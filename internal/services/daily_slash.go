package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/store"
)

type DailySlashService interface {
	InitializeGame(ctx context.Context, userId string) (DailySlashInitData, error)
	GetSearchableWeapons() []SearchWeaponData
	GetHint(ctx context.Context, userId string, hintNum int) (string, error)
	CheckGuess(ctx context.Context, userId string, weaponId int) (DailySlashCheckData, error)
	GetWinningData(ctx context.Context, userId string) (DailySlashWinningData, error)
}

type DailySlash struct {
	log             *slog.Logger
	answerCache     store.AnswerStore
	guessCountCache store.GuessCountsStore
	catalogCache    store.CatalogStore
	userCache       store.UserStore
}

func NewDailySlashGame(
	answerCache store.AnswerStore,
	guessCountCache store.GuessCountsStore,
	catalogCache store.CatalogStore,
	userCache store.UserStore,
) *DailySlash {

	return &DailySlash{
		answerCache:     answerCache,
		guessCountCache: guessCountCache,
		catalogCache:    catalogCache,
		userCache:       userCache,
	}
}

func (g *DailySlash) InitializeGame(ctx context.Context, userId string) (DailySlashInitData, error) {
	user, err := g.userCache.GetOrCreateUser(ctx, userId)
	if err != nil {
		return DailySlashInitData{}, fmt.Errorf("daily slash service: initialize game: %w", err)
	}

	checks := make(map[int]domain.WeaponChecks, len(user.DailySlash.Checks))
	for _, c := range user.DailySlash.Checks {
		checks[c.WeaponID] = c
	}

	guesses := make([]WeaponGuess, 0, len(user.DailySlash.Game.Guesses))

	for _, weaponID := range slices.Backward(user.DailySlash.Game.Guesses) {

		guessedWeapon, ok := g.catalogCache.GetWeapon(weaponID)
		if !ok {
			return DailySlashInitData{}, fmt.Errorf("daily slash service: initialize game: user with id: %s guessed weapon with id: %v doesn't exist", user.UserID, weaponID)
		}

		check, ok := checks[guessedWeapon.ID]
		if !ok {
			return DailySlashInitData{}, fmt.Errorf("daily slash service: initialize game: user with id: %v guessed weapon with id: %v does not have associated checks", user.UserID, guessedWeapon.ID)
		}

		guesses = append(guesses, WeaponGuess{
			Weapon: toWeaponData(guessedWeapon),
			Checks: toWeaponCheckData(check),
		})
	}

	previousWeapon := toPreview(g.answerCache.GetAnswers().DailySlash.PrevWeapon)

	output := DailySlashInitData{
		PreviousWeapon: previousWeapon,
		GuessedIDs:     user.DailySlash.Game.Guesses,
		Guesses:        guesses,
		Finished:       user.DailySlash.Game.Finished,
	}

	return output, nil
}

func (g *DailySlash) GetSearchableWeapons() []SearchWeaponData {
	return toSearchableWeapons(g.catalogCache.GetSearchableWeapons())
}

func (g *DailySlash) GetHint(ctx context.Context, userId string, hintNum int) (string, error) {
	if hintNum < 1 || hintNum > 3 {
		return "", domain.NotFound("The requested hint does not exist", nil)
	}

	defer g.userCache.LockUser(userId)()

	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", domain.UserNotFound("User not found", err)
		} else {
			return "", fmt.Errorf("daily slash service: get hint: %w", err)
		}
	}

	weapon := g.answerCache.GetAnswers().DailySlash.CurrentWeapon

	switch hintNum {
	case 1:
		if len(user.DailySlash.Game.Guesses) < 4 {
			return "", domain.Conflict("User has not guessed enough for this hint", nil)
		}
		return weapon.ModeObtained, nil
	case 2:
		if len(user.DailySlash.Game.Guesses) < 7 {
			return "", domain.Conflict("User has not guessed enough for this hint", nil)
		}
		return weapon.WeaponType, nil
	case 3:
		if len(user.DailySlash.Game.Guesses) < 12 {
			return "", domain.Conflict("User has not guessed enough for this hint", nil)
		}
		return weapon.Info.ImagePath, nil
	default:
		return "", domain.NotFound("The requested hint does not exist", nil)
	}
}

func (g *DailySlash) CheckGuess(ctx context.Context, userId string, weaponId int) (DailySlashCheckData, error) {
	defer g.userCache.LockUser(userId)()

	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return DailySlashCheckData{}, domain.UserNotFound("User not found", err)
		} else {
			return DailySlashCheckData{}, fmt.Errorf("daily slash service: check guess: %w", err)
		}
	}

	if user.DailySlash.Game.Finished {
		return DailySlashCheckData{}, domain.Conflict("Game already finished", nil)
	}

	if slices.Contains(user.DailySlash.Game.Guesses, weaponId) {
		return DailySlashCheckData{}, domain.Conflict("User previously guessed this weapon", nil)
	}

	weaponAnswer := g.answerCache.GetAnswers().DailySlash.CurrentWeapon
	guessedWeapon, ok := g.catalogCache.GetWeapon(weaponId)
	if !ok {
		return DailySlashCheckData{}, domain.NotFound("The requested weapon doesn't exist", nil)
	}

	checks := generateWeaponChecks(guessedWeapon, weaponAnswer)
	correct := weaponAnswer.ID == guessedWeapon.ID

	if correct {
		position, err := g.guessCountCache.IncrementDailySlashCount(ctx)
		if err != nil {
			return DailySlashCheckData{}, fmt.Errorf("daily slash service: check guess: %w", err)
		}

		user.DailySlash.Game.Finished = true
		user.DailySlash.Game.Position = position
	}

	user.DailySlash.Game.Guesses = append(user.DailySlash.Game.Guesses, guessedWeapon.ID)
	user.DailySlash.Checks = append(user.DailySlash.Checks, checks)

	err = g.userCache.UpsertUser(ctx, user)
	if err != nil {
		return DailySlashCheckData{}, fmt.Errorf("daily slash service: check guess: %w", err)
	}

	return DailySlashCheckData{
		Finished: correct,
		GuessResult: WeaponGuess{
			Weapon: toWeaponData(guessedWeapon),
			Checks: toWeaponCheckData(checks),
		},
	}, nil
}

func (g *DailySlash) GetWinningData(ctx context.Context, userId string) (DailySlashWinningData, error) {
	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return DailySlashWinningData{}, domain.UserNotFound("User not found", err)
		} else {
			return DailySlashWinningData{}, fmt.Errorf("daily slash service: get winning data: %w", err)
		}
	}

	if !user.DailySlash.Game.Finished {
		return DailySlashWinningData{}, domain.Conflict("User isn't finished guessing", nil)
	}

	return DailySlashWinningData{
		Position: user.DailySlash.Game.Position,
	}, nil
}

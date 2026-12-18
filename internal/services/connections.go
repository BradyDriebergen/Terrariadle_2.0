package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/store"
)

type ConnectionsService interface {
	InitializeGame(ctx context.Context, userId string) (ConnectionsInitData, error)
	CheckGuess(ctx context.Context, userId string, guessedOptions []string) (ConnectionsCheckData, error)
	RevealAnswers(ctx context.Context, userId string) (ConnectionsRevealData, error)
	GetWinningData(ctx context.Context, userId string) (ConnectionsWinningData, error)
}

type Connections struct {
	answerCache     store.AnswerStore
	guessCountCache store.GuessCountsStore
	catalogCache    store.CatalogStore
	userCache       store.UserStore
}

func NewConnectionsGame(
	answerCache store.AnswerStore,
	guessCountCache store.GuessCountsStore,
	catalogCache store.CatalogStore,
	userCache store.UserStore,
) *Connections {

	return &Connections{
		answerCache:     answerCache,
		guessCountCache: guessCountCache,
		catalogCache:    catalogCache,
		userCache:       userCache,
	}
}

func (g *Connections) InitializeGame(ctx context.Context, userId string) (ConnectionsInitData, error) {
	user, err := g.userCache.GetOrCreateUser(ctx, userId)
	if err != nil {
		return ConnectionsInitData{}, fmt.Errorf("connections service: initialize game: %w", err)
	}

	answerOptions := g.answerCache.GetAnswers().Connections.Options
	userGuesses := user.Connections.Game.Guesses

	guessedCategoryMap := make(map[int][]string) // category id -> options slice
	guessedCategories := []SolvedCategory{}
	options := []string{}

	for _, o := range answerOptions {
		if slices.Contains(userGuesses, o.CategoryID) {
			guessedCategoryMap[o.CategoryID] = append(guessedCategoryMap[o.CategoryID], o.Option)
		} else {
			options = append(options, o.Option)
		}
	}

	for catId := range guessedCategoryMap {
		category, ok := g.catalogCache.GetCategory(catId)
		if !ok {
			return ConnectionsInitData{}, fmt.Errorf("connections service: initialize game: failed to find the category with the id %v: category doesn't exist", catId)
		}

		guessedCategories = append(guessedCategories, SolvedCategory{
			Name:    category.Category,
			Options: guessedCategoryMap[catId],
		})
	}

	shuffleOptions(options)

	return ConnectionsInitData{
		Attempts:         user.Connections.Attempts,
		Finished:         user.Connections.Game.Finished,
		Options:          options,
		SolvedCategories: guessedCategories,
	}, nil
}

func (g *Connections) CheckGuess(ctx context.Context, userId string, guessedOptions []string) (ConnectionsCheckData, error) {
	if err := validateGuessedOptions(guessedOptions); err != nil {
		return ConnectionsCheckData{}, err
	}

	defer g.userCache.LockUser(userId)()

	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return ConnectionsCheckData{}, domain.UserNotFound("User not found", err)
		} else {
			return ConnectionsCheckData{}, fmt.Errorf("connections service: check guess: %w", err)
		}
	}

	if user.Connections.Game.Finished {
		return ConnectionsCheckData{}, domain.Conflict("Game already finished", nil)
	}

	if user.Connections.Attempts <= 0 {
		return ConnectionsCheckData{}, domain.Conflict("User does not have any more attempts", nil)
	}

	answerOptions := g.answerCache.GetAnswers().Connections.Options
	answerMap := make(map[string]int, 16) // option -> answer category id
	for _, o := range answerOptions {
		answerMap[o.Option] = o.CategoryID
	}

	oneAway := false
	isCorrect := false
	correctGuess := SolvedCategory{}

	guessedCategoryIdMap := make(map[int]int) // id -> id count

	for _, guess := range guessedOptions {
		guessedID, ok := answerMap[guess]
		if !ok {
			return ConnectionsCheckData{}, domain.NotFound("Connection guess is not an option", nil)
		}

		guessedCategoryIdMap[guessedID] += 1
		switch guessedCategoryIdMap[guessedID] {
		case 3:
			oneAway = true
		case 4:
			if slices.Contains(user.Connections.Game.Guesses, guessedID) {
				return ConnectionsCheckData{}, domain.Conflict("User already guessed this category", nil)
			}

			oneAway = false
			isCorrect = true

			correctCategory, ok := g.catalogCache.GetCategory(guessedID)
			if !ok {
				return ConnectionsCheckData{}, fmt.Errorf("connections service: check guess: failed to find category with id: %v: category doesn't exist", guessedID)
			}

			correctGuess = SolvedCategory{
				Name:    correctCategory.Category,
				Options: guessedOptions,
			}

			user.Connections.Game.Guesses = append(user.Connections.Game.Guesses, guessedID)
		}
	}

	if !isCorrect {
		user.Connections.Attempts--

		if user.Connections.Attempts <= 0 {
			user.Connections.Game.Finished = true
		}
	} else if len(user.Connections.Game.Guesses) == 4 {
		position, err := g.guessCountCache.IncrementConnectionsCount(ctx)
		if err != nil {
			return ConnectionsCheckData{}, fmt.Errorf("connections service: check guess: %w", err)
		}

		user.Connections.Game.Finished = true
		user.Connections.Game.Position = position
	}

	err = g.userCache.UpsertUser(ctx, user)
	if err != nil {
		return ConnectionsCheckData{}, fmt.Errorf("connections service: check guess: %w", err)
	}

	return ConnectionsCheckData{
		Attempts:     user.Connections.Attempts,
		IsCorrect:    isCorrect,
		OneAway:      oneAway,
		CorrectGuess: correctGuess,
		Finished:     user.Connections.Game.Finished,
	}, nil
}

func (g *Connections) RevealAnswers(ctx context.Context, userId string) (ConnectionsRevealData, error) {
	defer g.userCache.LockUser(userId)()

	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return ConnectionsRevealData{}, domain.UserNotFound("User not found", err)
		} else {
			return ConnectionsRevealData{}, fmt.Errorf("connections service: reveal answers: %w", err)
		}
	}

	if user.Connections.Attempts > 0 {
		return ConnectionsRevealData{}, domain.Conflict("User still has attempts", nil)
	}

	answerOptions := g.answerCache.GetAnswers().Connections.Options
	userGuesses := user.Connections.Game.Guesses

	correctCategoryMap := make(map[int][]string) // category id -> options slice
	correctCategories := []SolvedCategory{}

	for _, o := range answerOptions {
		if !slices.Contains(userGuesses, o.CategoryID) {
			userGuesses = append(userGuesses, o.CategoryID)
		}

		correctCategoryMap[o.CategoryID] = append(correctCategoryMap[o.CategoryID], o.Option)
	}

	for catId := range correctCategoryMap {
		category, ok := g.catalogCache.GetCategory(catId)
		if !ok {
			return ConnectionsRevealData{}, fmt.Errorf("connections service: reveal answers: failed to reveal category with id: %v: category doesn't exist", catId)
		}

		correctCategories = append(correctCategories, SolvedCategory{
			Name:    category.Category,
			Options: correctCategoryMap[catId],
		})
	}

	user.Connections.Game.Guesses = userGuesses

	err = g.userCache.UpsertUser(ctx, user)
	if err != nil {
		return ConnectionsRevealData{}, fmt.Errorf("connections service: reveal answers: %w", err)
	}

	return ConnectionsRevealData{
		RevealedCategories: correctCategories,
	}, nil
}

func (g *Connections) GetWinningData(ctx context.Context, userId string) (ConnectionsWinningData, error) {
	user, err := g.userCache.GetUser(ctx, userId)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return ConnectionsWinningData{}, domain.UserNotFound("User not found", err)
		} else {
			return ConnectionsWinningData{}, fmt.Errorf("connections service: get winning data: %w", err)
		}
	}

	if !user.Connections.Game.Finished {
		return ConnectionsWinningData{}, domain.Conflict("User isn't finished guessing", err)
	}

	return ConnectionsWinningData{
		Position: user.Connections.Game.Position,
	}, nil
}

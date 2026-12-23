package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/store"
	"time"
)

type PuzzleRefreshJob struct {
	log             *slog.Logger
	answerStore     store.AnswerStore
	guessCountStore store.GuessCountsStore
	catalogStore    store.CatalogStore
	userStore       store.UserStore
	nextReset       domain.NextResetFunc
	rng             *rand.Rand
}

func NewPuzzleRefresh(
	as store.AnswerStore,
	gcs store.GuessCountsStore,
	cs store.CatalogStore,
	us store.UserStore,
	nextReset domain.NextResetFunc,
) *PuzzleRefreshJob {

	return &PuzzleRefreshJob{
		log:             slog.Default().With("job", "daily_refresh"),
		answerStore:     as,
		catalogStore:    cs,
		guessCountStore: gcs,
		userStore:       us,
		nextReset:       nextReset,
		rng:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// TODO: add a retry if the job fails to refresh

func (j *PuzzleRefreshJob) Start(ctx context.Context) {
	j.log.Info("job started")

	next := j.answerStore.GetAnswers().NextResetTime
	var err error

	// If a reset was missed (e.g. server was down at midnight), refresh immediately.
	if next.Before(time.Now()) {
		next, err = j.refresh(ctx)
		if err != nil {
			j.log.ErrorContext(ctx, "an error occured when refreshing", "error", err)
		}
	}

	for {
		select {
		case <-ctx.Done():
			j.log.Info("job stopped")
			return
		case <-time.After(time.Until(next)):
			next, err = j.refresh(ctx)
			if err != nil {
				j.log.ErrorContext(ctx, "an error occured when refreshing", "error", err)
			}
		}
	}
}

func (j *PuzzleRefreshJob) refresh(parent context.Context) (time.Time, error) {
	// Lets the refresh job finish if shutdown signal is made
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 30*time.Second)
	defer cancel()

	j.log.InfoContext(ctx, "refreshing daily answers...")

	now := time.Now()
	// Add a second to avoid returning the same next reset time
	next := j.nextReset(now.Add(1 * time.Second))

	err := j.answerStore.UpsertAnswers(ctx, domain.DailyAnswers{
		DailySlash:    j.refreshWeapons(),
		Connections:   j.refreshCategories(),
		GuessTheNpc:   j.refreshNpc(),
		Hangman:       j.refreshEnemy(),
		TerraTrivia:   j.refreshTriviaQuestions(),
		ResetTime:     now,
		NextResetTime: next,
	})
	if err != nil {
		return next, fmt.Errorf("upserting refreshed answers: %w", err)
	}

	err = j.guessCountStore.ResetGuessCounts(ctx)
	if err != nil {
		return next, fmt.Errorf("refreshing guess counts: %w", err)
	}

	err = j.userStore.DropAllUsers(ctx)
	if err != nil {
		return next, fmt.Errorf("refreshing users: %w", err)
	}

	j.log.InfoContext(ctx, "daily answers refresh complete")

	return next, nil
}

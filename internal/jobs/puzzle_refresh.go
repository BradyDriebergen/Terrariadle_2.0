package jobs

import (
	"context"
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

func (j *PuzzleRefreshJob) Start(ctx context.Context) {
	j.log.Info("job started")

	next := j.answerStore.GetAnswers().NextResetTime

	// If a reset was missed (e.g. server was down at midnight), refresh immediately.
	if next.Before(time.Now()) {
		next = j.refresh(ctx)
	}

	for {
		select {
		case <-ctx.Done():
			j.log.Info("job stopped")
			return
		case <-time.After(time.Until(next)):
			next = j.refresh(ctx)
		}
	}
}

func (j *PuzzleRefreshJob) refresh(parent context.Context) time.Time {
	// Lets the refresh job finish if shutdown signal is made
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 30*time.Second)
	defer cancel()

	j.log.InfoContext(ctx, "refreshing daily answers...")

	now := time.Now()
	next := j.nextReset(now)

	j.answerStore.UpsertAnswers(ctx, domain.DailyAnswers{
		DailySlash:    j.refreshWeapons(),
		Connections:   j.refreshCategories(),
		GuessTheNpc:   j.refreshNpc(),
		Hangman:       j.refreshEnemy(),
		TerraTrivia:   j.refreshTriviaQuestions(),
		ResetTime:     now,
		NextResetTime: next,
	})

	j.guessCountStore.ResetGuessCounts(ctx)
	j.userStore.DropAllUsers(ctx)

	j.log.InfoContext(ctx, "daily answers refresh complete")

	return next
}

package jobs

import (
	"context"
	"log/slog"
	"terrariadle-backend/internal/store"
	"time"
)

type UserFlushJob struct {
	log       *slog.Logger
	userStore store.UserStore
}

func NewUserFlush(us store.UserStore) *UserFlushJob {
	return &UserFlushJob{
		log:       slog.Default().With("job", "user_flusher"),
		userStore: us,
	}
}

func (j *UserFlushJob) Start(ctx context.Context) {
	j.log.Info("job started")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)

			flushedCount, err := j.userStore.FlushDirty(flushCtx)
			if err != nil {
				j.log.ErrorContext(flushCtx, "user flush error", "error", err)
			}
			userCount := j.userStore.EvictStale()

			j.log.InfoContext(flushCtx, "dirty user flush complete",
				"flushed_users", flushedCount,
				"cached_users", userCount,
			)

			cancel()
		case <-ctx.Done():
			j.log.Info("job stopping")

			flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)

			flushedCount, err := j.userStore.FlushDirty(flushCtx)
			if err != nil {
				j.log.ErrorContext(flushCtx, "final user flush error", "error", err)
			}

			j.log.InfoContext(flushCtx, "job stopped", "flushed_users", flushedCount)

			cancel()
			return
		}
	}
}

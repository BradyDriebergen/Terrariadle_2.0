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
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()

			if err := j.userStore.FlushDirty(ctx); err != nil {
				j.log.Error("user flush error", "error", err)
			}
			count := j.userStore.EvictStale()

			j.log.Info("dirty user flush complete", "ammount", count)

		case <-ctx.Done():
			j.log.Info("job stopping")

			flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := j.userStore.FlushDirty(flushCtx); err != nil {
				j.log.Error("final user flush error:", "error", err)
			}

			j.log.Info("job stopped")
			return
		}
	}
}

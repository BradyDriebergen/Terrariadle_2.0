package jobs

import (
	"context"
	"log"
	"terrariadle-backend/internal/store"
	"time"
)

type UserFlushJob struct {
	userStore store.UserStore
}

func NewUserFlush(us store.UserStore) *UserFlushJob {
	return &UserFlushJob{userStore: us}
}

func (j *UserFlushJob) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := j.userStore.FlushDirty(ctx); err != nil {
				log.Printf("flush error: %v", err)
			}
			j.userStore.EvictStale()
		case <-ctx.Done():
			flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer cancel()
			if err := j.userStore.FlushDirty(flushCtx); err != nil {
				log.Printf("final flush error: %v", err)
			}
			return
		}
	}
}

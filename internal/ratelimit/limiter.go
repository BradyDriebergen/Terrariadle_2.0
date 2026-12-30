package ratelimit

import (
	"sync"
	"terrariadle-backend/internal/domain"
	"time"
)

type limiter struct {
	mu      sync.Mutex
	counts  map[string]int
	resetAt time.Time
	limit   int
	window  domain.NextResetFunc
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now := time.Now(); now.After(l.resetAt) {
		l.counts = make(map[string]int)
		l.resetAt = l.window(time.Now())
	}

	if l.counts[key] >= l.limit {
		return false
	}

	l.counts[key]++
	return true
}

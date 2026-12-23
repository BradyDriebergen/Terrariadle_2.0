package store

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"sync"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/repo"
	"time"
)

type UserStore interface {
	GetOrCreateUser(ctx context.Context, userID string) (domain.User, error)
	GetUser(ctx context.Context, userID string) (domain.User, error)
	UpsertUser(ctx context.Context, user domain.User) error
	DropAllUsers(ctx context.Context) error
	FlushDirty(ctx context.Context) (int, error)
	EvictStale() int
	LockUser(userID string) (unlock func())
}

// Number of striped per-user locks. Fixed size so memory never grows with user count.
const userLockCount = 256

type CachedUserStore struct {
	mu        sync.RWMutex
	userCache map[string]domain.User
	userRepo  repo.UserRepo
	userLocks [userLockCount]sync.Mutex
}

func NewUserStore(userRepo repo.UserRepo) *CachedUserStore {
	return &CachedUserStore{
		userCache: make(map[string]domain.User),
		userRepo:  userRepo,
	}
}

func (s *CachedUserStore) GetOrCreateUser(ctx context.Context, userID string) (domain.User, error) {
	s.mu.RLock()
	if user, ok := s.userCache[userID]; ok {
		s.mu.RUnlock()
		return user, nil
	}
	s.mu.RUnlock()

	user, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			// If no user is found, make a new one and put it in the cache
			user = createNewUser(userID)
		} else {
			return domain.User{}, fmt.Errorf("pull user from database (not in cache): %w", err)
		}
	}

	s.mu.Lock()
	// Prevents creating two new users from race condition
	if _, ok := s.userCache[userID]; !ok {
		s.userCache[userID] = user
	}
	s.mu.Unlock()

	return user, nil
}

func (s *CachedUserStore) GetUser(ctx context.Context, userID string) (domain.User, error) {
	s.mu.RLock()
	if user, ok := s.userCache[userID]; ok {
		s.mu.RUnlock()
		return user, nil
	}
	s.mu.RUnlock()

	user, err := s.userRepo.GetUser(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("pull user from database (not in cache): %w", err)
	}

	s.mu.Lock()
	user.LastSeen = time.Now()
	s.userCache[userID] = user
	s.mu.Unlock()

	return user, nil
}

func (s *CachedUserStore) UpsertUser(ctx context.Context, user domain.User) error {
	s.mu.Lock()
	user.Dirty = true
	user.LastSeen = time.Now()
	s.userCache[user.UserID] = user
	s.mu.Unlock()

	return nil
}

func (s *CachedUserStore) DropAllUsers(ctx context.Context) error {
	if err := s.userRepo.DropAllUserData(ctx); err != nil {
		return fmt.Errorf("clear user data from cache: %w", err)
	}

	s.mu.Lock()
	s.userCache = make(map[string]domain.User)
	s.mu.Unlock()

	return nil
}

func (s *CachedUserStore) FlushDirty(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	flushedCount := 0
	for userID, entry := range s.userCache {
		if !entry.Dirty {
			continue
		}

		if err := s.userRepo.UpsertUserData(ctx, entry); err != nil {
			return 0, fmt.Errorf("flush dirty users from cache: %w", err)
		}

		entry.Dirty = false
		s.userCache[userID] = entry
		flushedCount++
	}

	return flushedCount, nil
}

func (s *CachedUserStore) EvictStale() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-1 * time.Hour)

	for userID, entry := range s.userCache {
		if entry.LastSeen.Before(cutoff) && !entry.Dirty {
			delete(s.userCache, userID)
		}
	}

	return len(s.userCache)
}

// LockUser serializes read-modify-write requests for a single user (double-clicks, multiple tabs).
func (s *CachedUserStore) LockUser(userID string) (unlock func()) {
	h := fnv.New32a()
	h.Write([]byte(userID))
	l := &s.userLocks[h.Sum32()%userLockCount]

	l.Lock()
	return l.Unlock
}

func createNewUser(userID string) domain.User {
	emptyGame := domain.Game{
		Guesses:  []int{},
		Finished: false,
		Position: 0,
	}

	return domain.User{
		UserID: userID,
		DailySlash: domain.DailySlashGame{
			Game:   emptyGame,
			Checks: []domain.WeaponChecks{},
		},
		Connections: domain.ConnectionGame{
			Game:     emptyGame,
			Attempts: 4,
		},
		GuessTheNPC: domain.GuessTheNpcGame{
			Game:        emptyGame,
			GuessedName: "",
		},
		Hangman: domain.HangmanGame{
			Game:     emptyGame,
			Attempts: 6,
		},
		TerraTrivia: domain.TerraTriviaGame{
			Game: emptyGame,
		},
		LastSeen: time.Now(),
		Dirty:    true,
	}
}

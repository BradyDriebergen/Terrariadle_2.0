package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"terrariadle-backend/internal/api"
	"terrariadle-backend/internal/db"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/jobs"
	"terrariadle-backend/internal/repo"
	"terrariadle-backend/internal/services"
	"terrariadle-backend/internal/store"
	"terrariadle-backend/internal/web"
	"time"
)

type stores struct {
	user       *store.CachedUserStore
	catalog    *store.CachedCatalogStore
	answer     *store.CachedAnswerStore
	guessCount *store.CachedGuessCountsStore
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	interruptCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Read env variables
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		return fmt.Errorf("error: MONGODB_URI not set")
	}
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		return fmt.Errorf("error: SERVER_PORT not set")
	}
	dbName := os.Getenv("DB_NAME")
	if port == "" {
		return fmt.Errorf("error: DB_NAME not set")
	}

	// Connect to the database
	mongoDB, err := db.Connect(uri, dbName)
	if err != nil {
		return fmt.Errorf("db connect: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		db.Close(ctx, mongoDB)
	}()

	// Set up broker
	broker := domain.NewBroker()

	// Preload in-memory caches
	loadCtx, cancelLoad := context.WithTimeout(interruptCtx, 15*time.Second)
	stores, err := createStores(loadCtx, mongoDB, broker)
	cancelLoad()
	if err != nil {
		return err
	}

	// Waitgroup used to ensure jobs finish before closing the db connection
	jobCtx, cancelJobs := context.WithCancel(context.Background())
	defer cancelJobs()

	var jobsWG sync.WaitGroup
	startBackgroundJobs(jobCtx, &jobsWG, stores)

	// Start up server
	srvCtx, cancelSrv := context.WithCancel(context.Background())
	defer cancelSrv()

	srv := api.NewServer(srvCtx, ":"+port, buildServerDependencies(stores, broker))
	errCh := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("server error: %w", err)
		}
	}()

	fmt.Printf("Starting Terrariadle, listening on port :8080\n")

	select {
	case err := <-errCh:
		return err
	case <-interruptCtx.Done():
		stop() // a second signal kills the process immediately
	}

	fmt.Printf("shutting down\n")

	cancelSrv()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	cancelJobs()
	jobsWG.Wait()

	fmt.Println("server stopped cleanly")
	return nil
}

func createStores(ctx context.Context, mongoDB *db.MongoDB, broker *domain.Broker) (*stores, error) {
	userRepo := repo.NewUserRepo(mongoDB)
	catalogRepo := repo.NewCatalogRepo(mongoDB)
	answerRepo := repo.NewAnswerRepo(mongoDB)

	catalog, err := store.NewCatalogStore(ctx, catalogRepo)
	if err != nil {
		return nil, fmt.Errorf("catalog store: %w", err)
	}
	answer, err := store.NewAnswerStore(ctx, answerRepo, catalog)
	if err != nil {
		return nil, fmt.Errorf("answer store: %w", err)
	}
	guessCount, err := store.NewGuessCountStore(ctx, answerRepo, broker)
	if err != nil {
		return nil, fmt.Errorf("guess count store: %w", err)
	}
	user := store.NewUserStore(userRepo)

	return &stores{
		user:       user,
		catalog:    catalog,
		answer:     answer,
		guessCount: guessCount,
	}, nil
}

func buildServerDependencies(s *stores, b *domain.Broker) api.ServerDependencies {
	return api.ServerDependencies{
		DailySlash:  services.NewDailySlashGame(s.answer, s.guessCount, s.catalog, s.user),
		Connections: services.NewConnectionsGame(s.answer, s.guessCount, s.catalog, s.user),
		GuessTheNpc: services.NewGuessTheNpcGame(s.answer, s.guessCount, s.catalog, s.user),
		Hangman:     services.NewHangmanGame(s.answer, s.guessCount, s.catalog, s.user),
		TerraTrivia: services.NewTerraTriviaGame(s.answer, s.guessCount, s.catalog, s.user),
		Common:      services.NewCommonServices(s.guessCount, s.user),
		Broker:      b,
		FrontendFS:  web.Assets(),
	}
}

func startBackgroundJobs(ctx context.Context, wg *sync.WaitGroup, s *stores) {
	puzzleRefreshJob := jobs.NewPuzzleRefresh(s.answer, s.guessCount, s.catalog, s.user)
	userFlushJob := jobs.NewUserFlush(s.user)

	wg.Add(2)
	defer func() { defer wg.Done(); go puzzleRefreshJob.Start(ctx) }()
	defer func() { defer wg.Done(); go userFlushJob.Start(ctx) }()
}

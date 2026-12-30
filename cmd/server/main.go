package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"terrariadle-backend/internal/api"
	"terrariadle-backend/internal/broker"
	"terrariadle-backend/internal/config"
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
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	interruptCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Read env variables
	config, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: config.LogLevel,
	}))
	slog.SetDefault(logger)

	// Connect to the database
	mongoDB, err := db.Connect(config.MongoURI, config.DBName)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Close(ctx, mongoDB); err != nil {
			slog.Error("failed to close database", "error", err)
		}
	}()
	slog.Info("database successfully connected")

	// Set up broker
	broker := broker.NewBroker()

	// Preload in-memory caches
	loadCtx, cancelLoad := context.WithTimeout(interruptCtx, 15*time.Second)
	stores, err := createStores(loadCtx, mongoDB, broker)
	cancelLoad()
	if err != nil {
		return fmt.Errorf("failed to initialize stores: %w", err)
	}
	slog.Info("stores created and seeded")

	// Waitgroup used to ensure jobs finish before closing the db connection
	jobCtx, cancelJobs := context.WithCancel(context.Background())
	defer cancelJobs()

	var jobsWG sync.WaitGroup
	startBackgroundJobs(jobCtx, &jobsWG, stores, config.ResetSchedule)

	// Start up server
	srvCtx, cancelSrv := context.WithCancel(context.Background())
	defer cancelSrv()

	// Shutdown signal triggered by the shutdown of the server.
	shutdown := make(chan struct{})

	serverDependencies := buildServerHandlers(stores, broker, shutdown)
	frontend, err := web.Assets()
	if err != nil {
		return fmt.Errorf("load frontend file system: %w", err)
	}

	srv := api.NewServer(srvCtx, ":"+config.Port, serverDependencies, frontend, shutdown)
	errCh := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("failed to start stores: %w", err)
		}
	}()
	slog.Info("terrariadle server started", "port", config.Port)

	select {
	case err := <-errCh:
		return err
	case <-interruptCtx.Done():
		stop() // a second signal kills the process immediately
	}

	slog.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	slog.Info("shutting down jobs")
	cancelJobs()
	jobsWG.Wait()

	slog.Info("server shutdown cleanly")
	return nil
}

func createStores(ctx context.Context, mongoDB *db.MongoDB, broker *broker.Broker) (*stores, error) {
	userRepo := repo.NewUserRepo(mongoDB)
	catalogRepo := repo.NewCatalogRepo(mongoDB)
	answerRepo := repo.NewAnswerRepo(mongoDB)

	catalog, err := store.NewCatalogStore(ctx, catalogRepo)
	if err != nil {
		return nil, fmt.Errorf("initialize catalog store: %w", err)
	}
	answer, err := store.NewAnswerStore(ctx, answerRepo, catalog)
	if err != nil {
		return nil, fmt.Errorf("initialize answer store: %w", err)
	}
	guessCount, err := store.NewGuessCountStore(ctx, answerRepo, broker)
	if err != nil {
		return nil, fmt.Errorf("initialize guess count store: %w", err)
	}
	user := store.NewUserStore(userRepo)

	return &stores{
		user:       user,
		catalog:    catalog,
		answer:     answer,
		guessCount: guessCount,
	}, nil
}

func buildServerHandlers(s *stores, b *broker.Broker, shutdown chan struct{}) api.ServerHandlers {
	dailySlashService := services.NewDailySlashGame(s.answer, s.guessCount, s.catalog, s.user)
	connectionsService := services.NewConnectionsGame(s.answer, s.guessCount, s.catalog, s.user)
	guessTheNpcService := services.NewGuessTheNpcGame(s.answer, s.guessCount, s.catalog, s.user)
	hangmanService := services.NewHangmanGame(s.answer, s.guessCount, s.catalog, s.user)
	terraTriviaService := services.NewTerraTriviaGame(s.answer, s.guessCount, s.catalog, s.user)
	commonService := services.NewCommonService(s.guessCount, s.answer, s.user)

	return api.ServerHandlers{
		DailySlash:  api.NewDailySlashHandler(dailySlashService),
		Connections: api.NewConnectionsHandler(connectionsService),
		GuessTheNpc: api.NewGuessTheNpcHandler(guessTheNpcService),
		Hangman:     api.NewHangmanHandler(hangmanService),
		TerraTrivia: api.NewTerraTriviaHandler(terraTriviaService),
		Common:      api.NewCommonHandler(commonService, b, shutdown),
	}
}

func startBackgroundJobs(ctx context.Context, wg *sync.WaitGroup, s *stores, resetSchedule domain.NextResetFunc) {
	puzzleRefreshJob := jobs.NewPuzzleRefresh(s.answer, s.guessCount, s.catalog, s.user, resetSchedule)
	userFlushJob := jobs.NewUserFlush(s.user)

	wg.Go(func() { puzzleRefreshJob.Start(ctx) })
	wg.Go(func() { userFlushJob.Start(ctx) })
}

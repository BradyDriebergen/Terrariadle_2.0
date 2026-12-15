package api

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
	"time"
)

type Server struct {
	httpServer *http.Server
	cancelBase context.CancelFunc
	shutdown   chan struct{}
	deps       ServerDependencies
}

type ServerDependencies struct {
	DailySlash  services.DailySlashService
	Connections services.ConnectionsService
	GuessTheNpc services.GuessTheNpcService
	Hangman     services.HangmanService
	TerraTrivia services.TerraTriviaService
	Common      services.CommonService
	Broker      domain.GuessCountBroker
	FrontendFS  fs.FS
}

func NewServer(
	ctx context.Context,
	addr string,
	d ServerDependencies,
) *Server {
	baseCtx, cancelBase := context.WithCancel(ctx)

	s := &Server{
		cancelBase: cancelBase,
		shutdown:   make(chan struct{}),
		deps:       d,
	}

	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           s.newMux(),
		BaseContext:       func(_ net.Listener) context.Context { return baseCtx },
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Channel used to close SSE connections on shutdown request
	s.httpServer.RegisterOnShutdown(func() { close(s.shutdown) })

	return s
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	s.cancelBase()
	return err
}

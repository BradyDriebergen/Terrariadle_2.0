package api

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
)

type Server struct {
	httpServer *http.Server
	cancelBase context.CancelFunc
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
		deps:       d,
	}

	s.httpServer = &http.Server{
		Addr:        addr,
		Handler:     s.newMux(),
		BaseContext: func(_ net.Listener) context.Context { return baseCtx },
	}

	return s
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.cancelBase()
	return s.httpServer.Shutdown(ctx)
}

package api

import (
	"context"
	"io/fs"
	"net"
	"net/http"
	"time"
)

type Server struct {
	httpServer *http.Server
	cancelBase context.CancelFunc
	frontend   fs.FS
	handlers   ServerHandlers
}

type ServerHandlers struct {
	DailySlash  *DailySlashHandler
	Connections *ConnectionsHandler
	GuessTheNpc *GuessTheNpcHandler
	Hangman     *HangmanHandler
	TerraTrivia *TerraTriviaHandler
	Common      *CommonHandler
}

func NewServer(
	ctx context.Context,
	addr string,
	h ServerHandlers,
	f fs.FS,
	shutdown chan struct{},
) *Server {
	baseCtx, cancelBase := context.WithCancel(ctx)

	s := &Server{
		cancelBase: cancelBase,
		handlers:   h,
		frontend:   f,
	}

	s.httpServer = &http.Server{
		Addr:              addr,
		Handler:           s.newMux(),
		BaseContext:       func(_ net.Listener) context.Context { return baseCtx },
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Channel used to close SSE connections on shutdown request
	s.httpServer.RegisterOnShutdown(func() { close(shutdown) })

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

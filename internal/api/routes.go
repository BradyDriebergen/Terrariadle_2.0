package api

import (
	"io/fs"
	"net/http"
	"strings"
)

func (s *Server) newMux() http.Handler {
	mux := http.NewServeMux()

	s.registerCommonRoutes(mux)
	s.registerDailySlashRoutes(mux)
	s.registerConnectionsRoutes(mux)
	s.registerGuessTheNpcRoutes(mux)
	s.registerHangmanRoutes(mux)
	s.registerTerraTriviaRoutes(mux)

	mux.Handle("/", s.spaHandler())

	return mux
}

func (s *Server) spaHandler() http.Handler {
	fileServer := http.FileServer(http.FS(s.frontend))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if _, err := fs.Stat(s.frontend, path); err != nil {
			r.URL.Path = "/" // fall back to index.html for client-side routes
		}
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) registerCommonRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", s.handlers.Common.checkHealth)
	mux.HandleFunc("GET /api/remaining-time", s.handlers.Common.getRemainingTime)
	mux.HandleFunc("GET /api/guess-count", s.handlers.Common.guessCountStream)
	mux.HandleFunc("GET /api/finished-games", s.handlers.Common.getUserGameStatuses)
}

func (s *Server) registerDailySlashRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/daily-slash/initialize-game", s.handlers.DailySlash.initializeDailySlashGame)
	mux.HandleFunc("GET /api/daily-slash/search-items", s.handlers.DailySlash.getDailySlashSearchItems)
	mux.HandleFunc("GET /api/daily-slash/hint", s.handlers.DailySlash.getDailySlashHint)
	mux.HandleFunc("POST /api/daily-slash/check-guess", s.handlers.DailySlash.checkDailySlashGuess)
	mux.HandleFunc("GET /api/daily-slash/winning-data", s.handlers.DailySlash.getDailySlashWinningData)
}

func (s *Server) registerConnectionsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/connections/initialize-game", s.handlers.Connections.initializeConnectionsGame)
	mux.HandleFunc("POST /api/connections/check-guess", s.handlers.Connections.checkConnectionsGuess)
	mux.HandleFunc("POST /api/connections/reveal-answers", s.handlers.Connections.revealConnectionAnswers)
	mux.HandleFunc("GET /api/connections/winning-data", s.handlers.Connections.getConnectionsWinningData)
}

func (s *Server) registerGuessTheNpcRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/guess-the-npc/initialize-game", s.handlers.GuessTheNpc.initializeNpcGame)
	mux.HandleFunc("GET /api/guess-the-npc/search-items", s.handlers.GuessTheNpc.getNpcSearchItems)
	mux.HandleFunc("POST /api/guess-the-npc/check-guess", s.handlers.GuessTheNpc.checkNpcGuess)
	mux.HandleFunc("GET /api/guess-the-npc/winning-data", s.handlers.GuessTheNpc.getNpcWinningData)
	mux.HandleFunc("POST /api/guess-the-npc/check-name-guess", s.handlers.GuessTheNpc.checkNpcNameGuess)
}

func (s *Server) registerHangmanRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/hangman/initialize-game", s.handlers.Hangman.initializeHangmanGame)
	mux.HandleFunc("POST /api/hangman/check-guess", s.handlers.Hangman.checkHangmanGuess)
	mux.HandleFunc("GET /api/hangman/winning-data", s.handlers.Hangman.getHangmanWinningData)
}

func (s *Server) registerTerraTriviaRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/terratrivia/initialize-game", s.handlers.TerraTrivia.initializeTerraTriviaGame)
	mux.HandleFunc("POST /api/terratrivia/check-guess", s.handlers.TerraTrivia.checkTerraTriviaGuess)
	mux.HandleFunc("GET /api/terratrivia/winning-data", s.handlers.TerraTrivia.getTerraTriviaWinningData)
}

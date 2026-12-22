package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"terrariadle-backend/internal/domain"
)

func (s *Server) initializeDailySlashGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := s.deps.DailySlash.InitializeGame(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) getDailySlashSearchItems(w http.ResponseWriter, r *http.Request) {
	result := s.deps.DailySlash.GetSearchableWeapons()

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) getDailySlashHint(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	hint := r.URL.Query().Get("hint")
	hintNumber, err := strconv.Atoi(hint)
	if err != nil {
		writeError(w, r, domain.InvalidInput("Hint must be a number", nil))
		return
	}

	result, err := s.deps.DailySlash.GetHint(r.Context(), userID, hintNumber)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) checkDailySlashGuess(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		UserID string `json:"user_id"`
		Guess  int    `json:"guess"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, r, domain.InvalidInput("Invalid body for request", err))
		return
	}

	if strings.TrimSpace(payload.UserID) == "" {
		writeError(w, r, domain.InvalidInput("Invalid user id", nil))
		return
	}

	result, err := s.deps.DailySlash.CheckGuess(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) getDailySlashWinningData(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := s.deps.DailySlash.GetWinningData(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

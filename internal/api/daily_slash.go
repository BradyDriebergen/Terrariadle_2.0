package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) initializeDailySlashGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "missing user_id")
		return
	}

	result, err := s.deps.DailySlash.InitializeGame(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, result); err != nil {
		// Add logger later
	}
}

func (s *Server) getDailySlashSearchItems(w http.ResponseWriter, r *http.Request) {
	result := s.deps.DailySlash.GetSearchableWeapons()

	if err := writeJSON(w, http.StatusOK, result); err != nil {
		// Add logger later
	}
}

func (s *Server) getDailySlashHint(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "missing user_id")
		return
	}

	hint := r.URL.Query().Get("hint")
	hintNumber, err := strconv.Atoi(hint)
	if err != nil {
		writeError(w, http.StatusBadRequest, "hint must be a number")
		return
	}

	result, err := s.deps.DailySlash.GetHint(r.Context(), userID, hintNumber)
	if err != nil {
		handleError(w, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, result); err != nil {
		// Add logger later
	}
}

func (s *Server) checkDailySlashGuess(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		UserID string `json:"user_id"`
		Guess  int    `json:"guess"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body for request")
		return
	}

	if strings.TrimSpace(payload.UserID) == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	result, err := s.deps.DailySlash.CheckGuess(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		handleError(w, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, result); err != nil {
		// Add logger later
	}
}

func (s *Server) getDailySlashWinningData(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "missing user_id")
		return
	}

	result, err := s.deps.DailySlash.GetWinningData(r.Context(), userID)
	if err != nil {
		handleError(w, err)
		return
	}

	if err := writeJSON(w, http.StatusOK, result); err != nil {
		// Add logger later
	}
}

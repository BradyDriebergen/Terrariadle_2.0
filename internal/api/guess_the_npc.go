package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"terrariadle-backend/internal/domain"
)

func (s *Server) initializeNpcGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := s.deps.GuessTheNpc.InitializeGame(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) getNpcSearchItems(w http.ResponseWriter, r *http.Request) {
	result := s.deps.GuessTheNpc.GetSearchableNpcs()

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) checkNpcGuess(w http.ResponseWriter, r *http.Request) {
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

	result, err := s.deps.GuessTheNpc.CheckGuess(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) getNpcWinningData(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := s.deps.GuessTheNpc.GetWinningData(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (s *Server) checkNpcNameGuess(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		UserID string `json:"user_id"`
		Guess  string `json:"guess"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, r, domain.InvalidInput("Invalid body for request", err))
		return
	}

	if strings.TrimSpace(payload.UserID) == "" {
		writeError(w, r, domain.InvalidInput("Invalid user id", nil))
		return
	}

	result, err := s.deps.GuessTheNpc.CheckName(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

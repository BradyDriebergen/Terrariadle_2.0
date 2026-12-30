package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
)

type GuessTheNpcHandler struct {
	service services.GuessTheNpcService
}

func NewGuessTheNpcHandler(s services.GuessTheNpcService) *GuessTheNpcHandler {
	return &GuessTheNpcHandler{service: s}
}

func (h *GuessTheNpcHandler) initializeNpcGame(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := h.service.InitializeGame(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (h *GuessTheNpcHandler) getNpcSearchItems(w http.ResponseWriter, r *http.Request) {
	result := h.service.GetSearchableNpcs()

	writeJSON(w, r, http.StatusOK, result)
}

func (h *GuessTheNpcHandler) checkNpcGuess(w http.ResponseWriter, r *http.Request) {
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

	result, err := h.service.CheckGuess(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (h *GuessTheNpcHandler) getNpcWinningData(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result, err := h.service.GetWinningData(r.Context(), userID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (h *GuessTheNpcHandler) checkNpcNameGuess(w http.ResponseWriter, r *http.Request) {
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

	result, err := h.service.CheckName(r.Context(), payload.UserID, payload.Guess)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

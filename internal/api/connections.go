package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
)

type ConnectionsHandler struct {
	service services.ConnectionsService
}

func NewConnectionsHandler(s services.ConnectionsService) *ConnectionsHandler {
	return &ConnectionsHandler{service: s}
}

func (h *ConnectionsHandler) initializeConnectionsGame(w http.ResponseWriter, r *http.Request) {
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

func (h *ConnectionsHandler) checkConnectionsGuess(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		UserID string   `json:"user_id"`
		Guess  []string `json:"guess"`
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

func (h *ConnectionsHandler) revealConnectionAnswers(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		UserID string `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, r, domain.InvalidInput("Invalid body for request", err))
		return
	}

	if strings.TrimSpace(payload.UserID) == "" {
		writeError(w, r, domain.InvalidInput("Invalid user id", nil))
		return
	}

	result, err := h.service.RevealAnswers(r.Context(), payload.UserID)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (h *ConnectionsHandler) getConnectionsWinningData(w http.ResponseWriter, r *http.Request) {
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

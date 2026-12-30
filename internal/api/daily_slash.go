package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
)

type DailySlashHandler struct {
	service services.DailySlashService
}

func NewDailySlashHandler(s services.DailySlashService) *DailySlashHandler {
	return &DailySlashHandler{service: s}
}

func (h *DailySlashHandler) initializeDailySlashGame(w http.ResponseWriter, r *http.Request) {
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

func (h *DailySlashHandler) getDailySlashSearchItems(w http.ResponseWriter, r *http.Request) {
	result := h.service.GetSearchableWeapons()

	writeJSON(w, r, http.StatusOK, result)
}

func (h *DailySlashHandler) getDailySlashHint(w http.ResponseWriter, r *http.Request) {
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

	result, err := h.service.GetHint(r.Context(), userID, hintNumber)
	if err != nil {
		writeError(w, r, err)
		return
	}

	writeJSON(w, r, http.StatusOK, result)
}

func (h *DailySlashHandler) checkDailySlashGuess(w http.ResponseWriter, r *http.Request) {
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

func (h *DailySlashHandler) getDailySlashWinningData(w http.ResponseWriter, r *http.Request) {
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

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"terrariadle-backend/internal/broker"
	"terrariadle-backend/internal/domain"
	"terrariadle-backend/internal/services"
)

type CommonHandler struct {
	service  services.CommonService
	broker   broker.GuessCountBroker
	shutdown <-chan struct{}
}

func NewCommonHandler(
	s services.CommonService,
	b broker.GuessCountBroker,
	shutdown <-chan struct{},
) *CommonHandler {
	return &CommonHandler{service: s, broker: b, shutdown: shutdown}
}

func (h *CommonHandler) checkHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *CommonHandler) getRemainingTime(w http.ResponseWriter, r *http.Request) {
	remaining := h.service.GetRemainingTime()

	writeJSON(w, r, http.StatusOK, remaining)
}

func (h *CommonHandler) guessCountStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, r, domain.Internal("streaming unsupported",
			fmt.Errorf("flusher initialization failed: streaming unsupported")),
		)
		return
	}

	mode := broker.GameMode(r.URL.Query().Get("mode"))
	if !validGameMode(mode) {
		writeError(w, r, domain.InvalidInput("invalid game mode", nil))
		return
	}

	ch := h.broker.Subscribe()
	defer h.broker.Unsubscribe(ch)

	// Ignore error because it's already accounted for
	initialCount, _ := h.service.GetGuessCount(mode)
	initialEvent := broker.GuessCountEvent{GameMode: mode, Count: initialCount}
	data, _ := json.Marshal(initialEvent)
	fmt.Fprintf(w, "data: %s\n\n", data)
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-h.shutdown:
			return
		case event := <-ch:
			if event.GameMode != mode {
				continue // not our game mode, skip it
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (h *CommonHandler) getUserGameStatuses(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserID(r)
	if !ok {
		writeError(w, r, domain.InvalidInput("Missing user id", nil))
		return
	}

	result := h.service.GetUserFinishedGames(r.Context(), userID)

	writeJSON(w, r, http.StatusOK, result)
}

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"terrariadle-backend/internal/broker"
	"terrariadle-backend/internal/domain"
)

type errorResponse struct {
	Error string `json:"error"`
}

func getUserID(r *http.Request) (string, bool) {
	id := r.URL.Query().Get("user_id")
	return id, id != ""
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		writeError(w, r, fmt.Errorf("marshal response: %w", err))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.DebugContext(r.Context(), "write response failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	msg := "something went wrong"

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		status = handleError(appErr.Code)
		msg = appErr.Message
	}

	if status >= 500 {
		slog.ErrorContext(r.Context(), "request failed",
			"err", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

func handleError(code domain.ErrCode) int {
	switch code {
	case domain.ErrUsrNotFound:
		return http.StatusUnauthorized
	case domain.ErrNotFound:
		return http.StatusNotFound
	case domain.ErrConflict:
		return http.StatusConflict
	case domain.ErrInvalidInput:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func validGameMode(m broker.GameMode) bool {
	switch m {
	case broker.GameModeDailySlash,
		broker.GameModeConnections,
		broker.GameModeGuessTheNpc,
		broker.GameModeHangman,
		broker.GameModeTerraTrivia:
		return true
	}
	return false
}

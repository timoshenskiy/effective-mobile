package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/effective-mobile/subscriptions/internal/domain"
)

func writeJSON(ctx context.Context, w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.ErrorContext(ctx, "encode response failed", "error", err)
	}
}

func writeError(ctx context.Context, w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrInvalidPeriod):
		status = http.StatusBadRequest
	}

	if status >= 500 {
		slog.ErrorContext(ctx, "request failed", "error", err)
		writeJSON(ctx, w, status, errorResponse{Error: "internal server error"})
		return
	}
	slog.DebugContext(ctx, "request rejected", "error", err, "status", status)
	writeJSON(ctx, w, status, errorResponse{Error: err.Error()})
}

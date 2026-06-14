// Package http - драйвер-адаптер: HTTP-обработчики, маршрутизация и middleware.
// Преобразует HTTP-запросы в вызовы сервисов и доменные ошибки в HTTP-коды.
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

type errorBody struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrValidation),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrSameAccount),
		errors.Is(err, domain.ErrInvalidTerm),
		errors.Is(err, domain.ErrPredictRange):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrEmailTaken), errors.Is(err, domain.ErrUsernameTaken):
		return http.StatusConflict
	case errors.Is(err, domain.ErrInsufficientFunds):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// 500-ошибки логируются без раскрытия деталей (безопасность).
func respondError(w http.ResponseWriter, log port.Logger, err error) {
	status := statusForError(err)
	msg := err.Error()
	if status == http.StatusInternalServerError {
		log.Errorf("внутренняя ошибка: %v", err)
		msg = "внутренняя ошибка сервера"
	}
	writeJSON(w, status, errorBody{Error: msg})
}

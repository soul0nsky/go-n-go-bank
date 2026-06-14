package http

import (
	"fmt"
	"net/http"
	"strconv"

	"go-n-go-bank/internal/core/domain"
)

// defaultPredictDays - горизонт прогноза, если параметр days не передан.
const defaultPredictDays = 30

func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	report, err := h.analytics.Overview(r.Context(), userID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) Predict(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	accountID, err := pathInt(r, "accountId")
	if err != nil {
		respondError(w, h.log, err)
		return
	}

	days := defaultPredictDays
	if raw := r.URL.Query().Get("days"); raw != "" {
		days, err = strconv.Atoi(raw)
		if err != nil {
			respondError(w, h.log, fmt.Errorf("%w: параметр days не число", domain.ErrValidation))
			return
		}
	}

	prediction, err := h.analytics.Predict(r.Context(), userID, accountID, days)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, prediction)
}

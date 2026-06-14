package http

import "net/http"

// cbrRateResponse - текущая ставка ЦБ и эффективная ставка банка (ключевая + маржа).
// Live=false означает, что ЦБ недоступен и показана запасная ставка.
type cbrRateResponse struct {
	KeyRate       float64 `json:"key_rate"`
	EffectiveRate float64 `json:"effective_rate"`
	Live          bool    `json:"live"`
}

func (h *Handler) CBRRate(w http.ResponseWriter, r *http.Request) {
	key, effective, live := h.credits.Rate(r.Context())
	writeJSON(w, http.StatusOK, cbrRateResponse{KeyRate: key, EffectiveRate: effective, Live: live})
}

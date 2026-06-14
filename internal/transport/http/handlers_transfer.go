package http

import (
	"net/http"

	"go-n-go-bank/internal/core/domain"
)

type transferRequest struct {
	FromAccountID int64        `json:"from_account_id" validate:"required"`
	ToAccountID   int64        `json:"to_account_id" validate:"required"`
	Amount        domain.Money `json:"amount" validate:"required"`
	Description   string       `json:"description"`
}

func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req transferRequest
	if err := decode(r, &req); err != nil {
		respondError(w, h.log, err)
		return
	}
	if err := domain.Validate(req); err != nil {
		respondError(w, h.log, err)
		return
	}

	tx, err := h.transfers.Transfer(r.Context(), userID, req.FromAccountID, req.ToAccountID, req.Amount, req.Description)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, tx)
}

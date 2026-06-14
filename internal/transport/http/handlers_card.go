package http

import (
	"net/http"

	"go-n-go-bank/internal/core/domain"
)

type issueCardRequest struct {
	AccountID int64 `json:"account_id" validate:"required"`
}

func (h *Handler) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req issueCardRequest
	if err := decode(r, &req); err != nil {
		respondError(w, h.log, err)
		return
	}
	if err := domain.Validate(req); err != nil {
		respondError(w, h.log, err)
		return
	}

	card, err := h.cards.Issue(r.Context(), userID, req.AccountID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

func (h *Handler) ListCards(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	accountID, err := pathInt(r, "id")
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	cards, err := h.cards.List(r.Context(), userID, accountID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

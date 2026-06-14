package http

import (
	"net/http"

	"go-n-go-bank/internal/core/domain"
)

type amountRequest struct {
	Amount domain.Money `json:"amount" validate:"required"`
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	acc, err := h.accounts.Create(r.Context(), userID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	accs, err := h.accounts.List(r.Context(), userID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, accs)
}

func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	h.changeBalance(w, r, true)
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	h.changeBalance(w, r, false)
}

func (h *Handler) changeBalance(w http.ResponseWriter, r *http.Request, deposit bool) {
	userID, _ := userIDFromContext(r.Context())
	accountID, err := pathInt(r, "id")
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	var req amountRequest
	if err := decode(r, &req); err != nil {
		respondError(w, h.log, err)
		return
	}

	var acc domain.Account
	if deposit {
		acc, err = h.accounts.Deposit(r.Context(), userID, accountID, req.Amount)
	} else {
		acc, err = h.accounts.Withdraw(r.Context(), userID, accountID, req.Amount)
	}
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

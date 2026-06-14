package http

import (
	"net/http"

	"go-n-go-bank/internal/core/domain"
)

type issueCreditRequest struct {
	AccountID  int64        `json:"account_id" validate:"required"`
	Principal  domain.Money `json:"principal" validate:"required"`
	TermMonths int          `json:"term_months" validate:"required,min=1,max=360"`
}

// creditResponse - кредит вместе с рассчитанным графиком платежей.
type creditResponse struct {
	Credit   domain.Credit            `json:"credit"`
	Schedule []domain.PaymentSchedule `json:"schedule"`
}

func (h *Handler) IssueCredit(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())

	var req issueCreditRequest
	if err := decode(r, &req); err != nil {
		respondError(w, h.log, err)
		return
	}
	if err := domain.Validate(req); err != nil {
		respondError(w, h.log, err)
		return
	}

	credit, schedule, err := h.credits.Issue(r.Context(), userID, req.AccountID, req.Principal, req.TermMonths)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusCreated, creditResponse{Credit: credit, Schedule: schedule})
}

func (h *Handler) CreditSchedule(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	creditID, err := pathInt(r, "creditId")
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	schedule, err := h.credits.Schedule(r.Context(), userID, creditID)
	if err != nil {
		respondError(w, h.log, err)
		return
	}
	writeJSON(w, http.StatusOK, schedule)
}

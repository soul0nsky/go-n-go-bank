package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
	"go-n-go-bank/internal/core/service"
)

type Handler struct {
	auth      *service.AuthService
	accounts  *service.AccountService
	transfers *service.TransferService
	cards     *service.CardService
	credits   *service.CreditService
	analytics *service.AnalyticsService
	log       port.Logger
}

func NewHandler(auth *service.AuthService, accounts *service.AccountService, transfers *service.TransferService, cards *service.CardService, credits *service.CreditService, analytics *service.AnalyticsService, log port.Logger) *Handler {
	return &Handler{
		auth:      auth,
		accounts:  accounts,
		transfers: transfers,
		cards:     cards,
		credits:   credits,
		analytics: analytics,
		log:       log,
	}
}

// DisallowUnknownFields защищает от лишних полей в запросе.
func decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: некорректный JSON: %v", domain.ErrValidation, err)
	}
	return nil
}

func pathInt(r *http.Request, name string) (int64, error) {
	raw := mux.Vars(r)[name]
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: некорректный параметр %q", domain.ErrValidation, name)
	}
	return id, nil
}

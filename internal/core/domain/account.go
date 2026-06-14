package domain

import "time"

const CurrencyRUB = "RUB"

// Balance в копейках (тип Money), не в рублях.
type Account struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Balance   Money     `json:"balance"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}

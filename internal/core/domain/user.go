package domain

import "time"

// PasswordHash наружу не отдаётся (json:"-").
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email" validate:"required,email"`
	Username     string    `json:"username" validate:"required,min=3,max=50,alphanum"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

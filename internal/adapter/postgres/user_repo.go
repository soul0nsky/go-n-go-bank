package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"go-n-go-bank/internal/core/domain"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

// UNIQUE(email/username) → доменная ошибка через pq.Error (код 23505).
func (r *UserRepo) Create(ctx context.Context, email, username, passwordHash string) (domain.User, error) {
	const query = `
		INSERT INTO users (email, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	u := domain.User{Email: email, Username: username, PasswordHash: passwordHash}
	err := r.q(ctx).QueryRowContext(ctx, query, email, username, passwordHash).
		Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			switch {
			case strings.Contains(pqErr.Constraint, "email"):
				return domain.User{}, domain.ErrEmailTaken
			case strings.Contains(pqErr.Constraint, "username"):
				return domain.User{}, domain.ErrUsernameTaken
			}
		}
		return domain.User{}, fmt.Errorf("создание пользователя: %w", err)
	}
	return u, nil
}

func (r *UserRepo) ByEmail(ctx context.Context, email string) (domain.User, error) {
	const query = `SELECT id, email, username, password_hash, created_at FROM users WHERE email = $1`
	return r.scanUser(r.q(ctx).QueryRowContext(ctx, query, email))
}

func (r *UserRepo) ByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `SELECT id, email, username, password_hash, created_at FROM users WHERE id = $1`
	return r.scanUser(r.q(ctx).QueryRowContext(ctx, query, id))
}

func (r *UserRepo) scanUser(row *sql.Row) (domain.User, error) {
	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("чтение пользователя: %w", err)
	}
	return u, nil
}

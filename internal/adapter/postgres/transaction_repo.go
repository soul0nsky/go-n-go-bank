package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"go-n-go-bank/internal/core/domain"
)

type TransactionRepo struct {
	db *sql.DB
}

func NewTransactionRepo(db *sql.DB) *TransactionRepo { return &TransactionRepo{db: db} }

func (r *TransactionRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

// from/to nullable (используется sql.NullInt64 для хранения).
func (r *TransactionRepo) Record(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	query := `INSERT INTO transactions (from_account_id, to_account_id, amount, type, status, description)
		VALUES ($1, $2, $3::numeric / 100, $4, $5, $6)
		RETURNING id, ` + copecksExpr("amount") + `, created_at`

	var amountCop int64
	err := r.q(ctx).QueryRowContext(
		ctx, query,
		nullInt(t.FromAccountID), nullInt(t.ToAccountID), t.Amount.Copecks(),
		t.Type, t.Status, t.Description,
	).Scan(&t.ID, &amountCop, &t.CreatedAt)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf("запись транзакции: %w", err)
	}
	t.Amount = domain.Money(amountCop)
	return t, nil
}

func (r *TransactionRepo) ListByAccount(ctx context.Context, accountID int64, limit int) ([]domain.Transaction, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT id, from_account_id, to_account_id, ` + copecksExpr("amount") + `,
		type, status, description, created_at
		FROM transactions
		WHERE from_account_id = $1 OR to_account_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2`

	rows, err := r.q(ctx).QueryContext(ctx, query, accountID, limit)
	if err != nil {
		return nil, fmt.Errorf("список транзакций: %w", err)
	}
	defer rows.Close()

	var out []domain.Transaction
	for rows.Next() {
		var (
			t        domain.Transaction
			from, to sql.NullInt64
			amount   int64
		)
		if err := rows.Scan(&t.ID, &from, &to, &amount, &t.Type, &t.Status, &t.Description, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("чтение транзакции: %w", err)
		}
		if from.Valid {
			t.FromAccountID = &from.Int64
		}
		if to.Valid {
			t.ToAccountID = &to.Int64
		}
		t.Amount = domain.Money(amount)
		out = append(out, t)
	}
	return out, rows.Err()
}

func nullInt(p *int64) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *p, Valid: true}
}

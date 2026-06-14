package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"go-n-go-bank/internal/core/domain"
)

type AccountRepo struct {
	db *sql.DB
}

func NewAccountRepo(db *sql.DB) *AccountRepo { return &AccountRepo{db: db} }

func (r *AccountRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *AccountRepo) Create(ctx context.Context, userID int64) (domain.Account, error) {
	query := `INSERT INTO accounts (user_id, currency) VALUES ($1, $2)
		RETURNING id, ` + copecksExpr("balance") + `, created_at`

	a := domain.Account{UserID: userID, Currency: domain.CurrencyRUB}
	var cop int64
	err := r.q(ctx).QueryRowContext(ctx, query, userID, domain.CurrencyRUB).
		Scan(&a.ID, &cop, &a.CreatedAt)
	if err != nil {
		return domain.Account{}, fmt.Errorf("создание счёта: %w", err)
	}
	a.Balance = domain.Money(cop)
	return a, nil
}

func (r *AccountRepo) ByID(ctx context.Context, id int64) (domain.Account, error) {
	query := `SELECT id, user_id, ` + copecksExpr("balance") + `, currency, created_at FROM accounts WHERE id = $1`
	row := r.q(ctx).QueryRowContext(ctx, query, id)
	return scanAccount(row.Scan)
}

func (r *AccountRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Account, error) {
	query := `SELECT id, user_id, ` + copecksExpr("balance") + `, currency, created_at
		FROM accounts WHERE user_id = $1 ORDER BY id`
	rows, err := r.q(ctx).QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("список счетов: %w", err)
	}
	defer rows.Close()

	var out []domain.Account
	for rows.Next() {
		a, err := scanAccount(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// FOR UPDATE в порядке возрастания id (защита от взаимной блокировки встречных транзакций).
func (r *AccountRepo) LockForUpdate(ctx context.Context, ids ...int64) (map[int64]domain.Account, error) {
	if len(ids) == 0 {
		return map[int64]domain.Account{}, nil
	}
	ordered := append([]int64(nil), ids...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })

	out := make(map[int64]domain.Account, len(ordered))
	query := `SELECT id, user_id, ` + copecksExpr("balance") + `, currency, created_at
		FROM accounts WHERE id = $1 FOR UPDATE`
	for _, id := range ordered {
		if _, seen := out[id]; seen {
			continue
		}
		row := r.q(ctx).QueryRowContext(ctx, query, id)
		a, err := scanAccount(row.Scan)
		if err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, nil
}

// CHECK (balance >= 0) в схеме предотвращает овердраф на уровне целостности БД.
func (r *AccountRepo) AddBalance(ctx context.Context, id int64, delta domain.Money) error {
	const query = `UPDATE accounts SET balance = balance + ($1::numeric / 100) WHERE id = $2`
	res, err := r.q(ctx).ExecContext(ctx, query, delta.Copecks(), id)
	if err != nil {
		return fmt.Errorf("изменение баланса: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// balance возвращается уже как int64 копейки (copecksExpr конвертировал NUMERIC).
func scanAccount(scan func(dest ...any) error) (domain.Account, error) {
	var a domain.Account
	var cop int64
	err := scan(&a.ID, &a.UserID, &cop, &a.Currency, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("чтение счёта: %w", err)
	}
	a.Balance = domain.Money(cop)
	return a, nil
}

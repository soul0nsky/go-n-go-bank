package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"go-n-go-bank/internal/core/domain"
)

// CardRepo хранит только зашифрованные карточные данные.
type CardRepo struct {
	db *sql.DB
}

func NewCardRepo(db *sql.DB) *CardRepo { return &CardRepo{db: db} }

func (r *CardRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

func (r *CardRepo) Create(ctx context.Context, c domain.EncryptedCard) (domain.EncryptedCard, error) {
	const query = `
		INSERT INTO cards (account_id, number_pgp, expiry_pgp, cvv_bcrypt, number_hmac)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	err := r.q(ctx).QueryRowContext(
		ctx, query,
		c.AccountID, c.NumberPGP, c.ExpiryPGP, c.CVVBcrypt, c.NumberHMAC,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return domain.EncryptedCard{}, fmt.Errorf("создание карты: %w", err)
	}
	return c, nil
}

func (r *CardRepo) ListByAccount(ctx context.Context, accountID int64) ([]domain.EncryptedCard, error) {
	const query = `
		SELECT id, account_id, number_pgp, expiry_pgp, cvv_bcrypt, number_hmac, created_at
		FROM cards WHERE account_id = $1 ORDER BY id`
	rows, err := r.q(ctx).QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("список карт: %w", err)
	}
	defer rows.Close()

	var out []domain.EncryptedCard
	for rows.Next() {
		var c domain.EncryptedCard
		if err := rows.Scan(&c.ID, &c.AccountID, &c.NumberPGP, &c.ExpiryPGP,
			&c.CVVBcrypt, &c.NumberHMAC, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("чтение карты: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ExistsByNumberHMAC проверяет, есть ли карта с таким HMAC номера (контроль дублей).
func (r *CardRepo) ExistsByNumberHMAC(ctx context.Context, numberHMAC string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM cards WHERE number_hmac = $1)`
	var exists bool
	if err := r.q(ctx).QueryRowContext(ctx, query, numberHMAC).Scan(&exists); err != nil {
		return false, fmt.Errorf("проверка карты по HMAC: %w", err)
	}
	return exists, nil
}

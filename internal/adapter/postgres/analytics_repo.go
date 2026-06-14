package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-n-go-bank/internal/core/domain"
)

type AnalyticsRepo struct {
	db *sql.DB
}

func NewAnalyticsRepo(db *sql.DB) *AnalyticsRepo { return &AnalyticsRepo{db: db} }

func (r *AnalyticsRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

// MonthStats считает поступления и списания по счетам пользователя за период [from, to).
// Доход - операции, где получатель один из счетов пользователя; расход - где отправитель.
func (r *AnalyticsRepo) MonthStats(ctx context.Context, userID int64, from, to time.Time) (domain.Money, domain.Money, error) {
	const query = `
		SELECT
			(COALESCE(SUM(amount) FILTER (
				WHERE to_account_id IN (SELECT id FROM accounts WHERE user_id = $1)), 0) * 100)::bigint AS income,
			(COALESCE(SUM(amount) FILTER (
				WHERE from_account_id IN (SELECT id FROM accounts WHERE user_id = $1)), 0) * 100)::bigint AS expense
		FROM transactions
		WHERE created_at >= $2 AND created_at < $3`
	var income, expense int64
	if err := r.q(ctx).QueryRowContext(ctx, query, userID, from, to).Scan(&income, &expense); err != nil {
		return 0, 0, fmt.Errorf("статистика за месяц: %w", err)
	}
	return domain.Money(income), domain.Money(expense), nil
}

// CreditLoad считает кредитную нагрузку пользователя по активным кредитам.
func (r *AnalyticsRepo) CreditLoad(ctx context.Context, userID int64) (domain.CreditLoad, error) {
	const creditsQuery = `
		SELECT COUNT(*), (COALESCE(SUM(monthly_payment), 0) * 100)::bigint
		FROM credits
		WHERE status = $2 AND account_id IN (SELECT id FROM accounts WHERE user_id = $1)`
	var (
		load    domain.CreditLoad
		monthly int64
	)
	if err := r.q(ctx).QueryRowContext(ctx, creditsQuery, userID, domain.CreditActive).
		Scan(&load.ActiveCredits, &monthly); err != nil {
		return domain.CreditLoad{}, fmt.Errorf("кредитная нагрузка: %w", err)
	}
	load.MonthlyPayment = domain.Money(monthly)

	const outstandingQuery = `
		SELECT (COALESCE(SUM(ps.principal_part), 0) * 100)::bigint
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE ps.paid = FALSE AND c.status = $2
			AND c.account_id IN (SELECT id FROM accounts WHERE user_id = $1)`
	var outstanding int64
	if err := r.q(ctx).QueryRowContext(ctx, outstandingQuery, userID, domain.CreditActive).
		Scan(&outstanding); err != nil {
		return domain.CreditLoad{}, fmt.Errorf("остаток задолженности: %w", err)
	}
	load.Outstanding = domain.Money(outstanding)
	return load, nil
}

// ScheduledOutflow суммирует непогашенные платежи счёта (тело + штраф) со сроком <= until.
func (r *AnalyticsRepo) ScheduledOutflow(ctx context.Context, accountID int64, until time.Time) (domain.Money, error) {
	const query = `
		SELECT (COALESCE(SUM(ps.amount + ps.penalty), 0) * 100)::bigint
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		WHERE ps.paid = FALSE AND c.account_id = $1 AND ps.due_date <= $2`
	var outflow int64
	if err := r.q(ctx).QueryRowContext(ctx, query, accountID, until).Scan(&outflow); err != nil {
		return 0, fmt.Errorf("запланированные списания: %w", err)
	}
	return domain.Money(outflow), nil
}

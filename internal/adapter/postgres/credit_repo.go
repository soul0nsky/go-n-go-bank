package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go-n-go-bank/internal/core/domain"
)

type CreditRepo struct {
	db *sql.DB
}

func NewCreditRepo(db *sql.DB) *CreditRepo { return &CreditRepo{db: db} }

func (r *CreditRepo) q(ctx context.Context) querier {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return r.db
}

// principal и monthly_payment: копейки → рубли в БД (обратная конверсия при чтении).
func (r *CreditRepo) Create(ctx context.Context, c domain.Credit) (domain.Credit, error) {
	const query = `
		INSERT INTO credits (account_id, principal, rate, term_months, monthly_payment, status)
		VALUES ($1, $2::numeric / 100, $3, $4, $5::numeric / 100, $6)
		RETURNING id, created_at`
	if c.Status == "" {
		c.Status = domain.CreditActive
	}
	err := r.q(ctx).QueryRowContext(
		ctx, query,
		c.AccountID, c.Principal.Copecks(), c.Rate, c.TermMonths,
		c.MonthlyPayment.Copecks(), c.Status,
	).Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return domain.Credit{}, fmt.Errorf("создание кредита: %w", err)
	}
	return c, nil
}

func (r *CreditRepo) ByID(ctx context.Context, id int64) (domain.Credit, error) {
	query := `SELECT id, account_id, ` + copecksExpr("principal") + `, rate, term_months, ` +
		copecksExpr("monthly_payment") + `, status, created_at FROM credits WHERE id = $1`
	return scanCredit(r.q(ctx).QueryRowContext(ctx, query, id).Scan)
}

// ListByAccount возвращает кредиты счёта по возрастанию id.
func (r *CreditRepo) ListByAccount(ctx context.Context, accountID int64) ([]domain.Credit, error) {
	query := `SELECT id, account_id, ` + copecksExpr("principal") + `, rate, term_months, ` +
		copecksExpr("monthly_payment") + `, status, created_at
		FROM credits WHERE account_id = $1 ORDER BY id`
	rows, err := r.q(ctx).QueryContext(ctx, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("список кредитов: %w", err)
	}
	defer rows.Close()

	var out []domain.Credit
	for rows.Next() {
		c, err := scanCredit(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SaveSchedule вставляет график платежей пакетом. Дата m-го платежа = firstDue + m месяцев.
func (r *CreditRepo) SaveSchedule(ctx context.Context, creditID int64, entries []domain.ScheduleEntry, firstDue time.Time) error {
	const query = `
		INSERT INTO payment_schedules
			(credit_id, due_date, amount, principal_part, interest_part)
		VALUES ($1, $2, $3::numeric / 100, $4::numeric / 100, $5::numeric / 100)`
	for m, e := range entries {
		due := firstDue.AddDate(0, m, 0)
		if _, err := r.q(ctx).ExecContext(
			ctx, query,
			creditID, due, e.Amount.Copecks(), e.PrincipalPart.Copecks(), e.InterestPart.Copecks(),
		); err != nil {
			return fmt.Errorf("сохранение графика: %w", err)
		}
	}
	return nil
}

// Schedule возвращает график платежей кредита по возрастанию даты.
func (r *CreditRepo) Schedule(ctx context.Context, creditID int64) ([]domain.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, ` + copecksExpr("amount") + `, ` +
		copecksExpr("principal_part") + `, ` + copecksExpr("interest_part") + `, ` +
		copecksExpr("penalty") + `, paid, created_at
		FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date, id`
	rows, err := r.q(ctx).QueryContext(ctx, query, creditID)
	if err != nil {
		return nil, fmt.Errorf("график платежей: %w", err)
	}
	defer rows.Close()

	var out []domain.PaymentSchedule
	for rows.Next() {
		var (
			p                                domain.PaymentSchedule
			amount, principal, interest, pen int64
		)
		if err := rows.Scan(&p.ID, &p.CreditID, &p.DueDate, &amount, &principal,
			&interest, &pen, &p.Paid, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("чтение графика: %w", err)
		}
		p.Amount = domain.Money(amount)
		p.PrincipalPart = domain.Money(principal)
		p.InterestPart = domain.Money(interest)
		p.Penalty = domain.Money(pen)
		out = append(out, p)
	}
	return out, rows.Err()
}

// DuePayments возвращает непогашенные платежи со сроком <= on, со счётом и email владельца.
func (r *CreditRepo) DuePayments(ctx context.Context, on time.Time) ([]domain.DuePayment, error) {
	query := `
		SELECT ps.id, ps.credit_id, c.account_id, u.email,
			` + copecksExpr("ps.amount") + `, ` + copecksExpr("ps.penalty") + `
		FROM payment_schedules ps
		JOIN credits c ON c.id = ps.credit_id
		JOIN accounts a ON a.id = c.account_id
		JOIN users u ON u.id = a.user_id
		WHERE ps.paid = FALSE AND ps.due_date <= $1
		ORDER BY ps.id`
	rows, err := r.q(ctx).QueryContext(ctx, query, on)
	if err != nil {
		return nil, fmt.Errorf("платежи к списанию: %w", err)
	}
	defer rows.Close()

	var out []domain.DuePayment
	for rows.Next() {
		var (
			d               domain.DuePayment
			amount, penalty int64
		)
		if err := rows.Scan(&d.ScheduleID, &d.CreditID, &d.AccountID, &d.UserEmail, &amount, &penalty); err != nil {
			return nil, fmt.Errorf("чтение платежа: %w", err)
		}
		d.Amount = domain.Money(amount)
		d.Penalty = domain.Money(penalty)
		out = append(out, d)
	}
	return out, rows.Err()
}

// MarkPaid помечает платёж графика погашённым.
func (r *CreditRepo) MarkPaid(ctx context.Context, scheduleID int64) error {
	const query = `UPDATE payment_schedules SET paid = TRUE WHERE id = $1`
	if _, err := r.q(ctx).ExecContext(ctx, query, scheduleID); err != nil {
		return fmt.Errorf("отметка платежа оплаченным: %w", err)
	}
	return nil
}

// AddPenalty начисляет штраф на платёж графика (копейки -> рубли).
func (r *CreditRepo) AddPenalty(ctx context.Context, scheduleID int64, penalty domain.Money) error {
	const query = `UPDATE payment_schedules SET penalty = penalty + ($1::numeric / 100) WHERE id = $2`
	if _, err := r.q(ctx).ExecContext(ctx, query, penalty.Copecks(), scheduleID); err != nil {
		return fmt.Errorf("начисление штрафа: %w", err)
	}
	return nil
}

// CloseFullyPaid закрывает кредит, если по нему не осталось непогашенных платежей.
func (r *CreditRepo) CloseFullyPaid(ctx context.Context, creditID int64) error {
	const query = `
		UPDATE credits SET status = $1
		WHERE id = $2 AND NOT EXISTS (
			SELECT 1 FROM payment_schedules WHERE credit_id = $2 AND paid = FALSE
		)`
	if _, err := r.q(ctx).ExecContext(ctx, query, domain.CreditClosed, creditID); err != nil {
		return fmt.Errorf("закрытие кредита: %w", err)
	}
	return nil
}

// scanCredit разбирает строку кредита (денежные поля как копейки int64).
func scanCredit(scan func(dest ...any) error) (domain.Credit, error) {
	var (
		c                domain.Credit
		principal, month int64
	)
	err := scan(&c.ID, &c.AccountID, &principal, &c.Rate, &c.TermMonths, &month, &c.Status, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Credit{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Credit{}, fmt.Errorf("чтение кредита: %w", err)
	}
	c.Principal = domain.Money(principal)
	c.MonthlyPayment = domain.Money(month)
	return c, nil
}

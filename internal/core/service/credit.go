package service

import (
	"context"
	"time"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// maxTermMonths - предельный срок кредита.
const maxTermMonths = 360

// CreditService - оформление кредитов, аннуитетный график, выдача графика клиенту.
// Ставка = ключевая ставка ЦБ РФ + маржа банка; при недоступности ЦБ берётся запасная ставка.
type CreditService struct {
	credits  port.CreditRepository
	accounts port.AccountRepository
	txs      port.TransactionRepository
	tx       port.TxManager
	rates    port.RateProvider
	margin   float64
	fallback float64
	log      port.Logger
}

// fallback - запасная ключевая ставка, если ЦБ недоступен.
func NewCreditService(credits port.CreditRepository, accounts port.AccountRepository, txs port.TransactionRepository, tx port.TxManager, rates port.RateProvider, margin, fallback float64, log port.Logger) *CreditService {
	return &CreditService{
		credits:  credits,
		accounts: accounts,
		txs:      txs,
		tx:       tx,
		rates:    rates,
		margin:   margin,
		fallback: fallback,
		log:      log,
	}
}

// Issue оформляет кредит на счёт пользователя: считает аннуитет и график, зачисляет тело
// кредита на счёт и сохраняет всё в одной транзакции. Возвращает кредит и график платежей.
func (s *CreditService) Issue(ctx context.Context, userID, accountID int64, principal domain.Money, termMonths int) (domain.Credit, []domain.PaymentSchedule, error) {
	if principal <= 0 {
		return domain.Credit{}, nil, domain.ErrInvalidAmount
	}
	if termMonths < 1 || termMonths > maxTermMonths {
		return domain.Credit{}, nil, domain.ErrInvalidTerm
	}

	_, effective, _ := s.Rate(ctx)
	monthly := domain.Annuity(principal, effective, termMonths)
	entries := domain.BuildSchedule(principal, effective, termMonths)
	firstDue := time.Now().AddDate(0, 1, 0)

	var credit domain.Credit
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.accounts.LockForUpdate(ctx, accountID)
		if err != nil {
			return err
		}
		if locked[accountID].UserID != userID {
			return domain.ErrForbidden
		}

		credit, err = s.credits.Create(ctx, domain.Credit{
			AccountID:      accountID,
			Principal:      principal,
			Rate:           effective,
			TermMonths:     termMonths,
			MonthlyPayment: monthly,
			Status:         domain.CreditActive,
		})
		if err != nil {
			return err
		}
		if err := s.credits.SaveSchedule(ctx, credit.ID, entries, firstDue); err != nil {
			return err
		}
		// Зачисление тела кредита на счёт заёмщика.
		if err := s.accounts.AddBalance(ctx, accountID, principal); err != nil {
			return err
		}
		_, err = s.txs.Record(ctx, domain.Transaction{
			ToAccountID: &accountID,
			Amount:      principal,
			Type:        domain.TxCreditIssue,
			Status:      domain.TxStatusCompleted,
			Description: "зачисление кредита",
		})
		return err
	})
	if err != nil {
		return domain.Credit{}, nil, err
	}

	schedule, err := s.credits.Schedule(ctx, credit.ID)
	if err != nil {
		return domain.Credit{}, nil, err
	}
	s.log.WithField("account_id", accountID).Infof("оформлен кредит #%d на %s под %.2f%% на %d мес.",
		credit.ID, principal, effective, termMonths)
	return credit, schedule, nil
}

func (s *CreditService) Schedule(ctx context.Context, userID, creditID int64) ([]domain.PaymentSchedule, error) {
	credit, err := s.credits.ByID(ctx, creditID)
	if err != nil {
		return nil, err
	}
	acc, err := s.accounts.ByID(ctx, credit.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.UserID != userID {
		return nil, domain.ErrForbidden
	}
	return s.credits.Schedule(ctx, creditID)
}

// live=false означает, что ЦБ недоступен и взята запасная ставка.
func (s *CreditService) Rate(ctx context.Context) (key float64, effective float64, live bool) {
	key, err := s.rates.KeyRate(ctx)
	if err != nil {
		s.log.Warnf("ставка ЦБ недоступна (%v), используем запасную %.2f%%", err, s.fallback)
		return s.fallback, s.fallback + s.margin, false
	}
	return key, key + s.margin, true
}

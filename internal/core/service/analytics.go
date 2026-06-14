package service

import (
	"context"
	"time"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// AnalyticsService - финансовая аналитика клиента: доходы/расходы за месяц,
// кредитная нагрузка и прогноз баланса на N дней.
type AnalyticsService struct {
	repo     port.AnalyticsRepository
	accounts port.AccountRepository
	log      port.Logger
}

func NewAnalyticsService(repo port.AnalyticsRepository, accounts port.AccountRepository, log port.Logger) *AnalyticsService {
	return &AnalyticsService{repo: repo, accounts: accounts, log: log}
}

func (s *AnalyticsService) Overview(ctx context.Context, userID int64) (domain.Analytics, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 1, 0)

	income, expense, err := s.repo.MonthStats(ctx, userID, from, to)
	if err != nil {
		return domain.Analytics{}, err
	}
	load, err := s.repo.CreditLoad(ctx, userID)
	if err != nil {
		return domain.Analytics{}, err
	}
	return domain.Analytics{
		Month:      domain.MonthStats{From: from, To: to, Income: income, Expense: expense},
		CreditLoad: load,
	}, nil
}

// списания, которые наступят в этом окне. Проверяет владение счётом и горизонт (<=365 дней).
func (s *AnalyticsService) Predict(ctx context.Context, userID, accountID int64, days int) (domain.BalancePrediction, error) {
	if days < 1 || days > domain.MaxPredictDays {
		return domain.BalancePrediction{}, domain.ErrPredictRange
	}
	acc, err := s.accounts.ByID(ctx, accountID)
	if err != nil {
		return domain.BalancePrediction{}, err
	}
	if acc.UserID != userID {
		return domain.BalancePrediction{}, domain.ErrForbidden
	}

	until := time.Now().AddDate(0, 0, days)
	outflow, err := s.repo.ScheduledOutflow(ctx, accountID, until)
	if err != nil {
		return domain.BalancePrediction{}, err
	}
	return domain.BalancePrediction{
		AccountID:        accountID,
		Days:             days,
		CurrentBalance:   acc.Balance,
		ScheduledOutflow: outflow,
		PredictedBalance: acc.Balance - outflow,
	}, nil
}

// Package scheduler - фоновый шедулер списания кредитных платежей. Каждые interval
// (по ТЗ 12 часов) проходит по просроченным платежам: при достатке средств списывает,
// иначе начисляет штраф +10%. Горутина завершается по отмене контекста (graceful shutdown).
package scheduler

import (
	"context"
	"time"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// DefaultInterval - период обработки платежей по умолчанию (требование ТЗ).
const DefaultInterval = 12 * time.Hour

// Scheduler списывает платежи по кредитам и начисляет штрафы за просрочку.
type Scheduler struct {
	credits  port.CreditRepository
	accounts port.AccountRepository
	txs      port.TransactionRepository
	tx       port.TxManager
	mailer   port.Mailer
	log      port.Logger
	interval time.Duration
}

// New собирает шедулер. При interval <= 0 берётся DefaultInterval.
func New(credits port.CreditRepository, accounts port.AccountRepository, txs port.TransactionRepository, tx port.TxManager, mailer port.Mailer, log port.Logger, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = DefaultInterval
	}
	return &Scheduler{
		credits:  credits,
		accounts: accounts,
		txs:      txs,
		tx:       tx,
		mailer:   mailer,
		log:      log,
		interval: interval,
	}
}

// Start запускает цикл обработки в отдельной горутине: один прогон сразу, далее по тикеру.
// Горутина завершается при отмене ctx (ticker.Stop предотвращает утечку).
func (s *Scheduler) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		s.processDue(ctx)
		for {
			select {
			case <-ctx.Done():
				s.log.Infof("шедулер платежей остановлен")
				return
			case <-ticker.C:
				s.processDue(ctx)
			}
		}
	}()
}

// processDue обрабатывает все просроченные непогашенные платежи на текущий момент.
func (s *Scheduler) processDue(ctx context.Context) {
	due, err := s.credits.DuePayments(ctx, time.Now())
	if err != nil {
		s.log.Errorf("шедулер: выборка платежей: %v", err)
		return
	}
	if len(due) == 0 {
		return
	}
	s.log.WithField("count", len(due)).Infof("шедулер: обработка платежей")
	for _, d := range due {
		s.processOne(ctx, d)
	}
}

// processOne списывает один платёж под блокировкой счёта; при недостатке средств
// начисляет разовый штраф +10%. Уведомление об успешном списании отправляется после commit.
func (s *Scheduler) processOne(ctx context.Context, d domain.DuePayment) {
	total := d.Amount + d.Penalty
	var paid bool

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.accounts.LockForUpdate(ctx, d.AccountID)
		if err != nil {
			return err
		}
		acc := locked[d.AccountID]

		if acc.Balance < total {
			// Штраф начисляем один раз (penalty == 0), чтобы не накапливать его каждый прогон.
			if d.Penalty == 0 {
				penalty := d.Amount / 10 // ровно 10% в копейках
				if err := s.credits.AddPenalty(ctx, d.ScheduleID, penalty); err != nil {
					return err
				}
				s.log.WithField("schedule_id", d.ScheduleID).Warnf("недостаточно средств, штраф +%s", penalty)
			}
			return nil
		}

		if err := s.accounts.AddBalance(ctx, d.AccountID, -total); err != nil {
			return err
		}
		if _, err := s.txs.Record(ctx, domain.Transaction{
			FromAccountID: &d.AccountID,
			Amount:        total,
			Type:          domain.TxCreditPayment,
			Status:        domain.TxStatusCompleted,
			Description:   "списание платежа по кредиту",
		}); err != nil {
			return err
		}
		if err := s.credits.MarkPaid(ctx, d.ScheduleID); err != nil {
			return err
		}
		if err := s.credits.CloseFullyPaid(ctx, d.CreditID); err != nil {
			return err
		}
		paid = true
		return nil
	})
	if err != nil {
		s.log.WithField("schedule_id", d.ScheduleID).Errorf("шедулер: списание не выполнено: %v", err)
		return
	}
	if paid {
		s.log.WithField("schedule_id", d.ScheduleID).Infof("списан платёж %s", total)
		s.notify(d.UserEmail, total)
	}
}

// notify асинхронно шлёт письмо об успешном списании (после commit, чтобы не держать транзакцию).
func (s *Scheduler) notify(email string, amount domain.Money) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		body := "<h1>Платёж по кредиту проведён</h1><p>Списано: <strong>" + amount.String() + "</strong></p>" +
			"<small>Это автоматическое уведомление go-n-go-bank.</small>"
		if err := s.mailer.Send(ctx, email, "Платёж по кредиту списан", body); err != nil {
			s.log.Errorf("шедулер: уведомление на %s не отправлено: %v", email, err)
		}
	}()
}

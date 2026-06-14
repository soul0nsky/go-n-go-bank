package service

import (
	"context"
	"fmt"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// AccountService - операции со счетами: создание, просмотр, пополнение, списание.
type AccountService struct {
	accounts port.AccountRepository
	txs      port.TransactionRepository
	tx       port.TxManager
	log      port.Logger
}

func NewAccountService(accounts port.AccountRepository, txs port.TransactionRepository, tx port.TxManager, log port.Logger) *AccountService {
	return &AccountService{accounts: accounts, txs: txs, tx: tx, log: log}
}

func (s *AccountService) Create(ctx context.Context, userID int64) (domain.Account, error) {
	acc, err := s.accounts.Create(ctx, userID)
	if err != nil {
		return domain.Account{}, err
	}
	s.log.WithField("user_id", userID).Infof("открыт счёт #%d", acc.ID)
	return acc, nil
}

func (s *AccountService) List(ctx context.Context, userID int64) ([]domain.Account, error) {
	return s.accounts.ListByUser(ctx, userID)
}

func (s *AccountService) Get(ctx context.Context, userID, accountID int64) (domain.Account, error) {
	acc, err := s.accounts.ByID(ctx, accountID)
	if err != nil {
		return domain.Account{}, err
	}
	if acc.UserID != userID {
		return domain.Account{}, domain.ErrForbidden
	}
	return acc, nil
}

func (s *AccountService) Deposit(ctx context.Context, userID, accountID int64, amount domain.Money) (domain.Account, error) {
	return s.changeBalance(ctx, userID, accountID, amount, domain.TxDeposit)
}

func (s *AccountService) Withdraw(ctx context.Context, userID, accountID int64, amount domain.Money) (domain.Account, error) {
	return s.changeBalance(ctx, userID, accountID, amount, domain.TxWithdraw)
}

// changeBalance выполняет пополнение/списание в одной транзакции под блокировкой строки.
func (s *AccountService) changeBalance(ctx context.Context, userID, accountID int64, amount domain.Money, kind string) (domain.Account, error) {
	if amount <= 0 {
		return domain.Account{}, domain.ErrInvalidAmount
	}

	var updated domain.Account
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.accounts.LockForUpdate(ctx, accountID)
		if err != nil {
			return err
		}
		acc := locked[accountID]
		if acc.UserID != userID {
			return domain.ErrForbidden
		}

		delta := amount
		rec := domain.Transaction{Amount: amount, Type: kind, Status: domain.TxStatusCompleted}
		switch kind {
		case domain.TxDeposit:
			rec.ToAccountID = &accountID
		case domain.TxWithdraw:
			if acc.Balance < amount {
				return domain.ErrInsufficientFunds
			}
			delta = -amount
			rec.FromAccountID = &accountID
		default:
			return fmt.Errorf("неизвестная операция %q", kind)
		}

		if err := s.accounts.AddBalance(ctx, accountID, delta); err != nil {
			return err
		}
		if _, err := s.txs.Record(ctx, rec); err != nil {
			return err
		}
		updated, err = s.accounts.ByID(ctx, accountID)
		return err
	})
	if err != nil {
		return domain.Account{}, err
	}
	s.log.WithField("account_id", accountID).Infof("%s на %s", kind, amount)
	return updated, nil
}

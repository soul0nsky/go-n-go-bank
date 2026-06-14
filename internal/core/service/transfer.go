package service

import (
	"context"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// TransferService - переводы между счетами. Вся операция выполняется в одной
// транзакции под блокировкой обеих строк (SELECT FOR UPDATE) - это закрывает гонку
// TOCTOU на балансе и, за счёт блокировки в порядке возрастания id, исключает deadlock.
type TransferService struct {
	accounts port.AccountRepository
	txs      port.TransactionRepository
	tx       port.TxManager
	log      port.Logger
}

func NewTransferService(accounts port.AccountRepository, txs port.TransactionRepository, tx port.TxManager, log port.Logger) *TransferService {
	return &TransferService{accounts: accounts, txs: txs, tx: tx, log: log}
}

// Transfer переводит amount со счёта fromID (должен принадлежать userID) на счёт toID.
func (s *TransferService) Transfer(ctx context.Context, userID, fromID, toID int64, amount domain.Money, description string) (domain.Transaction, error) {
	if amount <= 0 {
		return domain.Transaction{}, domain.ErrInvalidAmount
	}
	if fromID == toID {
		return domain.Transaction{}, domain.ErrSameAccount
	}

	var result domain.Transaction
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.accounts.LockForUpdate(ctx, fromID, toID)
		if err != nil {
			return err
		}
		from := locked[fromID]
		if from.UserID != userID {
			return domain.ErrForbidden
		}
		if from.Balance < amount {
			return domain.ErrInsufficientFunds
		}

		if err := s.accounts.AddBalance(ctx, fromID, -amount); err != nil {
			return err
		}
		if err := s.accounts.AddBalance(ctx, toID, amount); err != nil {
			return err
		}

		result, err = s.txs.Record(ctx, domain.Transaction{
			FromAccountID: &fromID,
			ToAccountID:   &toID,
			Amount:        amount,
			Type:          domain.TxTransfer,
			Status:        domain.TxStatusCompleted,
			Description:   description,
		})
		return err
	})
	if err != nil {
		return domain.Transaction{}, err
	}
	s.log.WithField("from", fromID).WithField("to", toID).Infof("перевод %s выполнен", amount)
	return result, nil
}

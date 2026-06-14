package domain

import "time"

const (
	TxDeposit       = "deposit"        // пополнение счёта
	TxWithdraw      = "withdraw"       // списание со счёта
	TxTransfer      = "transfer"       // перевод между счетами
	TxCreditIssue   = "credit_issue"   // зачисление тела кредита
	TxCreditPayment = "credit_payment" // списание платежа по кредиту
)

const (
	TxStatusCompleted = "completed"
	TxStatusFailed    = "failed"
)

// Transaction - запись в истории операций. FromAccountID/ToAccountID nullable:
// у пополнения заполнен только To, у списания - только From, у перевода - оба.
type Transaction struct {
	ID            int64     `json:"id"`
	FromAccountID *int64    `json:"from_account_id,omitempty"`
	ToAccountID   *int64    `json:"to_account_id,omitempty"`
	Amount        Money     `json:"amount"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

package domain

import "time"

// MaxPredictDays - максимальный горизонт прогноза баланса (ограничение ТЗ).
const MaxPredictDays = 365

// Income — поступления на счета (пополнения + входящие переводы), Expense — исходящие.
type MonthStats struct {
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Income  Money     `json:"income"`
	Expense Money     `json:"expense"`
}

// Outstanding — сумма непогашенного тела долга по всем активным кредитам.
type CreditLoad struct {
	ActiveCredits  int   `json:"active_credits"`
	MonthlyPayment Money `json:"monthly_payment"`
	Outstanding    Money `json:"outstanding"`
}

type Analytics struct {
	Month      MonthStats `json:"month"`
	CreditLoad CreditLoad `json:"credit_load"`
}

// PredictedBalance = CurrentBalance − ScheduledOutflow (кредитные платежи в окне Days).
type BalancePrediction struct {
	AccountID        int64 `json:"account_id"`
	Days             int   `json:"days"`
	CurrentBalance   Money `json:"current_balance"`
	ScheduledOutflow Money `json:"scheduled_outflow"`
	PredictedBalance Money `json:"predicted_balance"`
}

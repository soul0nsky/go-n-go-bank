package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	CreditActive = "active"
	CreditClosed = "closed"
)

// PenaltyRate - доля штрафа за просрочку платежа (+10% к сумме платежа).
const PenaltyRate = 0.10

// Credit - выданный кредит. Rate - годовая ставка в процентах (ключевая ЦБ + маржа банка).
// MonthlyPayment - аннуитетный платёж, рассчитанный при оформлении.
type Credit struct {
	ID             int64     `json:"id"`
	AccountID      int64     `json:"account_id"`
	Principal      Money     `json:"principal"`
	Rate           float64   `json:"rate"`
	TermMonths     int       `json:"term_months"`
	MonthlyPayment Money     `json:"monthly_payment"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PaymentSchedule struct {
	ID            int64     `json:"id"`
	CreditID      int64     `json:"credit_id"`
	DueDate       time.Time `json:"due_date"`
	Amount        Money     `json:"amount"`
	PrincipalPart Money     `json:"principal_part"`
	InterestPart  Money     `json:"interest_part"`
	Penalty       Money     `json:"penalty"`
	Paid          bool      `json:"paid"`
	CreatedAt     time.Time `json:"created_at"`
}

// ScheduleEntry - расчётная строка графика до привязки к датам/БД (чистый результат математики).
type ScheduleEntry struct {
	Amount        Money
	PrincipalPart Money
	InterestPart  Money
}

// DuePayment - платёж к списанию для шедулера (склейка график + счёт + email владельца).
type DuePayment struct {
	ScheduleID int64
	CreditID   int64
	AccountID  int64
	UserEmail  string
	Amount     Money
	Penalty    Money
}

// monthlyRate переводит годовую ставку (в процентах) в месячную долю: 12% годовых -> 0.01.
func monthlyRate(annualPct float64) decimal.Decimal {
	return decimal.NewFromFloat(annualPct).Div(decimal.NewFromInt(1200))
}

// Annuity рассчитывает аннуитетный месячный платёж в копейках по формуле
// P = S * i * (1+i)^n / ((1+i)^n - 1), где i - месячная ставка, n - число платежей.
// При нулевой ставке выдаёт равные доли тела долга (S/n). Все промежуточные вычисления
// в decimal (без float-погрешностей), результат округляется до копейки.
func Annuity(principal Money, annualPct float64, termMonths int) Money {
	if termMonths <= 0 {
		return 0
	}
	s := decimal.NewFromInt(principal.Copecks())
	n := termMonths
	i := monthlyRate(annualPct)

	if i.IsZero() {
		return Money(s.Div(decimal.NewFromInt(int64(n))).Round(0).IntPart())
	}

	onePlusI := decimal.NewFromInt(1).Add(i)
	pow := decimal.NewFromInt(1)
	for k := 0; k < n; k++ {
		pow = pow.Mul(onePlusI)
	}
	payment := s.Mul(i).Mul(pow).Div(pow.Sub(decimal.NewFromInt(1)))
	return Money(payment.Round(0).IntPart())
}

// BuildSchedule раскладывает кредит на termMonths аннуитетных платежей: на каждый месяц
// процентная часть = остаток долга * месячная ставка, тело = платёж - проценты. В последнем
// платеже тело равно остатку (гасит накопленную копеечную погрешность округления).
func BuildSchedule(principal Money, annualPct float64, termMonths int) []ScheduleEntry {
	if termMonths <= 0 {
		return nil
	}
	payment := Annuity(principal, annualPct, termMonths)
	i := monthlyRate(annualPct)
	remaining := decimal.NewFromInt(principal.Copecks())
	paymentDec := decimal.NewFromInt(int64(payment))

	out := make([]ScheduleEntry, 0, termMonths)
	for m := 1; m <= termMonths; m++ {
		interest := remaining.Mul(i).Round(0)
		var principalPart, amount decimal.Decimal
		if m == termMonths {
			principalPart = remaining
			amount = principalPart.Add(interest)
		} else {
			principalPart = paymentDec.Sub(interest)
			amount = paymentDec
		}
		remaining = remaining.Sub(principalPart)
		out = append(out, ScheduleEntry{
			Amount:        Money(amount.IntPart()),
			PrincipalPart: Money(principalPart.IntPart()),
			InterestPart:  Money(interest.IntPart()),
		})
	}
	return out
}

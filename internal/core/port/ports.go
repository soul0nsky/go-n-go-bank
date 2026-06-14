// Package port объявляет интерфейсы-порты, которые ядру (сервисам) нужны от внешнего мира.
// Реализуют их адаптеры (adapter/postgres, adapter/crypto, adapter/cbr, adapter/smtp).
// Зависимости направлены внутрь: core определяет контракт, инфраструктура подчиняется.
package port

import (
	"context"
	"time"

	"go-n-go-bank/internal/core/domain"
)

// Репозитории получают транзакцию через контекст (инкапсуляция деталей).
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	Create(ctx context.Context, email, username, passwordHash string) (domain.User, error)
	ByEmail(ctx context.Context, email string) (domain.User, error)
	ByID(ctx context.Context, id int64) (domain.User, error)
}

// Методы блокировки/обновления баланса требуют TxManager.WithinTx.
type AccountRepository interface {
	Create(ctx context.Context, userID int64) (domain.Account, error)
	ByID(ctx context.Context, id int64) (domain.Account, error)
	ListByUser(ctx context.Context, userID int64) ([]domain.Account, error)

	// LockForUpdate блокирует строки счетов (SELECT ... FOR UPDATE) в порядке
	// возрастания id (защита от взаимной блокировки встречных переводов).
	// Возвращает карту id -> счёт. Должна вызываться внутри транзакции.
	LockForUpdate(ctx context.Context, ids ...int64) (map[int64]domain.Account, error)

	// Атомарно изменяет баланс (delta может быть отрицательной).
	AddBalance(ctx context.Context, id int64, delta domain.Money) error
}

type TransactionRepository interface {
	Record(ctx context.Context, tx domain.Transaction) (domain.Transaction, error)
	ListByAccount(ctx context.Context, accountID int64, limit int) ([]domain.Transaction, error)
}

// Хранит карты в зашифрованном виде.
type CardRepository interface {
	Create(ctx context.Context, card domain.EncryptedCard) (domain.EncryptedCard, error)
	ListByAccount(ctx context.Context, accountID int64) ([]domain.EncryptedCard, error)
	ExistsByNumberHMAC(ctx context.Context, numberHMAC string) (bool, error)
}

// Методы списания/штрафов требуют TxManager.WithinTx.
type CreditRepository interface {
	Create(ctx context.Context, c domain.Credit) (domain.Credit, error)
	ByID(ctx context.Context, id int64) (domain.Credit, error)
	ListByAccount(ctx context.Context, accountID int64) ([]domain.Credit, error)

	SaveSchedule(ctx context.Context, creditID int64, entries []domain.ScheduleEntry, firstDue time.Time) error
	Schedule(ctx context.Context, creditID int64) ([]domain.PaymentSchedule, error)

	// DuePayments возвращает непогашенные платежи со сроком <= on (для шедулера),
	// со счётом и email владельца для списания и уведомления.
	DuePayments(ctx context.Context, on time.Time) ([]domain.DuePayment, error)
	MarkPaid(ctx context.Context, scheduleID int64) error
	AddPenalty(ctx context.Context, scheduleID int64, penalty domain.Money) error
	CloseFullyPaid(ctx context.Context, creditID int64) error
}

type AnalyticsRepository interface {
	// Период [from, to) — правый конец не включается.
	MonthStats(ctx context.Context, userID int64, from, to time.Time) (income, expense domain.Money, err error)
	CreditLoad(ctx context.Context, userID int64) (domain.CreditLoad, error)
	// Непогашенные платежи со сроком <= until.
	ScheduledOutflow(ctx context.Context, accountID int64, until time.Time) (domain.Money, error)
}

// PasswordHasher - хеширование и проверка паролей (bcrypt).
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
}

// TokenIssuer выпускает JWT для аутентифицированного пользователя.
// Разбор токена живёт в адаптере и используется middleware напрямую.
type TokenIssuer interface {
	Issue(userID int64) (string, error)
}

// CardCipher защищает данные карты: PGP-шифр номера/срока, HMAC номера, bcrypt CVV.
type CardCipher interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(armored string) (string, error)
	HMAC(data string) string
	HashCVV(cvv string) (string, error)
}

// RateProvider - источник ключевой ставки (ЦБ РФ). Используется кредитным сервисом (сессия 2).
type RateProvider interface {
	KeyRate(ctx context.Context) (float64, error)
}

// Mailer - отправка email-уведомлений (SMTP). Используется при платежах (сессия 2).
type Mailer interface {
	Send(ctx context.Context, to, subject, htmlBody string) error
}

// Logger - минимальный контракт структурного логирования. Реализуется поверх logrus
// в platform/logger, чтобы ядро не зависело от конкретной библиотеки логирования.
type Logger interface {
	Infof(format string, args ...any)
	Warnf(format string, args ...any)
	Errorf(format string, args ...any)
	WithField(key string, value any) Logger
}

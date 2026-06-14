package domain

import "time"

// Card - виртуальная карта, привязанная к счёту. В JSON отдаются только расшифрованные
// данные владельцу; в БД номер и срок лежат в PGP-шифре, CVV - в bcrypt-хеше (см. adapter/crypto).
type Card struct {
	ID        int64     `json:"id"`
	AccountID int64     `json:"account_id"`
	Number    string    `json:"number,omitempty"` // расшифрованный PAN, только для владельца
	Expiry    string    `json:"expiry,omitempty"` // MM/YY
	CVV       string    `json:"cvv,omitempty"`    // отдаётся ровно один раз при выпуске, не хранится в открытом виде
	CreatedAt time.Time `json:"created_at"`
}

// EncryptedCard - представление карты для хранения: чувствительные поля уже защищены.
// Используется на границе репозитория, наружу (в JSON) не выходит.
type EncryptedCard struct {
	ID         int64
	AccountID  int64
	NumberPGP  string // PGP-шифр номера (armored)
	ExpiryPGP  string // PGP-шифр срока (armored)
	CVVBcrypt  string // bcrypt-хеш CVV
	NumberHMAC string // HMAC-SHA256 номера (контроль целостности, поиск без расшифровки)
	CreatedAt  time.Time
}

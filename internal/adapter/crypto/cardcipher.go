package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/ProtonMail/gopenpgp/v2/helper"
	"golang.org/x/crypto/bcrypt"
)

// CardCryptor защищает данные карты: номер и срок шифруются PGP (armored), номер
// дополнительно покрывается HMAC-SHA256 для контроля целостности и поиска без расшифровки,
// CVV хешируется bcrypt. Реализует port.CardCipher.
//
// Принцип fail-fast: без валидных ключей конструктор возвращает ошибку, а Encrypt при
// сбое шифрования - тоже ошибку (никаких тихих base64-фолбэков, в отличие от типовых решений).
type CardCryptor struct {
	publicKey  string
	privateKey string
	passphrase []byte
	hmacSecret []byte
}

func NewCardCryptor(publicKey, privateKey, passphrase, hmacSecret string) (*CardCryptor, error) {
	if publicKey == "" || privateKey == "" {
		return nil, errors.New("crypto: PGP-ключи не заданы (нужны публичный и приватный)")
	}
	if hmacSecret == "" {
		return nil, errors.New("crypto: не задан HMAC-секрет")
	}
	c := &CardCryptor{
		publicKey:  publicKey,
		privateKey: privateKey,
		passphrase: []byte(passphrase),
		hmacSecret: []byte(hmacSecret),
	}
	// Проверяем ключи реальным циклом encrypt/decrypt на старте, чтобы упасть рано.
	enc, err := c.Encrypt("self-test")
	if err != nil {
		return nil, errors.New("crypto: публичный PGP-ключ непригоден: " + err.Error())
	}
	if _, err := c.Decrypt(enc); err != nil {
		return nil, errors.New("crypto: приватный PGP-ключ/пароль непригоден: " + err.Error())
	}
	return c, nil
}

func (c *CardCryptor) Encrypt(plaintext string) (string, error) {
	return helper.EncryptMessageArmored(c.publicKey, plaintext)
}

func (c *CardCryptor) Decrypt(armored string) (string, error) {
	return helper.DecryptMessageArmored(c.privateKey, c.passphrase, armored)
}

func (c *CardCryptor) HMAC(data string) string {
	mac := hmac.New(sha256.New, c.hmacSecret)
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// CVV хранится только в хешированном виде.
func (c *CardCryptor) HashCVV(cvv string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

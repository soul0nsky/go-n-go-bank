package service

import (
	"context"
	"fmt"
	"time"

	"go-n-go-bank/internal/core/domain"
	"go-n-go-bank/internal/core/port"
)

// cardValidityYears - срок действия выпускаемой карты.
const cardValidityYears = 4

// CardService - выпуск и просмотр виртуальных карт.
type CardService struct {
	cards    port.CardRepository
	accounts port.AccountRepository
	cipher   port.CardCipher
	log      port.Logger
}

func NewCardService(cards port.CardRepository, accounts port.AccountRepository, cipher port.CardCipher, log port.Logger) *CardService {
	return &CardService{cards: cards, accounts: accounts, cipher: cipher, log: log}
}

// Issue выпускает карту на счёт пользователя: номер по Луну, PGP-шифр номера и срока,
// HMAC номера для целостности, bcrypt-хеш CVV. Открытые данные (включая CVV) возвращаются
// один раз - в ответе на выпуск.
func (s *CardService) Issue(ctx context.Context, userID, accountID int64) (domain.Card, error) {
	if _, err := s.ownedAccount(ctx, userID, accountID); err != nil {
		return domain.Card{}, err
	}

	number, err := domain.GenerateCardNumber()
	if err != nil {
		return domain.Card{}, fmt.Errorf("генерация номера: %w", err)
	}
	cvv, err := domain.GenerateCVV()
	if err != nil {
		return domain.Card{}, fmt.Errorf("генерация CVV: %w", err)
	}
	expiry := time.Now().AddDate(cardValidityYears, 0, 0).Format("01/06")

	numberPGP, err := s.cipher.Encrypt(number)
	if err != nil {
		return domain.Card{}, fmt.Errorf("шифрование номера: %w", err)
	}
	expiryPGP, err := s.cipher.Encrypt(expiry)
	if err != nil {
		return domain.Card{}, fmt.Errorf("шифрование срока: %w", err)
	}
	cvvHash, err := s.cipher.HashCVV(cvv)
	if err != nil {
		return domain.Card{}, fmt.Errorf("хеширование CVV: %w", err)
	}
	numberHMAC := s.cipher.HMAC(number)

	if exists, err := s.cards.ExistsByNumberHMAC(ctx, numberHMAC); err != nil {
		return domain.Card{}, err
	} else if exists {
		return domain.Card{}, fmt.Errorf("сгенерирован дубликат номера, повторите запрос")
	}

	stored, err := s.cards.Create(ctx, domain.EncryptedCard{
		AccountID:  accountID,
		NumberPGP:  numberPGP,
		ExpiryPGP:  expiryPGP,
		CVVBcrypt:  cvvHash,
		NumberHMAC: numberHMAC,
	})
	if err != nil {
		return domain.Card{}, err
	}

	s.log.WithField("account_id", accountID).Infof("выпущена карта #%d", stored.ID)
	return domain.Card{
		ID:        stored.ID,
		AccountID: accountID,
		Number:    number,
		Expiry:    expiry,
		CVV:       cvv,
		CreatedAt: stored.CreatedAt,
	}, nil
}

func (s *CardService) List(ctx context.Context, userID, accountID int64) ([]domain.Card, error) {
	if _, err := s.ownedAccount(ctx, userID, accountID); err != nil {
		return nil, err
	}
	stored, err := s.cards.ListByAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	out := make([]domain.Card, 0, len(stored))
	for _, c := range stored {
		number, err := s.cipher.Decrypt(c.NumberPGP)
		if err != nil {
			return nil, fmt.Errorf("расшифровка номера карты #%d: %w", c.ID, err)
		}
		// Контроль целостности: HMAC расшифрованного номера должен совпасть с сохранённым.
		if s.cipher.HMAC(number) != c.NumberHMAC {
			return nil, fmt.Errorf("нарушена целостность данных карты #%d", c.ID)
		}
		expiry, err := s.cipher.Decrypt(c.ExpiryPGP)
		if err != nil {
			return nil, fmt.Errorf("расшифровка срока карты #%d: %w", c.ID, err)
		}
		out = append(out, domain.Card{
			ID:        c.ID,
			AccountID: c.AccountID,
			Number:    number,
			Expiry:    expiry,
			CreatedAt: c.CreatedAt,
		})
	}
	return out, nil
}

// ownedAccount проверяет, что счёт существует и принадлежит пользователю.
func (s *CardService) ownedAccount(ctx context.Context, userID, accountID int64) (domain.Account, error) {
	acc, err := s.accounts.ByID(ctx, accountID)
	if err != nil {
		return domain.Account{}, err
	}
	if acc.UserID != userID {
		return domain.Account{}, domain.ErrForbidden
	}
	return acc, nil
}

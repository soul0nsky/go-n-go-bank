package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

// cardNumberLen - длина генерируемого номера (16 цифр, как у обычной карты).
const cardNumberLen = 16

// GenerateCardNumber выпускает 16-значный номер с корректной контрольной цифрой Луна.
// Первые 15 цифр случайны (crypto/rand), последняя вычисляется так, чтобы номер прошёл проверку.
func GenerateCardNumber() (string, error) {
	digits := make([]byte, cardNumberLen)
	for i := 0; i < cardNumberLen-1; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits[i] = byte(n.Int64())
	}
	// первая цифра не должна быть нулём, чтобы номер выглядел естественно
	if digits[0] == 0 {
		digits[0] = 4
	}
	digits[cardNumberLen-1] = luhnCheckDigit(digits[:cardNumberLen-1])

	var b strings.Builder
	for _, d := range digits {
		b.WriteByte('0' + d)
	}
	return b.String(), nil
}

func GenerateCVV() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%03d", n.Int64()), nil
}

func ValidLuhn(number string) bool {
	if number == "" {
		return false
	}
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		c := number[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

// luhnCheckDigit считает контрольную цифру для массива цифр (без неё).
func luhnCheckDigit(digits []byte) byte {
	sum := 0
	// контрольная цифра встанет в крайнюю правую позицию, поэтому удвоение
	// начинается с предпоследней цифры исходного массива (double=true сразу).
	double := true
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i])
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return byte((10 - (sum % 10)) % 10)
}

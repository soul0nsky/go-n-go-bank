package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Money - денежная сумма в копейках (1 рубль = 100) 
// целочисленное представление исключает ошибки округления, неизбежные при float64
// в БД хранится как NUMERIC(18,2); конверсия рубли<->копейки происходит в репозитории
type Money int64

func (m Money) Copecks() int64 { return int64(m) }

// Форматирует как рубли: 12345 -> "123.45"
func (m Money) RublesString() string {
	v := int64(m)
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

func (m Money) String() string { return m.RublesString() + " RUB" }

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(m.RublesString()), nil
}

// Принимает рубли как JSON-число или строку (123.45, "123.45").
func (m *Money) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	if s == "" || s == "null" {
		*m = 0
		return nil
	}
	parsed, err := ParseRubles(s)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// Парсит рубли: "123.45"→12345. Поддерживает "100" и "100.5" (одна/две цифры после точки).
func ParseRubles(s string) (Money, error) {
	s = strings.TrimSpace(s)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	whole, frac, hasFrac := strings.Cut(s, ".")
	rub, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("некорректная сумма %q: %w", s, err)
	}

	var cop int64
	if hasFrac {
		switch len(frac) {
		case 1:
			frac += "0"
		case 2:
			// ok
		default:
			return 0, fmt.Errorf("сумма %q: больше двух знаков после точки", s)
		}
		cop, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("некорректная дробная часть %q: %w", frac, err)
		}
	}

	total := rub*100 + cop
	if neg {
		total = -total
	}
	return Money(total), nil
}

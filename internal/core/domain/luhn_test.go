package domain

import "testing"

func TestValidLuhn(t *testing.T) {
	cases := []struct {
		number string
		valid  bool
	}{
		{"4539578763621486", true},  // валидный по Луну
		{"79927398713", true},       // классический пример
		{"1234567812345670", true},  // валидный
		{"4539578763621487", false}, // испорчена контрольная цифра
		{"1234567812345678", false}, // невалидный
		{"", false},                 // пустая строка
		{"4539a78763621486", false}, // нецифровой символ
	}
	for _, c := range cases {
		if got := ValidLuhn(c.number); got != c.valid {
			t.Errorf("ValidLuhn(%q) = %v, ожидалось %v", c.number, got, c.valid)
		}
	}
}

func TestGenerateCardNumberPassesLuhn(t *testing.T) {
	for i := 0; i < 1000; i++ {
		number, err := GenerateCardNumber()
		if err != nil {
			t.Fatalf("GenerateCardNumber: %v", err)
		}
		if len(number) != cardNumberLen {
			t.Fatalf("длина номера %d, ожидалось %d", len(number), cardNumberLen)
		}
		if !ValidLuhn(number) {
			t.Fatalf("сгенерированный номер %q не проходит проверку Луна", number)
		}
	}
}

func TestGenerateCVV(t *testing.T) {
	for i := 0; i < 100; i++ {
		cvv, err := GenerateCVV()
		if err != nil {
			t.Fatalf("GenerateCVV: %v", err)
		}
		if len(cvv) != 3 {
			t.Fatalf("длина CVV %d, ожидалось 3 (значение %q)", len(cvv), cvv)
		}
	}
}

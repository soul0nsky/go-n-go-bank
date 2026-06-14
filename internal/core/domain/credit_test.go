package domain

import "testing"

func TestAnnuityZeroRate(t *testing.T) {
	// 12000.00 на 12 месяцев под 0% => ровно 1000.00 в месяц.
	got := Annuity(Money(1_200_000), 0, 12)
	if got != Money(100_000) {
		t.Fatalf("Annuity(0%%) = %s, ожидалось 1000.00", got)
	}
}

func TestAnnuityKnownValue(t *testing.T) {
	// 100000.00 под 12%% годовых на 12 месяцев => эталонный аннуитет 8884.88.
	got := Annuity(Money(10_000_000), 12, 12)
	if got != Money(888_488) {
		t.Fatalf("Annuity(12%%,12) = %s, ожидалось 8884.88", got)
	}
}

func TestBuildScheduleConsistency(t *testing.T) {
	cases := []struct {
		name      string
		principal Money
		rate      float64
		term      int
	}{
		{"zero rate", Money(1_200_000), 0, 12},
		{"12pct 12m", Money(10_000_000), 12, 12},
		{"20pct 36m", Money(50_000_000), 20, 36},
		{"single payment", Money(500_000), 15, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			schedule := BuildSchedule(c.principal, c.rate, c.term)
			if len(schedule) != c.term {
				t.Fatalf("длина графика %d, ожидалось %d", len(schedule), c.term)
			}
			var principalSum, total Money
			for i, e := range schedule {
				if e.Amount <= 0 {
					t.Fatalf("платёж %d неположителен: %s", i, e.Amount)
				}
				if e.Amount != e.PrincipalPart+e.InterestPart {
					t.Fatalf("платёж %d: amount %s != principal %s + interest %s",
						i, e.Amount, e.PrincipalPart, e.InterestPart)
				}
				principalSum += e.PrincipalPart
				total += e.Amount
			}
			// Сумма тел погашения точно равна основному долгу (последний платёж добивает остаток).
			if principalSum != c.principal {
				t.Fatalf("сумма тел %s != тело кредита %s", principalSum, c.principal)
			}
			// Переплата неотрицательна (общая сумма выплат >= тела).
			if total < c.principal {
				t.Fatalf("сумма выплат %s меньше тела %s", total, c.principal)
			}
		})
	}
}

package domain

import "testing"

func TestMoneyAdd(t *testing.T) {
	a := NewFromMinor(100)
	b := NewFromMinor(250)
	if got := a.Add(b); got.Minor() != 350 {
		t.Fatalf("100+250=%d, ожидается 350", got.Minor())
	}
}

func TestMoneyHalfUpMultiply(t *testing.T) {
	cases := []struct {
		minor  int64
		factor float64
		want   int64
	}{
		{220000, 12.5, 2750000}, // §5.4 пример
		{100, 1.0, 100},
		{100, 1.5, 150},
		{100, 1.51, 151},
		{100, 1.49, 149},
		{1, 0.5, 1},
		{1, 0.49, 0},
		{1, 0.51, 1},
		{10, 2.345, 23}, // 23.45 → 23
		{10, 2.355, 24}, // 23.55 → 24
	}

	for _, tc := range cases {
		m := NewFromMinor(tc.minor)
		got := m.HalfUpMultiply(tc.factor)
		if got.Minor() != tc.want {
			t.Fatalf("HalfUpMultiply(%d, %v) = %d, ожидается %d", tc.minor, tc.factor, got.Minor(), tc.want)
		}
	}
}

func TestMoneyMultiplyFraction(t *testing.T) {
	cases := []struct {
		minor       int64
		num, den    int64
		want        int64
		description string
	}{
		{220000, 12500, 1000, 2750000, "§5.4: 12.5 м² × 220000"},
		{220000, 1, 1000, 220, "0.001 м² × 220000 = 220 коп."},
		{1235, 3, 1000, 4, "half-up: 3.705 → 4 коп."},
		{100, 1000, 1000, 100, "1 м² не меняет сумму"},
		{1, 1, 2000, 0, "0.0005 → 0 (ниже половины)"},
		{1, 1, 1000, 0, "0.001 → 0 (ниже половины)"},
		{1, 1, 2, 1, "ровно 0.5 → 1 (half-up)"},
	}

	for _, tc := range cases {
		got := NewFromMinor(tc.minor).MultiplyFraction(tc.num, tc.den)
		if got.Minor() != tc.want {
			t.Fatalf("%s: MultiplyFraction(%d, %d/%d) = %d, ожидается %d", tc.description, tc.minor, tc.num, tc.den, got.Minor(), tc.want)
		}
	}
}

func TestMoneyWithVATPercent(t *testing.T) {
	// D-039 §9 ТЗ: 2200→2420, 2500→2750, 2600→2860; 0 %/100 % — границы; half-up на копейках.
	cases := []struct {
		minor   int64
		percent int64
		want    int64
	}{
		{220000, 10, 242000},
		{250000, 10, 275000},
		{260000, 10, 286000},
		{220000, 0, 220000},
		{220000, 100, 440000},
		{5, 10, 6}, // 5.5 → 6 (half-up)
		{4, 10, 4}, // 4.4 → 4
		{1, 50, 2}, // 1.5 → 2
	}
	for _, tc := range cases {
		if got := NewFromMinor(tc.minor).WithVATPercent(tc.percent).Minor(); got != tc.want {
			t.Fatalf("WithVATPercent(%d, %d) = %d, ожидается %d", tc.minor, tc.percent, got, tc.want)
		}
	}
}

func TestMoneyEqual(t *testing.T) {
	if !NewFromMinor(100).Equal(NewFromMinor(100)) {
		t.Fatal("ожидается равенство")
	}
	if NewFromMinor(100).Equal(NewFromMinor(101)) {
		t.Fatal("ожидается неравенство")
	}
}

func TestHalfUpNegative(t *testing.T) {
	// Для полноты, хотя в проекте цены неотрицательны.
	if got := halfUp(-1.5); got != -2 {
		t.Fatalf("halfUp(-1.5)=%d, ожидается -2", got)
	}
	if got := halfUp(-1.4); got != -1 {
		t.Fatalf("halfUp(-1.4)=%d, ожидается -1", got)
	}
}

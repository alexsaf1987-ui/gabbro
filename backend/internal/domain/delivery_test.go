package domain

import (
	"math"
	"testing"
)

func TestCoordinatesIsValid(t *testing.T) {
	valid := []Coordinates{
		{Lat: 54.2279, Lon: 28.5050},
		{Lat: 0, Lon: 0},
		{Lat: -90, Lon: -180},
		{Lat: 90, Lon: 180},
	}
	for _, c := range valid {
		if !c.IsValid() {
			t.Fatalf("%+v: ожидались валидные координаты", c)
		}
	}

	invalid := []Coordinates{
		{Lat: math.NaN(), Lon: 0},
		{Lat: 0, Lon: math.NaN()},
		{Lat: math.Inf(1), Lon: 0},
		{Lat: 0, Lon: math.Inf(-1)},
		{Lat: 90.0001, Lon: 0},
		{Lat: -90.0001, Lon: 0},
		{Lat: 0, Lon: 180.0001},
		{Lat: 0, Lon: -180.0001},
	}
	for _, c := range invalid {
		if c.IsValid() {
			t.Fatalf("%+v: ожидались невалидные координаты", c)
		}
	}
}

func standardTariffs() []DeliveryTariff {
	return []DeliveryTariff{
		{ID: 1, Name: "До 1.5 т", MaxWeightKg: 1500, BaseRateMinor: 5000, PerKmRateMinor: 100, IsActive: true, SortOrder: 10},
		{ID: 2, Name: "До 5 т", MaxWeightKg: 5000, BaseRateMinor: 10000, PerKmRateMinor: 150, IsActive: true, SortOrder: 20},
		{ID: 3, Name: "До 20 т", MaxWeightKg: 20000, BaseRateMinor: 20000, PerKmRateMinor: 250, IsActive: true, SortOrder: 30},
	}
}

func TestSelectTariff(t *testing.T) {
	tariffs := standardTariffs()

	cases := []struct {
		weight    float64
		wantID    int64
		wantFound bool
	}{
		{weight: 0, wantID: 1, wantFound: true},
		{weight: 1500, wantID: 1, wantFound: true},
		{weight: 1500.5, wantID: 2, wantFound: true},
		{weight: 5000, wantID: 2, wantFound: true},
		{weight: 5000.5, wantID: 3, wantFound: true},
		{weight: 20000, wantID: 3, wantFound: true},
		{weight: 20000.1, wantFound: false},
		{weight: 150000, wantFound: false},
	}
	for _, tc := range cases {
		got, ok := SelectTariff(tariffs, tc.weight)
		if ok != tc.wantFound {
			t.Fatalf("вес %g: ok=%v, ожидается %v", tc.weight, ok, tc.wantFound)
		}
		if !ok {
			continue
		}
		if got.ID != tc.wantID {
			t.Fatalf("вес %g: тариф id=%d, ожидается %d", tc.weight, got.ID, tc.wantID)
		}
	}
}

func TestSelectTariffIgnoresInactive(t *testing.T) {
	tariffs := []DeliveryTariff{
		{ID: 1, Name: "Выключенный", MaxWeightKg: 1000, IsActive: false, SortOrder: 1},
		{ID: 2, Name: "Активный", MaxWeightKg: 5000, IsActive: true, SortOrder: 2},
	}
	got, ok := SelectTariff(tariffs, 500)
	if !ok || got.ID != 2 {
		t.Fatalf("выбран неактивный тариф: ok=%v, got=%+v", ok, got)
	}

	if _, ok := SelectTariff([]DeliveryTariff{{ID: 1, MaxWeightKg: 1000, IsActive: false}}, 500); ok {
		t.Fatal("неактивный тариф не должен выбираться")
	}
}

func TestSelectTariffTieBreaksBySortOrderThenID(t *testing.T) {
	tariffs := []DeliveryTariff{
		{ID: 5, Name: "Позже", MaxWeightKg: 5000, IsActive: true, SortOrder: 30},
		{ID: 9, Name: "Раньше, больший id", MaxWeightKg: 5000, IsActive: true, SortOrder: 10},
		{ID: 3, Name: "Раньше, меньший id", MaxWeightKg: 5000, IsActive: true, SortOrder: 10},
	}
	got, ok := SelectTariff(tariffs, 1000)
	if !ok || got.ID != 3 {
		t.Fatalf("tie-break: ok=%v, id=%v (ожидается 3)", ok, got)
	}
}

func TestMaxTariffWeight(t *testing.T) {
	if got := MaxTariffWeight(standardTariffs()); got != 20000 {
		t.Fatalf("max=%v, ожидается 20000", got)
	}
	if got := MaxTariffWeight(nil); got != 0 {
		t.Fatalf("без тарифов max=%v, ожидается 0", got)
	}
	if got := MaxTariffWeight([]DeliveryTariff{{MaxWeightKg: 999, IsActive: false}}); got != 0 {
		t.Fatalf("только неактивные: max=%v, ожидается 0", got)
	}
}

func TestDistanceCentiKm(t *testing.T) {
	cases := []struct {
		meters float64
		want   int64
	}{
		{meters: 0, want: 0},
		{meters: 10420, want: 1042},
		{meters: 10425, want: 1043}, // 1042.5 → half-up 1043 (§5.4)
		{meters: 5, want: 1},        // 0.5 → half-up 1
		{meters: 4, want: 0},
	}
	for _, tc := range cases {
		if got := DistanceCentiKm(tc.meters); got != tc.want {
			t.Fatalf("DistanceCentiKm(%g)=%d, ожидается %d", tc.meters, got, tc.want)
		}
	}

	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if got := DistanceCentiKm(bad); got != -1 {
			t.Fatalf("DistanceCentiKm(%g)=%d, ожидается -1", bad, got)
		}
	}
}

func TestCalcDeliveryTotalMinor(t *testing.T) {
	// Пример API.md §5.4: база 10000, 150/км, 10.42 км (1042 сотых км) → 11563.
	if got := CalcDeliveryTotalMinor(10000, 150, 1042); got != 11563 {
		t.Fatalf("delivery_total=%d, ожидается 11563 (пример §5.4)", got)
	}
	// Half-up километровой части: 150 × 10.43 = 1564.5 → 1565.
	if got := CalcDeliveryTotalMinor(10000, 150, 1043); got != 11565 {
		t.Fatalf("delivery_total=%d, ожидается 11565", got)
	}
	if got := CalcDeliveryTotalMinor(5000, 100, 0); got != 5000 {
		t.Fatalf("нулевая дистанция: %d, ожидается 5000", got)
	}
}

func TestDeliveryQuoteTotalMinor(t *testing.T) {
	quote := DeliveryQuote{
		Cart:               &CartSummary{ProductsTotalMinor: 2750000},
		DeliveryTotalMinor: 11563,
	}
	if got := quote.TotalMinor(); got != 2761563 {
		t.Fatalf("total=%d, ожидается 2761563 (пример §5.4)", got)
	}
}

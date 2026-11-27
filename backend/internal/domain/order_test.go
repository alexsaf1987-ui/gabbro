package domain

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestOrderStatusTransitions — замороженные переходы §17/API.md §7.
func TestOrderStatusTransitions(t *testing.T) {
	allowed := map[OrderStatus][]OrderStatus{
		OrderStatusNew:        {OrderStatusConfirmed, OrderStatusCancelled},
		OrderStatusConfirmed:  {OrderStatusInProgress, OrderStatusCancelled},
		OrderStatusInProgress: {OrderStatusCompleted, OrderStatusCancelled},
		OrderStatusCompleted:  {},
		OrderStatusCancelled:  {},
	}
	all := []OrderStatus{
		OrderStatusNew, OrderStatusConfirmed, OrderStatusInProgress, OrderStatusCompleted, OrderStatusCancelled,
	}

	for from, want := range allowed {
		if !from.IsValid() {
			t.Fatalf("статус %q должен быть валидным", from)
		}
		wantSet := make(map[OrderStatus]bool, len(want))
		for _, to := range want {
			wantSet[to] = true
			if !from.CanTransitionTo(to) {
				t.Fatalf("переход %s→%s должен быть разрешён", from, to)
			}
		}
		for _, to := range all {
			if !wantSet[to] && from.CanTransitionTo(to) {
				t.Fatalf("переход %s→%s должен быть запрещён", from, to)
			}
		}
	}

	if !OrderStatusCompleted.IsTerminal() || !OrderStatusCancelled.IsTerminal() {
		t.Fatal("completed/cancelled — терминальные")
	}
	if OrderStatusNew.IsTerminal() || OrderStatusConfirmed.IsTerminal() || OrderStatusInProgress.IsTerminal() {
		t.Fatal("new/confirmed/in_progress не терминальные")
	}
	if OrderStatus("shipped").IsValid() {
		t.Fatal("неизвестный статус невалиден")
	}
	if OrderStatus("").CanTransitionTo(OrderStatusConfirmed) {
		t.Fatal("пустой статус не может переходить")
	}
}

// TestOrderRestoreTarget — снятие отмены заказа (D-040): цель — cancelled_from
// (NULL → new), окно 30 дней от updated_at (момент отмены), границы включительно.
func TestOrderRestoreTarget(t *testing.T) {
	now := time.Date(2026, 9, 18, 12, 0, 0, 0, time.UTC)
	from := func(status OrderStatus) *OrderStatus { return &status }

	cancelled := func(updatedAt time.Time, cancelledFrom *OrderStatus) *Order {
		return &Order{Status: OrderStatusCancelled, UpdatedAt: updatedAt, CancelledFrom: cancelledFrom}
	}

	t.Run("cancelled_from заполнен → прежняя стадия", func(t *testing.T) {
		for _, want := range []OrderStatus{OrderStatusNew, OrderStatusConfirmed, OrderStatusInProgress} {
			order := cancelled(now.Add(-24*time.Hour), from(want))
			target, ok := order.RestoreTarget(now)
			if !ok || target != want {
				t.Fatalf("target=%q ok=%v, ожидается %q/true", target, ok, want)
			}
		}
	})

	t.Run("cancelled_from пусто (старый заказ) → new", func(t *testing.T) {
		order := cancelled(now.Add(-24*time.Hour), nil)
		target, ok := order.RestoreTarget(now)
		if !ok || target != OrderStatusNew {
			t.Fatalf("target=%q ok=%v, ожидается new/true", target, ok)
		}
	})

	t.Run("не cancelled → ok=false", func(t *testing.T) {
		for _, status := range []OrderStatus{OrderStatusNew, OrderStatusConfirmed, OrderStatusInProgress, OrderStatusCompleted} {
			order := &Order{Status: status, UpdatedAt: now, CancelledFrom: from(OrderStatusNew)}
			if target, ok := order.RestoreTarget(now); ok || target != "" {
				t.Fatalf("статус %s: target=%q ok=%v, ожидается пустая цель/false", status, target, ok)
			}
		}
	})

	t.Run("границы окна 30 дней", func(t *testing.T) {
		atLimit := cancelled(now.Add(-OrderRestoreWindowDays*24*time.Hour), from(OrderStatusConfirmed))
		if target, ok := atLimit.RestoreTarget(now); !ok || target != OrderStatusConfirmed {
			t.Fatalf("ровно 30 дней: target=%q ok=%v, ожидается confirmed/true", target, ok)
		}

		past := cancelled(now.Add(-(OrderRestoreWindowDays*24*time.Hour + time.Second)), from(OrderStatusConfirmed))
		if target, ok := past.RestoreTarget(now); ok || target != "" {
			t.Fatalf("30 дней + 1 с: target=%q ok=%v, ожидается пустая цель/false", target, ok)
		}
	})

	t.Run("невалидное cancelled_from трактуется как new", func(t *testing.T) {
		order := cancelled(now.Add(-time.Hour), from(OrderStatusCompleted))
		target, ok := order.RestoreTarget(now)
		if !ok || target != OrderStatusNew {
			t.Fatalf("target=%q ok=%v, ожидается new/true", target, ok)
		}
	})

	t.Run("CanRestoreFrom — только new/confirmed/in_progress", func(t *testing.T) {
		for _, status := range []OrderStatus{OrderStatusNew, OrderStatusConfirmed, OrderStatusInProgress} {
			if !CanRestoreFrom(status) {
				t.Fatalf("%s должен быть допустимой целью", status)
			}
		}
		for _, status := range []OrderStatus{OrderStatusCompleted, OrderStatusCancelled, OrderStatus("shipped")} {
			if CanRestoreFrom(status) {
				t.Fatalf("%s не должен быть допустимой целью", status)
			}
		}
	})
}

func TestNormalizePhone(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"+375291234567", "+375291234567"},
		{"+375 (29) 123-45-67", "+375291234567"},
		{"375 29 123 45 67", "+375291234567"},
		{"8 029 123 45 67", "+80291234567"},
		{"+1 202 555 0142", "+12025550142"},
	}
	for _, tc := range valid {
		got, ok := NormalizePhone(tc.in)
		if !ok || got != tc.want {
			t.Fatalf("NormalizePhone(%q) = %q, %v; ожидается %q, true", tc.in, got, ok, tc.want)
		}
	}

	invalid := []string{
		"",
		"12345678",            // 8 цифр — мало
		"1234567890123456",    // 16 цифр — много
		"+375 29 123 45 67ab", // буквы
		"++375291234567",      // «+» не в начале
		"375;291234567",       // недопустимый разделитель
	}
	for _, in := range invalid {
		if got, ok := NormalizePhone(in); ok {
			t.Fatalf("NormalizePhone(%q) должен быть невалиден, получено %q", in, got)
		}
	}
}

func strPtr(s string) *string { return &s }

func TestValidateCustomer(t *testing.T) {
	base := OrderCustomer{
		Name: "Иван Петров", Phone: "+375 (29) 123-45-67", Email: "ivan@example.com",
		Address: "г. Минск, ул. Примерная, 10",
	}

	t.Run("валидные поля нормализуются", func(t *testing.T) {
		got, err := ValidateCustomer(base)
		if err != nil {
			t.Fatalf("ожидался успех, получено %v", err)
		}
		if got.Phone != "+375291234567" {
			t.Fatalf("phone=%q", got.Phone)
		}
		if got.Comment != nil {
			t.Fatalf("comment должен остаться nil: %v", got.Comment)
		}
		if got.Name != "Иван Петров" || got.Email != "ivan@example.com" {
			t.Fatalf("поля изменились: %+v", got)
		}
	})

	t.Run("пустой комментарий превращается в nil", func(t *testing.T) {
		c := base
		c.Comment = strPtr("   ")
		got, err := ValidateCustomer(c)
		if err != nil {
			t.Fatalf("ожидался успех, получено %v", err)
		}
		if got.Comment != nil {
			t.Fatalf("comment=%v, ожидается nil", *got.Comment)
		}
	})

	t.Run("комментарий сохраняется с trim", func(t *testing.T) {
		c := base
		c.Comment = strPtr("  Позвонить за час  ")
		got, err := ValidateCustomer(c)
		if err != nil {
			t.Fatalf("ожидался успех, получено %v", err)
		}
		if got.Comment == nil || *got.Comment != "Позвонить за час" {
			t.Fatalf("comment=%v", got.Comment)
		}
	})

	invalid := []struct {
		name  string
		mut   func(*OrderCustomer)
		field string
	}{
		{"короткое имя", func(c *OrderCustomer) { c.Name = "И" }, "customer.name"},
		{"длинное имя", func(c *OrderCustomer) { c.Name = strings.Repeat("я", 101) }, "customer.name"},
		{"пустое имя", func(c *OrderCustomer) { c.Name = "  " }, "customer.name"},
		{"битый телефон", func(c *OrderCustomer) { c.Phone = "abc" }, "customer.phone"},
		{"короткий телефон", func(c *OrderCustomer) { c.Phone = "12345" }, "customer.phone"},
		{"email без @", func(c *OrderCustomer) { c.Email = "ivan.example.com" }, "customer.email"},
		{"email с @ в начале", func(c *OrderCustomer) { c.Email = "@example.com" }, "customer.email"},
		{"email с @ в конце", func(c *OrderCustomer) { c.Email = "ivan@" }, "customer.email"},
		{"email со пробелом", func(c *OrderCustomer) { c.Email = "ivan @example.com" }, "customer.email"},
		{"короткий адрес", func(c *OrderCustomer) { c.Address = "дом" }, "address"},
		{"длинный адрес", func(c *OrderCustomer) { c.Address = strings.Repeat("у", 501) }, "address"},
		{"длинный комментарий", func(c *OrderCustomer) { c.Comment = strPtr(strings.Repeat("к", 2001)) }, "comment"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mut(&c)
			_, err := ValidateCustomer(c)
			if err == nil {
				t.Fatal("ожидалась ошибка валидации")
			}
			if _, ok := err.Fields[tc.field]; !ok {
				t.Fatalf("нет ключа %q: %v", tc.field, err.Fields)
			}
		})
	}
}

func TestGenerateOrderNumber(t *testing.T) {
	now := time.Date(2026, 9, 14, 12, 30, 0, 0, time.UTC)

	number, err := GenerateOrderNumber(now)
	if err != nil {
		t.Fatalf("GenerateOrderNumber: %v", err)
	}
	if !IsValidOrderNumber(number) {
		t.Fatalf("номер %q не соответствует формату", number)
	}
	if want := "GBR-20260914-"; !strings.HasPrefix(number, want) {
		t.Fatalf("номер %q, ожидается префикс %q", number, want)
	}

	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		n, err := GenerateOrderNumber(now)
		if err != nil {
			t.Fatalf("номер %d: %v", i, err)
		}
		if !regexp.MustCompile(`^GBR-20260914-[A-Z0-9]{6}$`).MatchString(n) {
			t.Fatalf("номер %q не соответствует шаблону", n)
		}
		if seen[n] {
			t.Fatalf("повтор номера %q на итерации %d", n, i)
		}
		seen[n] = true
	}

	if IsValidOrderNumber("GBR-2026-ABC123") || IsValidOrderNumber("gbr-20260914-ABC123") ||
		IsValidOrderNumber("GBR-20260914-ABC12") {
		t.Fatal("IsValidOrderNumber принимает некорректный номер")
	}
}

// TestOrderItemFromCartLine — снапшот полей позиции заказа (§17, DATABASE.md §2.6):
// unit_price_minor/line_total_minor — цена покупателя С НДС (D-039).
func TestOrderItemFromCartLine(t *testing.T) {
	line := CalcCartLine(
		CartItemInput{ProductID: 1, AreaM2: 12.5},
		Product{ID: 1, Name: "Плитка габбро-диабаз", SizeMM: "80x80x50", PcsPerM2: 121,
			WeightPerM2: 123, PriceBYNMinor: 220000, IsActive: true},
		10,
	)
	item := OrderItemFromCartLine(line)

	if item.ProductID != 1 || item.ProductName != "Плитка габбро-диабаз" || item.SizeMM != "80x80x50" {
		t.Fatalf("идентификация позиции: %+v", item)
	}
	if item.PcsPerM2 != 121 || item.WeightPerM2 != 123 || item.AreaM2 != 12.5 {
		t.Fatalf("характеристики: %+v", item)
	}
	if item.Quantity != 1513 || item.WeightKg != 1537.5 {
		t.Fatalf("количество/вес: %+v", item)
	}
	if item.UnitPriceMinor != 242000 || item.LineTotalMinor != 3025000 {
		t.Fatalf("цена-снапшот должна быть с НДС: %+v", item)
	}
}

// TestDeliveryMethod — способ получения заказа (D-030): нормализация и валидность.
func TestDeliveryMethod(t *testing.T) {
	cases := []struct {
		raw  string
		want DeliveryMethod
	}{
		{"", DeliveryMethodDelivery},
		{"delivery", DeliveryMethodDelivery},
		{"  delivery  ", DeliveryMethodDelivery},
		{"pickup", DeliveryMethodPickup},
	}
	for _, tc := range cases {
		got, ok := NormalizeDeliveryMethod(tc.raw)
		if !ok || got != tc.want {
			t.Fatalf("NormalizeDeliveryMethod(%q) = %q, %v; ожидается %q, true", tc.raw, got, ok, tc.want)
		}
	}

	if _, ok := NormalizeDeliveryMethod("courier"); ok {
		t.Fatal("неизвестный способ должен возвращать ok=false (400)")
	}
	if DeliveryMethod("").IsValid() || DeliveryMethod("courier").IsValid() {
		t.Fatal("пустой/неизвестный способ невалиден")
	}
	if !DeliveryMethodDelivery.IsValid() || !DeliveryMethodPickup.IsValid() {
		t.Fatal("delivery/pickup должны быть валидны")
	}
}

// TestValidateCustomerPickupWithoutAddress — для самовывоза адрес не требуется (D-030).
func TestValidateCustomerPickupWithoutAddress(t *testing.T) {
	customer := OrderCustomer{
		Name: "Иван Петров", Phone: "+375 (29) 123-45-67", Email: "ivan@example.com", Address: "",
	}
	got, err := ValidateCustomerFor(customer, false)
	if err != nil {
		t.Fatalf("самовывоз без адреса должен проходить валидацию: %v", err)
	}
	if got.Address != "" {
		t.Fatalf("address=%q, ожидается пустой", got.Address)
	}
	if _, err := ValidateCustomerFor(customer, true); err == nil {
		t.Fatal("для доставки пустой адрес обязан быть ошибкой (регресс §9)")
	}
}

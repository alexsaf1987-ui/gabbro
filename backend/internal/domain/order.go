package domain

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// OrderStatus — статус заказа (§17, API.md §7). Переходы заморожены.
type OrderStatus string

const (
	OrderStatusNew        OrderStatus = "new"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusInProgress OrderStatus = "in_progress"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

// orderTransitions — допустимые переходы статусов (§17, API.md §7):
// new→{confirmed,cancelled}, confirmed→{in_progress,cancelled}, in_progress→{completed,cancelled};
// completed/cancelled — терминальные.
var orderTransitions = map[OrderStatus]map[OrderStatus]bool{
	OrderStatusNew: {
		OrderStatusConfirmed: true,
		OrderStatusCancelled: true,
	},
	OrderStatusConfirmed: {
		OrderStatusInProgress: true,
		OrderStatusCancelled:  true,
	},
	OrderStatusInProgress: {
		OrderStatusCompleted: true,
		OrderStatusCancelled: true,
	},
	OrderStatusCompleted: {},
	OrderStatusCancelled: {},
}

// IsValid — статус входит в замороженный список §17.
func (s OrderStatus) IsValid() bool {
	_, ok := orderTransitions[s]
	return ok
}

// CanTransitionTo — допустим ли переход в next (API.md §7). Невалидный next → false.
func (s OrderStatus) CanTransitionTo(next OrderStatus) bool {
	return orderTransitions[s][next]
}

// IsTerminal — completed/cancelled: дальнейшие переходы запрещены.
func (s OrderStatus) IsTerminal() bool {
	return s == OrderStatusCompleted || s == OrderStatusCancelled
}

// OrderRestoreWindowDays — окно восстановления отменённого заказа (D-040):
// вернуть заказ на прежнюю стадию можно в течение 30 дней от отмены.
const OrderRestoreWindowDays = 30

// CanRestoreFrom — статус может быть целью восстановления (D-040):
// cancelled_from хранит только new/confirmed/in_progress (completed терминален,
// cancelled в cancelled_from не попадает).
func CanRestoreFrom(status OrderStatus) bool {
	return status == OrderStatusNew || status == OrderStatusConfirmed || status == OrderStatusInProgress
}

// RestoreTarget — статус, в который возвращается отменённый заказ (D-040):
// cancelled_from, при пустом значении (старые заказы) — new; окно — 30 дней
// от момента отмены (updated_at; заказ в cancelled больше не редактируется).
// ok=false — заказ не отменён или окно истекло (400 VALIDATION_ERROR на сервере).
func (o *Order) RestoreTarget(now time.Time) (OrderStatus, bool) {
	if o == nil || o.Status != OrderStatusCancelled {
		return "", false
	}
	if now.Sub(o.UpdatedAt) > OrderRestoreWindowDays*24*time.Hour {
		return "", false
	}
	target := OrderStatusNew
	if o.CancelledFrom != nil && CanRestoreFrom(*o.CancelledFrom) {
		target = *o.CancelledFrom
	}
	return target, true
}

// DeliveryMethod — способ получения заказа (§5.5, D-030): доставка или самовывоз со склада.
// Пустая строка в запросе = delivery (полная обратная совместимость контракта).
type DeliveryMethod string

const (
	DeliveryMethodDelivery DeliveryMethod = "delivery"
	DeliveryMethodPickup   DeliveryMethod = "pickup"
)

// IsValid — способ входит в замороженный список D-030.
func (m DeliveryMethod) IsValid() bool {
	return m == DeliveryMethodDelivery || m == DeliveryMethodPickup
}

// NormalizeDeliveryMethod разбирает поле delivery_method (D-030): пустая строка — «доставка»
// (прежнее поведение §5.5), неизвестное значение — false (400 VALIDATION_ERROR).
func NormalizeDeliveryMethod(raw string) (DeliveryMethod, bool) {
	switch strings.TrimSpace(raw) {
	case "", string(DeliveryMethodDelivery):
		return DeliveryMethodDelivery, true
	case string(DeliveryMethodPickup):
		return DeliveryMethodPickup, true
	default:
		return "", false
	}
}

// OrderCustomer — поля покупателя (§9, §16): имя, телефон, email, адрес, комментарий.
type OrderCustomer struct {
	Name    string
	Phone   string
	Email   string
	Address string
	Comment *string
}

// OrderItem — позиция заказа: снапшот характеристик и цены на момент оформления (§17,
// DATABASE.md §2.6). Последующее изменение товара не меняет уже оформленный заказ.
type OrderItem struct {
	ProductID      int64
	ProductName    string
	SizeMM         string
	PcsPerM2       int
	WeightPerM2    float64
	AreaM2         float64
	Quantity       int64
	UnitPriceMinor int64 // цена за м² на момент заказа
	LineTotalMinor int64
	WeightKg       float64
}

// Order — заказ (§17, DATABASE.md §2.5). Деньги — копейки BYN (D-003).
type Order struct {
	ID                 int64
	Number             string
	CustomerName       string
	Phone              string
	Email              string
	Address            string
	DeliveryLat        float64
	DeliveryLon        float64
	DistanceKm         float64
	TotalWeightKg      float64
	ProductsTotalMinor int64
	DeliveryTotalMinor int64
	TotalMinor         int64
	Currency           string
	Comment            *string
	Status             OrderStatus
	DeliveryMethod     DeliveryMethod // delivery | pickup (D-030)
	CancelledFrom      *OrderStatus   // из какого статуса отменён (D-040); NULL — старый заказ
	Items              []OrderItem
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// OrderItemFromCartLine делает снапшот позиции заказа из пересчитанной сервером строки корзины (§17).
func OrderItemFromCartLine(line CartLine) OrderItem {
	return OrderItem{
		ProductID:      line.ProductID,
		ProductName:    line.Name,
		SizeMM:         line.SizeMM,
		PcsPerM2:       line.PcsPerM2,
		WeightPerM2:    line.WeightPerM2,
		AreaM2:         line.AreaM2,
		Quantity:       line.Quantity,
		UnitPriceMinor: line.UnitPriceMinor,
		LineTotalMinor: line.LineTotalMinor,
		WeightKg:       line.WeightKg,
	}
}

// Валидация полей §9: name 2…100; phone 9…15 цифр после нормализации к «+…»;
// email ≤254 с «@»; address 5…500; comment ≤2000.
const (
	maxNameLen    = 100
	minNameLen    = 2
	minPhoneDigit = 9
	maxPhoneDigit = 15
	maxEmailLen   = 254
	minAddressLen = 5
	maxAddressLen = 500
	maxCommentLen = 2000
)

// ValidateCustomer валидирует и нормализует поля покупателя (§9, §16).
// Возвращает нормализованную копию (trim, телефон «+цифры», пустой комментарий → nil).
// Ошибки — *ValidationError с ключами customer.name/phone/email, address, comment (400 §26).
func ValidateCustomer(c OrderCustomer) (OrderCustomer, *ValidationError) {
	return ValidateCustomerFor(c, true)
}

// ValidateCustomerFor — как ValidateCustomer, но requireAddress=false для самовывоза (D-030):
// адрес не вводится покупателем — сервер подставляет адрес склада.
func ValidateCustomerFor(c OrderCustomer, requireAddress bool) (OrderCustomer, *ValidationError) {
	fields := make(map[string]string)

	name := strings.TrimSpace(c.Name)
	if n := utf8.RuneCountInString(name); n < minNameLen || n > maxNameLen {
		fields["customer.name"] = fmt.Sprintf("Имя: от %d до %d символов", minNameLen, maxNameLen)
	}
	c.Name = name

	phone, ok := NormalizePhone(c.Phone)
	if !ok {
		fields["customer.phone"] = "Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки"
	}
	c.Phone = phone

	email := strings.TrimSpace(c.Email)
	if !isValidEmail(email) {
		fields["customer.email"] = "Email: до 254 символов, обязателен символ @"
	}
	c.Email = email

	address := strings.TrimSpace(c.Address)
	if requireAddress {
		if n := utf8.RuneCountInString(address); n < minAddressLen || n > maxAddressLen {
			fields["address"] = fmt.Sprintf("Адрес: от %d до %d символов", minAddressLen, maxAddressLen)
		}
	}
	c.Address = address

	if c.Comment != nil {
		comment := strings.TrimSpace(*c.Comment)
		if utf8.RuneCountInString(comment) > maxCommentLen {
			fields["comment"] = fmt.Sprintf("Комментарий: не более %d символов", maxCommentLen)
		}
		if comment == "" {
			c.Comment = nil
		} else {
			c.Comment = &comment
		}
	}

	if len(fields) > 0 {
		return OrderCustomer{}, &ValidationError{Fields: fields}
	}
	return c, nil
}

// NormalizePhone приводит телефон к виду «+» + 9…15 цифр (§9). Разрешены только
// цифры, «+», пробелы, дефисы и скобки; «+» допускается лишь в начале.
func NormalizePhone(raw string) (string, bool) {
	var digits strings.Builder
	for i, r := range raw {
		switch {
		case r >= '0' && r <= '9':
			digits.WriteRune(r)
		case r == '+' && i == 0:
			// знак «+» в начале — допустим, в нормализованном виде добавляется всегда
		case r == ' ' || r == '-' || r == '(' || r == ')':
			// разделители допустимы
		default:
			return "", false
		}
	}
	normalized := digits.String()
	if len(normalized) < minPhoneDigit || len(normalized) > maxPhoneDigit {
		return "", false
	}
	return "+" + normalized, true
}

func isValidEmail(email string) bool {
	if len(email) == 0 || len(email) > maxEmailLen {
		return false
	}
	if strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	at := strings.Index(email, "@")
	return at > 0 && at < len(email)-1
}

// orderNumberAlphabet — символы 6-символьного хвоста номера (DATABASE.md §2.5).
const orderNumberAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

const orderNumberTailLen = 6

var orderNumberPattern = regexp.MustCompile(`^GBR-[0-9]{8}-[A-Z0-9]{6}$`)

// GenerateOrderNumber генерирует номер заказа формата GBR-YYYYMMDD-XXXXXX (API.md §5.5):
// дата оформления + 6 случайных символов A-Z0-9 через crypto/rand. Коллизии (UNIQUE в БД)
// обрабатываются retry на уровне usecase.
func GenerateOrderNumber(now time.Time) (string, error) {
	var tail strings.Builder
	tail.Grow(orderNumberTailLen)
	for i := 0; i < orderNumberTailLen; i++ {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(orderNumberAlphabet))))
		if err != nil {
			return "", fmt.Errorf("генерация номера заказа: %w", err)
		}
		tail.WriteByte(orderNumberAlphabet[idx.Int64()])
	}
	return "GBR-" + now.UTC().Format("20060102") + "-" + tail.String(), nil
}

// IsValidOrderNumber проверяет формат номера (CHECK в DATABASE.md §2.5).
func IsValidOrderNumber(number string) bool {
	return orderNumberPattern.MatchString(number)
}

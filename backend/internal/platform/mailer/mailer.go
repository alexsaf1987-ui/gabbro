// Package mailer — уведомления администратору (§18): SMTP при настроенных переменных,
// иначе — no-op с записью в лог (dev корректно работает без SMTP).
package mailer

import (
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"strings"

	"gabbro/backend/internal/config"
	"gabbro/backend/internal/domain"
)

// Mailer реализует platform.Notifier через SMTP (§18, D-016).
type Mailer struct {
	host     string
	port     string
	user     string
	password string
	from     string
}

// New создаёт Mailer из конфигурации (.env, §35). SMTP_HOST пустой → уведомления не отправляются.
func New(cfg config.Config) *Mailer {
	return &Mailer{
		host:     cfg.SMTPHost,
		port:     cfg.SMTPPort,
		user:     cfg.SMTPUser,
		password: cfg.SMTPPassword,
		from:     cfg.SMTPFrom,
	}
}

// Configured — задан ли SMTP_HOST (без него отправка невозможна, §18).
func (m *Mailer) Configured() bool {
	return m.host != ""
}

// SendOrderNotification уведомляет администратора о новом заказе (§18).
// Ошибки отправки возвращаются вызывающему (usecase логирует их, ответу клиенту не мешают).
// Без настроенного SMTP — только лог, не ошибка.
func (m *Mailer) SendOrderNotification(order *domain.Order) error {
	if !m.Configured() {
		slog.Info("SMTP не настроен: уведомление о заказе пропущено (dev)", "order_number", order.Number)
		return nil
	}
	if m.from == "" {
		return fmt.Errorf("SMTP_FROM не задан")
	}

	recipient := m.from
	methodLabel := "Доставка"
	if order.DeliveryMethod == domain.DeliveryMethodPickup {
		methodLabel = "Самовывоз со склада"
	}
	body := fmt.Sprintf(
		"Новый заказ %s\n\nКлиент: %s\nТелефон: %s\nEmail: %s\nСпособ получения: %s\nАдрес: %s\n\n"+
			"Товары: %d\nСтоимость товаров: %.2f BYN\nДоставка: %.2f BYN\nИтого: %.2f BYN\n\n"+
			"Статус: %s\n",
		order.Number,
		order.CustomerName,
		order.Phone,
		order.Email,
		methodLabel,
		order.Address,
		len(order.Items),
		float64(order.ProductsTotalMinor)/100,
		float64(order.DeliveryTotalMinor)/100,
		float64(order.TotalMinor)/100,
		order.Status,
	)

	subject := "Новый заказ " + order.Number
	msg := "From: " + m.from + "\r\n" +
		"To: " + recipient + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		strings.ReplaceAll(body, "\n", "\r\n")

	addr := net.JoinHostPort(m.host, m.port)
	var auth smtp.Auth
	if m.user != "" {
		auth = smtp.PlainAuth("", m.user, m.password, m.host)
	}
	return smtp.SendMail(addr, auth, m.from, []string{recipient}, []byte(msg))
}

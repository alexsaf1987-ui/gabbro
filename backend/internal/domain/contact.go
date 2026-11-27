package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// ContactMessage — сообщение формы обратной связи (§5.1, DATABASE.md §2.11).
type ContactMessage struct {
	ID        int64
	Name      string
	Phone     string
	Email     *string
	Message   string
	CreatedAt time.Time
}

// ContactInput — поля формы обратной связи (API.md §5.8).
type ContactInput struct {
	Name    string
	Phone   string
	Email   *string
	Message string
}

// Ограничения API.md §9 / DATABASE.md §2.11 (совпадают с CHECK в БД).
const (
	contactNameMinLen    = 2
	contactNameMaxLen    = 100
	contactMessageMinLen = 10
	contactMessageMaxLen = 5000
	contactEmailMaxLen   = 254
)

// ValidateContactInput валидирует и нормализует поля контакта (§9, API.md §5.8):
// name 2…100 (trim), телефон «+»9–15 цифр (NormalizePhone), email опционален (≤254, содержит @),
// message 10…5000 (trim). Возвращает нормализованную копию или *ValidationError (400 §26).
func ValidateContactInput(in ContactInput) (ContactInput, *ValidationError) {
	fields := make(map[string]string)

	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < contactNameMinLen || n > contactNameMaxLen {
		fields["name"] = fmt.Sprintf("Имя: от %d до %d символов", contactNameMinLen, contactNameMaxLen)
	}
	in.Name = name

	phone, ok := NormalizePhone(in.Phone)
	if !ok {
		fields["phone"] = "Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки"
	}
	in.Phone = phone

	if in.Email != nil {
		email := strings.TrimSpace(*in.Email)
		if email == "" {
			// Пустая строка эквивалентна отсутствию email (опциональное поле §9).
			in.Email = nil
		} else if n := utf8.RuneCountInString(email); n > contactEmailMaxLen || strings.IndexByte(email, '@') < 1 {
			fields["email"] = fmt.Sprintf("Email: необязателен, до %d символов, должен содержать «@» не первым символом", contactEmailMaxLen)
		} else {
			in.Email = &email
		}
	}

	message := strings.TrimSpace(in.Message)
	if n := utf8.RuneCountInString(message); n < contactMessageMinLen || n > contactMessageMaxLen {
		fields["message"] = fmt.Sprintf("Сообщение: от %d до %d символов", contactMessageMinLen, contactMessageMaxLen)
	}
	in.Message = message

	if len(fields) > 0 {
		return ContactInput{}, &ValidationError{Fields: fields}
	}
	return in, nil
}

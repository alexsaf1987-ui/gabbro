package domain

import (
	"strings"
	"testing"
)

func TestValidateContactInput(t *testing.T) {
	t.Run("полный валидный ввод с email", func(t *testing.T) {
		email := "  buyer@example.by "
		got, err := ValidateContactInput(ContactInput{
			Name:    "  Иван Петров ",
			Phone:   "+375 (29) 123-45-67",
			Email:   &email,
			Message: "  Хочу заказать плитку 80×80.  ",
		})
		if err != nil {
			t.Fatalf("не ожидали ошибку: %v", err)
		}
		if got.Name != "Иван Петров" {
			t.Errorf("name: %q", got.Name)
		}
		if got.Phone != "+375291234567" {
			t.Errorf("phone: %q", got.Phone)
		}
		if got.Email == nil || *got.Email != "buyer@example.by" {
			t.Errorf("email: %v", got.Email)
		}
		if got.Message != "Хочу заказать плитку 80×80." {
			t.Errorf("message: %q", got.Message)
		}
	})

	t.Run("email опционален: nil и пустая строка", func(t *testing.T) {
		for _, email := range []*string{nil, strPtr("  ")} {
			got, err := ValidateContactInput(ContactInput{Name: "Иван", Phone: "+375291234567", Email: email, Message: "Сообщение длиной больше десяти"})
			if err != nil {
				t.Fatalf("не ожидали ошибку при email=%v: %v", email, err)
			}
			if got.Email != nil {
				t.Errorf("email должен стать nil, got %v", *got.Email)
			}
		}
	})

	t.Run("ошибки по всем полям", func(t *testing.T) {
		badEmail := "@"
		_, err := ValidateContactInput(ContactInput{
			Name:    "И",
			Phone:   "abc",
			Email:   &badEmail,
			Message: "коротко",
		})
		if err == nil {
			t.Fatal("ожидали ошибку валидации")
		}
		ve := err
		for _, field := range []string{"name", "phone", "email", "message"} {
			if _, exists := ve.Fields[field]; !exists {
				t.Errorf("нет ошибки по полю %q: %v", field, ve.Fields)
			}
		}
	})

	t.Run("границы message 10…5000", func(t *testing.T) {
		_, err := ValidateContactInput(ContactInput{Name: "Иван", Phone: "+375291234567", Message: strings.Repeat("а", 10)})
		if err != nil {
			t.Errorf("10 символов — валидно: %v", err)
		}
		_, err = ValidateContactInput(ContactInput{Name: "Иван", Phone: "+375291234567", Message: strings.Repeat("а", 5000)})
		if err != nil {
			t.Errorf("5000 символов — валидно: %v", err)
		}
		_, err = ValidateContactInput(ContactInput{Name: "Иван", Phone: "+375291234567", Message: strings.Repeat("а", 5001)})
		if err == nil {
			t.Error("5001 символ — ошибка")
		}
	})
}

package domain

import (
	"strings"
	"testing"
)

func TestReviewStatusIsValid(t *testing.T) {
	for _, status := range []ReviewStatus{ReviewStatusPending, ReviewStatusApproved, ReviewStatusRejected} {
		if !status.IsValid() {
			t.Fatalf("%q должен быть валидным", status)
		}
	}
	for _, status := range []ReviewStatus{"new", "", "moderated", ReviewStatus("APPROVED")} {
		if status.IsValid() {
			t.Fatalf("%q не должен быть валидным", status)
		}
	}
}

func TestValidateReviewInput(t *testing.T) {
	valid := ReviewInput{Name: "Анна", Phone: "+375 (29) 123-45-67", Rating: 5, Text: "Отличная плитка, рекомендую!"}

	t.Run("валидный ввод нормализуется", func(t *testing.T) {
		normalized, err := ValidateReviewInput(valid)
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if normalized.Name != "Анна" {
			t.Fatalf("name=%q", normalized.Name)
		}
		if normalized.Phone != "+375291234567" {
			t.Fatalf("phone=%q", normalized.Phone)
		}
		if normalized.Text != valid.Text {
			t.Fatalf("text=%q", normalized.Text)
		}
	})

	t.Run("имя 1 символ и 101 символ → ошибка", func(t *testing.T) {
		_, err := ValidateReviewInput(ReviewInput{Name: "А", Phone: valid.Phone, Rating: 5, Text: valid.Text})
		if err == nil || err.Fields["name"] == "" {
			t.Fatalf("ожидалась ошибка name: %v", err)
		}
		longName := strings.Repeat("а", 101)
		_, err = ValidateReviewInput(ReviewInput{Name: longName, Phone: valid.Phone, Rating: 5, Text: valid.Text})
		if err == nil || err.Fields["name"] == "" {
			t.Fatalf("ожидалась ошибка name: %v", err)
		}
	})

	t.Run("name/text с пробелами обрезаются", func(t *testing.T) {
		normalized, err := ValidateReviewInput(ReviewInput{
			Name: "  Анна  ", Phone: "+375 (29) 123-45-67", Rating: 3, Text: "  Хорошо, но долго.  ",
		})
		if err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if normalized.Name != "Анна" || normalized.Text != "Хорошо, но долго." {
			t.Fatalf("normalized=%+v", normalized)
		}
	})

	t.Run("невалидный телефон", func(t *testing.T) {
		_, err := ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: "abc", Rating: 5, Text: valid.Text})
		if err == nil || err.Fields["phone"] == "" {
			t.Fatalf("ожидалась ошибка phone: %v", err)
		}
	})

	t.Run("rating 0 и 6 → ошибка; 1 и 5 → ок", func(t *testing.T) {
		for _, rating := range []int{0, 6} {
			_, err := ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: valid.Phone, Rating: rating, Text: valid.Text})
			if err == nil || err.Fields["rating"] == "" {
				t.Fatalf("rating=%d: ожидалась ошибка: %v", rating, err)
			}
		}
		for _, rating := range []int{1, 5} {
			if _, err := ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: valid.Phone, Rating: rating, Text: valid.Text}); err != nil {
				t.Fatalf("rating=%d: неожиданная ошибка: %v", rating, err)
			}
		}
	})

	t.Run("text 9 и 2001 символов → ошибка", func(t *testing.T) {
		_, err := ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: valid.Phone, Rating: 5, Text: strings.Repeat("т", 9)})
		if err == nil || err.Fields["text"] == "" {
			t.Fatalf("короткий text: ожидалась ошибка: %v", err)
		}
		_, err = ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: valid.Phone, Rating: 5, Text: strings.Repeat("т", 2001)})
		if err == nil || err.Fields["text"] == "" {
			t.Fatalf("длинный text: ожидалась ошибка: %v", err)
		}
	})

	t.Run("границы: name=2/100, text=10/2000 → ок", func(t *testing.T) {
		for _, name := range []string{"Ан", strings.Repeat("а", 100)} {
			if _, err := ValidateReviewInput(ReviewInput{Name: name, Phone: valid.Phone, Rating: 5, Text: strings.Repeat("т", 10)}); err != nil {
				t.Fatalf("name у границы: %v", err)
			}
		}
		if _, err := ValidateReviewInput(ReviewInput{Name: valid.Name, Phone: valid.Phone, Rating: 5, Text: strings.Repeat("т", 2000)}); err != nil {
			t.Fatalf("text у границы: %v", err)
		}
	})
}

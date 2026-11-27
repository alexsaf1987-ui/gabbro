package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// ReviewStatus — статус отзыва (§19, DATABASE.md §2.7): премодерация — новый отзыв
// всегда pending, публикуется только после approve.
type ReviewStatus string

const (
	ReviewStatusPending  ReviewStatus = "pending"
	ReviewStatusApproved ReviewStatus = "approved"
	ReviewStatusRejected ReviewStatus = "rejected"
)

// IsValid — статус входит в замороженный список §19.
func (s ReviewStatus) IsValid() bool {
	switch s {
	case ReviewStatusPending, ReviewStatusApproved, ReviewStatusRejected:
		return true
	}
	return false
}

// ReviewPhoto — фотография отзыва (DATABASE.md §2.8): путь `reviews/<uuid>.<ext>`.
type ReviewPhoto struct {
	ID        int64
	FilePath  string
	MimeType  string
	SizeBytes int
}

// Review — отзыв (§19, DATABASE.md §2.7).
type Review struct {
	ID          int64
	Name        string
	Phone       string
	Rating      int
	Text        string
	Status      ReviewStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ModeratedAt *time.Time
	Photos      []ReviewPhoto
}

// ReviewInput — поля из формы отзыва (API.md §5.7). Фотографии передаются отдельно (файлы).
type ReviewInput struct {
	Name   string
	Phone  string
	Rating int
	Text   string
}

// Ограничения §19/API.md §9 (совпадают с CHECK в DATABASE.md §2.7).
const (
	reviewNameMinLen = 2
	reviewNameMaxLen = 100
	reviewTextMinLen = 10
	reviewTextMaxLen = 2000
	MaxReviewPhotos  = 5 // API.md §5.7: photos[] — 0…5 файлов
)

// ValidateReviewInput валидирует и нормализует поля отзыва (§19, API.md §9):
// name 2…100 (trim), телефон «+»9–15 цифр (NormalizePhone), rating 1…5,
// text 10…2000 (trim). Возвращает нормализованную копию или *ValidationError (400 §26).
func ValidateReviewInput(in ReviewInput) (ReviewInput, *ValidationError) {
	fields := make(map[string]string)

	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < reviewNameMinLen || n > reviewNameMaxLen {
		fields["name"] = fmt.Sprintf("Имя: от %d до %d символов", reviewNameMinLen, reviewNameMaxLen)
	}
	in.Name = name

	phone, ok := NormalizePhone(in.Phone)
	if !ok {
		fields["phone"] = "Телефон: 9…15 цифр, допускаются +, пробелы, дефисы и скобки"
	}
	in.Phone = phone

	if in.Rating < 1 || in.Rating > 5 {
		fields["rating"] = "Оценка: целое число от 1 до 5"
	}

	text := strings.TrimSpace(in.Text)
	if n := utf8.RuneCountInString(text); n < reviewTextMinLen || n > reviewTextMaxLen {
		fields["text"] = fmt.Sprintf("Текст отзыва: от %d до %d символов", reviewTextMinLen, reviewTextMaxLen)
	}
	in.Text = text

	if len(fields) > 0 {
		return ReviewInput{}, &ValidationError{Fields: fields}
	}
	return in, nil
}

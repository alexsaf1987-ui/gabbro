// Package filestore — безопасное хранение загруженных изображений (§20, §27, §32):
// MIME по сигнатуре файла, лимиты размера, имена `uuid.<ext>` без пользовательских
// компонентов, best-effort удаление.
package filestore

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Лимиты размера (§32, DATABASE.md §2.4/§2.8).
const (
	MaxProductImageBytes = 10 << 20 // 10 MiB — изображения товаров
	MaxReviewPhotoBytes  = 5 << 20  // 5 MiB — фотографии отзывов
)

// ErrUnsupportedType — файл не является jpeg/png/webp (415, API.md §3).
var ErrUnsupportedType = errors.New("недопустимый тип файла")

// allowedImageTypes — mime → расширение (контракт API.md §6.10/§5.7).
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// AllowedImageMIMEs — для details ошибки 415 (API.md §3: {"allowed": [...]}).
var AllowedImageMIMEs = []string{"image/jpeg", "image/png", "image/webp"}

// Store хранит файлы в каталоге root (UPLOADS_DIR); относительные пути —
// `products/<uuid>.jpg`, `reviews/<uuid>.png` и т.п.
type Store struct {
	root string
}

// New создаёт Store; root — абсолютный/относительный каталог загрузок.
func New(root string) *Store {
	return &Store{root: root}
}

// DetectImageMIME определяет тип по сигнатуре (http.DetectContentType), не по
// Content-Type заголовку. Второе значение — разрешён ли тип для загрузки (§20, §32).
func DetectImageMIME(data []byte) (string, bool) {
	if len(data) < 12 {
		return "", false
	}
	mime := http.DetectContentType(data)
	_, ok := allowedImageTypes[mime]
	return mime, ok
}

// Save сохраняет data как <subdir>/<uuid><ext> и возвращает относительный путь и MIME.
func (s *Store) Save(subdir string, data []byte) (string, string, error) {
	mime, ok := DetectImageMIME(data)
	if !ok {
		return "", "", ErrUnsupportedType
	}
	rel := path.Join(subdir, newUUID()+allowedImageTypes[mime])
	full := filepath.Join(s.root, filepath.FromSlash(rel))

	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", "", fmt.Errorf("filestore mkdir: %w", err)
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return "", "", fmt.Errorf("filestore write: %w", err)
	}
	return rel, mime, nil
}

// Delete удаляет файл по относительному пути (best-effort, §6.11): отсутствие файла — не ошибка.
// Пути за пределами root (path traversal) отклоняются.
func (s *Store) Delete(relPath string) error {
	if relPath == "" {
		return nil
	}
	clean := path.Clean("/" + relPath)
	rel := strings.TrimPrefix(clean, "/")
	if rel == ".." || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
		return fmt.Errorf("filestore: недопустимый путь %q", relPath)
	}
	full := filepath.Join(s.root, filepath.FromSlash(rel))
	if !isWithinRoot(s.root, full) {
		return fmt.Errorf("filestore: путь вне каталога загрузок %q", relPath)
	}
	stat, err := os.Stat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if stat.IsDir() {
		return nil
	}
	return os.Remove(full)
}

// isWithinRoot проверяет, что путь находится внутри root (с учётом абсолютных путей).
func isWithinRoot(root, full string) bool {
	rootAbs, errRoot := filepath.Abs(root)
	fullAbs, errFull := filepath.Abs(full)
	if errRoot != nil || errFull != nil {
		return false
	}
	return fullAbs == rootAbs || strings.HasPrefix(fullAbs, rootAbs+string(os.PathSeparator))
}

// newUUID — UUID v4 (RFC 4122) на crypto/rand: безопасные имена файлов (§32).
func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand практически не возвращает ошибку; при её появлении файл не сохранить.
		panic(fmt.Sprintf("filestore: crypto/rand: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

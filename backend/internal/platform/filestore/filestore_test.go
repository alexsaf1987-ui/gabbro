package filestore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// минимальные валидные сигнатуры (значимы первые байты для DetectContentType).
var (
	jpegBytes = []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01}
	pngBytes  = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	webpBytes = []byte{0x52, 0x49, 0x46, 0x46, 0x00, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x20}
	textBytes = []byte("#!/bin/sh\nrm -rf /\n<html><script>alert(1)</script></html>")
)

func TestDetectImageMIME(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		want string
		ok   bool
	}{
		{"jpeg", jpegBytes, "image/jpeg", true},
		{"png", pngBytes, "image/png", true},
		{"webp", webpBytes, "image/webp", true},
		{"скрипт с подделанным расширением", textBytes, "", false},
		{"короткий файл", []byte{0x89, 0x50}, "", false},
		{"пустой файл", []byte{}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mime, ok := DetectImageMIME(tc.data)
			if ok != tc.ok || (ok && mime != tc.want) {
				t.Fatalf("DetectImageMIME=%q,%v, ожидается %q,%v", mime, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestStoreSave(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)

	rel, mime, err := store.Save("products", pngBytes)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !strings.HasPrefix(rel, "products/") || !strings.HasSuffix(rel, ".png") {
		t.Fatalf("rel=%q", rel)
	}
	if mime != "image/png" {
		t.Fatalf("mime=%q", mime)
	}

	full := filepath.Join(dir, filepath.FromSlash(rel))
	data, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("файл не записан: %v", err)
	}
	if string(data) != string(pngBytes) {
		t.Fatal("содержимое файла отличается")
	}

	rel2, _, err := store.Save("products", pngBytes)
	if err != nil {
		t.Fatalf("Save 2: %v", err)
	}
	if rel == rel2 {
		t.Fatal("имена должны быть уникальными (uuid)")
	}
}

func TestStoreSaveRejectsUnsupported(t *testing.T) {
	store := New(t.TempDir())
	if _, _, err := store.Save("products", textBytes); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("err=%v, ожидается ErrUnsupportedType", err)
	}
}

func TestStoreSaveReviewPhotos(t *testing.T) {
	// TASK-082: фотографии отзывов — подкаталог reviews/, лимит 5 MiB на стороне вызывающего,
	// имена uuid.ext, тип только по сигнатуре (исполняемые файлы отклоняются).
	dir := t.TempDir()
	store := New(dir)

	rel, mime, err := store.Save("reviews", webpBytes)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !strings.HasPrefix(rel, "reviews/") || !strings.HasSuffix(rel, ".webp") {
		t.Fatalf("rel=%q (ожидается reviews/<uuid>.webp)", rel)
	}
	if mime != "image/webp" {
		t.Fatalf("mime=%q", mime)
	}

	// Вредный файл (скрипт) не проходит проверку сигнатуры даже с именем photo.png.
	if _, _, err := store.Save("reviews", textBytes); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("скрипт должен отклоняться: %v", err)
	}

	// Оба подкаталога изолированы: products и reviews не пересекаются.
	relProducts, _, err := store.Save("products", pngBytes)
	if err != nil {
		t.Fatalf("products Save: %v", err)
	}
	if rel == relProducts {
		t.Fatal("пути в разных подкаталогах не должны совпадать")
	}

	// Delete в подкаталоге reviews работает.
	if err := store.Delete(rel); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestStoreDelete(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)

	rel, _, err := store.Save("products", jpegBytes)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := store.Delete(rel); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
		t.Fatal("файл должен быть удалён")
	}
	if err := store.Delete(rel); err != nil {
		t.Fatalf("повторный Delete должен быть идемпотентным: %v", err)
	}
}

func TestStoreDeleteRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	store := New(dir)

	// файл в родительском каталоге root — вне зоны видимости store
	outside := filepath.Join(dir, "..", "evil.txt")
	if err := os.WriteFile(outside, []byte("x"), 0o644); err != nil {
		t.Fatalf("write outside: %v", err)
	}

	if err := store.Delete("../evil.txt"); err != nil {
		t.Fatalf("Delete с ../ не должен быть ошибкой (clean внутри root): %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("файл вне root не должен удаляться")
	}
}

func TestStoreDeleteKeepsWithinRoot(t *testing.T) {
	// isWithinRoot отклоняет пути за пределами каталога загрузок.
	root := t.TempDir()
	if !isWithinRoot(root, filepath.Join(root, "products", "a.jpg")) {
		t.Fatal("путь внутри root должен допускаться")
	}
	if isWithinRoot(root, filepath.Join(root, "..", "outside.txt")) {
		t.Fatal("путь вне root должен отклоняться")
	}
}

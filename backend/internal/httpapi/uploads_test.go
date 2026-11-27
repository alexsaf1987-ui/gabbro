package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUploadsHandler(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "products"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "products", "a.png"), []byte("png-bytes"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "script.sh"), []byte("#!/bin/sh"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	handler := uploadsHandler(dir)

	serve := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	t.Run("отдаёт изображение по /uploads/products/<file>", func(t *testing.T) {
		rec := serve("/uploads/products/a.png")
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d", rec.Code)
		}
		if rec.Body.String() != "png-bytes" {
			t.Fatalf("body=%q", rec.Body.String())
		}
	})

	t.Run("не отдаёт не-изображения", func(t *testing.T) {
		rec := serve("/uploads/script.sh")
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("не листает каталоги", func(t *testing.T) {
		rec := serve("/uploads/products/")
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("path traversal → 404", func(t *testing.T) {
		rec := serve("/uploads/../script.sh")
		assertAPIError(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("отсутствующий файл → 404", func(t *testing.T) {
		rec := serve("/uploads/products/missing.png")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d", rec.Code)
		}
	})
}

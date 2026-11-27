package httpapi

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// uploadsHandler отдаёт только изображения из UploadsDir: без листинга каталогов
// и без произвольных файлов (§32: исполняемые файлы не отдаются и не загружаются).
func uploadsHandler(dir string) http.Handler {
	files := http.StripPrefix("/uploads/", http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
			return
		}
		switch strings.ToLower(path.Ext(r.URL.Path)) {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
			return
		}
		// защита от path traversal: путь обязан резолвиться внутри UploadsDir
		if !insideDir(dir, r.URL.Path) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
			return
		}
		files.ServeHTTP(w, r)
	})
}

// insideDir проверяет, что URL-путь после снятия префикса /uploads/ не выходит за dir.
func insideDir(dir, urlPath string) bool {
	rel := strings.TrimPrefix(path.Clean("/"+strings.TrimPrefix(urlPath, "/uploads/")), "/")
	full := filepath.Join(dir, filepath.FromSlash(rel))
	dirAbs, errDir := filepath.Abs(dir)
	fullAbs, errFull := filepath.Abs(full)
	if errDir != nil || errFull != nil {
		return false
	}
	return fullAbs == dirAbs || strings.HasPrefix(fullAbs, dirAbs+string(os.PathSeparator))
}

package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// SPAHandler отдаёт статику frontend и index.html для клиентских маршрутов (D-002).
func SPAHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Не найдено", nil)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}

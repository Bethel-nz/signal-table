package httpapi

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"signal-table/internal/notifications"
)

func NewServer(addr string, store *notifications.Store, hub *notifications.Hub) *http.Server {
	h := &handlers{store: store, hub: hub}

	staticDir := "web/dist"
	if _, err := os.Stat(staticDir); err != nil {
		staticDir = "web"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/notifications", h.createNotification)
	mux.HandleFunc("GET /api/users/{userId}/notifications", h.listNotifications)
	mux.HandleFunc("PATCH /api/notifications/{notificationId}/read", h.markRead)
	mux.HandleFunc("GET /api/users/{userId}/events", h.sseStream)

	fs := http.FileServer(http.Dir(staticDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(staticDir, r.URL.Path)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})

	return &http.Server{
		Addr:    addr,
		Handler: logMiddleware(mux),
	}
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

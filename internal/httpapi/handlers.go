package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"signal-table/internal/notifications"
)

type handlers struct {
	store *notifications.Store
	hub   *notifications.Hub
}

type createRequest struct {
	UserID string `json:"userId"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func (h *handlers) createNotification(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.UserID == "" || req.Kind == "" || req.Title == "" || req.Body == "" {
		http.Error(w, `{"error":"userId, kind, title, body are required"}`, http.StatusBadRequest)
		return
	}

	n, err := h.store.CreateNotification(r.Context(), req.UserID, req.Kind, req.Title, req.Body)
	if err != nil {
		log.Printf("handler: create notification: %v", err)
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(n)
}

func (h *handlers) listNotifications(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		http.Error(w, `{"error":"userId required"}`, http.StatusBadRequest)
		return
	}

	items, err := h.store.ListByUser(r.Context(), userID)
	if err != nil {
		log.Printf("handler: list notifications: %v", err)
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []notifications.Notification{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (h *handlers) markRead(w http.ResponseWriter, r *http.Request) {
	notificationID := r.PathValue("notificationId")
	userID := r.URL.Query().Get("userId")
	if notificationID == "" || userID == "" {
		http.Error(w, `{"error":"notificationId and userId query param required"}`, http.StatusBadRequest)
		return
	}

	n, err := h.store.MarkRead(r.Context(), notificationID, userID)
	if err != nil {
		log.Printf("handler: mark read: %v", err)
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}

func (h *handlers) sseStream(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	if userID == "" {
		http.Error(w, `{"error":"userId required"}`, http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, `{"error":"streaming not supported"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	events, cancel := h.hub.Subscribe(userID)
	defer cancel()

	ctx := r.Context()

	items, err := h.store.ListByUser(ctx, userID)
	if err != nil {
		log.Printf("handler: sse snapshot: %v", err)
		http.Error(w, `{"error":"internal"}`, http.StatusInternalServerError)
		return
	}
	if items == nil {
		items = []notifications.Notification{}
	}

	writeSSE(w, "snapshot", items)
	flusher.Flush()

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			writeSSE(w, "", ": heartbeat\n\n")
			flusher.Flush()
		case event, ok := <-events:
			if !ok {
				return
			}
			n, err := h.store.GetByID(ctx, event.ID, userID)
			if err != nil {
				log.Printf("handler: sse load notification %s: %v", event.ID, err)
				continue
			}
			writeSSE(w, "notification", n)
			flusher.Flush()
		}
	}
}

func writeSSE(w http.ResponseWriter, event string, data interface{}) {
	var msg []byte
	switch v := data.(type) {
	case string:
		msg = []byte(v)
	default:
		var err error
		msg, err = json.Marshal(v)
		if err != nil {
			log.Printf("handler: sse marshal: %v", err)
			return
		}
	}
	if event != "" {
		w.Write([]byte("event: " + event + "\n"))
	}
	w.Write([]byte("data: " + string(msg) + "\n\n"))
}

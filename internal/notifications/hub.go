package notifications

import "sync"

const subscriberBufferSize = 1

type Hub struct {
	mu   sync.RWMutex
	subs map[string]map[chan NotificationEvent]struct{}
}

func NewHub() *Hub {
	return &Hub{
		subs: make(map[string]map[chan NotificationEvent]struct{}),
	}
}

func (h *Hub) Subscribe(userID string) (<-chan NotificationEvent, func()) {
	ch := make(chan NotificationEvent, subscriberBufferSize)

	h.mu.Lock()
	if h.subs[userID] == nil {
		h.subs[userID] = make(map[chan NotificationEvent]struct{})
	}
	h.subs[userID][ch] = struct{}{}
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if subs, ok := h.subs[userID]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(h.subs, userID)
			}
		}
		close(ch)
	}

	return ch, cancel
}

func (h *Hub) Publish(userID string, event NotificationEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.subs[userID] {
		select {
		case ch <- event:
		default:
		}
	}
}

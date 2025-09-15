package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	initialBackoff = 500 * time.Millisecond
	maxBackoff     = 10 * time.Second
	maxRetries     = 10
)

type Listener struct {
	dsn string
	hub *Hub
}

func NewListener(dsn string, hub *Hub) *Listener {
	return &Listener{dsn: dsn, hub: hub}
}

func (l *Listener) Run(ctx context.Context) {
	retries := 0
	for {
		if err := l.listen(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			retries++
			if retries > maxRetries {
				log.Fatalf("listener: exceeded max retries: %v", err)
			}
			backoff := time.Duration(math.Min(
				float64(initialBackoff)*math.Pow(2, float64(retries-1)),
				float64(maxBackoff),
			))
			log.Printf("listener: connection lost (%v), reconnecting in %v", err, backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
		} else {
			retries = 0
		}
	}
}

func (l *Listener) listen(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, l.dsn)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close(context.Background())

	if _, err := conn.Exec(ctx, "LISTEN notification_events"); err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	log.Println("listener: connected and listening on notification_events")

	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("wait: %w", err)
		}

		var event NotificationEvent
		if err := json.Unmarshal([]byte(notification.Payload), &event); err != nil {
			log.Printf("listener: malformed payload: %s", notification.Payload)
			continue
		}

		log.Printf("listener: received event for user %s (notification %s)", event.UserID, event.ID)
		l.hub.Publish(event.UserID, event)
	}
}

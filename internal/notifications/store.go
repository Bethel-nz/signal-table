package notifications

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateNotification(ctx context.Context, userID, kind, title, body string) (*Notification, error) {
	n := &Notification{}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO notifications (user_id, kind, title, body)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, kind, title, body, read_at, created_at`,
		userID, kind, title, body,
	).Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert notification: %w", err)
	}
	return n, nil
}

func (s *Store) ListByUser(ctx context.Context, userID string) ([]Notification, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, kind, title, body, read_at, created_at
		 FROM notifications
		 WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query notifications: %w", err)
	}
	defer rows.Close()

	var items []Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		items = append(items, n)
	}
	return items, rows.Err()
}

func (s *Store) GetByID(ctx context.Context, id, userID string) (*Notification, error) {
	n := &Notification{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, user_id, kind, title, body, read_at, created_at
		 FROM notifications
		 WHERE id = $1 AND user_id = $2`,
		id, userID,
	).Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get notification: %w", err)
	}
	return n, nil
}

func (s *Store) MarkRead(ctx context.Context, id, userID string) (*Notification, error) {
	n := &Notification{}
	err := s.pool.QueryRow(ctx,
		`UPDATE notifications
		 SET read_at = now()
		 WHERE id = $1 AND user_id = $2 AND read_at IS NULL
		 RETURNING id, user_id, kind, title, body, read_at, created_at`,
		id, userID,
	).Scan(&n.ID, &n.UserID, &n.Kind, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("mark read: %w", err)
	}
	return n, nil
}

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"signal-table/internal/database"
	"signal-table/internal/httpapi"
	"signal-table/internal/notifications"
)

func main() {
	dsn := envOr("DATABASE_URL", "postgres://signal:signal@localhost:5432/signal_table?sslmode=disable")
	addr := envOr("PORT", "8080")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := database.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	hub := notifications.NewHub()
	store := notifications.NewStore(pool)
	listener := notifications.NewListener(dsn, hub)
	go listener.Run(ctx)

	srv := httpapi.NewServer(":"+addr, store, hub)

	go func() {
		log.Printf("server listening on :%s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	srv.Shutdown(context.Background())
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

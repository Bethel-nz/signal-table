# Signal Table

A small, production-readable Go project demonstrating a reactive notification system using PostgreSQL `LISTEN/NOTIFY`.

## Architecture

```
Browser (SSE) ← Go HTTP ← Go Hub ← Go Listener ← PostgreSQL LISTEN
                                ↑
                        PostgreSQL INSERT (trigger → pg_notify)
```

### Event flow

1. `POST /api/notifications` inserts a row into the `notifications` table.
2. An `AFTER INSERT` trigger calls `pg_notify('notification_events', '{"id":"...","user_id":"..."}')`.
3. PostgreSQL delivers the signal only after the transaction commits.
4. A dedicated Go connection receives it via `LISTEN notification_events`.
5. An in-process Go hub fans the signal out to all SSE subscribers for that user.
6. Each SSE handler loads the authoritative row from PostgreSQL before sending it.
7. A disconnected client catches up by reading stored rows on reconnect.

## Design decisions

### The database row is the source of truth

`NOTIFY` is an ephemeral invalidation signal. It carries an ID, not a copy of the row. The table is durable; the signal is transient.

### LISTEN needs a dedicated connection

`LISTEN` is session-scoped. The ordinary `pgxpool` rotates sessions, so a listener must own one `pgx.Conn` for its entire lifetime. This connection is never returned to the query pool.

### Payload contains IDs instead of full rows

PostgreSQL limits `NOTIFY` payloads to ~8000 bytes. Sending only `{id, user_id}` keeps the payload small and avoids serializing the full record twice. The SSE handler reads the authoritative row from the database.

### Subscribe before snapshot

The SSE handler subscribes to the hub *before* querying the current rows. This prevents a gap where a notification commits between the snapshot query and the subscription start.

### Slow subscribers lose signals, not notifications

Each subscriber has a small buffered channel (size 1). If a browser is too slow, the signal is dropped. The notification still exists in PostgreSQL, and the client catches up on reconnect. The PostgreSQL listener is never blocked by a slow browser.

### Appropriate scope

This pattern is suitable for lightweight in-app notifications where the durable state already lives in PostgreSQL. For guaranteed background work like email delivery, you would eventually need Redis Streams or a transactional outbox to handle retries, acknowledgment, and dead-lettering.

### Neon-specific notes

- Use the **direct** (non-pooler) connection string for `LISTEN`. Poolers cycle sessions and will break the subscription.
- Neon's scale-to-zero terminates idle compute, which closes the listener connection. The code reconnects with exponential backoff, but expect a brief gap after cold starts.

## Running locally

### Start PostgreSQL

```bash
docker compose up -d
```

### Run migrations

```bash
psql postgres://signal:signal@localhost:5432/signal_table -f migrations/001_notifications.sql
```

### Install and build the frontend

```bash
cd web && npm install && npm run build && cd ..
```

### Start the Go application

```bash
cp .env.example .env
go run ./cmd/server
```

The server starts on `http://localhost:8080`.

### Open the demo

Open `http://localhost:8080` in your browser. Enter a user UUID (or generate one), connect, and create notifications.

### Create a notification with curl

```bash
curl -X POST http://localhost:8080/api/notifications \
  -H 'Content-Type: application/json' \
  -d '{
    "userId": "YOUR-UUID-HERE",
    "kind": "message",
    "title": "Hello",
    "body": "This is a test notification"
  }'
```

### Demonstrating offline catch-up

1. Open two browser tabs for the same user ID.
2. Connect both.
3. Create a notification — both tabs update.
4. Disconnect one tab.
5. Create another notification — the connected tab updates.
6. Reconnect the disconnected tab — it receives the stored notification from PostgreSQL.

## File structure

```
cmd/server/main.go                  Entry point
internal/database/postgres.go       Connection pool
internal/notifications/model.go     Data types
internal/notifications/store.go     Database queries
internal/notifications/hub.go       In-process subscriber hub
internal/notifications/listener.go  PostgreSQL LISTEN loop
internal/httpapi/server.go          HTTP server setup
internal/httpapi/handlers.go        API + SSE handlers
migrations/001_notifications.sql    Schema + trigger
web/                                Vite + React frontend
docker-compose.yml                  Local PostgreSQL
```

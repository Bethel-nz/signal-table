CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL,
    kind       text NOT NULL,
    title      text NOT NULL,
    body       text NOT NULL,
    read_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user_id ON notifications (user_id, created_at DESC);

CREATE OR REPLACE FUNCTION signal_notification_insert()
RETURNS trigger AS $$
BEGIN
    PERFORM pg_notify(
        'notification_events',
        json_build_object(
            'id', NEW.id,
            'user_id', NEW.user_id
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notification_inserted
    AFTER INSERT ON notifications
    FOR EACH ROW EXECUTE FUNCTION signal_notification_insert();

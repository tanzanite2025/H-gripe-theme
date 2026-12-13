ALTER TABLE tickets
    ADD COLUMN IF NOT EXISTS customer_last_read_message_id BIGINT NOT NULL DEFAULT 0;

DO $customer_read_cursor_backfill$
DECLARE
    legacy_read_marker_clause TEXT := '';
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'ticket_messages'
          AND column_name = 'is_read'
    ) THEN
        legacy_read_marker_clause := 'agent_messages.is_read = TRUE OR ';
    END IF;

    EXECUTE format($customer_read_cursor_update$
        UPDATE tickets AS customer_service_conversations
        SET customer_last_read_message_id = COALESCE((
            SELECT MAX(agent_messages.id)
            FROM ticket_messages AS agent_messages
            WHERE agent_messages.ticket_id = customer_service_conversations.id
              AND agent_messages.is_staff = TRUE
              AND agent_messages.is_internal = FALSE
              AND (%s agent_messages.id <= COALESCE((
                  SELECT MAX(customer_messages.id)
                  FROM ticket_messages AS customer_messages
                  WHERE customer_messages.ticket_id = customer_service_conversations.id
                    AND customer_messages.is_staff = FALSE
              ), 0))
        ), 0)
        WHERE customer_service_conversations.category = 'customer_service'
    $customer_read_cursor_update$, legacy_read_marker_clause);
END
$customer_read_cursor_backfill$;

CREATE INDEX IF NOT EXISTS idx_ticket_messages_customer_unread_cursor
    ON ticket_messages(ticket_id, id)
    WHERE is_staff = TRUE AND is_internal = FALSE;

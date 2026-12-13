DROP INDEX IF EXISTS idx_ticket_messages_customer_unread_cursor;

ALTER TABLE tickets
    DROP COLUMN IF EXISTS customer_last_read_message_id;

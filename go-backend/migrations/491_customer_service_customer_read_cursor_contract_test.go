package migrations_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCustomerServiceCustomerReadCursorMigrationContract(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve migration test location")
	}
	readMigration := func(name string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(filepath.Dir(sourceFile), name))
		if err != nil {
			t.Fatalf("read migration %s: %v", name, err)
		}
		return string(content)
	}

	upSQL := readMigration("491_customer_service_customer_read_cursor.up.sql")
	for _, fragment := range []string{
		"ADD COLUMN IF NOT EXISTS customer_last_read_message_id BIGINT NOT NULL DEFAULT 0",
		"information_schema.columns",
		"legacy_read_marker_clause := 'agent_messages.is_read = TRUE OR '",
		"agent_messages.id <= COALESCE((",
		"UPDATE tickets AS customer_service_conversations",
		"idx_ticket_messages_customer_unread_cursor",
		"WHERE is_staff = TRUE AND is_internal = FALSE",
	} {
		if !strings.Contains(upSQL, fragment) {
			t.Fatalf("customer-service customer read migration is missing contract fragment %q", fragment)
		}
	}

	downSQL := readMigration("491_customer_service_customer_read_cursor.down.sql")
	for _, fragment := range []string{
		"DROP INDEX IF EXISTS idx_ticket_messages_customer_unread_cursor",
		"DROP COLUMN IF EXISTS customer_last_read_message_id",
	} {
		if !strings.Contains(downSQL, fragment) {
			t.Fatalf("customer-service customer read down migration is missing contract fragment %q", fragment)
		}
	}
}

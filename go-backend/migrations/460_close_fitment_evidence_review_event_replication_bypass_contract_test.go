package migrations_test

import (
	"strings"
	"testing"
)

func TestFitmentEvidenceReviewEventReplicationBypassMigrationIsFailClosed(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "460_close_fitment_evidence_review_event_replication_bypass.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "460_close_fitment_evidence_review_event_replication_bypass.down.sql"))
	if strings.Contains(upSQL, "session_replication_role") {
		t.Fatal("migration 460 must not preserve a replication-role bypass")
	}
	if !strings.Contains(upSQL, "fitment evidence review events are append-only") {
		t.Fatal("migration 460 must keep review events append-only")
	}
	if !strings.Contains(downSQL, "cannot be rolled back independently") {
		t.Fatal("migration 460 must refuse an independent rollback")
	}
}

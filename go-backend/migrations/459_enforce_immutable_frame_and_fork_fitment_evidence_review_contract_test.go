package migrations_test

import (
	"strings"
	"testing"
)

func TestImmutableFrameAndForkFitmentEvidenceReviewMigrationReplacesAuditGuards(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "459_enforce_immutable_frame_and_fork_fitment_evidence_review.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "459_enforce_immutable_frame_and_fork_fitment_evidence_review.down.sql"))
	for _, required := range []string{
		"create or replace function public.enforce_current_frame_fitment_evidence",
		"frame source facts are immutable",
		"frame evidence status changes require a matching review event",
		"create or replace function public.enforce_current_fork_fitment_evidence",
		"fork source facts are immutable",
		"fork evidence status changes require a matching review event",
		"create or replace function public.prevent_fitment_evidence_review_event_mutation",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("migration 459 is missing required audit guard %q", required)
		}
	}
	if !strings.Contains(strings.ToLower(downSQL), "cannot be rolled back independently") {
		t.Error("migration 459 must refuse an independent rollback")
	}
}

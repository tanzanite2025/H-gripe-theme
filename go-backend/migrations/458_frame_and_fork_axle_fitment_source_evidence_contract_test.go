package migrations_test

import (
	"strings"
	"testing"
)

func TestFrameAndForkFitmentEvidenceMigrationStoresTypedReviewableSourceHistory(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "458_frame_and_fork_axle_fitment_source_evidence_and_review.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "458_frame_and_fork_axle_fitment_source_evidence_and_review.down.sql"))
	for _, required := range []string{
		"add column id bigserial",
		"add column is_active boolean not null default true",
		"fitment_frame_axle_interface_standard_evidence",
		"fitment_fork_axle_interface_standard_evidence",
		"fitment_frame_axle_interface_standard_evidence_review_events",
		"fitment_fork_axle_interface_standard_evidence_review_events",
		"applicability_snapshot jsonb not null",
		"verified_by_user_id bigint references users(id)",
		"create trigger fitment_frame_entry_verified_evidence_guard",
		"create trigger fitment_fork_entry_verified_evidence_guard",
		"create trigger fitment_frame_evidence_review_event_append_only",
		"create trigger fitment_fork_evidence_review_event_append_only",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("up migration is missing required contract %q", required)
		}
	}
	for _, required := range []string{
		"cannot remove fitment source evidence after evidence or retired relationships have been recorded",
		"drop table fitment_frame_axle_interface_standard_evidence_review_events",
		"drop table fitment_fork_axle_interface_standard_evidence_review_events",
		"primary key (frame_entry_id, standard_id)",
		"primary key (fork_entry_id, standard_id)",
	} {
		if !strings.Contains(downSQL, required) {
			t.Errorf("down migration is missing required contract %q", required)
		}
	}
}

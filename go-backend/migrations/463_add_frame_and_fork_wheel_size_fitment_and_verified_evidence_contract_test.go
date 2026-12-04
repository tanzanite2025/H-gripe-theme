package migrations_test

import (
	"strings"
	"testing"
)

func TestAddFrameAndForkWheelSizeKeepsUnknownValuesUnassertedAndExtendsEvidenceScope(t *testing.T) {
	up := readMigrationFile(t, "463_add_frame_and_fork_wheel_size_fitment_and_verified_evidence.up.sql")
	down := readMigrationFile(t, "463_add_frame_and_fork_wheel_size_fitment_and_verified_evidence.down.sql")

	for _, required := range []string{
		"ALTER TABLE fitment_frame_entries",
		"ALTER TABLE fitment_fork_entries",
		"ADD COLUMN wheel_size VARCHAR(32) NOT NULL DEFAULT ''",
		"fitment_claim_snapshot_with_optional_wheel_size",
		"fitment_frame_entry_verified_evidence_guard",
		"fitment_fork_entry_verified_evidence_guard",
		"fitment_frame_wheel_size_review_field_guard",
		"fitment_fork_wheel_size_review_field_guard",
		"event.reviewed_fields @> '[\"wheel_size\"]'::jsonb",
	} {
		if !strings.Contains(up, required) {
			t.Errorf("up migration is missing contract %q", required)
		}
	}
	for _, forbidden := range []string{
		"UPDATE fitment_frame_entries SET wheel_size",
		"UPDATE fitment_fork_entries SET wheel_size",
		"UPDATE products",
		"UPDATE product_variants",
		"product_category_id",
	} {
		if strings.Contains(up, forbidden) {
			t.Errorf("up migration must not invent fitment or product facts: found %q", forbidden)
		}
	}
	for _, required := range []string{
		"cannot remove wheel-size fitment after wheel-size facts or evidence have been recorded",
		"CREATE TRIGGER fitment_frame_entry_verified_evidence_guard",
		"CREATE TRIGGER fitment_fork_entry_verified_evidence_guard",
		"DROP COLUMN wheel_size",
	} {
		if !strings.Contains(down, required) {
			t.Errorf("down migration is missing rollback contract %q", required)
		}
	}
}

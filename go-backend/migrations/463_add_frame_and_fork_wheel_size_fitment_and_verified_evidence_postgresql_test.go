package migrations_test

import (
	"strings"
	"testing"
)

func TestWheelSizeFitmentMigrationPreservesLegacySnapshotsAndRequiresReviewedWheelSize(t *testing.T) {
	tx := prepareFrameAndForkFitmentEvidenceMigrationTransaction(t)
	for _, filename := range []string{
		"459_enforce_immutable_frame_and_fork_fitment_evidence_review.up.sql",
		"460_close_fitment_evidence_review_event_replication_bypass.up.sql",
	} {
		if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, filename)); err != nil {
			t.Fatalf("apply %s: %v", filename, err)
		}
	}
	insertActiveFrameAndForkEvidenceMigrationStandards(t, tx)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_frame_entries(id,brand_name,model_name,year_mode,year_from,year_to,market_code)
VALUES (1,'Example','Road X','range',2024,2025,'EU');
INSERT INTO fitment_fork_entries(id,brand_name,model_name,year_mode,year_from,year_to,market_code)
VALUES (1,'Example','Road X','range',2024,2025,'EU');
INSERT INTO fitment_frame_axle_interface_standards(frame_entry_id,standard_id)
SELECT 1,id FROM bicycle_axle_interface_standards WHERE standard_code='rear_ta_12x142';
INSERT INTO fitment_fork_axle_interface_standards(fork_entry_id,standard_id)
SELECT 1,id FROM bicycle_axle_interface_standards WHERE standard_code='front_ta_12x100';
INSERT INTO fitment_frame_axle_interface_standard_evidence(
    relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,applicability_snapshot,submitted_by_user_id
)
SELECT relation.id,'manufacturer_document','Example','Road X technical manual','https://example.test/road-x.pdf',
       '2024-2025 EU frame range',
       jsonb_build_object('brand_name','Example','model_name','Road X','series_name','','generation_name','','year_mode','range','year_from',2024,'year_to',2025,'market_code','EU','standard_code','rear_ta_12x142'),1
FROM fitment_frame_axle_interface_standards relation;
INSERT INTO fitment_fork_axle_interface_standard_evidence(
    relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,applicability_snapshot,submitted_by_user_id
)
SELECT relation.id,'manufacturer_document','Example','Road X fork technical manual','https://example.test/road-x-fork.pdf',
       '2024-2025 EU fork range',
       jsonb_build_object('brand_name','Example','model_name','Road X','series_name','','generation_name','','year_mode','range','year_from',2024,'year_to',2025,'market_code','EU','standard_code','front_ta_12x100'),1
FROM fitment_fork_axle_interface_standards relation;
INSERT INTO fitment_frame_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified legacy frame evidence.'
FROM fitment_frame_axle_interface_standard_evidence;
INSERT INTO fitment_fork_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified legacy fork evidence.'
FROM fitment_fork_axle_interface_standard_evidence;
UPDATE fitment_frame_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1;
UPDATE fitment_fork_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1;
UPDATE fitment_frame_entries SET is_enabled=TRUE WHERE id=1;
UPDATE fitment_fork_entries SET is_enabled=TRUE WHERE id=1;
`); err != nil {
		t.Fatalf("prepare live fitment with legacy evidence snapshots: %v", err)
	}

	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "463_add_frame_and_fork_wheel_size_fitment_and_verified_evidence.up.sql")); err != nil {
		t.Fatalf("apply wheel-size fitment migration: %v", err)
	}
	for _, statement := range []string{
		`UPDATE fitment_frame_entries SET is_enabled=TRUE WHERE id=1`,
		`UPDATE fitment_fork_entries SET is_enabled=TRUE WHERE id=1`,
		`UPDATE fitment_frame_entries SET wheel_size='700C' WHERE id=1`,
		`UPDATE fitment_fork_entries SET wheel_size='700C' WHERE id=1`,
	} {
		if strings.Contains(statement, "wheel_size") {
			expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, statement)
			continue
		}
		if _, err := tx.ExecContext(t.Context(), statement); err != nil {
			t.Fatalf("legacy empty wheel-size snapshot should remain current for %q: %v", statement, err)
		}
	}
	if _, err := tx.ExecContext(t.Context(), `
UPDATE fitment_frame_entries SET is_enabled=FALSE WHERE id=1;
UPDATE fitment_fork_entries SET is_enabled=FALSE WHERE id=1;
UPDATE fitment_frame_entries SET wheel_size='700C' WHERE id=1;
UPDATE fitment_fork_entries SET wheel_size='700C' WHERE id=1;
`); err != nil {
		t.Fatalf("record sourced wheel size on disabled entries: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_frame_axle_interface_standard_evidence(
    relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,applicability_snapshot,submitted_by_user_id
)
SELECT relation.id,'manufacturer_document','Example','Road X wheel specification','https://example.test/road-x.pdf',
       'The manufacturer lists a 700C wheel size for the 2024-2025 frame.',
       public.fitment_claim_snapshot_with_optional_wheel_size(
           jsonb_build_object('brand_name','Example','model_name','Road X','series_name','','generation_name','','year_mode','range','year_from',2024,'year_to',2025,'market_code','EU','standard_code','rear_ta_12x142'),
           '700C'),1
FROM fitment_frame_axle_interface_standards relation;
INSERT INTO fitment_fork_axle_interface_standard_evidence(
    relation_id,source_type,publisher_name,document_title,source_url,applicability_scope,applicability_snapshot,submitted_by_user_id
)
SELECT relation.id,'manufacturer_document','Example','Road X fork wheel specification','https://example.test/road-x.pdf',
       'The manufacturer lists a 700C wheel size for the 2024-2025 fork.',
       public.fitment_claim_snapshot_with_optional_wheel_size(
           jsonb_build_object('brand_name','Example','model_name','Road X','series_name','','generation_name','','year_mode','range','year_from',2024,'year_to',2025,'market_code','EU','standard_code','front_ta_12x100'),
           '700C'),1
FROM fitment_fork_axle_interface_standards relation;
`); err != nil {
		t.Fatalf("submit new wheel-size evidence: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `
INSERT INTO fitment_frame_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Missing wheel-size review.'
FROM fitment_frame_axle_interface_standard_evidence WHERE applicability_snapshot ? 'wheel_size'
`)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_frame_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard","wheel_size"]','Verified manufacturer wheel-size fact.'
FROM fitment_frame_axle_interface_standard_evidence WHERE applicability_snapshot ? 'wheel_size';
INSERT INTO fitment_fork_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard","wheel_size"]','Verified manufacturer wheel-size fact.'
FROM fitment_fork_axle_interface_standard_evidence WHERE applicability_snapshot ? 'wheel_size';
UPDATE fitment_frame_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1 WHERE applicability_snapshot ? 'wheel_size';
UPDATE fitment_fork_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1 WHERE applicability_snapshot ? 'wheel_size';
UPDATE fitment_frame_entries SET is_enabled=TRUE WHERE id=1;
UPDATE fitment_fork_entries SET is_enabled=TRUE WHERE id=1;
`); err != nil {
		t.Fatalf("verify wheel-size claims and re-enable fitments: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, readMigrationFile(t, "463_add_frame_and_fork_wheel_size_fitment_and_verified_evidence.down.sql"))
}

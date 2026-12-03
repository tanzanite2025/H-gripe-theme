package migrations_test

import (
	"database/sql"
	"testing"
)

func prepareFrameAndForkFitmentEvidenceMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	for _, filename := range []string{
		"453_create_bicycle_axle_interface_standard_catalog.up.sql",
		"455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql",
	} {
		if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, filename)); err != nil {
			t.Fatalf("apply %s: %v", filename, err)
		}
	}
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE fitment_frame_entries
    ADD COLUMN brand_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN model_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN series_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN generation_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN year_mode VARCHAR(16) NOT NULL DEFAULT 'unknown',
    ADD COLUMN year_from INTEGER,
    ADD COLUMN year_to INTEGER,
    ADD COLUMN market_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE fitment_fork_entries
    ADD COLUMN brand_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN model_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN series_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN generation_name VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN year_mode VARCHAR(16) NOT NULL DEFAULT 'unknown',
    ADD COLUMN year_from INTEGER,
    ADD COLUMN year_to INTEGER,
    ADD COLUMN market_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN deleted_at TIMESTAMPTZ;
`); err != nil {
		t.Fatalf("prepare fitment entry columns: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "458_frame_and_fork_axle_fitment_source_evidence_and_review.up.sql")); err != nil {
		t.Fatalf("apply fitment evidence migration: %v", err)
	}
	return tx
}

func insertActiveFrameAndForkEvidenceMigrationStandards(t *testing.T, tx *sql.Tx) {
	t.Helper()
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO bicycle_axle_interface_standards(standard_code,display_name,position,axle_type,hub_over_locknut_dimension_mm,dropout_interface_diameter_mm)
VALUES ('rear_ta_12x142','Rear 12 x 142 mm','rear','thru_axle',142,12),('front_ta_12x100','Front 12 x 100 mm','front','thru_axle',100,12);
INSERT INTO bicycle_axle_interface_standard_sources(standard_id,source_type,publisher_name,document_title,source_url,reviewed_fields,review_status,verified_at,verified_by_user_id)
SELECT id,'formal_standard','Test standards body','Axle interface dimensions','https://example.test/standard.pdf',
       '["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]','verified',NOW(),1
FROM bicycle_axle_interface_standards;
UPDATE bicycle_axle_interface_standards SET lifecycle_status='active';
`); err != nil {
		t.Fatalf("insert reviewed axle standards: %v", err)
	}
}

func TestFrameAndForkFitmentEvidenceMigrationRequiresCurrentReviewedEvidenceToEnable(t *testing.T) {
	tx := prepareFrameAndForkFitmentEvidenceMigrationTransaction(t)
	insertActiveFrameAndForkEvidenceMigrationStandards(t, tx)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_frame_entries(id,brand_name,model_name,year_mode,year_from,year_to,market_code)
VALUES (1,'Example','Road X','range',2024,2025,'EU');
INSERT INTO fitment_fork_entries(id,brand_name,model_name,year_mode,year_from,year_to,market_code)
VALUES (1,'Example','Road Fork','range',2024,2025,'EU');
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
SELECT relation.id,'manufacturer_document','Example','Road fork technical manual','https://example.test/road-fork.pdf',
       '2024-2025 EU fork range',
       jsonb_build_object('brand_name','Example','model_name','Road Fork','series_name','','generation_name','','year_mode','range','year_from',2024,'year_to',2025,'market_code','EU','standard_code','front_ta_12x100'),1
FROM fitment_fork_axle_interface_standards relation;
INSERT INTO fitment_frame_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified against the manufacturer manual.'
FROM fitment_frame_axle_interface_standard_evidence;
INSERT INTO fitment_fork_axle_interface_standard_evidence_review_events(evidence_id,previous_status,new_status,reviewer_user_id,reviewed_fields,review_notes)
SELECT id,'submitted','verified',1,'["brand_model_identity","model_year_scope","market_scope","axle_interface_standard"]','Verified against the manufacturer manual.'
FROM fitment_fork_axle_interface_standard_evidence;
`); err != nil {
		t.Fatalf("insert typed frame and fork evidence: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_frame_entries SET is_enabled=TRUE WHERE id=1`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_fork_entries SET is_enabled=TRUE WHERE id=1`)
	if _, err := tx.ExecContext(t.Context(), `
UPDATE fitment_frame_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1;
UPDATE fitment_fork_axle_interface_standard_evidence SET review_status='verified',verified_at=NOW(),verified_by_user_id=1;
UPDATE fitment_frame_entries SET is_enabled=TRUE WHERE id=1;
UPDATE fitment_fork_entries SET is_enabled=TRUE WHERE id=1;
`); err != nil {
		t.Fatalf("verify current model claims and enable entries: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_frame_entries SET year_to=2026 WHERE id=1`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_fork_entries SET market_code='US' WHERE id=1`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_frame_axle_interface_standard_evidence SET publisher_name='Changed source'`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_fork_axle_interface_standard_evidence SET review_status='withdrawn',verified_at=NULL,verified_by_user_id=NULL`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_frame_axle_interface_standard_evidence_review_events SET review_notes='rewritten history'`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_frame_axle_interface_standards SET is_active=FALSE WHERE frame_entry_id=1`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE fitment_fork_axle_interface_standards SET is_active=FALSE WHERE fork_entry_id=1`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, readMigrationFile(t, "458_frame_and_fork_axle_fitment_source_evidence_and_review.down.sql"))
}

func TestFrameAndForkFitmentEvidenceMigrationCanRollBackBeforeSourcesAreRecorded(t *testing.T) {
	tx := prepareFrameAndForkFitmentEvidenceMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "458_frame_and_fork_axle_fitment_source_evidence_and_review.down.sql")); err != nil {
		t.Fatalf("roll back empty evidence migration: %v", err)
	}
	for _, table := range []string{"fitment_frame_axle_interface_standards", "fitment_fork_axle_interface_standards"} {
		var stableRelationIDExists bool
		if err := tx.QueryRowContext(t.Context(), `SELECT EXISTS (
SELECT 1 FROM pg_attribute WHERE attrelid=$1::regclass AND attname='id' AND NOT attisdropped
)`, table).Scan(&stableRelationIDExists); err != nil {
			t.Fatalf("inspect restored relationship table %s: %v", table, err)
		}
		if stableRelationIDExists {
			t.Fatalf("down migration retained surrogate relationship ID on %s", table)
		}
	}
}

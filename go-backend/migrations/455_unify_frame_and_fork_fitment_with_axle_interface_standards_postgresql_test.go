package migrations_test

import (
	"testing"
)

func TestUnifyFrameAndForkFitmentMigrationRenamesDimensionAndEnforcesPosition(t *testing.T) {
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql")); err != nil {
		t.Fatalf("apply standard catalog migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO bicycle_axle_interface_standards(
    standard_code, display_name, position, axle_type, axle_spacing_mm,
    dropout_interface_diameter_mm
)
VALUES ('rear_ta_12x142', 'Rear 12 x 142 mm', 'rear', 'thru_axle', 142, 12)
RETURNING id`); err != nil {
		t.Fatalf("insert axle standard: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO bicycle_axle_interface_standard_sources(
    standard_id, source_type, publisher_name, document_title, source_url,
    reviewed_fields, review_status
)
SELECT id, 'manufacturer_document', 'Example Manufacturer', 'Rear hub dimensions',
       'https://example.invalid/rear-hub.pdf',
       '["position", "axle_type", "axle_spacing_mm", "dropout_interface_diameter_mm"]',
       'submitted'
FROM bicycle_axle_interface_standards
WHERE standard_code = 'rear_ta_12x142'`); err != nil {
		t.Fatalf("insert verified source evidence: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql")); err != nil {
		t.Fatalf("apply fitment relationship migration: %v", err)
	}
	var reviewedFields string
	if err := tx.QueryRowContext(t.Context(), `
SELECT reviewed_fields::text
FROM bicycle_axle_interface_standard_sources`).Scan(&reviewedFields); err != nil {
		t.Fatalf("read renamed review field: %v", err)
	}
	if reviewedFields != `["position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"]` {
		t.Fatalf("source review fields were not migrated: %s", reviewedFields)
	}
	if _, err := tx.ExecContext(t.Context(), `
UPDATE bicycle_axle_interface_standard_sources
SET review_status = 'verified', verified_at = NOW(), verified_by_user_id = 1;
UPDATE bicycle_axle_interface_standards
SET lifecycle_status = 'active'
WHERE standard_code = 'rear_ta_12x142'`); err != nil {
		t.Fatalf("verify source and activate axle standard after field migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "INSERT INTO fitment_frame_entries(id) VALUES (1)"); err != nil {
		t.Fatalf("insert frame entry fixture: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_frame_axle_interface_standards(frame_entry_id, standard_id)
SELECT 1, id FROM bicycle_axle_interface_standards WHERE standard_code = 'rear_ta_12x142'`); err != nil {
		t.Fatalf("link rear axle standard to frame: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "INSERT INTO fitment_fork_entries(id) VALUES (1)"); err != nil {
		t.Fatalf("insert fork entry fixture: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(
		t,
		tx,
		`INSERT INTO fitment_fork_axle_interface_standards(fork_entry_id, standard_id)
SELECT 1, id FROM bicycle_axle_interface_standards WHERE standard_code = 'rear_ta_12x142'`,
	)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.down.sql")); err == nil {
		t.Fatal("down migration must reject removal of referenced axle standards")
	}
}

func TestUnifyFrameAndForkFitmentMigrationStopsWhenLegacyRowsExist(t *testing.T) {
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql")); err != nil {
		t.Fatalf("apply standard catalog migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_hub_specifications(id, spec_code, display_name, position, axle_type, axle_spacing_mm)
VALUES (10, 'FRONT-QR', 'Front QR', 'front', 'quick_release', 100)`); err != nil {
		t.Fatalf("insert legacy hub specification fixture: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT legacy_data_migration_guard"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql")); err == nil {
		t.Fatal("migration must stop when old fitment specifications need review")
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT legacy_data_migration_guard"); err != nil {
		t.Fatalf("restore migration transaction after expected rejection: %v", err)
	}
	var legacyRows int64
	if err := tx.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM fitment_hub_specifications").Scan(&legacyRows); err != nil {
		t.Fatal(err)
	}
	if legacyRows != 1 {
		t.Fatalf("legacy row was not preserved after migration rejection: count=%d", legacyRows)
	}
}

func TestUnifyFrameAndForkFitmentMigrationCanRollBackWhenNewRelationshipsAreEmpty(t *testing.T) {
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql")); err != nil {
		t.Fatalf("apply standard catalog migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql")); err != nil {
		t.Fatalf("apply fitment relationship migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "455_unify_frame_and_fork_fitment_with_axle_interface_standards.down.sql")); err != nil {
		t.Fatalf("roll back empty fitment relationship migration: %v", err)
	}
	for _, column := range []string{"wr_mm", "wl_mm", "pcdr_mm", "pcdl_mm"} {
		var exists bool
		if err := tx.QueryRowContext(t.Context(), `
SELECT EXISTS (
    SELECT 1 FROM pg_attribute
    WHERE attrelid = 'pg_temp.fitment_hub_specifications'::regclass
      AND attname = $1
      AND NOT attisdropped
)`, column).Scan(&exists); err != nil {
			t.Fatalf("inspect restored legacy geometry column %s: %v", column, err)
		}
		if !exists {
			t.Fatalf("down migration did not restore legacy geometry column %s", column)
		}
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO fitment_hub_specifications(id, spec_code, display_name, position, axle_type, axle_spacing_mm, wr_mm, wl_mm, pcdr_mm, pcdl_mm)
	VALUES (10, 'FRONT-QR', 'Front QR', 'front', 'quick_release', 100, 30, 35, 45, 45)`); err != nil {
		t.Fatalf("legacy fitment tables were not restored: %v", err)
	}
}

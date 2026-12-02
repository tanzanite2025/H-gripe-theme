package migrations_test

import (
	"context"
	"database/sql"
	"testing"
)

func TestBicycleAxleInterfaceStandardCatalogRequiresVerifiedSourceAndProtectsItsRollback(t *testing.T) {
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	upSQL := readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql")
	downSQL := readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.down.sql")
	if _, err := tx.ExecContext(t.Context(), upSQL); err != nil {
		t.Fatalf("apply axle interface standard catalog migration: %v", err)
	}

	var standardID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO bicycle_axle_interface_standards(
    standard_code, display_name, position, axle_type, axle_spacing_mm,
    dropout_interface_diameter_mm
)
VALUES ('front_ta_15x100', 'Front 15 x 100 mm thru axle', 'front', 'thru_axle', 100, 15)
RETURNING id`).Scan(&standardID); err != nil {
		t.Fatalf("insert draft standard without guessed diameter: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(
		t,
		tx,
		"UPDATE bicycle_axle_interface_standards SET lifecycle_status = 'active' WHERE id = "+formatDedicatedHubMigrationTestInteger(standardID),
	)

	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO bicycle_axle_interface_standard_sources(
    standard_id, source_type, publisher_name, document_title, source_url,
    reviewed_fields, review_status, verified_at, verified_by_user_id
)
VALUES (
    $1, 'manufacturer_document', 'Example Manufacturer', 'Hub axle specification',
    'https://example.invalid/hub-specification.pdf',
    '["position", "axle_type", "axle_spacing_mm", "dropout_interface_diameter_mm"]',
    'verified', NOW(), 1
)`, standardID); err != nil {
		t.Fatalf("insert complete source evidence: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
UPDATE bicycle_axle_interface_standards
SET lifecycle_status = 'active'
WHERE id = $1`, standardID); err != nil {
		t.Fatalf("activate reviewed standard: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "SET CONSTRAINTS bicycle_axle_interface_standard_activation_guard IMMEDIATE"); err != nil {
		t.Fatalf("validate reviewed activation: %v", err)
	}

	expectBicycleAxleInterfaceStandardMigrationStatementRejection(
		t,
		tx,
		"UPDATE bicycle_axle_interface_standards SET axle_spacing_mm = 110 WHERE id = "+formatDedicatedHubMigrationTestInteger(standardID),
	)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(
		t,
		tx,
		"DELETE FROM bicycle_axle_interface_standard_sources WHERE standard_id = "+formatDedicatedHubMigrationTestInteger(standardID),
	)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, downSQL)
}

func TestBicycleAxleInterfaceStandardCatalogMigrationCanBeRolledBackWhenEmpty(t *testing.T) {
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	upSQL := readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.up.sql")
	downSQL := readMigrationFile(t, "453_create_bicycle_axle_interface_standard_catalog.down.sql")
	if _, err := tx.ExecContext(t.Context(), upSQL); err != nil {
		t.Fatalf("apply axle interface standard catalog migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), downSQL); err != nil {
		t.Fatalf("roll back empty axle interface standard catalog: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upSQL); err != nil {
		t.Fatalf("reapply axle interface standard catalog migration: %v", err)
	}
}

func createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	transaction := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	_, err := transaction.ExecContext(t.Context(), `
CREATE TEMP TABLE users (id BIGINT PRIMARY KEY) ON COMMIT DROP;
CREATE TEMP TABLE fitment_hub_specifications (
    id BIGINT PRIMARY KEY,
    spec_code VARCHAR(80) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    position VARCHAR(16) NOT NULL,
    axle_type VARCHAR(32) NOT NULL,
    axle_spacing_mm INTEGER NOT NULL,
    notes TEXT,
    is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
) ON COMMIT DROP;
CREATE TEMP TABLE fitment_frame_entries (id BIGINT PRIMARY KEY) ON COMMIT DROP;
CREATE TEMP TABLE fitment_fork_entries (id BIGINT PRIMARY KEY) ON COMMIT DROP;
CREATE TEMP TABLE fitment_frame_hub_specifications (
    frame_entry_id BIGINT NOT NULL,
    hub_specification_id BIGINT NOT NULL REFERENCES fitment_hub_specifications(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(frame_entry_id, hub_specification_id)
) ON COMMIT DROP;
CREATE TEMP TABLE fitment_fork_hub_specifications (
    fork_entry_id BIGINT NOT NULL,
    hub_specification_id BIGINT NOT NULL REFERENCES fitment_hub_specifications(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(fork_entry_id, hub_specification_id)
) ON COMMIT DROP;
CREATE TEMP TABLE spoke_hub_models (id BIGINT PRIMARY KEY, fitment_hub_specification_id BIGINT) ON COMMIT DROP;
INSERT INTO users(id) VALUES (1);
SET LOCAL search_path TO pg_temp, public;
`)
	if err != nil {
		t.Fatalf("prepare axle interface catalog migration fixture: %v", err)
	}
	return transaction
}

func expectBicycleAxleInterfaceStandardMigrationStatementRejection(t *testing.T, transaction *sql.Tx, statement string) {
	t.Helper()
	ctx := context.Background()
	if _, err := transaction.ExecContext(ctx, "SAVEPOINT expected_axle_interface_standard_rejection"); err != nil {
		t.Fatal(err)
	}
	_, statementErr := transaction.ExecContext(ctx, statement)
	if statementErr == nil {
		_, statementErr = transaction.ExecContext(ctx, "SET CONSTRAINTS bicycle_axle_interface_standard_activation_guard IMMEDIATE")
	}
	if statementErr == nil {
		t.Fatalf("expected statement to be rejected: %s", statement)
	}
	if _, err := transaction.ExecContext(ctx, "ROLLBACK TO SAVEPOINT expected_axle_interface_standard_rejection"); err != nil {
		t.Fatal(err)
	}
}

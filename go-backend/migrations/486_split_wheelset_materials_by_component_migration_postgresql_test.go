package migrations_test

import (
	"database/sql"
	"strings"
	"testing"
)

func TestWheelsetMaterialSplitMigrationConvertsSingleCountsAndGuardsRollback(t *testing.T) {
	tx := createWheelsetMaterialSplitMigrationTransaction(t)
	const wheelsetSchemaVersionOne = `{"schema_version":1,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_counts":[24],"lacing_patterns":["2x"],"material":"carbon fiber"},"rear_wheel":{"wheel_size":"700C","spoke_hole_counts":[28],"lacing_patterns":["3x"],"material":"carbon fiber"}}`
	var productID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)
RETURNING id`, wheelsetSchemaVersionOne).Scan(&productID); err != nil {
		t.Fatalf("insert schema version 1 wheelset: %v", err)
	}

	upMigration := readMigrationFile(t, "486_split_wheelset_materials_by_component.up.sql")
	constraintMarker := "ALTER TABLE products\n    ADD CONSTRAINT products_wheelset_type_and_specification_check"
	constraintOffset := strings.Index(upMigration, constraintMarker)
	if constraintOffset < 0 {
		t.Fatal("wheelset schema version 2 migration does not add its specification constraint")
	}
	if _, err := tx.ExecContext(t.Context(), upMigration[:constraintOffset]); err != nil {
		t.Fatalf("transform wheelset product data to schema version 2: %#v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upMigration[constraintOffset:]); err != nil {
		t.Fatalf("add schema version 2 wheelset constraint: %#v", err)
	}
	var migratedSpecification string
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&migratedSpecification); err != nil {
		t.Fatalf("read migrated wheelset specification: %v", err)
	}
	for _, expected := range []string{`"schema_version": 2`, `"spoke_hole_count": 24`, `"spoke_hole_count": 28`, `"rim_material": "carbon fiber"`} {
		if !wheelsetMigrationSpecificationContainsFragment(migratedSpecification, expected) {
			t.Fatalf("migrated wheelset specification %s does not contain %s", migratedSpecification, expected)
		}
	}
	for _, removed := range []string{`"schema_version": 1`, `"spoke_hole_counts"`, `"material"`} {
		if wheelsetMigrationSpecificationContainsFragment(migratedSpecification, removed) {
			t.Fatalf("migrated wheelset specification retained old field %s: %s", removed, migratedSpecification)
		}
	}

	if _, err := tx.ExecContext(t.Context(), `
UPDATE products
SET wheelset_specification = jsonb_set(
    wheelset_specification,
    '{front_wheel}',
    (wheelset_specification->'front_wheel') || '{"hub_material":"aluminum","spoke_material":"stainless steel"}'::jsonb
)
WHERE id = $1`, productID); err != nil {
		t.Fatalf("add component materials before rollback check: %v", err)
	}
	downMigration := readMigrationFile(t, "486_split_wheelset_materials_by_component.down.sql")
	expectWheelsetMaterialSplitMigrationRejection(t, tx, downMigration)

	if _, err := tx.ExecContext(t.Context(), `UPDATE products SET wheelset_specification = $1::jsonb WHERE id = $2`, `{"schema_version":2,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"lacing_patterns":["2x"],"rim_material":"carbon fiber"},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"lacing_patterns":["3x"],"rim_material":"carbon fiber"}}`, productID); err != nil {
		t.Fatalf("restore schema version 2 wheelset before rollback: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), downMigration); err != nil {
		t.Fatalf("roll back wheelset schema version 2 migration: %v", err)
	}
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&migratedSpecification); err != nil {
		t.Fatalf("read rolled back wheelset specification: %v", err)
	}
	for _, expected := range []string{`"schema_version": 1`, `"spoke_hole_counts": [24]`, `"spoke_hole_counts": [28]`, `"material": "carbon fiber"`} {
		if !wheelsetMigrationSpecificationContainsFragment(migratedSpecification, expected) {
			t.Fatalf("rolled back wheelset specification %s does not contain %s", migratedSpecification, expected)
		}
	}
}

func TestWheelsetMaterialSplitMigrationRejectsMultipleLegacySpokeHoleCounts(t *testing.T) {
	tx := createWheelsetMaterialSplitMigrationTransaction(t)
	const wheelsetWithMultipleSpokeHoleCounts = `{"schema_version":1,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_counts":[24,28],"lacing_patterns":["2x"]},"rear_wheel":{"wheel_size":"700C","spoke_hole_counts":[28],"lacing_patterns":["3x"]}}`
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)`, wheelsetWithMultipleSpokeHoleCounts); err != nil {
		t.Fatalf("insert wheelset with legacy multiple hole counts: %v", err)
	}

	expectWheelsetMaterialSplitMigrationRejection(t, tx, readMigrationFile(t, "486_split_wheelset_materials_by_component.up.sql"))
	var schemaVersion string
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification->>'schema_version' FROM products WHERE product_type = 'wheelset'`).Scan(&schemaVersion); err != nil {
		t.Fatalf("read wheelset schema after rejected migration: %v", err)
	}
	if schemaVersion != "1" {
		t.Fatalf("rejected migration changed wheelset schema version to %s", schemaVersion)
	}
}

func createWheelsetMaterialSplitMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE products
    ADD COLUMN product_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN wheelset_specification JSONB;
ALTER TABLE products
    ADD CONSTRAINT products_wheelset_type_and_specification_check
    CHECK (
        (product_type = 'wheelset'
            AND jsonb_typeof(wheelset_specification) = 'object'
            AND wheelset_specification->>'schema_version' = '1'
            AND jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_hole_counts') = 'array'
            AND jsonb_array_length(wheelset_specification->'front_wheel'->'spoke_hole_counts') > 0
            AND jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_hole_counts') = 'array'
            AND jsonb_array_length(wheelset_specification->'rear_wheel'->'spoke_hole_counts') > 0)
        OR (product_type <> 'wheelset' AND wheelset_specification IS NULL)
    );`); err != nil {
		t.Fatalf("create schema version 1 wheelset migration fixture: %v", err)
	}
	return tx
}

func expectWheelsetMaterialSplitMigrationRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	const savepointName = "expected_wheelset_material_split_rejection"
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), statement); err == nil {
		t.Fatal("expected wheelset material split migration to reject unsafe state")
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
}

func wheelsetMigrationSpecificationContainsFragment(value, fragment string) bool {
	return strings.Contains(value, fragment)
}

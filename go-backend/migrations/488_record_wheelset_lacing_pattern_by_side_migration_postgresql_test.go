package migrations_test

import (
	"database/sql"
	"encoding/json"
	"testing"
)

func TestWheelsetSideSpecificLacingMigrationCopiesLegacyPatternToBothSidesAndPreservesRollbackData(t *testing.T) {
	tx := createWheelsetSideSpecificLacingMigrationTransaction(t)
	const singlePatternWheelset = `{"schema_version":3,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"lacing_patterns":["2x"]},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"lacing_patterns":["3x"]}}`
	var wheelsetProductID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)
RETURNING id`, singlePatternWheelset).Scan(&wheelsetProductID); err != nil {
		t.Fatalf("insert wheelset with one lacing pattern per wheel: %v", err)
	}
	const multipleLegacyPatterns = `{"schema_version":3,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"lacing_patterns":["2x","radial"]},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"lacing_patterns":["3x"]}}`
	var unsupportedProductID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)
RETURNING id`, multipleLegacyPatterns).Scan(&unsupportedProductID); err != nil {
		t.Fatalf("insert wheelset with multiple unassigned legacy patterns: %v", err)
	}

	upMigration := readMigrationFile(t, "488_record_wheelset_lacing_pattern_by_side.up.sql")
	expectWheelsetSideSpecificLacingMigrationRejection(t, tx, upMigration)
	var schemaVersion string
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification->>'schema_version' FROM products WHERE id = $1`, unsupportedProductID).Scan(&schemaVersion); err != nil {
		t.Fatalf("read wheelset after rejected migration: %v", err)
	}
	if schemaVersion != "3" {
		t.Fatalf("rejected migration changed wheelset schema version to %s", schemaVersion)
	}
	if _, err := tx.ExecContext(t.Context(), `DELETE FROM products WHERE id = $1`, unsupportedProductID); err != nil {
		t.Fatalf("remove unsupported legacy fixture: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upMigration); err != nil {
		t.Fatalf("apply side-specific lacing migration: %v", err)
	}

	migratedSpecification := readWheelsetMigrationJSONSpecification(t, tx, wheelsetProductID)
	assertWheelsetSideSpecificLacing(t, migratedSpecification, "front_wheel", "2x", "2x")
	assertWheelsetSideSpecificLacing(t, migratedSpecification, "rear_wheel", "3x", "3x")
	const manuallyAssignedSidePatterns = `{"schema_version":4,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"left_side_lacing_pattern":"2x","right_side_lacing_pattern":"radial"},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"left_side_lacing_pattern":"3x","right_side_lacing_pattern":"3x"}}`
	if _, err := tx.ExecContext(t.Context(), `UPDATE products SET wheelset_specification = $1::jsonb WHERE id = $2`, manuallyAssignedSidePatterns, wheelsetProductID); err != nil {
		t.Fatalf("set reviewed side-specific lacing patterns: %v", err)
	}

	const missingRightSidePattern = `{"schema_version":4,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"left_side_lacing_pattern":"2x"},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"left_side_lacing_pattern":"3x","right_side_lacing_pattern":"3x"}}`
	expectWheelsetSideSpecificLacingMigrationRejection(t, tx, `INSERT INTO products(product_type, wheelset_specification) VALUES ('wheelset', '`+missingRightSidePattern+`'::jsonb)`)

	downMigration := readMigrationFile(t, "488_record_wheelset_lacing_pattern_by_side.down.sql")
	if _, err := tx.ExecContext(t.Context(), downMigration); err != nil {
		t.Fatalf("roll back side-specific lacing migration: %v", err)
	}
	differentSideSpecificationData := readWheelsetMigrationJSONSpecification(t, tx, wheelsetProductID)
	assertWheelsetLegacyLacingPatterns(t, differentSideSpecificationData, "front_wheel", []string{"2x", "radial"})
	assertWheelsetLegacyLacingPatterns(t, differentSideSpecificationData, "rear_wheel", []string{"3x"})
}

func createWheelsetSideSpecificLacingMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE products
    ADD COLUMN product_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN wheelset_specification JSONB;
ALTER TABLE products
    ADD CONSTRAINT products_wheelset_type_and_specification_check CHECK (TRUE);`); err != nil {
		t.Fatalf("create schema version 3 wheelset migration fixture: %v", err)
	}
	return tx
}

func expectWheelsetSideSpecificLacingMigrationRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	const savepointName = "expected_wheelset_side_lacing_rejection"
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), statement); err == nil {
		t.Fatal("expected wheelset side-specific lacing constraint or migration to reject invalid data")
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
}

func readWheelsetMigrationJSONSpecification(t *testing.T, tx *sql.Tx, productID int64) map[string]any {
	t.Helper()
	var serializedSpecification string
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&serializedSpecification); err != nil {
		t.Fatalf("read wheelset specification %d: %v", productID, err)
	}
	var specification map[string]any
	if err := json.Unmarshal([]byte(serializedSpecification), &specification); err != nil {
		t.Fatalf("decode wheelset specification %d: %v", productID, err)
	}
	return specification
}

func assertWheelsetSideSpecificLacing(t *testing.T, specification map[string]any, wheelPosition, expectedLeft, expectedRight string) {
	t.Helper()
	wheel, ok := specification[wheelPosition].(map[string]any)
	if !ok {
		t.Fatalf("wheelset specification is missing %s: %#v", wheelPosition, specification)
	}
	if specification["schema_version"] != float64(4) || wheel["left_side_lacing_pattern"] != expectedLeft || wheel["right_side_lacing_pattern"] != expectedRight {
		t.Fatalf("side lacing for %s = %#v, want schema 4 and %q / %q", wheelPosition, specification, expectedLeft, expectedRight)
	}
	if _, exists := wheel["lacing_patterns"]; exists {
		t.Fatalf("wheelset specification retained the ambiguous lacing_patterns field: %#v", wheel)
	}
}

func assertWheelsetLegacyLacingPatterns(t *testing.T, specification map[string]any, wheelPosition string, expected []string) {
	t.Helper()
	wheel, ok := specification[wheelPosition].(map[string]any)
	if !ok {
		t.Fatalf("wheelset specification is missing %s: %#v", wheelPosition, specification)
	}
	actualValues, ok := wheel["lacing_patterns"].([]any)
	if !ok || len(actualValues) != len(expected) {
		t.Fatalf("rolled back lacing patterns for %s = %#v, want %v", wheelPosition, wheel["lacing_patterns"], expected)
	}
	for index, expectedValue := range expected {
		if actualValues[index] != expectedValue {
			t.Fatalf("rolled back lacing patterns for %s = %#v, want %v", wheelPosition, actualValues, expected)
		}
	}
}

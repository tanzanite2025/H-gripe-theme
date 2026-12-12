package migrations_test

import (
	"database/sql"
	"strings"
	"testing"
)

func TestWheelsetHubInterfaceRemovalMigrationDropsOnlyReviewedDuplicateValuesAndGuardsRollback(t *testing.T) {
	tx := createWheelsetHubInterfaceRemovalMigrationTransaction(t)
	const wheelsetWithHubInterface = `{"schema_version":2,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"lacing_patterns":["2x"],"hub_interface":"12x100 mm"},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"lacing_patterns":["3x"]}}`
	var productID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)
RETURNING id`, wheelsetWithHubInterface).Scan(&productID); err != nil {
		t.Fatalf("insert wheelset with product-level hub interface: %v", err)
	}

	upMigration := readMigrationFile(t, "487_remove_duplicate_wheelset_product_level_hub_interface.up.sql")
	expectWheelsetHubInterfaceRemovalMigrationRejection(t, tx, upMigration)
	var storedSpecification string
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&storedSpecification); err != nil {
		t.Fatalf("read wheelset after rejected migration: %v", err)
	}
	if !strings.Contains(storedSpecification, `"schema_version": 2`) || !strings.Contains(storedSpecification, `"hub_interface": "12x100 mm"`) {
		t.Fatalf("rejected migration changed the existing wheelset data: %s", storedSpecification)
	}
	if _, err := tx.ExecContext(t.Context(), `DELETE FROM products WHERE id = $1`, productID); err != nil {
		t.Fatalf("remove reviewed legacy fixture: %v", err)
	}

	const wheelsetWithEmptyHubInterface = `{"schema_version":2,"riding_uses":["road"],"front_wheel":{"wheel_size":"700C","spoke_hole_count":24,"lacing_patterns":["2x"],"hub_interface":" "},"rear_wheel":{"wheel_size":"700C","spoke_hole_count":28,"lacing_patterns":["3x"]}}`
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', $1::jsonb)
RETURNING id`, wheelsetWithEmptyHubInterface).Scan(&productID); err != nil {
		t.Fatalf("insert wheelset with blank duplicate field: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upMigration); err != nil {
		t.Fatalf("apply hub interface removal migration: %v", err)
	}
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&storedSpecification); err != nil {
		t.Fatalf("read migrated wheelset specification: %v", err)
	}
	if !strings.Contains(storedSpecification, `"schema_version": 3`) || strings.Contains(storedSpecification, `"hub_interface"`) {
		t.Fatalf("migration did not remove the blank duplicate field and advance schema version: %s", storedSpecification)
	}

	downMigration := readMigrationFile(t, "487_remove_duplicate_wheelset_product_level_hub_interface.down.sql")
	if _, err := tx.ExecContext(t.Context(), downMigration); err != nil {
		t.Fatalf("roll back hub interface removal migration: %v", err)
	}
	if err := tx.QueryRowContext(t.Context(), `SELECT wheelset_specification::text FROM products WHERE id = $1`, productID).Scan(&storedSpecification); err != nil {
		t.Fatalf("read rolled back wheelset specification: %v", err)
	}
	if !strings.Contains(storedSpecification, `"schema_version": 2`) || strings.Contains(storedSpecification, `"hub_interface"`) {
		t.Fatalf("rollback did not restore schema version 2 without reintroducing the duplicate field: %s", storedSpecification)
	}
}

func createWheelsetHubInterfaceRemovalMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE products
    ADD COLUMN product_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN wheelset_specification JSONB;
ALTER TABLE products
    ADD CONSTRAINT products_wheelset_type_and_specification_check CHECK (TRUE);`); err != nil {
		t.Fatalf("create schema version 2 wheelset migration fixture: %v", err)
	}
	return tx
}

func expectWheelsetHubInterfaceRemovalMigrationRejection(t *testing.T, tx *sql.Tx, migration string) {
	t.Helper()
	const savepointName = "expected_wheelset_hub_interface_removal_rejection"
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), migration); err == nil {
		t.Fatal("expected hub interface removal migration to reject an unreviewed non-empty value")
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
}

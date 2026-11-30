package migrations_test

import (
	"database/sql"
	"testing"
)

func TestWheelsetRidingUsesDatabaseConstraintRequiresNonEmptyArray(t *testing.T) {
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE products
    ADD COLUMN product_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN wheelset_specification JSONB;`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "450_require_riding_uses_for_dedicated_wheelset_products.up.sql")); err != nil {
		t.Fatalf("apply wheelset riding uses migration: %v", err)
	}

	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', '{"riding_uses":["road"],"front_wheel":{},"rear_wheel":{}}');`); err != nil {
		t.Fatalf("non-empty wheelset riding uses were rejected: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('', NULL);`); err != nil {
		t.Fatalf("non-wheelset product was rejected: %v", err)
	}

	for _, specification := range []string{
		`{"front_wheel":{},"rear_wheel":{}}`,
		`{"riding_uses":null,"front_wheel":{},"rear_wheel":{}}`,
		`{"riding_uses":[],"front_wheel":{},"rear_wheel":{}}`,
		`{"riding_uses":"road","front_wheel":{},"rear_wheel":{}}`,
	} {
		statement := "INSERT INTO products(product_type, wheelset_specification) VALUES ('wheelset', '" + specification + "')"
		expectWheelsetRidingUsesConstraintRejection(t, tx, statement)
	}

	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "450_require_riding_uses_for_dedicated_wheelset_products.down.sql")); err != nil {
		t.Fatalf("roll back wheelset riding uses migration: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO products(product_type, wheelset_specification)
VALUES ('wheelset', '{"front_wheel":{},"rear_wheel":{}}');`); err != nil {
		t.Fatalf("down migration did not restore the prior constraint behavior: %v", err)
	}
}

func expectWheelsetRidingUsesConstraintRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	const savepointName = "expected_wheelset_riding_uses_rejection"
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), statement); err == nil {
		t.Fatalf("expected wheelset riding uses constraint to reject %q", statement)
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
}

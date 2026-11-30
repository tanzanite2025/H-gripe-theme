package migrations_test

import (
	"strings"
	"testing"
)

func TestWheelsetRidingUsesMigrationRequiresNonEmptyArrayAndRollsBackOnlyItsConstraint(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "450_require_riding_uses_for_dedicated_wheelset_products.up.sql"))
	for _, required := range []string{
		"products_wheelset_riding_uses_required_check",
		"product_type <> 'wheelset'",
		"jsonb_typeof(wheelset_specification->'riding_uses') = 'array'",
		"jsonb_array_length(wheelset_specification->'riding_uses') > 0",
	} {
		if !strings.Contains(upSQL, required) {
			t.Fatalf("wheelset riding uses up migration missing %q", required)
		}
	}

	downSQL := strings.ToLower(readMigrationFile(t, "450_require_riding_uses_for_dedicated_wheelset_products.down.sql"))
	if !strings.Contains(downSQL, "drop constraint products_wheelset_riding_uses_required_check") {
		t.Fatal("wheelset riding uses down migration must remove only its own constraint")
	}
}

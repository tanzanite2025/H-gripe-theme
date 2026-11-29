package migrations_test

import (
	"strings"
	"testing"
)

func TestConsolidatingSupplierCostBreakdownsPreservesCompleteSKUCostAndDropsRedundantColumns(t *testing.T) {
	upSQL := readMigrationFile(t, "449_consolidate_product_supplier_costs_into_complete_sku_unit_cost.up.sql")
	for _, fragment := range []string{
		"ALTER COLUMN formula_version TYPE VARCHAR(64)",
		"UPDATE product_procurement_records",
		"purchase_price_minor = COALESCE(purchase_price_minor, 0)",
		"COALESCE(packaging_unit_cost_minor, 0)",
		"COALESCE(other_unit_cost_minor, 0)",
		"UPDATE product_profit_calculations",
		"gross_profit_minor = effective_selling_price_minor",
		"gross_margin_bps = ROUND(",
		"landed_cost_minor",
		"gross-margin-v5-sku-unit-cost",
		"DROP COLUMN IF EXISTS inbound_shipping_unit_cost_minor",
		"DROP COLUMN IF EXISTS packaging_unit_cost_minor",
		"DROP COLUMN IF EXISTS other_unit_cost_minor",
		"DROP COLUMN IF EXISTS landed_cost_minor",
	} {
		if !strings.Contains(upSQL, fragment) {
			t.Fatalf("complete SKU unit-cost migration is missing contract fragment %q", fragment)
		}
	}
	if strings.Contains(upSQL, "+ COALESCE(inbound_shipping_unit_cost_minor, 0)") {
		t.Fatal("complete SKU unit-cost migration must exclude freight from the profitability cost")
	}

	downSQL := readMigrationFile(t, "449_consolidate_product_supplier_costs_into_complete_sku_unit_cost.down.sql")
	for _, fragment := range []string{
		"ADD COLUMN IF NOT EXISTS inbound_shipping_unit_cost_minor BIGINT NOT NULL DEFAULT 0",
		"ADD COLUMN IF NOT EXISTS packaging_unit_cost_minor BIGINT NOT NULL DEFAULT 0",
		"ADD COLUMN IF NOT EXISTS other_unit_cost_minor BIGINT NOT NULL DEFAULT 0",
		"landed_cost_minor = purchase_price_minor",
	} {
		if !strings.Contains(downSQL, fragment) {
			t.Fatalf("complete SKU unit-cost rollback is missing contract fragment %q", fragment)
		}
	}
}

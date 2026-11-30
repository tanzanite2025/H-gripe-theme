package migrations_test

import (
	"strings"
	"testing"
)

func TestDedicatedHubProductAndSKUSpecificationMigrationProtectsIndependentIdentity(t *testing.T) {
	upSQL := strings.ToLower(readMigrationFile(t, "451_add_dedicated_hub_product_and_sku_specifications.up.sql"))
	downSQL := strings.ToLower(readMigrationFile(t, "451_add_dedicated_hub_product_and_sku_specifications.down.sql"))
	for _, required := range []string{
		"add column hub_specification jsonb",
		"add column hub_variant_specification jsonb",
		"product_type in ('', 'carbon_rim', 'bicycle_tire', 'wheelset', 'spoke', 'hub')",
		"products_hub_type_and_specification_check",
		"product_variants_hub_variant_specification_object_check",
		"is_valid_hub_product_riding_uses",
		"quick_release",
		"center_lock",
		"straight_pull",
		"freehub_body",
		"protect_hub_system_category_identity_and_tree_position",
		"require_hub_product_type_and_system_category_binding",
		"require_hub_sku_specification_for_hub_products",
		"the hub category slug is already in use",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("hub up migration missing %q", required)
		}
	}
	if strings.Contains(upSQL, "fitment_hub_specifications") || strings.Contains(upSQL, "spoke_hub_models") {
		t.Fatal("hub product migration must not merge product rows with fitment or spoke-calculator identities")
	}
	for _, required := range []string{
		"cannot remove hub product support while hub product or sku specifications exist",
		"cannot remove the hub system category while products or quickbuy steps reference it",
		"drop column hub_variant_specification",
		"drop column hub_specification",
	} {
		if !strings.Contains(downSQL, required) {
			t.Errorf("hub down migration missing guarded rollback contract %q", required)
		}
	}
}

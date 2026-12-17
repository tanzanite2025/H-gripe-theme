package localbackup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHubRestoreTriggerContractsMatchDedicatedProductMigrationBodies(t *testing.T) {
	migrationSQL, err := os.ReadFile(filepath.Join("..", "..", "migrations", "451_add_dedicated_hub_product_and_sku_specifications.up.sql"))
	if err != nil {
		t.Fatalf("read dedicated hub product migration: %v", err)
	}
	sharedCatalogSQL, err := os.ReadFile(filepath.Join("..", "..", "migrations", "456_bind_hub_and_wheelset_sales_variant_axle_codes_to_shared_catalog.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	independentSalesVariantSQL, err := os.ReadFile(filepath.Join("..", "..", "migrations", "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	currentHubVariantGuardSQL, err := os.ReadFile(filepath.Join("..", "..", "migrations", "515_remove_hub_variant_position_weight_g_from_hub_variant_guard_function.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sqlText := strings.ReplaceAll(string(migrationSQL)+string(sharedCatalogSQL)+string(independentSalesVariantSQL)+string(currentHubVariantGuardSQL), "\r\n", "\n")
	for _, contract := range []struct {
		function string
		body     string
	}{
		{"protect_hub_system_category_identity_and_tree_position", historicalHubCategoryTriggerFunctionBody},
		{"require_hub_product_type_and_system_category_binding", productCatalogHubProductTypeAndCategoryBindingFunctionBody},
		{"require_hub_sku_specification_for_hub_products", productCatalogHubVariantSpecificationBindingFunctionBody},
		{"require_sales_variant_axle_interface_catalog_references", productCatalogSalesVariantAxleInterfaceReferenceFunctionBody},
	} {
		t.Run(contract.function, func(t *testing.T) {
			functionStart := -1
			for _, prefix := range []string{"CREATE FUNCTION ", "CREATE OR REPLACE FUNCTION ", "CREATE FUNCTION public.", "CREATE OR REPLACE FUNCTION public."} {
				if index := strings.LastIndex(sqlText, prefix+contract.function+"()"); index > functionStart {
					functionStart = index
				}
			}
			if functionStart < 0 {
				t.Fatalf("migration does not define %s", contract.function)
			}
			bodyStartOffset := strings.Index(sqlText[functionStart:], "AS $$")
			if bodyStartOffset < 0 {
				t.Fatalf("migration function %s has no dollar-quoted body", contract.function)
			}
			bodyStart := functionStart + bodyStartOffset + len("AS $$")
			bodyEndOffset := strings.Index(sqlText[bodyStart:], "$$;")
			if bodyEndOffset < 0 {
				t.Fatalf("migration function %s has no closing dollar quote", contract.function)
			}
			actualBody := strings.TrimSpace(sqlText[bodyStart : bodyStart+bodyEndOffset])
			if actualBody != contract.body {
				t.Fatalf("restore trigger body for %s differs from the migration", contract.function)
			}
		})
	}
}

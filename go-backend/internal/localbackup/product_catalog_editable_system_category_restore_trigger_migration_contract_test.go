package localbackup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditableSystemCategoryRestoreTriggerBodiesMatchActiveMigrations(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "466_allow_system_product_category_parent_edits.up.sql")
	migrationBytes, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration 466: %v", err)
	}
	migrationSQL := strings.ReplaceAll(string(migrationBytes), "\r\n", "\n")
	carbonSpokeMigrationPath := filepath.Join("..", "..", "migrations", "478_add_dedicated_carbon_spoke_product_schema_and_system_category_binding.up.sql")
	carbonSpokeMigrationBytes, err := os.ReadFile(carbonSpokeMigrationPath)
	if err != nil {
		t.Fatalf("read migration 478: %v", err)
	}
	activeMigrationSQL := migrationSQL + "\n" + strings.ReplaceAll(string(carbonSpokeMigrationBytes), "\r\n", "\n")
	for functionName, expectedBody := range map[string]string{
		"serialize_product_category_hierarchy_writes":                   productCatalogSystemCategoryHierarchyWriteSerializationFunctionBody,
		"protect_system_product_category_identity_and_enabled_state":    productCatalogSystemCategoryIdentityProtectionFunctionBody,
		"validate_system_product_category_paths":                        productCatalogSystemCategoryPathValidationFunctionBody,
		"require_carbon_spoke_product_type_and_system_category_binding": productCatalogCarbonSpokeProductTypeAndCategoryBindingFunctionBody,
	} {
		actualBody := extractLatestSystemCategoryTriggerFunctionBodyFromMigrationSQL(t, activeMigrationSQL, functionName)
		if actualBody != expectedBody {
			t.Errorf("restore contract body for %s differs from its latest migration definition", functionName)
		}
	}

	for _, requiredContract := range []string{
		"CREATE TRIGGER serialize_product_category_hierarchy_writes",
		"BEFORE INSERT OR UPDATE OR DELETE ON product_categories",
		"FOR EACH STATEMENT EXECUTE FUNCTION serialize_product_category_hierarchy_writes()",
		"CREATE CONSTRAINT TRIGGER validate_system_product_category_paths",
		"AFTER INSERT OR UPDATE OR DELETE ON product_categories",
		"DEFERRABLE INITIALLY DEFERRED",
	} {
		if !strings.Contains(migrationSQL, requiredContract) {
			t.Errorf("migration 466 is missing restore trigger contract %q", requiredContract)
		}
	}
}

func extractLatestSystemCategoryTriggerFunctionBodyFromMigrationSQL(t *testing.T, migrationSQL, functionName string) string {
	t.Helper()
	functionStart := max(
		strings.LastIndex(migrationSQL, "CREATE FUNCTION "+functionName+"()"),
		strings.LastIndex(migrationSQL, "CREATE OR REPLACE FUNCTION "+functionName+"()"),
	)
	if functionStart < 0 {
		t.Fatalf("migration does not define trigger function %s", functionName)
	}
	bodyStartOffset := strings.Index(migrationSQL[functionStart:], "AS $$")
	if bodyStartOffset < 0 {
		t.Fatalf("trigger function %s has no dollar-quoted body", functionName)
	}
	bodyStart := functionStart + bodyStartOffset + len("AS $$")
	bodyEndOffset := strings.Index(migrationSQL[bodyStart:], "$$;")
	if bodyEndOffset < 0 {
		t.Fatalf("trigger function %s has no closing dollar quote", functionName)
	}
	return strings.TrimSpace(migrationSQL[bodyStart : bodyStart+bodyEndOffset])
}

package localbackup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditableSystemCategoryRestoreTriggerBodiesMatchMigration466(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "466_allow_system_product_category_parent_edits.up.sql")
	migrationBytes, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration 466: %v", err)
	}
	migrationSQL := strings.ReplaceAll(string(migrationBytes), "\r\n", "\n")
	for functionName, expectedBody := range map[string]string{
		"serialize_product_category_hierarchy_writes":                productCatalogSystemCategoryHierarchyWriteSerializationFunctionBody,
		"protect_system_product_category_identity_and_enabled_state": productCatalogSystemCategoryIdentityProtectionFunctionBody,
		"validate_system_product_category_paths":                     productCatalogSystemCategoryPathValidationFunctionBody,
	} {
		actualBody := extractSystemCategoryTriggerFunctionBodyFromMigrationSQL(t, migrationSQL, functionName)
		if actualBody != expectedBody {
			t.Errorf("restore contract body for %s differs from migration 466", functionName)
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

func extractSystemCategoryTriggerFunctionBodyFromMigrationSQL(t *testing.T, migrationSQL, functionName string) string {
	t.Helper()
	functionStart := strings.Index(migrationSQL, "CREATE FUNCTION "+functionName+"()")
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

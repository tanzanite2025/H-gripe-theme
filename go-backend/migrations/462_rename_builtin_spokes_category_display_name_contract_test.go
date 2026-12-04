package migrations_test

import (
	"strings"
	"testing"
)

func TestRenameBuiltinSpokesCategoryDisplayNamePreservesCategoryIdentityAndProductBindings(t *testing.T) {
	up := readMigrationFile(t, "462_rename_builtin_spokes_category_display_name.up.sql")
	down := readMigrationFile(t, "462_rename_builtin_spokes_category_display_name.down.sql")

	for _, contract := range []string{
		"WHERE slug = 'spokes'",
		"Stainless Steel Spokes",
		"不锈钢辐条",
		"translation.locale IN ('en', 'zh_cn')",
		"product_category_translations",
	} {
		if !strings.Contains(up, contract) {
			t.Errorf("up migration is missing contract %q", contract)
		}
	}
	for _, forbidden := range []string{"UPDATE products", "product_type", "spoke_specification", "SET slug", "description =", "parent_id ="} {
		if strings.Contains(up, forbidden) {
			t.Errorf("up migration must change only the category display name: found %q", forbidden)
		}
	}
	for _, contract := range []string{
		"Stainless Steel Spokes",
		"不锈钢辐条",
		"WHEN 'zh_cn' THEN '辐条'",
		"ELSE 'Spokes'",
	} {
		if !strings.Contains(down, contract) {
			t.Errorf("down migration is missing rollback contract %q", contract)
		}
	}
}

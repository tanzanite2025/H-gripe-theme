package migrations_test

import (
	"strings"
	"testing"
)

func TestRenameBuiltinProductCategoryDisplayNamesPreservesStableCategoryIdentity(t *testing.T) {
	up := readMigrationFile(t, "461_rename_builtin_product_category_display_names.up.sql")
	down := readMigrationFile(t, "461_rename_builtin_product_category_display_names.down.sql")

	for _, contract := range []string{
		"slug IN ('wheelset', 'wheel-components')",
		"Flagship Products",
		"Components & Accessories",
		"'zh_cn' THEN '旗舰产品'",
		"'zh_cn' THEN '组件与配件'",
		"product_category_translations",
		"updated_at = NOW()",
	} {
		if !strings.Contains(up, contract) {
			t.Errorf("up migration is missing contract %q", contract)
		}
	}
	for _, forbidden := range []string{"INSERT INTO product_categories", "DELETE FROM product_categories", "UPDATE products", "parent_id ="} {
		if strings.Contains(up, forbidden) {
			t.Errorf("up migration must not alter category structure or product bindings: found %q", forbidden)
		}
	}
	for _, contract := range []string{
		"WHERE (slug = 'wheelset' AND name = 'Flagship Products')",
		"Wheelsets",
		"Wheel Components",
		"'zh_cn' THEN '轮组'",
		"'zh_cn' THEN '轮组配件'",
	} {
		if !strings.Contains(down, contract) {
			t.Errorf("down migration is missing rollback contract %q", contract)
		}
	}
}

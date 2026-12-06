package migrations_test

import (
	"database/sql"
	"strings"
	"testing"
)

func TestCarbonRimCategoryMovePreservesIdentityAndAllowsAdminReparenting(t *testing.T) {
	tx := createCarbonRimSystemCategoryMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `
INSERT INTO product_categories (id, name, slug, depth, is_enabled)
VALUES (700, 'Flagship Products', 'wheelset', 1, TRUE);`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "432_seed_and_protect_carbon_rim_system_category_and_require_dedicated_product_binding.up.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "465_move_carbon_rim_category_under_flagship_products.up.sql")); err != nil {
		t.Fatal(err)
	}

	var carbonID int64
	if err := tx.QueryRowContext(t.Context(), `SELECT id FROM product_categories WHERE slug='carbon-rim'`).Scan(&carbonID); err != nil {
		t.Fatal(err)
	}
	assertCarbonRimCategoryMoveMigrationState(t, tx, 700, carbonID)

	for _, statement := range []string{
		"UPDATE product_categories SET is_enabled = FALSE WHERE slug = 'carbon-rim'",
		"UPDATE product_categories SET slug = 'renamed-carbon-rim' WHERE slug = 'carbon-rim'",
		"UPDATE product_categories SET id = 888 WHERE slug = 'carbon-rim'",
		"DELETE FROM product_categories WHERE slug = 'carbon-rim'",
	} {
		expectCarbonRimMigrationStatementRejection(t, tx, statement)
	}
	if _, err := tx.ExecContext(t.Context(), "UPDATE product_categories SET parent_id=317,depth=2 WHERE slug='carbon-rim'"); err != nil {
		t.Fatalf("admin must be able to reparent the carbon-rim system category: %v", err)
	}
	var adminSelectedParentID int64
	if err := tx.QueryRowContext(t.Context(), `SELECT parent_id FROM product_categories WHERE slug='carbon-rim'`).Scan(&adminSelectedParentID); err != nil || adminSelectedParentID != 317 {
		t.Fatalf("admin reparented carbon-rim to %d, want wheel-components id 317: %v", adminSelectedParentID, err)
	}
	if _, err := tx.ExecContext(t.Context(), "UPDATE product_categories SET parent_id=700,depth=2 WHERE slug='carbon-rim'"); err != nil {
		t.Fatalf("carbon-rim must be movable back under Flagship Products: %v", err)
	}

	if _, err := tx.ExecContext(t.Context(), "UPDATE product_categories SET name='Brand Wheelsets' WHERE slug='wheelset'; UPDATE product_categories SET name='Carbon Fiber Rims' WHERE slug='carbon-rim'"); err != nil {
		t.Fatal(err)
	}
	assertCarbonRimCategoryMoveMigrationState(t, tx, 700, carbonID)

	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "465_move_carbon_rim_category_under_flagship_products.down.sql")); err != nil {
		t.Fatal(err)
	}
	var parentID int64
	if err := tx.QueryRowContext(t.Context(), `SELECT parent_id FROM product_categories WHERE slug='carbon-rim'`).Scan(&parentID); err != nil {
		t.Fatal(err)
	}
	if parentID != 317 {
		t.Fatalf("rollback parent id = %d, want wheel-components id 317", parentID)
	}
	var carbonProducts int
	if err := tx.QueryRowContext(t.Context(), `SELECT count(*) FROM products p JOIN product_categories c ON c.id=p.product_category_id WHERE p.product_type='carbon_rim' AND c.id=$1`, carbonID).Scan(&carbonProducts); err != nil || carbonProducts != 3 {
		t.Fatalf("rollback changed dedicated carbon rim product bindings: count=%d err=%v", carbonProducts, err)
	}
}

func assertCarbonRimCategoryMoveMigrationState(t *testing.T, tx *sql.Tx, wheelsetID, carbonID int64) {
	t.Helper()
	var preserved bool
	err := tx.QueryRowContext(t.Context(), `
SELECT carbon.id=$2 AND carbon.parent_id=$1 AND carbon.depth=2 AND carbon.is_enabled
   AND wheelset.parent_id IS NULL AND wheelset.depth=1 AND wheelset.is_enabled
   AND (SELECT count(*) FROM products p WHERE p.product_type='carbon_rim' AND p.product_category_id=carbon.id)=3
FROM product_categories wheelset
JOIN product_categories carbon ON carbon.parent_id=wheelset.id
WHERE wheelset.id=$1 AND carbon.id=$2 AND carbon.slug='carbon-rim' AND wheelset.slug='wheelset'`, wheelsetID, carbonID).Scan(&preserved)
	if err != nil || !preserved {
		t.Fatalf("carbon-rim category move did not preserve its identity and product bindings: %v", err)
	}
}

func TestCarbonRimCategoryMigrationMovesTheDefaultAndLeavesTheParentEditable(t *testing.T) {
	up := readMigrationFile(t, "465_move_carbon_rim_category_under_flagship_products.up.sql")
	down := readMigrationFile(t, "465_move_carbon_rim_category_under_flagship_products.down.sql")
	for _, contract := range []string{
		"slug = 'wheelset'",
		"slug = 'wheel-components'",
		"SET parent_id = (SELECT id FROM product_categories WHERE slug = 'wheelset')",
		"carbon-rim must remain enabled",
	} {
		if !strings.Contains(up, contract) {
			t.Errorf("up migration is missing contract %q", contract)
		}
	}
	for _, forbidden := range []string{"parent.slug = 'wheelset'", "carbon-rim must remain enabled directly under wheelset"} {
		if strings.Contains(up, forbidden) {
			t.Errorf("up migration must leave carbon-rim parent selection editable: found %q", forbidden)
		}
	}
	for _, contract := range []string{
		"SET parent_id = (SELECT id FROM product_categories WHERE slug = 'wheel-components')",
		"carbon-rim must remain enabled directly under wheel-components",
	} {
		if !strings.Contains(down, contract) {
			t.Errorf("down migration is missing rollback contract %q", contract)
		}
	}
	for _, forbidden := range []string{"DELETE FROM products", "UPDATE products", "DELETE FROM product_category_translations"} {
		if strings.Contains(up, forbidden) || strings.Contains(down, forbidden) {
			t.Errorf("category move must preserve product bindings and translations: found %q", forbidden)
		}
	}
}

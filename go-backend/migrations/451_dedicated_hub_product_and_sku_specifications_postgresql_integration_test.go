package migrations_test

import (
	"database/sql"
	"fmt"
	"testing"
)

func TestDedicatedHubMigrationEnforcesDatabaseContractsAndGuardedRollback(t *testing.T) {
	tx := createDedicatedHubProductMigrationTransaction(t)
	upMigration := readMigrationFile(t, "451_add_dedicated_hub_product_and_sku_specifications.up.sql")
	downMigration := readMigrationFile(t, "451_add_dedicated_hub_product_and_sku_specifications.down.sql")
	if _, err := tx.ExecContext(t.Context(), upMigration); err != nil {
		t.Fatalf("apply dedicated hub migration: %v", err)
	}

	var hubCategoryID int64
	if err := tx.QueryRowContext(t.Context(), "SELECT id FROM product_categories WHERE slug = 'hub'").Scan(&hubCategoryID); err != nil {
		t.Fatalf("read seeded hub system category: %v", err)
	}
	productJSON := `{"schema_version":1,"sales_unit":"front_hub","model":"Test Front Hub","riding_uses":["road"],"front_hub":{}}`
	var hubProductID int64
	if err := tx.QueryRowContext(t.Context(), `
INSERT INTO products(product_type, product_category_id, hub_specification)
VALUES ('hub', $1, $2::jsonb)
RETURNING id`, hubCategoryID, productJSON).Scan(&hubProductID); err != nil {
		t.Fatalf("insert valid dedicated hub product: %v", err)
	}

	for _, invalidSpecification := range []string{
		`{"schema_version":1,"sales_unit":"front_hub","model":"Missing uses","front_hub":{}}`,
		`{"schema_version":1,"sales_unit":"front_hub","model":"Wrong position","riding_uses":["road"],"rear_hub":{}}`,
		`{"schema_version":1,"sales_unit":"rear_hub","model":"Duplicate use","riding_uses":["road","road"],"rear_hub":{}}`,
	} {
		query := `INSERT INTO products(product_type, product_category_id, hub_specification) VALUES ('hub', (SELECT id FROM product_categories WHERE slug = 'hub'), '` + invalidSpecification + `'::jsonb)`
		expectDedicatedHubMigrationStatementRejection(t, tx, query)
	}
	expectDedicatedHubMigrationStatementRejection(t, tx, `INSERT INTO products(product_type, product_category_id) VALUES ('', (SELECT id FROM product_categories WHERE slug = 'hub'))`)
	expectDedicatedHubMigrationStatementRejection(t, tx, `UPDATE products SET product_type = '' WHERE id = `+formatDedicatedHubMigrationTestInteger(hubProductID))
	expectDedicatedHubMigrationStatementRejection(t, tx, "UPDATE product_categories SET parent_id = 621 WHERE slug = 'hub'")
	expectDedicatedHubMigrationStatementRejection(t, tx, "UPDATE product_categories SET slug = 'renamed-hub' WHERE slug = 'hub'")

	validVariantJSON := `{"front_hub":{"axle_type":"thru_axle","axle_standard":"12x100 mm","axle_spacing_mm":100,"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend"}}`
	if _, err := tx.ExecContext(t.Context(), "INSERT INTO product_variants(product_id, hub_variant_specification) VALUES ($1, $2::jsonb)", hubProductID, validVariantJSON); err != nil {
		t.Fatalf("insert valid front hub SKU: %v", err)
	}
	for _, invalidVariantJSON := range []string{
		`{"front_hub":{"axle_type":"thru_axle"}}`,
		`{"front_hub":{"axle_type":"thru_axle","axle_standard":"12x100 mm","axle_spacing_mm":100,"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend","drive_interface":"freehub"}}`,
		`{"front_hub":{"axle_type":"thru_axle","axle_standard":"12x100 mm","axle_spacing_mm":251,"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend"}}`,
	} {
		query := `INSERT INTO product_variants(product_id, hub_variant_specification) VALUES (` + formatDedicatedHubMigrationTestInteger(hubProductID) + `, '` + invalidVariantJSON + `'::jsonb)`
		expectDedicatedHubMigrationStatementRejection(t, tx, query)
	}
	expectDedicatedHubMigrationStatementRejection(t, tx, `INSERT INTO product_variants(product_id) VALUES (`+formatDedicatedHubMigrationTestInteger(hubProductID)+`)`)
	expectDedicatedHubMigrationStatementRejection(t, tx, "INSERT INTO product_variants(product_id, hub_variant_specification) VALUES (1, '{\"front_hub\":{}}'::jsonb)")

	expectDedicatedHubMigrationStatementRejection(t, tx, downMigration)
	if _, err := tx.ExecContext(t.Context(), "DELETE FROM product_variants WHERE product_id = $1", hubProductID); err != nil {
		t.Fatalf("remove fixture hub SKUs before guarded rollback: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "DELETE FROM products WHERE id = $1", hubProductID); err != nil {
		t.Fatalf("remove fixture hub data before guarded rollback: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), downMigration); err != nil {
		t.Fatalf("roll back dedicated hub migration after removing hub data: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), upMigration); err != nil {
		t.Fatalf("reapply dedicated hub migration after rollback: %v", err)
	}
}

func TestDedicatedHubMigrationRejectsConflictingExistingIdentityInPostgreSQL(t *testing.T) {
	for _, scenario := range []struct {
		name  string
		setup string
	}{
		{
			name:  "existing hub category slug",
			setup: "INSERT INTO product_categories(id, parent_id, name, slug, depth, is_enabled) VALUES (975, 621, 'Custom category', 'hub', 2, TRUE)",
		},
		{
			name: "existing hub product type",
			setup: `ALTER TABLE products DROP CONSTRAINT products_dedicated_product_type_allowed_check;
UPDATE products SET product_type = 'hub' WHERE id = 1`,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			tx := createDedicatedHubProductMigrationTransaction(t)
			if _, err := tx.ExecContext(t.Context(), scenario.setup); err != nil {
				t.Fatalf("prepare conflicting legacy identity: %v", err)
			}
			expectDedicatedHubMigrationStatementRejection(t, tx, readMigrationFile(t, "451_add_dedicated_hub_product_and_sku_specifications.up.sql"))
			var hubColumnExists bool
			if err := tx.QueryRowContext(t.Context(), `
SELECT EXISTS (
    SELECT 1 FROM pg_attribute
    WHERE attrelid = 'products'::regclass AND attname = 'hub_specification' AND NOT attisdropped
)`).Scan(&hubColumnExists); err != nil || hubColumnExists {
				t.Fatalf("conflicting identity partially installed the hub schema: exists=%t err=%v", hubColumnExists, err)
			}
		})
	}
}

func createDedicatedHubProductMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createIsolatedCarbonRimSpecificationMigrationTransaction(t)
	_, err := tx.ExecContext(t.Context(), `
CREATE TEMP TABLE product_categories (
    id BIGSERIAL PRIMARY KEY,
    parent_id BIGINT REFERENCES product_categories(id),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    depth INTEGER NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_enabled BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
) ON COMMIT DROP;
CREATE TEMP TABLE product_category_translations (
    product_category_id BIGINT REFERENCES product_categories(id),
    locale TEXT,
    name TEXT,
    description TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    UNIQUE(product_category_id, locale)
) ON COMMIT DROP;
CREATE TEMP TABLE quick_buy_step_product_categories (
    product_category_id BIGINT REFERENCES product_categories(id)
) ON COMMIT DROP;
ALTER TABLE products
    ADD COLUMN product_type TEXT NOT NULL DEFAULT '',
    ADD COLUMN product_category_id BIGINT REFERENCES product_categories(id),
    ADD COLUMN brand_id BIGINT,
    ADD COLUMN carbon_rim_specification JSONB,
    ADD COLUMN bicycle_tire_specification JSONB,
    ADD COLUMN wheelset_specification JSONB,
    ADD COLUMN spoke_specification JSONB,
    ADD CONSTRAINT products_dedicated_product_type_allowed_check CHECK (product_type IN ('', 'carbon_rim', 'bicycle_tire', 'wheelset', 'spoke')),
    ADD CONSTRAINT products_carbon_rim_type_and_specification_check CHECK (TRUE),
    ADD CONSTRAINT products_bicycle_tire_type_and_specification_check CHECK (TRUE),
    ADD CONSTRAINT products_wheelset_type_and_specification_check CHECK (TRUE),
    ADD CONSTRAINT products_spoke_type_and_specification_check CHECK (TRUE);
ALTER TABLE product_variants
    ADD COLUMN product_id BIGINT REFERENCES products(id),
    ADD COLUMN deleted_at TIMESTAMPTZ;
INSERT INTO product_categories(id, name, slug, depth, is_enabled)
VALUES (317, 'Wheel Components', 'wheel-components', 1, TRUE), (621, 'Other', 'other', 1, TRUE);
`)
	if err != nil {
		t.Fatalf("prepare product catalog migration fixture: %v", err)
	}
	if _, err := tx.ExecContext(t.Context(), "SET LOCAL search_path TO public, pg_temp"); err != nil {
		t.Fatalf("configure product catalog migration search path: %v", err)
	}
	return tx
}

func expectDedicatedHubMigrationStatementRejection(t *testing.T, tx *sql.Tx, statement string) {
	t.Helper()
	const savepointName = "expected_dedicated_hub_migration_rejection"
	if _, err := tx.ExecContext(t.Context(), "SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), statement); err == nil {
		t.Fatalf("expected dedicated hub migration contract to reject statement %q", statement)
	}
	if _, err := tx.ExecContext(t.Context(), "ROLLBACK TO SAVEPOINT "+savepointName); err != nil {
		t.Fatal(err)
	}
}

func formatDedicatedHubMigrationTestInteger(value int64) string {
	return fmt.Sprintf("%d", value)
}

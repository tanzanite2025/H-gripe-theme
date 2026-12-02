package migrations_test

import (
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func createFullSchemaHubSalesVariantMigrationVerificationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	databaseURL := os.Getenv("HUB_SALES_VARIANT_MIGRATION_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("a dedicated migration-456 restore database is required")
	}
	parsedURL, err := url.Parse(databaseURL)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(strings.TrimPrefix(parsedURL.Path, "/"), "hub_sku_457_verification"), "only a dedicated disposable restore database is allowed")
	database, err := sql.Open("postgres", databaseURL)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	transaction, err := database.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = transaction.Rollback() })
	var version int
	require.NoError(t, transaction.QueryRowContext(t.Context(), "SELECT version FROM schema_migrations WHERE NOT dirty").Scan(&version))
	require.Equal(t, 456, version)
	return transaction
}

func insertLegacyFrontHubForIndependentSalesVariantMigrationTest(t *testing.T, transaction *sql.Tx, duplicateVariant bool) (int64, int64) {
	t.Helper()
	var productID, variantID int64
	require.NoError(t, transaction.QueryRowContext(t.Context(), `INSERT INTO products(name,slug,price_minor,locale,product_type,product_category_id,merchant_product_identifier,manufacturer_product_identifier,standard_product_identifier,hub_specification)
VALUES ('Migration fixture','migration-457-isolated-fixture',18500,'en','hub',(SELECT id FROM product_categories WHERE slug='hub'),'MERCHANT-457','FACTORY-457','4006381333931',
'{"schema_version":1,"sales_unit":"front_hub","model":"Reviewed legacy model","riding_uses":["road"],"front_hub":{"material":"aluminum","bearing_type":"cartridge"}}') RETURNING id`).Scan(&productID))
	legacy := `{"schema_version":2,"front_hub":{"axle_interface_standard_codes":["front_ta_12x100"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend","weight_g":140}}`
	require.NoError(t, transaction.QueryRowContext(t.Context(), `INSERT INTO product_variants(product_id,sku,currency,price_minor,stock,is_default,hub_variant_specification) VALUES ($1,'MIGRATION-457-FRONT','USD',18500,7,true,$2::jsonb) RETURNING id`, productID, legacy).Scan(&variantID))
	if duplicateVariant {
		_, err := transaction.ExecContext(t.Context(), `INSERT INTO product_variants(product_id,sku,currency,price_minor,stock,hub_variant_specification) VALUES ($1,'MIGRATION-457-FRONT-28','USD',19500,3,$2::jsonb)`, productID, strings.Replace(legacy, `"spoke_hole_count":24`, `"spoke_hole_count":28`, 1))
		require.NoError(t, err)
	}
	return productID, variantID
}

func TestIndependentHubSalesVariantMigrationPreservesNonemptyDataAndAcceptsMixedConfigurations(t *testing.T) {
	transaction := createFullSchemaHubSalesVariantMigrationVerificationTransaction(t)
	productID, variantID := insertLegacyFrontHubForIndependentSalesVariantMigrationTest(t, transaction, false)
	_, err := transaction.ExecContext(t.Context(), readMigrationFile(t, "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.up.sql"))
	require.NoError(t, err)
	var series, unit, model, material, mpn, gtin string
	var stock int
	var price int64
	require.NoError(t, transaction.QueryRowContext(t.Context(), `SELECT owner.hub_specification->>'series_name',variant.hub_variant_specification->>'sales_unit',variant.hub_variant_specification->>'model',variant.hub_variant_specification->'front_hub'->>'material',variant.manufacturer_product_identifier,variant.standard_product_identifier,variant.stock,variant.price_minor FROM products owner JOIN product_variants variant ON variant.product_id=owner.id WHERE variant.id=$1`, variantID).Scan(&series, &unit, &model, &material, &mpn, &gtin, &stock, &price))
	require.Equal(t, "Reviewed legacy model", series)
	require.Equal(t, "front_hub", unit)
	require.Equal(t, series, model)
	require.Equal(t, "aluminum", material)
	require.Equal(t, "FACTORY-457", mpn)
	require.Equal(t, "4006381333931", gtin)
	require.Equal(t, 7, stock)
	require.EqualValues(t, 18500, price)
	for _, specification := range []string{
		`{"schema_version":3,"sales_unit":"rear_hub","model":"Rear","riding_uses":["road"],"rear_hub":{"axle_interface_standard_codes":["rear_ta_12x142"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend","drive_interface":"freehub","freehub_body":"HG"}}`,
		`{"schema_version":3,"sales_unit":"hubset","model":"Set","riding_uses":["road"],"front_hub":{"axle_interface_standard_codes":["front_ta_12x100"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend"},"rear_hub":{"axle_interface_standard_codes":["rear_ta_12x142"],"brake_interface":"center_lock","spoke_hole_count":24,"spoke_head_style":"j_bend","drive_interface":"freehub","freehub_body":"HG"}}`,
	} {
		_, err = transaction.ExecContext(t.Context(), `INSERT INTO product_variants(product_id,sku,currency,price_minor,hub_variant_specification) VALUES ($1,'MIGRATION-457-'||($2::jsonb->>'sales_unit'),'USD',25000,$2::jsonb)`, productID, specification)
		require.NoError(t, err)
	}
	_, err = transaction.ExecContext(t.Context(), `UPDATE products SET status='active' WHERE id=$1;`, productID)
	require.NoError(t, err)
	_, err = transaction.ExecContext(t.Context(), `UPDATE product_variants SET stock=5 WHERE product_id=$1;`, productID)
	require.NoError(t, err)
	queryDatabase, err := gorm.Open(postgres.New(postgres.Config{Conn: transaction}), &gorm.Config{})
	require.NoError(t, err)
	products, count, err := repository.NewProductRepository(queryDatabase).ListQuickBuyCandidates(repository.ProductQuickBuyCandidateQuery{Locale: "en", Limit: 10, SpecFilters: map[string][]string{"front_axle": {"front_ta_12x100"}, "rear_axle": {"rear_ta_12x142"}}})
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, products, 1)
	require.Len(t, products[0].Variants, 1)
	require.Equal(t, product.HubSalesUnitHubset, products[0].Variants[0].HubVariantSpecification.SalesUnit)
	for _, statement := range []string{
		`UPDATE product_variants SET standard_product_identifier='4006381333932' WHERE id=` + formatDedicatedHubMigrationTestInteger(variantID),
		`UPDATE product_variants SET hub_variant_specification=jsonb_set(hub_variant_specification,'{sales_unit}','"rear_hub"') WHERE id=` + formatDedicatedHubMigrationTestInteger(variantID),
		`UPDATE products SET hub_specification=hub_specification||'{"sales_unit":"front_hub"}' WHERE id=` + formatDedicatedHubMigrationTestInteger(productID),
		readMigrationFile(t, "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.down.sql"),
	} {
		expectDedicatedHubMigrationStatementRejection(t, transaction, statement)
	}
}

func TestIndependentHubSalesVariantMigrationRejectsAmbiguousIdentifiersWithoutPartialSchemaChanges(t *testing.T) {
	transaction := createFullSchemaHubSalesVariantMigrationVerificationTransaction(t)
	insertLegacyFrontHubForIndependentSalesVariantMigrationTest(t, transaction, true)
	expectDedicatedHubMigrationStatementRejection(t, transaction, readMigrationFile(t, "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.up.sql"))
	var columns int
	require.NoError(t, transaction.QueryRowContext(t.Context(), `SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='product_variants' AND column_name='manufacturer_product_identifier'`).Scan(&columns))
	require.Zero(t, columns)
}

func TestIndependentHubSalesVariantMigrationCanDowngradeAndReapplyOnlyWhenEmpty(t *testing.T) {
	transaction := createFullSchemaHubSalesVariantMigrationVerificationTransaction(t)
	for _, filename := range []string{"457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.up.sql", "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.down.sql", "457_move_hub_sales_units_and_position_facts_to_independent_sales_variants.up.sql"} {
		_, err := transaction.ExecContext(t.Context(), readMigrationFile(t, filename))
		require.NoError(t, err, filename)
	}
}

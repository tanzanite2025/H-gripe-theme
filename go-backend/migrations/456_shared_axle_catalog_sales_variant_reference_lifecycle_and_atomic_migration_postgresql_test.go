package migrations_test

import (
	"database/sql"
	"testing"
)

func createSharedAxleCatalogSalesVariantMigrationTransaction(t *testing.T) *sql.Tx {
	t.Helper()
	tx := createBicycleAxleInterfaceStandardCatalogMigrationTransaction(t)
	for _, filename := range []string{"453_create_bicycle_axle_interface_standard_catalog.up.sql", "455_unify_frame_and_fork_fitment_with_axle_interface_standards.up.sql"} {
		if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, filename)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.ExecContext(t.Context(), `
ALTER TABLE products ADD COLUMN product_type TEXT, ADD COLUMN hub_specification JSONB, ADD COLUMN wheelset_specification JSONB;
ALTER TABLE product_variants ADD COLUMN product_id BIGINT, ADD COLUMN hub_variant_specification JSONB;
INSERT INTO products(id,product_type,hub_specification) VALUES (100,'hub','{"sales_unit":"front_hub"}'),(101,'wheelset',NULL);
INSERT INTO bicycle_axle_interface_standards(standard_code,display_name,position,axle_type,hub_over_locknut_dimension_mm,dropout_interface_diameter_mm)
VALUES ('front_ta_12x100','Same label','front','thru_axle',100,12),('front_ta_15x100','Same label','front','thru_axle',100,15),('rear_ta_12x142','Rear','rear','thru_axle',142,12);
INSERT INTO bicycle_axle_interface_standard_sources(standard_id,source_type,publisher_name,document_title,source_url,reviewed_fields,review_status,verified_at,verified_by_user_id)
SELECT id,'manufacturer_document','Test manufacturer','Dimensions','https://example.invalid/test.pdf','["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]','verified',NOW(),1 FROM bicycle_axle_interface_standards;
UPDATE bicycle_axle_interface_standards SET lifecycle_status='active';
SET CONSTRAINTS ALL IMMEDIATE;
`); err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestSharedAxleCatalogSalesVariantMigrationValidatesPositionLifecycleEvidenceAndDeletion(t *testing.T) {
	tx := createSharedAxleCatalogSalesVariantMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), readMigrationFile(t, "456_bind_hub_and_wheelset_sales_variant_axle_codes_to_shared_catalog.up.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO product_variants(id,product_id,wheelset_variant_specification) VALUES (100,101,'{"schema_version":2,"front_wheel":{"axle_interface_standard_codes":["front_ta_12x100","front_ta_15x100"]},"rear_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]}}')`); err != nil {
		t.Fatal(err)
	}
	for _, specification := range []string{
		`{"schema_version":2,"front_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]},"rear_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]}}`,
		`{"schema_version":2,"front_wheel":{"axle_interface_standard_codes":["front_ta_12x100","front_ta_12x100"]},"rear_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]}}`,
		`{"schema_version":2,"front_wheel":{"axle_interface_standard_codes":["unknown"]},"rear_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]}}`,
		`{"schema_version":2,"front_wheel":{"axle_standard":"12x100"},"rear_wheel":{"axle_interface_standard_codes":["rear_ta_12x142"]}}`,
	} {
		expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `INSERT INTO product_variants(product_id,wheelset_variant_specification) VALUES (101,'`+specification+`')`)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `DELETE FROM bicycle_axle_interface_standards WHERE standard_code='front_ta_12x100'`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE bicycle_axle_interface_standards SET standard_code='renamed' WHERE standard_code='front_ta_12x100'`)
	if _, err := tx.ExecContext(t.Context(), `UPDATE bicycle_axle_interface_standards SET lifecycle_status='retired' WHERE standard_code='front_ta_12x100'; UPDATE product_variants SET wheelset_variant_specification=wheelset_variant_specification WHERE id=100`); err != nil {
		t.Fatalf("existing retired reference must remain editable: %v", err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `INSERT INTO product_variants(product_id,wheelset_variant_specification) SELECT product_id,wheelset_variant_specification FROM product_variants WHERE id=100`)
	if _, err := tx.ExecContext(t.Context(), `UPDATE bicycle_axle_interface_standards SET lifecycle_status='withdrawn' WHERE standard_code='front_ta_15x100'`); err != nil {
		t.Fatal(err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `UPDATE product_variants SET wheelset_variant_specification=wheelset_variant_specification WHERE id=100`)
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, readMigrationFile(t, "456_bind_hub_and_wheelset_sales_variant_axle_codes_to_shared_catalog.down.sql"))
}

func TestSharedAxleCatalogSalesVariantMigrationRejectsLegacyLabelsWithoutPartialSchemaWrites(t *testing.T) {
	tx := createSharedAxleCatalogSalesVariantMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `INSERT INTO product_variants(product_id,hub_variant_specification) VALUES (100,'{"front_hub":{"axle_standard":"12x100 mm"}}')`); err != nil {
		t.Fatal(err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, readMigrationFile(t, "456_bind_hub_and_wheelset_sales_variant_axle_codes_to_shared_catalog.up.sql"))
	var count int
	if err := tx.QueryRowContext(t.Context(), `SELECT count(*) FROM pg_attribute WHERE attrelid='product_variants'::regclass AND attname='wheelset_variant_specification' AND NOT attisdropped`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed migration partially changed the SKU schema: count=%d, error=%v", count, err)
	}
}

func TestSharedAxleCatalogMigrationRejectsLegacyQuestionnaireFiltersAndProtectsTheirCatalogReferences(t *testing.T) {
	tx := createSharedAxleCatalogSalesVariantMigrationTransaction(t)
	if _, err := tx.ExecContext(t.Context(), `CREATE TEMP TABLE wheelset_fit_question_options(id BIGINT PRIMARY KEY,product_filter_effects JSONB);
INSERT INTO wheelset_fit_question_options VALUES(1,'{"spec_filters":{"front_axle":["12x100"]}}')`); err != nil {
		t.Fatal(err)
	}
	up := readMigrationFile(t, "456_bind_hub_and_wheelset_sales_variant_axle_codes_to_shared_catalog.up.sql")
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, up)
	if _, err := tx.ExecContext(t.Context(), `UPDATE wheelset_fit_question_options SET product_filter_effects='{"spec_filters":{"front_axle":["front_ta_12x100"]}}'`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(t.Context(), up); err != nil {
		t.Fatal(err)
	}
	expectBicycleAxleInterfaceStandardMigrationStatementRejection(t, tx, `DELETE FROM bicycle_axle_interface_standards WHERE standard_code='front_ta_12x100'`)
}

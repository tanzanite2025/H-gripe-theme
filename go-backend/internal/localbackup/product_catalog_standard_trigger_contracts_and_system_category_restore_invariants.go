package localbackup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/lib/pq"
)

// Version 13 includes the dedicated carbon spoke category and binding.
const productCatalogStandardWriteGuardVersion = 13

// These exact bodies come from migrations 432, 439, 440, 442, 444, 445, 465, 466, 475 and 478. Only surrounding
// whitespace and CRLF line endings are normalized; names alone never approve a function body.
const productCatalogSystemCategoryIdentityProtectionFunctionBody = `DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spoke-repair-kits',
        'spokes',
        'spoke-nipples',
        'carbon-spokes',
        'hub'
    ];
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = ANY(protected_system_category_slugs) THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'System product category % cannot be deleted', OLD.slug USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'System product category % identity cannot be changed', OLD.slug USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = ANY(protected_system_category_slugs) AND NOT NEW.is_enabled THEN
        RAISE EXCEPTION 'System product category % must remain enabled', NEW.slug USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogSystemCategoryPathValidationFunctionBody = `DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spoke-repair-kits',
        'spokes',
        'spoke-nipples',
        'carbon-spokes',
        'hub'
    ];
    invalid_system_category_slug TEXT;
BEGIN
    WITH RECURSIVE system_category_paths AS (
        SELECT
            category.id AS category_id,
            category.id AS ancestor_id,
            category.parent_id AS ancestor_parent_id,
            category.depth AS ancestor_depth,
            category.is_enabled AS ancestor_enabled,
            ARRAY[category.id] AS ancestor_ids,
            1 AS path_length,
            TRUE AS edges_valid
        FROM product_categories category
        WHERE category.slug = ANY(protected_system_category_slugs)

        UNION ALL

        SELECT
            path.category_id,
            parent.id,
            parent.parent_id,
            parent.depth,
            parent.is_enabled,
            path.ancestor_ids || parent.id,
            path.path_length + 1,
            path.edges_valid AND path.ancestor_depth = parent.depth + 1
        FROM system_category_paths path
        JOIN product_categories parent ON parent.id = path.ancestor_parent_id
        WHERE path.path_length <= 5
          AND NOT parent.id = ANY(path.ancestor_ids)
    ), valid_system_category_paths AS (
        SELECT category_id
        FROM system_category_paths
        GROUP BY category_id
        HAVING BOOL_AND(ancestor_enabled)
           AND BOOL_AND(edges_valid)
           AND BOOL_OR(ancestor_parent_id IS NULL AND ancestor_depth = 1 AND path_length BETWEEN 1 AND 5)
    )
    SELECT category.slug INTO invalid_system_category_slug
    FROM product_categories category
    LEFT JOIN valid_system_category_paths path ON path.category_id = category.id
    WHERE category.slug = ANY(protected_system_category_slugs)
      AND path.category_id IS NULL
    LIMIT 1;

    IF invalid_system_category_slug IS NOT NULL THEN
        RAISE EXCEPTION 'System product category % must remain on a complete enabled category path no deeper than five levels', invalid_system_category_slug USING ERRCODE = '23514';
    END IF;

    RETURN NULL;
END`

const productCatalogSystemCategoryHierarchyWriteSerializationFunctionBody = `BEGIN
    PERFORM pg_advisory_xact_lock(179002);
    RETURN NULL;
END`

const productCatalogCarbonRimProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'carbon_rim' OR OLD.product_type = 'carbon_rim') THEN
        RAISE EXCEPTION 'Dedicated carbon_rim product type is immutable' USING ERRCODE = '23514';
    END IF;
    SELECT slug INTO category_slug FROM product_categories WHERE id = NEW.product_category_id;
    IF NEW.product_type = 'carbon_rim' AND category_slug IS DISTINCT FROM 'carbon-rim' THEN
        RAISE EXCEPTION 'carbon_rim products must belong to the carbon-rim system category' USING ERRCODE = '23514';
    END IF;
    IF NEW.product_type <> 'carbon_rim' AND category_slug = 'carbon-rim' THEN
        RAISE EXCEPTION 'carbon-rim is reserved for dedicated carbon_rim products' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END`

const productCatalogBicycleTireProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'bicycle_tire' OR OLD.product_type = 'bicycle_tire') THEN
        RAISE EXCEPTION 'Dedicated bicycle_tire product type is immutable' USING ERRCODE = '23514';
    END IF;

    IF NEW.product_type = 'bicycle_tire' THEN
        SELECT slug INTO category_slug
        FROM product_categories
        WHERE id = NEW.product_category_id;

        IF category_slug IS DISTINCT FROM 'tire' THEN
            RAISE EXCEPTION 'bicycle_tire products must belong to the tire category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END`

const productCatalogWheelsetProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'wheelset' OR OLD.product_type = 'wheelset') THEN
        RAISE EXCEPTION 'Dedicated wheelset product type is immutable' USING ERRCODE = '23514';
    END IF;

    IF NEW.product_type = 'wheelset' THEN
        SELECT slug, is_enabled INTO category_slug, category_enabled
        FROM product_categories
        WHERE id = NEW.product_category_id;

        IF category_slug IS DISTINCT FROM 'wheelset' OR category_enabled IS DISTINCT FROM TRUE THEN
            RAISE EXCEPTION 'wheelset products must belong to the enabled wheelset system category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END`

const productCatalogRejectProductBindingToUnimplementedSpokesCategoryFunctionBody = `DECLARE
    category_slug TEXT;
BEGIN
    SELECT slug INTO category_slug
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF category_slug = 'spokes' THEN
        RAISE EXCEPTION 'spokes products require the dedicated spoke product type, which is not implemented yet' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogSpokeProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'spoke' OR OLD.product_type = 'spoke') THEN
        RAISE EXCEPTION 'Dedicated spoke product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'spoke' THEN
        IF category_slug IS DISTINCT FROM 'spokes' OR category_enabled IS DISTINCT FROM TRUE THEN
            RAISE EXCEPTION 'spoke products must belong to the enabled spokes system category' USING ERRCODE = '23514';
        END IF;
    ELSIF category_slug = 'spokes' THEN
        RAISE EXCEPTION 'spokes is reserved for dedicated spoke products' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogCarbonSpokeProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'carbon_spoke' OR OLD.product_type = 'carbon_spoke') THEN
        RAISE EXCEPTION 'Dedicated carbon spoke product type is immutable' USING ERRCODE = '23514';
    END IF;

    IF NEW.product_type = 'carbon_spoke' THEN
        SELECT slug, is_enabled INTO category_slug, category_enabled
        FROM product_categories
        WHERE id = NEW.product_category_id;

        IF category_slug IS DISTINCT FROM 'carbon-spokes' OR category_enabled IS DISTINCT FROM TRUE THEN
            RAISE EXCEPTION 'carbon spoke products must belong to the enabled carbon-spokes system category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END`

const productCatalogSpokeNippleProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'spoke_nipple' OR OLD.product_type = 'spoke_nipple') THEN
        RAISE EXCEPTION 'Dedicated spoke nipple product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'spoke_nipple' THEN
        IF category_slug IS DISTINCT FROM 'spoke-nipples' OR category_enabled IS DISTINCT FROM TRUE THEN
            RAISE EXCEPTION 'spoke nipple products must belong to the enabled spoke-nipples system category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END`

const productCatalogHubProductTypeAndCategoryBindingFunctionBody = `DECLARE category_slug TEXT; category_enabled BOOLEAN;
BEGIN
    IF TG_OP='UPDATE' AND NEW.product_type IS DISTINCT FROM OLD.product_type AND (NEW.product_type='hub' OR OLD.product_type='hub') THEN
        RAISE EXCEPTION 'Dedicated hub product type is immutable' USING ERRCODE='23514';
    END IF;
    SELECT slug,is_enabled INTO category_slug,category_enabled FROM product_categories WHERE id=NEW.product_category_id;
    IF NEW.product_type='hub' AND (category_slug IS DISTINCT FROM 'hub' OR category_enabled IS DISTINCT FROM TRUE) THEN
        RAISE EXCEPTION 'hub products must belong to the enabled hub system category' USING ERRCODE='23514';
    ELSIF NEW.product_type<>'hub' AND category_slug='hub' THEN
        RAISE EXCEPTION 'hub is reserved for dedicated hub products' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END`

const productCatalogHubVariantSpecificationBindingFunctionBody = `DECLARE
    owner_type TEXT;
    specification JSONB;
    sales_unit TEXT;
    position_name TEXT;
    configuration JSONB;
    geometry JSONB;
    field_name TEXT;
    field_value TEXT;
    maximum NUMERIC;
    checksum INTEGER;
    digit_index INTEGER;
BEGIN
    SELECT product_type INTO owner_type FROM products WHERE id=NEW.product_id;
    IF TG_OP='UPDATE' THEN
        IF OLD.product_id IS DISTINCT FROM NEW.product_id AND (owner_type='hub' OR EXISTS (SELECT 1 FROM products WHERE id=OLD.product_id AND product_type='hub')) THEN
            RAISE EXCEPTION 'existing hub SKU owner is immutable' USING ERRCODE='23514';
        END IF;
        IF owner_type='hub' AND OLD.hub_variant_specification->'schema_version'='3'::jsonb
           AND ((OLD.hub_variant_specification - 'model' - 'riding_uses') #- '{front_hub,weight_g}' #- '{rear_hub,weight_g}' #- '{front_hub,axle_interface_standard_codes}' #- '{rear_hub,axle_interface_standard_codes}')
           IS DISTINCT FROM ((NEW.hub_variant_specification - 'model' - 'riding_uses') #- '{front_hub,weight_g}' #- '{rear_hub,weight_g}' #- '{front_hub,axle_interface_standard_codes}' #- '{rear_hub,axle_interface_standard_codes}') THEN
            RAISE EXCEPTION 'existing hub SKU mechanical identity is immutable; add a new SKU' USING ERRCODE='23514';
        END IF;
    END IF;
    IF owner_type IS DISTINCT FROM 'hub' THEN
        IF NEW.hub_variant_specification IS NOT NULL OR NEW.manufacturer_product_identifier<>'' OR NEW.standard_product_identifier<>'' THEN
            RAISE EXCEPTION 'hub SKU specifications and identifiers require a hub product' USING ERRCODE='23514';
        END IF;
        RETURN NEW;
    END IF;
    specification:=NEW.hub_variant_specification;
    IF specification IS NULL OR jsonb_typeof(specification) IS DISTINCT FROM 'object'
       OR specification->'schema_version' IS DISTINCT FROM '3'::jsonb
       OR specification - 'schema_version' - 'sales_unit' - 'model' - 'riding_uses' - 'front_hub' - 'rear_hub'<>'{}'::jsonb
       OR jsonb_typeof(specification->'model') IS DISTINCT FROM 'string'
       OR NULLIF(BTRIM(specification->>'model'),'') IS NULL OR octet_length(specification->>'model')>160
       OR NOT is_valid_hub_product_riding_uses(specification->'riding_uses') THEN
        RAISE EXCEPTION 'hub SKU requires schema_version 3, model, riding uses and supported fields' USING ERRCODE='23514';
    END IF;
    sales_unit:=specification->>'sales_unit';
    IF sales_unit IS NULL OR sales_unit NOT IN ('front_hub','rear_hub','hubset')
       OR (sales_unit IN ('front_hub','hubset') AND jsonb_typeof(specification->'front_hub') IS DISTINCT FROM 'object')
       OR (sales_unit IN ('rear_hub','hubset') AND jsonb_typeof(specification->'rear_hub') IS DISTINCT FROM 'object')
       OR (sales_unit='front_hub' AND specification ? 'rear_hub')
       OR (sales_unit='rear_hub' AND specification ? 'front_hub') THEN
        RAISE EXCEPTION 'hub SKU positions must match its own sales_unit' USING ERRCODE='23514';
    END IF;
    IF NEW.manufacturer_product_identifier<>BTRIM(NEW.manufacturer_product_identifier) OR NEW.standard_product_identifier<>BTRIM(NEW.standard_product_identifier) THEN
        RAISE EXCEPTION 'hub SKU identifiers must be normalized' USING ERRCODE='23514';
    END IF;
    IF NEW.standard_product_identifier<>'' THEN
        field_value:=NEW.standard_product_identifier;
        IF field_value !~ '^[0-9]+$' OR length(field_value) NOT IN (8,12,13,14) THEN
            RAISE EXCEPTION 'hub SKU GTIN requires 8, 12, 13 or 14 digits' USING ERRCODE='23514';
        END IF;
        checksum:=0;
        FOR digit_index IN 1..length(field_value) LOOP
            checksum:=checksum+substring(field_value,digit_index,1)::INTEGER * CASE WHEN (length(field_value)-digit_index)%2=1 THEN 3 ELSE 1 END;
        END LOOP;
        IF checksum%10<>0 THEN RAISE EXCEPTION 'hub SKU GTIN check digit is invalid' USING ERRCODE='23514'; END IF;
    END IF;
    FOREACH position_name IN ARRAY ARRAY['front_hub','rear_hub'] LOOP
        IF NOT specification ? position_name THEN CONTINUE; END IF;
        configuration:=specification->position_name;
        IF configuration - ARRAY['axle_interface_standard_codes','brake_interface','spoke_hole_count','spoke_hole_distribution','spoke_head_style','spoke_hole_diameter_mm','weight_g','drive_interface','freehub_body','material','bearing_type','spoke_flange_geometry']<>'{}'::jsonb
           OR COALESCE(configuration->>'brake_interface','') NOT IN ('6_bolt','center_lock','rim_brake','no_disc_mount','other')
           OR COALESCE(configuration->>'spoke_head_style','') NOT IN ('j_bend','straight_pull','other')
           OR jsonb_typeof(configuration->'spoke_hole_count') IS DISTINCT FROM 'number'
           OR COALESCE(configuration->>'spoke_hole_count','') !~ '^[0-9]+$' THEN
            RAISE EXCEPTION 'hub SKU position has missing, unknown or unsupported mechanical fields' USING ERRCODE='23514';
        END IF;
        IF (configuration->>'spoke_hole_count')::NUMERIC NOT BETWEEN 1 AND 128 THEN
            RAISE EXCEPTION 'hub SKU spoke hole count is outside 1-128' USING ERRCODE='23514';
        END IF;
        IF configuration ? 'spoke_hole_distribution' AND COALESCE(configuration->>'spoke_hole_distribution','') NOT IN ('uniform','paired','2-to-1','g3','other') THEN
            RAISE EXCEPTION 'hub SKU spoke distribution is unsupported' USING ERRCODE='23514';
        END IF;
        FOREACH field_name IN ARRAY ARRAY['material','bearing_type'] LOOP
            IF configuration ? field_name AND (jsonb_typeof(configuration->field_name) IS DISTINCT FROM 'string' OR octet_length(configuration->>field_name)>120) THEN
                RAISE EXCEPTION 'hub SKU material or bearing fact is invalid' USING ERRCODE='23514';
            END IF;
        END LOOP;
        FOREACH field_name IN ARRAY ARRAY['spoke_hole_diameter_mm','weight_g'] LOOP
            IF configuration ? field_name THEN
                IF jsonb_typeof(configuration->field_name) IS DISTINCT FROM 'number' OR (configuration->>field_name)::NUMERIC<=0
                   OR (field_name='spoke_hole_diameter_mm' AND (configuration->>field_name)::NUMERIC>10) THEN
                    RAISE EXCEPTION 'hub SKU measurement is invalid' USING ERRCODE='23514';
                END IF;
            END IF;
        END LOOP;
        IF configuration ? 'spoke_flange_geometry' THEN
            geometry:=configuration->'spoke_flange_geometry';
            IF jsonb_typeof(geometry) IS DISTINCT FROM 'object' OR geometry - ARRAY['left_flange_distance_from_center_mm','right_flange_distance_from_center_mm','left_flange_pcd_mm','right_flange_pcd_mm']<>'{}'::jsonb THEN
                RAISE EXCEPTION 'hub SKU flange geometry requires four supported measurements' USING ERRCODE='23514';
            END IF;
            FOREACH field_name IN ARRAY ARRAY['left_flange_distance_from_center_mm','right_flange_distance_from_center_mm','left_flange_pcd_mm','right_flange_pcd_mm'] LOOP
                maximum:=CASE WHEN field_name LIKE '%pcd_mm' THEN 150 ELSE 100 END;
                IF jsonb_typeof(geometry->field_name) IS DISTINCT FROM 'number' OR (geometry->>field_name)::NUMERIC<=0 OR (geometry->>field_name)::NUMERIC>maximum THEN
                    RAISE EXCEPTION 'hub SKU flange measurements are incomplete or invalid' USING ERRCODE='23514';
                END IF;
            END LOOP;
        END IF;
        IF position_name='front_hub' AND configuration ?| ARRAY['drive_interface','freehub_body'] THEN
            RAISE EXCEPTION 'front hub SKU cannot contain rear drive fields' USING ERRCODE='23514';
        END IF;
        IF position_name='rear_hub' THEN
            field_value:=configuration->>'drive_interface';
            IF field_value IS NULL OR field_value NOT IN ('freehub','freewheel','fixed','single_speed','internal_gear','other')
               OR (field_value='freehub' AND (jsonb_typeof(configuration->'freehub_body') IS DISTINCT FROM 'string' OR NULLIF(BTRIM(configuration->>'freehub_body'),'') IS NULL OR octet_length(configuration->>'freehub_body')>120))
               OR (field_value<>'freehub' AND configuration ? 'freehub_body') THEN
                RAISE EXCEPTION 'rear hub SKU drive interface and freehub body must agree' USING ERRCODE='23514';
            END IF;
        END IF;
    END LOOP;
    RETURN NEW;
END`

type productCatalogApprovedStandardTriggerContract struct {
	Table, Name, UpdatedColumns, FunctionBody        string
	TriggerType                                      int
	ConstraintTrigger, Deferrable, InitiallyDeferred bool
}

func productCatalogApprovedStandardTriggerContracts() []productCatalogApprovedStandardTriggerContract {
	return []productCatalogApprovedStandardTriggerContract{
		{"product_variants", "require_sales_variant_axle_interface_catalog_references", "hub_variant_specification,product_id,wheelset_variant_specification", productCatalogSalesVariantAxleInterfaceReferenceFunctionBody, 23, false, false, false},
		{"product_categories", "serialize_product_category_hierarchy_writes", "", productCatalogSystemCategoryHierarchyWriteSerializationFunctionBody, 30, false, false, false},
		{"product_categories", "protect_system_product_category_identity_and_enabled_state", "", productCatalogSystemCategoryIdentityProtectionFunctionBody, 31, false, false, false},
		{"product_categories", "validate_system_product_category_paths", "", productCatalogSystemCategoryPathValidationFunctionBody, 29, true, true, true},
		{"products", "require_carbon_rim_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogCarbonRimProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_bicycle_tire_product_type_and_tire_category", "product_category_id,product_type", productCatalogBicycleTireProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_wheelset_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogWheelsetProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_spoke_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogSpokeProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_carbon_spoke_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogCarbonSpokeProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_spoke_nipple_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogSpokeNippleProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"products", "require_hub_product_type_and_system_category_binding", "hub_specification,product_category_id,product_type", productCatalogHubProductTypeAndCategoryBindingFunctionBody, 23, false, false, false},
		{"product_variants", "require_hub_sku_specification_for_hub_products", "hub_variant_specification,manufacturer_product_identifier,product_id,standard_product_identifier", productCatalogHubVariantSpecificationBindingFunctionBody, 23, false, false, false},
	}
}

func validateProductCatalogStandardTriggersAndRejectUnregisteredRewriteRules(ctx context.Context, tx *sql.Tx) error {
	allowedTables := productCatalogAllowedTableNames()
	definitions, err := inspectModuleRecoveryDatabaseWriteSideEffectDefinitions(ctx, tx)
	if err != nil {
		return err
	}
	approved := map[string]productCatalogApprovedStandardTriggerContract{}
	for _, contract := range productCatalogApprovedStandardTriggerContracts() {
		approved[contract.Table+"/"+contract.Name] = contract
	}
	seen := map[string]bool{}
	for table, effects := range definitions {
		if !allowedTables[table] {
			continue
		}
		for _, effect := range effects {
			identity := table + "/" + effect.Name
			contract, exists := approved[identity]
			if !exists || effect.Kind != "trigger" || effect.Enabled != "O" || seen[identity] {
				return fmt.Errorf("product restore has an unregistered or altered write trigger/rewrite rule on %s", table)
			}
			var triggerType int
			var functionSchema, functionName, language, resultType, updatedColumns, body string
			var isConstraintTrigger, deferrable, initiallyDeferred, metadataAllowed bool
			err := tx.QueryRowContext(ctx, `SELECT t.tgtype::int, namespace.nspname, p.proname, language.lanname, p.prorettype::regtype::text,
COALESCE((SELECT string_agg(a.attname,',' ORDER BY a.attname) FROM unnest(t.tgattr::smallint[]) column_number JOIN pg_attribute a ON a.attrelid=t.tgrelid AND a.attnum=column_number),''), p.prosrc,
t.tgconstraint<>0, t.tgdeferrable, t.tginitdeferred,
t.tgnargs=0 AND octet_length(t.tgargs)=0 AND t.tgqual IS NULL AND t.tgoldtable IS NULL AND t.tgnewtable IS NULL
AND p.pronargs=0 AND p.prokind='f' AND NOT p.proretset AND NOT p.prosecdef AND NOT p.proleakproof AND p.provolatile='v' AND p.proparallel='u' AND p.proconfig IS NULL AND p.prosupport=0
FROM pg_trigger t JOIN pg_proc p ON p.oid=t.tgfoid JOIN pg_namespace namespace ON namespace.oid=p.pronamespace JOIN pg_language language ON language.oid=p.prolang
			WHERE t.tgrelid=to_regclass($1) AND t.tgname=$2 AND NOT t.tgisinternal`, "public."+table, effect.Name).Scan(&triggerType, &functionSchema, &functionName, &language, &resultType, &updatedColumns, &body, &isConstraintTrigger, &deferrable, &initiallyDeferred, &metadataAllowed)
			if err != nil {
				return err
			}
			body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
			if !metadataAllowed || triggerType != contract.TriggerType || isConstraintTrigger != contract.ConstraintTrigger || deferrable != contract.Deferrable || initiallyDeferred != contract.InitiallyDeferred || functionSchema != "public" || functionName != contract.Name || language != "plpgsql" || resultType != "trigger" || updatedColumns != contract.UpdatedColumns || body != contract.FunctionBody {
				return fmt.Errorf("product standard trigger function or execution contract differs on %s", table)
			}
			seen[identity] = true
		}
	}
	if len(seen) != len(approved) {
		return errors.New("product standard trigger contract is missing")
	}
	return nil
}

type productCatalogProtectedDedicatedSystemCategoryIdentities struct {
	CarbonRimID    int64
	BicycleTireID  int64
	WheelsetID     int64
	SpokesID       int64
	HubID          int64
	SpokeNipplesID int64
	CarbonSpokesID int64
}

func inspectProductCatalogRequiredDedicatedSystemCategoriesAndBindings(ctx context.Context, tx *sql.Tx) (productCatalogProtectedDedicatedSystemCategoryIdentities, error) {
	var identities productCatalogProtectedDedicatedSystemCategoryIdentities
	if err := tx.QueryRowContext(ctx, `
	WITH RECURSIVE required_system_categories(slug) AS (
	    VALUES ('wheelset'), ('wheel-components'), ('carbon-rim'), ('tire'), ('spoke-repair-kits'),
	           ('spokes'), ('spoke-nipples'), ('carbon-spokes'), ('hub')
	), system_category_paths AS (
	    SELECT
	        category.id AS category_id,
	        category.id AS ancestor_id,
	        category.parent_id AS ancestor_parent_id,
	        category.depth AS ancestor_depth,
	        category.is_enabled AS ancestor_enabled,
	        ARRAY[category.id] AS ancestor_ids,
	        1 AS path_length,
	        TRUE AS edges_valid
	    FROM public.product_categories category
	    JOIN required_system_categories required ON required.slug = category.slug

	    UNION ALL

	    SELECT
	        path.category_id,
	        parent.id,
	        parent.parent_id,
	        parent.depth,
	        parent.is_enabled,
	        path.ancestor_ids || parent.id,
	        path.path_length + 1,
	        path.edges_valid AND path.ancestor_depth = parent.depth + 1
	    FROM system_category_paths path
	    JOIN public.product_categories parent ON parent.id = path.ancestor_parent_id
	    WHERE path.path_length <= 5
	      AND NOT parent.id = ANY(path.ancestor_ids)
	), valid_system_category_paths AS (
	    SELECT category_id
	    FROM system_category_paths
	    GROUP BY category_id
	    HAVING BOOL_AND(ancestor_enabled)
	       AND BOOL_AND(edges_valid)
	       AND BOOL_OR(ancestor_parent_id IS NULL AND ancestor_depth = 1 AND path_length BETWEEN 1 AND 5)
	)
	SELECT MAX(category.id) FILTER (WHERE required.slug = 'carbon-rim'),
	       MAX(category.id) FILTER (WHERE required.slug = 'tire'),
	       MAX(category.id) FILTER (WHERE required.slug = 'wheelset'),
	       MAX(category.id) FILTER (WHERE required.slug = 'spokes'),
	       MAX(category.id) FILTER (WHERE required.slug = 'hub'),
	       MAX(category.id) FILTER (WHERE required.slug = 'spoke-nipples'),
	       MAX(category.id) FILTER (WHERE required.slug = 'carbon-spokes')
	FROM required_system_categories required
	LEFT JOIN public.product_categories category ON category.slug = required.slug
	LEFT JOIN valid_system_category_paths valid ON valid.category_id = category.id
	HAVING COUNT(valid.category_id) = COUNT(*)`).Scan(
		&identities.CarbonRimID, &identities.BicycleTireID, &identities.WheelsetID,
		&identities.SpokesID, &identities.HubID, &identities.SpokeNipplesID, &identities.CarbonSpokesID,
	); err != nil {
		if err == sql.ErrNoRows {
			return identities, errors.New("product restore requires all enabled system categories on complete, consistent paths no deeper than five levels")
		}
		return identities, err
	}
	var invalid bool
	if err := tx.QueryRowContext(ctx, `
SELECT EXISTS(
    SELECT 1 FROM public.products
    WHERE (product_type='carbon_rim' AND product_category_id IS DISTINCT FROM $1)
       OR (product_type<>'carbon_rim' AND product_category_id=$1)
       OR (product_type='bicycle_tire' AND product_category_id IS DISTINCT FROM $2)
       OR (product_type='wheelset' AND product_category_id IS DISTINCT FROM $3)
       OR (product_type='spoke' AND product_category_id IS DISTINCT FROM $4)
       OR (product_type<>'spoke' AND product_category_id=$4)
       OR (product_type='hub' AND product_category_id IS DISTINCT FROM $5)
       OR (product_type<>'hub' AND product_category_id=$5)
       OR (product_type='spoke_nipple' AND product_category_id IS DISTINCT FROM $6)
       OR (product_type='carbon_spoke' AND product_category_id IS DISTINCT FROM $7)
)`, identities.CarbonRimID, identities.BicycleTireID, identities.WheelsetID, identities.SpokesID, identities.HubID, identities.SpokeNipplesID, identities.CarbonSpokesID).Scan(&invalid); err != nil {
		return identities, err
	}
	if invalid {
		return identities, errors.New("product restore would break dedicated product type and system category bindings")
	}
	return identities, nil
}

func lockProductCatalogWriteTablesAndValidateStandardBusinessContractsBeforeMerge(ctx context.Context, tx *sql.Tx, snapshot productCatalogModuleSnapshot) (productCatalogProtectedDedicatedSystemCategoryIdentities, error) {
	var identities productCatalogProtectedDedicatedSystemCategoryIdentities
	names := []string{}
	for table := range productCatalogAllowedTableNames() {
		names = append(names, "public."+pq.QuoteIdentifier(table))
	}
	sort.Strings(names)
	// Prevent an isolated-stage ALTER from installing an ALWAYS/REPLICA trigger
	// between validation and writes. This never locks the live target for merging.
	if _, err := tx.ExecContext(ctx, `LOCK TABLE `+strings.Join(names, ",")+` IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return identities, err
	}
	if err := validateProductCatalogStandardTriggersAndRejectUnregisteredRewriteRules(ctx, tx); err != nil {
		return identities, err
	}
	identities, err := inspectProductCatalogRequiredDedicatedSystemCategoriesAndBindings(ctx, tx)
	if err != nil {
		return identities, err
	}
	for _, row := range snapshot.Tables["products"].Rows {
		id, err := readBusinessModuleSnapshotRowColumnText(row, "id")
		if err != nil {
			return identities, err
		}
		incomingType, err := readBusinessModuleSnapshotRowColumnText(row, "product_type")
		if err != nil {
			return identities, err
		}
		var currentType string
		err = tx.QueryRowContext(ctx, `SELECT product_type FROM public.products WHERE id::text=$1`, id).Scan(&currentType)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return identities, err
		}
		if currentType != incomingType && (currentType == "carbon_rim" || incomingType == "carbon_rim" || currentType == "bicycle_tire" || incomingType == "bicycle_tire" || currentType == "wheelset" || incomingType == "wheelset" || currentType == "spoke" || incomingType == "spoke" || currentType == "spoke_nipple" || incomingType == "spoke_nipple" || currentType == "carbon_spoke" || incomingType == "carbon_spoke" || currentType == "hub" || incomingType == "hub") {
			return identities, errors.New("product restore cannot change an existing dedicated product type")
		}
	}
	return identities, nil
}

const productCatalogSalesVariantAxleInterfaceReferenceFunctionBody = `DECLARE
    owner_type TEXT;
    specification JSONB;
    previous_specification JSONB;
    position_name TEXT;
    expected_position TEXT;
    codes JSONB;
    code_value JSONB;
    catalog_standard bicycle_axle_interface_standards%ROWTYPE;
BEGIN
    SELECT product_type INTO owner_type FROM products WHERE id = NEW.product_id;
    IF owner_type = 'hub' THEN
        specification := NEW.hub_variant_specification;
        IF TG_OP = 'UPDATE' AND OLD.product_id = NEW.product_id THEN previous_specification := OLD.hub_variant_specification; END IF;
    ELSIF owner_type = 'wheelset' THEN
        specification := NEW.wheelset_variant_specification;
        IF TG_OP = 'UPDATE' AND OLD.product_id = NEW.product_id THEN previous_specification := OLD.wheelset_variant_specification; END IF;
    END IF;
    IF owner_type IS DISTINCT FROM 'wheelset' AND NEW.wheelset_variant_specification IS NOT NULL THEN
        RAISE EXCEPTION 'wheelset_variant_specification requires wheelset product_type' USING ERRCODE = '23514';
    END IF;
    IF owner_type NOT IN ('hub', 'wheelset') THEN RETURN NEW; END IF;
    IF specification IS NULL OR jsonb_typeof(specification) IS DISTINCT FROM 'object'
       OR specification->'schema_version' IS DISTINCT FROM (CASE WHEN owner_type='hub' THEN '3'::jsonb ELSE '2'::jsonb END) THEN
        RAISE EXCEPTION 'hub SKU v3 and wheelset SKU v2 require shared axle standard codes' USING ERRCODE = '23514';
    END IF;
    IF owner_type = 'wheelset' AND (specification - 'schema_version' - 'front_wheel' - 'rear_wheel' <> '{}'::jsonb
       OR jsonb_typeof(specification->'front_wheel') IS DISTINCT FROM 'object'
       OR jsonb_typeof(specification->'rear_wheel') IS DISTINCT FROM 'object') THEN
        RAISE EXCEPTION 'wheelset SKU requires exactly front_wheel and rear_wheel configurations' USING ERRCODE = '23514';
    END IF;
    FOR position_name IN SELECT jsonb_object_keys(specification - ARRAY['schema_version','sales_unit','model','riding_uses']) LOOP
        expected_position := CASE position_name WHEN 'front_hub' THEN 'front' WHEN 'front_wheel' THEN 'front' WHEN 'rear_hub' THEN 'rear' WHEN 'rear_wheel' THEN 'rear' END;
        IF expected_position IS NULL
           OR (owner_type = 'hub' AND position_name NOT IN ('front_hub', 'rear_hub'))
           OR (owner_type = 'wheelset' AND position_name NOT IN ('front_wheel', 'rear_wheel'))
           OR specification->position_name ?| ARRAY['axle_standard', 'axle_spacing_mm', 'axle_type', 'hub_over_locknut_dimension_mm', 'dropout_interface_diameter_mm'] THEN
            RAISE EXCEPTION 'SKU axle facts must come exclusively from the shared catalog' USING ERRCODE = '23514';
        END IF;
        IF owner_type = 'wheelset' AND (specification->position_name) - 'axle_interface_standard_codes' <> '{}'::jsonb THEN
            RAISE EXCEPTION 'wheelset SKU axle configuration contains unsupported fields' USING ERRCODE = '23514';
        END IF;
        codes := specification->position_name->'axle_interface_standard_codes';
        IF jsonb_typeof(codes) IS DISTINCT FROM 'array' THEN
            RAISE EXCEPTION 'axle_interface_standard_codes must be an array' USING ERRCODE = '23514';
        END IF;
        IF jsonb_array_length(codes) NOT BETWEEN 1 AND 32
           OR (SELECT count(DISTINCT value) FROM jsonb_array_elements(codes)) <> jsonb_array_length(codes) THEN
            RAISE EXCEPTION 'each SKU position requires 1-32 distinct catalog codes' USING ERRCODE = '23514';
        END IF;
        FOR code_value IN SELECT value FROM jsonb_array_elements(codes) LOOP
            IF jsonb_typeof(code_value) IS DISTINCT FROM 'string' OR (code_value #>> '{}') !~ '^[a-z0-9][a-z0-9_-]{1,79}$' THEN
                RAISE EXCEPTION 'SKU axle code must be a valid catalog code' USING ERRCODE = '23514';
            END IF;
            SELECT * INTO catalog_standard FROM bicycle_axle_interface_standards
            WHERE standard_code = (code_value #>> '{}') FOR SHARE;
            IF NOT FOUND OR catalog_standard.position <> expected_position THEN
                RAISE EXCEPTION 'unknown or wrong-position axle standard code %', code_value USING ERRCODE = '23514';
            END IF;
            IF catalog_standard.lifecycle_status <> 'active' AND NOT (
                catalog_standard.lifecycle_status = 'retired'
                AND COALESCE(previous_specification->position_name->'axle_interface_standard_codes' @> jsonb_build_array(code_value), FALSE)
            ) THEN
                RAISE EXCEPTION 'axle standard % is unavailable for new selection', code_value USING ERRCODE = '23514';
            END IF;
            IF catalog_standard.dropout_interface_diameter_mm IS NULL OR NOT EXISTS (
                SELECT 1 FROM bicycle_axle_interface_standard_sources evidence
                WHERE evidence.standard_id = catalog_standard.id AND evidence.review_status = 'verified'
                  AND evidence.verified_at IS NOT NULL AND evidence.verified_by_user_id IS NOT NULL
                  AND evidence.reviewed_fields @> '["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]'::jsonb
            ) THEN
                RAISE EXCEPTION 'axle standard % requires complete verified source evidence', code_value USING ERRCODE = '23514';
            END IF;
        END LOOP;
    END LOOP;
    RETURN NEW;
END`

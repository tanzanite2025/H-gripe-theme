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

// Version 6 adds the dedicated hub product, category and SKU write guards.
const productCatalogStandardWriteGuardVersion = 6

// These exact bodies come from migrations 432, 439, 440, 442, 444 and 445. Only surrounding
// whitespace and CRLF line endings are normalized; names alone never approve a function body.
const productCatalogSystemCategoryIdentityAndTreeProtectionFunctionBody = `BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug IN ('wheel-components', 'carbon-rim') THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'System category % cannot be deleted', OLD.slug USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'System category % identity cannot be changed', OLD.slug USING ERRCODE = '23514';
        END IF;
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    IF NEW.slug = 'wheel-components' AND (NEW.parent_id IS NOT NULL OR NEW.depth <> 1 OR NOT NEW.is_enabled) THEN
        RAISE EXCEPTION 'wheel-components must remain an enabled root category' USING ERRCODE = '23514';
    END IF;
    IF NEW.slug = 'carbon-rim' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent WHERE parent.id = NEW.parent_id
            AND parent.slug = 'wheel-components' AND parent.parent_id IS NULL AND parent.depth = 1 AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'carbon-rim must remain enabled directly under wheel-components' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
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

const productCatalogBicycleTireSystemCategoryIdentityAndTreeProtectionFunctionBody = `BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'tire' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The tire system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The tire system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'tire' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent
            WHERE parent.id = NEW.parent_id
              AND parent.slug = 'wheel-components'
              AND parent.parent_id IS NULL
              AND parent.depth = 1
              AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'tire must remain enabled directly under wheel-components' USING ERRCODE = '23514';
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

const productCatalogWheelsetSystemCategoryIdentityProtectionFunctionBody = `BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'wheelset' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The wheelset system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The wheelset system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'wheelset' AND NOT NEW.is_enabled THEN
        RAISE EXCEPTION 'The wheelset system category must remain enabled' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogSpokesSystemCategoryIdentityAndTreeProtectionFunctionBody = `BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'spokes' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The spokes system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The spokes system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'spokes' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent
            WHERE parent.id = NEW.parent_id
              AND parent.slug = 'wheel-components'
              AND parent.parent_id IS NULL
              AND parent.depth = 1
              AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'spokes must remain enabled directly under wheel-components' USING ERRCODE = '23514';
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

const productCatalogHubSystemCategoryIdentityAndTreeProtectionFunctionBody = `BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'hub' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The hub system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The hub system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'hub' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent
            WHERE parent.id = NEW.parent_id
              AND parent.slug = 'wheel-components'
              AND parent.parent_id IS NULL
              AND parent.depth = 1
              AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'hub must remain enabled directly under wheel-components' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogHubProductTypeAndCategoryBindingFunctionBody = `DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
    sales_unit TEXT;
    invalid_variant BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'hub' OR OLD.product_type = 'hub') THEN
        RAISE EXCEPTION 'Dedicated hub product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'hub' THEN
        IF category_slug IS DISTINCT FROM 'hub' OR category_enabled IS DISTINCT FROM TRUE THEN
            RAISE EXCEPTION 'hub products must belong to the enabled hub system category' USING ERRCODE = '23514';
        END IF;

        sales_unit := NEW.hub_specification->>'sales_unit';
        SELECT EXISTS (
            SELECT 1 FROM product_variants variant
            WHERE variant.product_id = NEW.id AND variant.deleted_at IS NULL
              AND (
                (sales_unit = 'front_hub' AND (
                    jsonb_typeof(variant.hub_variant_specification->'front_hub') IS DISTINCT FROM 'object'
                    OR variant.hub_variant_specification ? 'rear_hub'
                ))
                OR (sales_unit = 'rear_hub' AND (
                    jsonb_typeof(variant.hub_variant_specification->'rear_hub') IS DISTINCT FROM 'object'
                    OR variant.hub_variant_specification ? 'front_hub'
                ))
                OR (sales_unit = 'hubset' AND (
                    jsonb_typeof(variant.hub_variant_specification->'front_hub') IS DISTINCT FROM 'object'
                    OR jsonb_typeof(variant.hub_variant_specification->'rear_hub') IS DISTINCT FROM 'object'
                ))
              )
        ) INTO invalid_variant;
        IF invalid_variant THEN
            RAISE EXCEPTION 'hub product sales unit must match every SKU position configuration' USING ERRCODE = '23514';
        END IF;
    ELSIF category_slug = 'hub' THEN
        RAISE EXCEPTION 'hub is reserved for dedicated hub products' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

const productCatalogHubVariantSpecificationBindingFunctionBody = `DECLARE
    product_type TEXT;
    sales_unit TEXT;
    position_name TEXT;
    position_configuration JSONB;
    rear BOOLEAN;
    field_value TEXT;
BEGIN
    SELECT owner.product_type, owner.hub_specification->>'sales_unit'
    INTO product_type, sales_unit
    FROM products owner
    WHERE owner.id = NEW.product_id;

    IF product_type = 'hub' THEN
        IF NEW.hub_variant_specification IS NULL OR jsonb_typeof(NEW.hub_variant_specification) IS DISTINCT FROM 'object' THEN
            RAISE EXCEPTION 'every hub SKU requires hub_variant_specification' USING ERRCODE = '23514';
        END IF;
        IF (sales_unit = 'front_hub' AND (
                jsonb_typeof(NEW.hub_variant_specification->'front_hub') IS DISTINCT FROM 'object'
                OR NEW.hub_variant_specification ? 'rear_hub'
            )) OR (sales_unit = 'rear_hub' AND (
                jsonb_typeof(NEW.hub_variant_specification->'rear_hub') IS DISTINCT FROM 'object'
                OR NEW.hub_variant_specification ? 'front_hub'
            )) OR (sales_unit = 'hubset' AND (
                jsonb_typeof(NEW.hub_variant_specification->'front_hub') IS DISTINCT FROM 'object'
                OR jsonb_typeof(NEW.hub_variant_specification->'rear_hub') IS DISTINCT FROM 'object'
            )) THEN
            RAISE EXCEPTION 'hub SKU position configuration must match its product sales unit' USING ERRCODE = '23514';
        END IF;

        FOREACH position_name IN ARRAY ARRAY['front_hub', 'rear_hub'] LOOP
            IF NOT (NEW.hub_variant_specification ? position_name) THEN
                CONTINUE;
            END IF;
            position_configuration := NEW.hub_variant_specification->position_name;
            rear := position_name = 'rear_hub';

            IF COALESCE(position_configuration->>'axle_type', '') NOT IN ('quick_release', 'thru_axle', 'bolt_on', 'other')
               OR NULLIF(BTRIM(position_configuration->>'axle_standard'), '') IS NULL
               OR COALESCE(position_configuration->>'axle_spacing_mm', '') !~ '^[0-9]+$'
               OR COALESCE(position_configuration->>'brake_interface', '') NOT IN ('6_bolt', 'center_lock', 'rim_brake', 'no_disc_mount', 'other')
               OR COALESCE(position_configuration->>'spoke_hole_count', '') !~ '^[0-9]+$'
               OR COALESCE(position_configuration->>'spoke_head_style', '') NOT IN ('j_bend', 'straight_pull', 'other') THEN
                RAISE EXCEPTION 'hub SKU position % is missing a required or supported mechanical field', position_name USING ERRCODE = '23514';
            END IF;
            IF COALESCE(position_configuration->>'axle_spacing_mm', '') !~ '^[0-9]+$'
               OR COALESCE(position_configuration->>'spoke_hole_count', '') !~ '^[0-9]+$'
               OR (position_configuration->>'axle_spacing_mm')::NUMERIC NOT BETWEEN 1 AND 250
               OR (position_configuration->>'spoke_hole_count')::NUMERIC NOT BETWEEN 1 AND 128 THEN
                RAISE EXCEPTION 'hub SKU position % has an out-of-range axle spacing or spoke hole count', position_name USING ERRCODE = '23514';
            END IF;

            field_value := position_configuration->>'spoke_hole_distribution';
            IF field_value IS NOT NULL AND field_value NOT IN ('uniform', 'paired', '2-to-1', 'g3', 'other') THEN
                RAISE EXCEPTION 'hub SKU position % has an unsupported spoke_hole_distribution', position_name USING ERRCODE = '23514';
            END IF;

            FOREACH field_value IN ARRAY ARRAY['spoke_hole_diameter_mm', 'weight_g'] LOOP
                IF position_configuration ? field_value THEN
                    IF jsonb_typeof(position_configuration->field_value) IS DISTINCT FROM 'number'
                       OR (position_configuration->>field_value)::NUMERIC <= 0
                       OR (field_value = 'spoke_hole_diameter_mm' AND (position_configuration->>field_value)::NUMERIC > 10) THEN
                        RAISE EXCEPTION 'hub SKU position % has an invalid %', position_name, field_value USING ERRCODE = '23514';
                    END IF;
                END IF;
            END LOOP;

            IF NOT rear AND (position_configuration ? 'drive_interface' OR position_configuration ? 'freehub_body') THEN
                RAISE EXCEPTION 'front hub SKU cannot contain rear drive fields' USING ERRCODE = '23514';
            END IF;
            IF rear THEN
                field_value := position_configuration->>'drive_interface';
                IF field_value NOT IN ('freehub', 'freewheel', 'fixed', 'single_speed', 'internal_gear', 'other') THEN
                    RAISE EXCEPTION 'rear hub SKU requires a supported drive_interface' USING ERRCODE = '23514';
                END IF;
                IF (field_value = 'freehub' AND NULLIF(BTRIM(position_configuration->>'freehub_body'), '') IS NULL)
                   OR (field_value <> 'freehub' AND position_configuration ? 'freehub_body') THEN
                    RAISE EXCEPTION 'rear hub SKU freehub_body must match drive_interface' USING ERRCODE = '23514';
                END IF;
            END IF;
        END LOOP;
    ELSIF NEW.hub_variant_specification IS NOT NULL THEN
        RAISE EXCEPTION 'hub_variant_specification is reserved for hub products' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END`

type productCatalogApprovedStandardTriggerContract struct {
	Table, Name, UpdatedColumns, FunctionBody string
	TriggerType                               int
}

func productCatalogApprovedStandardTriggerContracts() []productCatalogApprovedStandardTriggerContract {
	return []productCatalogApprovedStandardTriggerContract{
		{"product_categories", "protect_carbon_rim_system_category_identity_and_tree_position", "", productCatalogSystemCategoryIdentityAndTreeProtectionFunctionBody, 31},
		{"products", "require_carbon_rim_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogCarbonRimProductTypeAndCategoryBindingFunctionBody, 23},
		{"product_categories", "protect_bicycle_tire_system_category_identity_and_tree_position", "", productCatalogBicycleTireSystemCategoryIdentityAndTreeProtectionFunctionBody, 31},
		{"products", "require_bicycle_tire_product_type_and_tire_category", "product_category_id,product_type", productCatalogBicycleTireProductTypeAndCategoryBindingFunctionBody, 23},
		{"product_categories", "protect_wheelset_system_category_identity", "", productCatalogWheelsetSystemCategoryIdentityProtectionFunctionBody, 31},
		{"products", "require_wheelset_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogWheelsetProductTypeAndCategoryBindingFunctionBody, 23},
		{"product_categories", "protect_spokes_system_category_identity_and_tree_position", "", productCatalogSpokesSystemCategoryIdentityAndTreeProtectionFunctionBody, 31},
		{"products", "require_spoke_product_type_and_system_category_binding", "product_category_id,product_type", productCatalogSpokeProductTypeAndCategoryBindingFunctionBody, 23},
		{"product_categories", "protect_hub_system_category_identity_and_tree_position", "", productCatalogHubSystemCategoryIdentityAndTreeProtectionFunctionBody, 31},
		{"products", "require_hub_product_type_and_system_category_binding", "hub_specification,product_category_id,product_type", productCatalogHubProductTypeAndCategoryBindingFunctionBody, 23},
		{"product_variants", "require_hub_sku_specification_for_hub_products", "hub_variant_specification,product_id", productCatalogHubVariantSpecificationBindingFunctionBody, 23},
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
			var metadataAllowed bool
			err := tx.QueryRowContext(ctx, `SELECT t.tgtype::int, namespace.nspname, p.proname, language.lanname, p.prorettype::regtype::text,
COALESCE((SELECT string_agg(a.attname,',' ORDER BY a.attname) FROM unnest(t.tgattr::smallint[]) column_number JOIN pg_attribute a ON a.attrelid=t.tgrelid AND a.attnum=column_number),''), p.prosrc,
t.tgnargs=0 AND octet_length(t.tgargs)=0 AND t.tgqual IS NULL AND t.tgconstraint=0 AND NOT t.tgdeferrable AND NOT t.tginitdeferred AND t.tgoldtable IS NULL AND t.tgnewtable IS NULL
AND p.pronargs=0 AND p.prokind='f' AND NOT p.proretset AND NOT p.prosecdef AND NOT p.proleakproof AND p.provolatile='v' AND p.proparallel='u' AND p.proconfig IS NULL AND p.prosupport=0
FROM pg_trigger t JOIN pg_proc p ON p.oid=t.tgfoid JOIN pg_namespace namespace ON namespace.oid=p.pronamespace JOIN pg_language language ON language.oid=p.prolang
WHERE t.tgrelid=to_regclass($1) AND t.tgname=$2 AND NOT t.tgisinternal`, "public."+table, effect.Name).Scan(&triggerType, &functionSchema, &functionName, &language, &resultType, &updatedColumns, &body, &metadataAllowed)
			if err != nil {
				return err
			}
			body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
			if !metadataAllowed || triggerType != contract.TriggerType || functionSchema != "public" || functionName != contract.Name || language != "plpgsql" || resultType != "trigger" || updatedColumns != contract.UpdatedColumns || body != contract.FunctionBody {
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
	WheelComponentsID int64
	CarbonRimID       int64
	BicycleTireID     int64
	WheelsetID        int64
	SpokesID          int64
	HubID             int64
}

func inspectProductCatalogRequiredDedicatedSystemCategoriesAndBindings(ctx context.Context, tx *sql.Tx) (productCatalogProtectedDedicatedSystemCategoryIdentities, error) {
	var identities productCatalogProtectedDedicatedSystemCategoryIdentities
	if err := tx.QueryRowContext(ctx, `
SELECT root.id, carbon.id, tire.id, wheelset.id, spokes.id, hub.id
FROM public.product_categories root
JOIN public.product_categories carbon ON carbon.parent_id=root.id
JOIN public.product_categories tire ON tire.parent_id=root.id
JOIN public.product_categories spokes ON spokes.parent_id=root.id
JOIN public.product_categories hub ON hub.parent_id=root.id
JOIN public.product_categories wheelset ON wheelset.slug='wheelset' AND wheelset.is_enabled
WHERE root.slug='wheel-components' AND root.parent_id IS NULL AND root.depth=1 AND root.is_enabled
  AND carbon.slug='carbon-rim' AND carbon.depth=2 AND carbon.is_enabled
	AND tire.slug='tire' AND tire.depth=2 AND tire.is_enabled
	AND spokes.slug='spokes' AND spokes.depth=2 AND spokes.is_enabled
	AND hub.slug='hub' AND hub.depth=2 AND hub.is_enabled`).Scan(&identities.WheelComponentsID, &identities.CarbonRimID, &identities.BicycleTireID, &identities.WheelsetID, &identities.SpokesID, &identities.HubID); err != nil {
		if err == sql.ErrNoRows {
			return identities, errors.New("product restore requires the enabled wheel-components root, its carbon-rim, tire, spokes and hub categories, and the enabled wheelset category")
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
)`, identities.CarbonRimID, identities.BicycleTireID, identities.WheelsetID, identities.SpokesID, identities.HubID).Scan(&invalid); err != nil {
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
		if currentType != incomingType && (currentType == "carbon_rim" || incomingType == "carbon_rim" || currentType == "bicycle_tire" || incomingType == "bicycle_tire" || currentType == "wheelset" || incomingType == "wheelset" || currentType == "spoke" || incomingType == "spoke" || currentType == "hub" || incomingType == "hub") {
			return identities, errors.New("product restore cannot change an existing dedicated product type")
		}
	}
	return identities, nil
}

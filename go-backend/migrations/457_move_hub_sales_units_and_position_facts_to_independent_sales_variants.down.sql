LOCK TABLE products, product_variants IN SHARE ROW EXCLUSIVE MODE;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM products WHERE product_type='hub')
 OR EXISTS(SELECT 1 FROM product_variants WHERE hub_variant_specification IS NOT NULL OR manufacturer_product_identifier<>'' OR standard_product_identifier<>'') THEN
  RAISE EXCEPTION 'migration 457 cannot downgrade existing hub sales identities; restore a verified pre-migration backup with the matching application';
 END IF;
END $$;
DROP TRIGGER require_hub_product_type_and_system_category_binding ON products;
DROP TRIGGER require_hub_sku_specification_for_hub_products ON product_variants;
DROP TRIGGER require_sales_variant_axle_interface_catalog_references ON product_variants;
ALTER TABLE products DROP CONSTRAINT products_hub_type_and_specification_check;
ALTER TABLE products
    ADD CONSTRAINT products_hub_type_and_specification_check
        CHECK (
            (
                product_type = 'hub'
                AND product_specification_template_id IS NULL
                AND hub_specification IS NOT NULL
                AND jsonb_typeof(hub_specification) = 'object'
                AND (hub_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                AND hub_specification->>'sales_unit' IN ('front_hub', 'rear_hub', 'hubset')
                AND NULLIF(BTRIM(hub_specification->>'model'), '') IS NOT NULL
                AND is_valid_hub_product_riding_uses(hub_specification->'riding_uses')
                AND CASE hub_specification->>'sales_unit'
                    WHEN 'front_hub' THEN
                        jsonb_typeof(hub_specification->'front_hub') = 'object'
                        AND NOT (hub_specification ? 'rear_hub')
                    WHEN 'rear_hub' THEN
                        jsonb_typeof(hub_specification->'rear_hub') = 'object'
                        AND NOT (hub_specification ? 'front_hub')
                    WHEN 'hubset' THEN
                        jsonb_typeof(hub_specification->'front_hub') = 'object'
                        AND jsonb_typeof(hub_specification->'rear_hub') = 'object'
                    ELSE FALSE
                END
            ) IS TRUE
            OR (product_type <> 'hub' AND hub_specification IS NULL)
        );
CREATE OR REPLACE FUNCTION require_hub_product_type_and_system_category_binding() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;
CREATE TRIGGER require_hub_product_type_and_system_category_binding
BEFORE INSERT OR UPDATE OF product_category_id, product_type, hub_specification ON products
FOR EACH ROW EXECUTE FUNCTION require_hub_product_type_and_system_category_binding();
CREATE OR REPLACE FUNCTION require_hub_sku_specification_for_hub_products() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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

            IF COALESCE(position_configuration->>'brake_interface', '') NOT IN ('6_bolt', 'center_lock', 'rim_brake', 'no_disc_mount', 'other')
               OR COALESCE(position_configuration->>'spoke_hole_count', '') !~ '^[0-9]+$'
               OR COALESCE(position_configuration->>'spoke_head_style', '') NOT IN ('j_bend', 'straight_pull', 'other') THEN
                RAISE EXCEPTION 'hub SKU position % is missing a required or supported mechanical field', position_name USING ERRCODE = '23514';
            END IF;
            IF COALESCE(position_configuration->>'spoke_hole_count', '') !~ '^[0-9]+$'
               OR (position_configuration->>'spoke_hole_count')::NUMERIC NOT BETWEEN 1 AND 128 THEN
                RAISE EXCEPTION 'hub SKU position % has an out-of-range spoke hole count', position_name USING ERRCODE = '23514';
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
END $$;
CREATE TRIGGER require_hub_sku_specification_for_hub_products
BEFORE INSERT OR UPDATE OF product_id, hub_variant_specification ON product_variants
FOR EACH ROW EXECUTE FUNCTION require_hub_sku_specification_for_hub_products();
CREATE OR REPLACE FUNCTION require_sales_variant_axle_interface_catalog_references() RETURNS TRIGGER LANGUAGE plpgsql AS $$DECLARE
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
       OR specification->'schema_version' IS DISTINCT FROM '2'::jsonb THEN
        RAISE EXCEPTION 'hub and wheelset SKUs require schema_version 2 with shared axle standard codes' USING ERRCODE = '23514';
    END IF;
    IF owner_type = 'wheelset' AND (specification - 'schema_version' - 'front_wheel' - 'rear_wheel' <> '{}'::jsonb
       OR jsonb_typeof(specification->'front_wheel') IS DISTINCT FROM 'object'
       OR jsonb_typeof(specification->'rear_wheel') IS DISTINCT FROM 'object') THEN
        RAISE EXCEPTION 'wheelset SKU requires exactly front_wheel and rear_wheel configurations' USING ERRCODE = '23514';
    END IF;
    FOR position_name IN SELECT jsonb_object_keys(specification - 'schema_version') LOOP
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
END$$;
CREATE TRIGGER require_sales_variant_axle_interface_catalog_references
BEFORE INSERT OR UPDATE OF product_id, hub_variant_specification, wheelset_variant_specification ON product_variants
FOR EACH ROW EXECUTE FUNCTION public.require_sales_variant_axle_interface_catalog_references();
ALTER TABLE product_variants DROP COLUMN manufacturer_product_identifier, DROP COLUMN standard_product_identifier;

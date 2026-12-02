-- Legacy labels cannot prove a manufacturer-supported catalog identity.
LOCK TABLE products, product_variants, bicycle_axle_interface_standards IN SHARE ROW EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM product_variants WHERE hub_variant_specification IS NOT NULL AND hub_variant_specification->'schema_version' IS DISTINCT FROM '2'::jsonb)
       OR EXISTS (SELECT 1 FROM products WHERE wheelset_specification->'front_wheel' ? 'axle_standard' OR wheelset_specification->'rear_wheel' ? 'axle_standard') THEN
        RAISE EXCEPTION 'review legacy hub/wheelset SKU axle facts and assign verified catalog codes before migration 456; automatic text mapping is forbidden';
    END IF;
    IF EXISTS (SELECT 1 FROM product_variants variant JOIN products owner ON owner.id=variant.product_id WHERE owner.product_type='wheelset') THEN
        RAISE EXCEPTION 'existing wheelset SKUs require an explicitly reviewed per-SKU axle-code migration before migration 456';
    END IF;
END $$;
DO $$
DECLARE invalid_filter BOOLEAN;
BEGIN
    IF to_regclass('wheelset_fit_question_options') IS NOT NULL THEN
        SELECT EXISTS (
            SELECT 1 FROM wheelset_fit_question_options option_row
            CROSS JOIN LATERAL jsonb_each(CASE WHEN jsonb_typeof(option_row.product_filter_effects->'spec_filters')='object' THEN option_row.product_filter_effects->'spec_filters' ELSE '{}'::jsonb END) axle_filter
            CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(axle_filter.value)='array' THEN axle_filter.value ELSE '[null]'::jsonb END) code
            WHERE axle_filter.key IN ('front_axle','rear_axle') AND NOT EXISTS (
                SELECT 1 FROM bicycle_axle_interface_standards standard
                WHERE standard.standard_code=(code.value #>> '{}') AND jsonb_typeof(code.value)='string'
                  AND standard.position=replace(axle_filter.key,'_axle','') AND standard.lifecycle_status IN ('active','retired')
                  AND standard.dropout_interface_diameter_mm IS NOT NULL AND EXISTS (
                    SELECT 1 FROM bicycle_axle_interface_standard_sources evidence WHERE evidence.standard_id=standard.id
                    AND evidence.review_status='verified' AND evidence.verified_at IS NOT NULL AND evidence.verified_by_user_id IS NOT NULL
                    AND evidence.reviewed_fields @> '["position","axle_type","hub_over_locknut_dimension_mm","dropout_interface_diameter_mm"]'::jsonb
                  )
            )
        ) INTO invalid_filter;
        IF invalid_filter THEN RAISE EXCEPTION 'review legacy questionnaire axle filters and use verified shared catalog codes before migration 456'; END IF;
    END IF;
END $$;
ALTER TABLE product_variants ADD COLUMN wheelset_variant_specification JSONB;
ALTER TABLE products ADD CONSTRAINT wheelset_product_axle_facts_belong_to_sales_variants CHECK (
    NOT (COALESCE(wheelset_specification->'front_wheel', '{}'::jsonb) ? 'axle_standard')
    AND NOT (COALESCE(wheelset_specification->'rear_wheel', '{}'::jsonb) ? 'axle_standard')
);
CREATE OR REPLACE FUNCTION require_hub_sku_specification_for_hub_products()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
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
CREATE FUNCTION public.require_sales_variant_axle_interface_catalog_references() RETURNS TRIGGER LANGUAGE plpgsql AS $$DECLARE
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
CREATE FUNCTION public.protect_sales_variant_referenced_axle_interface_standard_identity() RETURNS TRIGGER LANGUAGE plpgsql AS $$BEGIN
    IF TG_OP = 'UPDATE' AND ROW(NEW.standard_code, NEW.position, NEW.axle_type, NEW.hub_over_locknut_dimension_mm, NEW.dropout_interface_diameter_mm, NEW.interface_variant)
       IS NOT DISTINCT FROM ROW(OLD.standard_code, OLD.position, OLD.axle_type, OLD.hub_over_locknut_dimension_mm, OLD.dropout_interface_diameter_mm, OLD.interface_variant) THEN RETURN NEW; END IF;
    IF EXISTS (
        SELECT 1 FROM product_variants variant
        WHERE variant.hub_variant_specification @> jsonb_build_object('front_hub', jsonb_build_object('axle_interface_standard_codes', jsonb_build_array(OLD.standard_code)))
           OR variant.hub_variant_specification @> jsonb_build_object('rear_hub', jsonb_build_object('axle_interface_standard_codes', jsonb_build_array(OLD.standard_code)))
           OR variant.wheelset_variant_specification @> jsonb_build_object('front_wheel', jsonb_build_object('axle_interface_standard_codes', jsonb_build_array(OLD.standard_code)))
           OR variant.wheelset_variant_specification @> jsonb_build_object('rear_wheel', jsonb_build_object('axle_interface_standard_codes', jsonb_build_array(OLD.standard_code)))
    ) THEN RAISE EXCEPTION 'SKU-referenced axle interface standards cannot be deleted or redefined'; END IF;
    IF to_regclass('wheelset_fit_question_options') IS NOT NULL THEN
        IF EXISTS (SELECT 1 FROM wheelset_fit_question_options option_row
            WHERE option_row.product_filter_effects->'spec_filters'->'front_axle' @> jsonb_build_array(OLD.standard_code)
               OR option_row.product_filter_effects->'spec_filters'->'rear_axle' @> jsonb_build_array(OLD.standard_code)) THEN
            RAISE EXCEPTION 'questionnaire-referenced axle interface standards cannot be deleted or redefined';
        END IF;
    END IF;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END$$;
CREATE TRIGGER protect_sales_variant_referenced_axle_interface_standard_identity
BEFORE DELETE OR UPDATE ON bicycle_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.protect_sales_variant_referenced_axle_interface_standard_identity();
CREATE INDEX idx_product_variants_wheelset_axle_codes ON product_variants USING GIN(wheelset_variant_specification);
CREATE INDEX idx_product_variants_hub_axle_codes ON product_variants USING GIN(hub_variant_specification);
-- Recheck every preexisting v2 hub SKU under the new reference contract.
UPDATE product_variants SET hub_variant_specification=hub_variant_specification WHERE hub_variant_specification IS NOT NULL;
REVOKE ALL ON FUNCTION public.require_sales_variant_axle_interface_catalog_references() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.protect_sales_variant_referenced_axle_interface_standard_identity() FROM PUBLIC;

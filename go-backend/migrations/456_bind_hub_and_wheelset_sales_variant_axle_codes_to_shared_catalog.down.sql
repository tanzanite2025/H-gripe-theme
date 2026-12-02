DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM product_variants WHERE wheelset_variant_specification IS NOT NULL OR hub_variant_specification IS NOT NULL) THEN
        RAISE EXCEPTION 'cannot roll back shared axle-code SKU contracts while sales variant specifications exist';
    END IF;
END $$;
DROP TRIGGER protect_sales_variant_referenced_axle_interface_standard_identity ON bicycle_axle_interface_standards;
DROP FUNCTION public.protect_sales_variant_referenced_axle_interface_standard_identity();
DROP TRIGGER require_sales_variant_axle_interface_catalog_references ON product_variants;
DROP FUNCTION public.require_sales_variant_axle_interface_catalog_references();
DROP INDEX idx_product_variants_wheelset_axle_codes;
DROP INDEX idx_product_variants_hub_axle_codes;
ALTER TABLE products DROP CONSTRAINT wheelset_product_axle_facts_belong_to_sales_variants;
ALTER TABLE product_variants DROP COLUMN wheelset_variant_specification;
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
END $$;

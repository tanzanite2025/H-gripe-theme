LOCK TABLE products, product_variants IN SHARE ROW EXCLUSIVE MODE;

-- Existing sales identities and inventory are preserved. Ambiguous package
-- identifiers require a reviewed mapping before this migration can run.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM products WHERE product_type='hub' AND hub_specification->'schema_version' IS DISTINCT FROM '1'::jsonb)
       OR EXISTS (SELECT 1 FROM product_variants variant JOIN products owner ON owner.id=variant.product_id WHERE owner.product_type='hub' AND variant.hub_variant_specification->'schema_version' IS DISTINCT FROM '2'::jsonb) THEN
        RAISE EXCEPTION 'migration 457 requires hub product v1 and SKU v2; review unknown or incomplete legacy records';
    END IF;
    IF EXISTS (
        SELECT 1 FROM products owner WHERE owner.product_type='hub'
        AND (BTRIM(owner.manufacturer_product_identifier)<>'' OR BTRIM(owner.standard_product_identifier)<>'')
        AND (SELECT count(DISTINCT COALESCE(variant.master_variant_id,variant.id)) FROM product_variants variant WHERE variant.product_id=owner.id AND variant.deleted_at IS NULL) <> 1
    ) THEN RAISE EXCEPTION 'ambiguous hub product identifiers require an explicit per-SKU mapping before migration 457'; END IF;
    IF EXISTS (
        SELECT 1 FROM products translation JOIN products master ON master.id=translation.parent_id
        WHERE translation.product_type='hub' AND (translation.manufacturer_product_identifier IS DISTINCT FROM master.manufacturer_product_identifier OR translation.standard_product_identifier IS DISTINCT FROM master.standard_product_identifier)
    ) THEN RAISE EXCEPTION 'hub translation identifiers differ from the source; review before migration 457'; END IF;
    IF EXISTS (
        SELECT 1 FROM product_variants variant JOIN products owner ON owner.id=variant.product_id
        CROSS JOIN (VALUES ('front_hub'),('rear_hub')) position(name)
        CROSS JOIN (VALUES ('material'),('bearing_type'),('spoke_flange_geometry')) fact(name)
        WHERE owner.product_type='hub' AND (variant.hub_variant_specification->position.name) ? fact.name
        AND (owner.hub_specification->position.name) ? fact.name
        AND variant.hub_variant_specification->position.name->fact.name IS DISTINCT FROM owner.hub_specification->position.name->fact.name
    ) THEN RAISE EXCEPTION 'conflicting hub position facts require review before migration 457'; END IF;
END $$;

ALTER TABLE product_variants
    ADD COLUMN manufacturer_product_identifier VARCHAR(70) NOT NULL DEFAULT '',
    ADD COLUMN standard_product_identifier VARCHAR(70) NOT NULL DEFAULT '';

ALTER TABLE products DROP CONSTRAINT products_hub_type_and_specification_check;
DROP TRIGGER require_hub_product_type_and_system_category_binding ON products;
DROP TRIGGER require_hub_sku_specification_for_hub_products ON product_variants;
DROP TRIGGER require_sales_variant_axle_interface_catalog_references ON product_variants;

UPDATE product_variants variant SET
    manufacturer_product_identifier=owner.manufacturer_product_identifier,
    standard_product_identifier=owner.standard_product_identifier,
    hub_variant_specification=variant.hub_variant_specification || jsonb_build_object(
        'schema_version',3,'sales_unit',owner.hub_specification->>'sales_unit',
        'model',owner.hub_specification->>'model','riding_uses',owner.hub_specification->'riding_uses'
    ) || CASE WHEN variant.hub_variant_specification ? 'front_hub' THEN jsonb_build_object('front_hub',COALESCE(owner.hub_specification->'front_hub','{}'::jsonb) || (variant.hub_variant_specification->'front_hub')) ELSE '{}'::jsonb END
      || CASE WHEN variant.hub_variant_specification ? 'rear_hub' THEN jsonb_build_object('rear_hub',COALESCE(owner.hub_specification->'rear_hub','{}'::jsonb) || (variant.hub_variant_specification->'rear_hub')) ELSE '{}'::jsonb END
FROM products owner WHERE owner.id=variant.product_id AND owner.product_type='hub';

UPDATE products SET hub_specification=jsonb_build_object('schema_version',2,'series_name',hub_specification->>'model'),
    manufacturer_product_identifier='',standard_product_identifier=''
WHERE product_type='hub';

ALTER TABLE products ADD CONSTRAINT products_hub_type_and_specification_check CHECK (
    (product_type='hub' AND product_specification_template_id IS NULL
      AND hub_specification IS NOT NULL AND jsonb_typeof(hub_specification)='object'
      AND hub_specification->'schema_version'='2'::jsonb
      AND jsonb_typeof(hub_specification->'series_name')='string'
      AND NULLIF(BTRIM(hub_specification->>'series_name'),'') IS NOT NULL
      AND octet_length(hub_specification->>'series_name')<=160
      AND hub_specification - 'schema_version' - 'series_name'='{}'::jsonb
      AND manufacturer_product_identifier='' AND standard_product_identifier='') IS TRUE
    OR (product_type<>'hub' AND hub_specification IS NULL)
);

CREATE OR REPLACE FUNCTION require_hub_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE category_slug TEXT; category_enabled BOOLEAN;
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
END $$;
CREATE TRIGGER require_hub_product_type_and_system_category_binding
BEFORE INSERT OR UPDATE OF product_category_id,product_type,hub_specification ON products
FOR EACH ROW EXECUTE FUNCTION require_hub_product_type_and_system_category_binding();

CREATE OR REPLACE FUNCTION require_hub_sku_specification_for_hub_products()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;
CREATE TRIGGER require_hub_sku_specification_for_hub_products
BEFORE INSERT OR UPDATE OF hub_variant_specification,product_id,manufacturer_product_identifier,standard_product_identifier ON product_variants
FOR EACH ROW EXECUTE FUNCTION require_hub_sku_specification_for_hub_products();

CREATE OR REPLACE FUNCTION public.require_sales_variant_axle_interface_catalog_references() RETURNS TRIGGER LANGUAGE plpgsql AS $$DECLARE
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
END$$;
CREATE TRIGGER require_sales_variant_axle_interface_catalog_references
BEFORE INSERT OR UPDATE OF product_id, hub_variant_specification, wheelset_variant_specification ON product_variants
FOR EACH ROW EXECUTE FUNCTION public.require_sales_variant_axle_interface_catalog_references();

-- Validate transformed rows with the same final write path, including catalog
-- position, lifecycle and evidence checks. No pricing or inventory is changed.
UPDATE product_variants variant SET hub_variant_specification=variant.hub_variant_specification
FROM products owner WHERE owner.id=variant.product_id AND owner.product_type='hub';
UPDATE products SET hub_specification=hub_specification WHERE product_type='hub';

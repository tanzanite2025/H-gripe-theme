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
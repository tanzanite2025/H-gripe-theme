LOCK TABLE product_categories, product_category_translations, products, product_variants
    IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    wheel_components_id BIGINT;
BEGIN
    SELECT id INTO wheel_components_id
    FROM product_categories
    WHERE slug = 'wheel-components'
      AND parent_id IS NULL
      AND depth = 1
      AND is_enabled;

    IF wheel_components_id IS NULL THEN
        RAISE EXCEPTION 'The enabled wheel-components root category is required before adding hubs';
    END IF;

    IF EXISTS (SELECT 1 FROM product_categories WHERE slug = 'hub') THEN
        RAISE EXCEPTION 'The hub category slug is already in use; resolve its identity and product bindings before installing the dedicated hub category';
    END IF;

    IF EXISTS (SELECT 1 FROM products WHERE product_type = 'hub') THEN
        RAISE EXCEPTION 'Existing hub products require explicit classification before installing dedicated hub support';
    END IF;
END $$;

INSERT INTO product_categories (
    parent_id, name, slug, description, depth, sort_order, is_enabled, created_at, updated_at
)
SELECT
    id,
    'Hubs',
    'hub',
    'System category for individual front hubs, rear hubs and hubsets with dedicated product and SKU specifications.',
    2,
    20,
    TRUE,
    NOW(),
    NOW()
FROM product_categories
WHERE slug = 'wheel-components';

INSERT INTO product_category_translations (
    product_category_id, locale, name, description, created_at, updated_at
)
SELECT
    category.id,
    translation.locale,
    translation.name,
    translation.description,
    NOW(),
    NOW()
FROM product_categories category
CROSS JOIN (
    VALUES
        ('en', 'Hubs', 'Individual front hubs, rear hubs and hubsets with dedicated product and SKU specifications.'),
        ('zh_cn', '花鼓', '使用独立产品级和 SKU 规格的前花鼓、后花鼓及前后花鼓套装商品。')
) AS translation(locale, name, description)
WHERE category.slug = 'hub';

ALTER TABLE products ADD COLUMN hub_specification JSONB;
ALTER TABLE product_variants ADD COLUMN hub_variant_specification JSONB;

CREATE FUNCTION is_valid_hub_product_riding_uses(riding_uses JSONB)
RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE AS $$
    SELECT CASE
        WHEN jsonb_typeof(riding_uses) = 'array' THEN
            jsonb_array_length(riding_uses) > 0
            AND NOT EXISTS (
                SELECT value
                FROM jsonb_array_elements_text(riding_uses) AS item(value)
                WHERE value NOT IN (
                    'road', 'gravel', 'cyclocross', 'cross-country', 'trail', 'enduro',
                    'downhill', 'triathlon-time-trial', 'touring-bikepacking', 'urban-commuting'
                )
            )
            AND (SELECT COUNT(*) FROM jsonb_array_elements_text(riding_uses)) =
                (SELECT COUNT(DISTINCT value) FROM jsonb_array_elements_text(riding_uses) AS item(value))
        ELSE FALSE
    END
$$;

ALTER TABLE products
    DROP CONSTRAINT products_dedicated_product_type_allowed_check,
    DROP CONSTRAINT products_carbon_rim_type_and_specification_check,
    DROP CONSTRAINT products_bicycle_tire_type_and_specification_check,
    DROP CONSTRAINT products_wheelset_type_and_specification_check,
    DROP CONSTRAINT products_spoke_type_and_specification_check;

ALTER TABLE products
    ADD CONSTRAINT products_dedicated_product_type_allowed_check
        CHECK (product_type IN ('', 'carbon_rim', 'bicycle_tire', 'wheelset', 'spoke', 'hub')),
    ADD CONSTRAINT products_carbon_rim_type_and_specification_check
        CHECK (
            (
                product_type = 'carbon_rim'
                AND product_specification_template_id IS NULL
                AND carbon_rim_specification IS NOT NULL
                AND jsonb_typeof(carbon_rim_specification) = 'object'
                AND (carbon_rim_specification->>'schema_version') IS NOT DISTINCT FROM '1'
            )
            OR (product_type <> 'carbon_rim' AND carbon_rim_specification IS NULL)
        ),
    ADD CONSTRAINT products_bicycle_tire_type_and_specification_check
        CHECK (
            (
                product_type = 'bicycle_tire'
                AND product_specification_template_id IS NULL
                AND bicycle_tire_specification IS NOT NULL
                AND jsonb_typeof(bicycle_tire_specification) = 'object'
                AND (bicycle_tire_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                AND (
                    NULLIF(BTRIM(bicycle_tire_specification->>'article_no'), '') IS NULL
                    OR brand_id IS NOT NULL
                )
            )
            OR (product_type <> 'bicycle_tire' AND bicycle_tire_specification IS NULL)
        ),
    ADD CONSTRAINT products_wheelset_type_and_specification_check
        CHECK (
            (
                product_type = 'wheelset'
                AND product_specification_template_id IS NULL
                AND wheelset_specification IS NOT NULL
                AND jsonb_typeof(wheelset_specification) = 'object'
                AND (wheelset_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                AND jsonb_typeof(wheelset_specification->'front_wheel') = 'object'
                AND NULLIF(BTRIM(wheelset_specification->'front_wheel'->>'wheel_size'), '') IS NOT NULL
                AND CASE
                    WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_hole_counts') = 'array'
                    THEN jsonb_array_length(wheelset_specification->'front_wheel'->'spoke_hole_counts') > 0
                    ELSE FALSE
                END
                AND CASE
                    WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'lacing_patterns') = 'array'
                    THEN jsonb_array_length(wheelset_specification->'front_wheel'->'lacing_patterns') > 0
                    ELSE FALSE
                END
                AND jsonb_typeof(wheelset_specification->'rear_wheel') = 'object'
                AND NULLIF(BTRIM(wheelset_specification->'rear_wheel'->>'wheel_size'), '') IS NOT NULL
                AND CASE
                    WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_hole_counts') = 'array'
                    THEN jsonb_array_length(wheelset_specification->'rear_wheel'->'spoke_hole_counts') > 0
                    ELSE FALSE
                END
                AND CASE
                    WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'lacing_patterns') = 'array'
                    THEN jsonb_array_length(wheelset_specification->'rear_wheel'->'lacing_patterns') > 0
                    ELSE FALSE
                END
            ) IS TRUE
            OR (product_type <> 'wheelset' AND wheelset_specification IS NULL)
        ),
    ADD CONSTRAINT products_spoke_type_and_specification_check
        CHECK (
            (
                product_type = 'spoke'
                AND product_specification_template_id IS NULL
                AND spoke_specification IS NOT NULL
                AND jsonb_typeof(spoke_specification) = 'object'
                AND (spoke_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                AND NULLIF(BTRIM(spoke_specification->>'model_name'), '') IS NOT NULL
            )
            OR (product_type <> 'spoke' AND spoke_specification IS NULL)
        ),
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

ALTER TABLE product_variants
    ADD CONSTRAINT product_variants_hub_variant_specification_object_check
        CHECK (hub_variant_specification IS NULL OR jsonb_typeof(hub_variant_specification) = 'object');

CREATE INDEX idx_products_dedicated_hub_type
    ON products(product_type)
    WHERE product_type = 'hub' AND deleted_at IS NULL;

CREATE FUNCTION protect_hub_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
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
END $$;

CREATE TRIGGER protect_hub_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_hub_system_category_identity_and_tree_position();

CREATE FUNCTION require_hub_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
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

CREATE FUNCTION require_hub_sku_specification_for_hub_products()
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

CREATE TRIGGER require_hub_sku_specification_for_hub_products
BEFORE INSERT OR UPDATE OF product_id, hub_variant_specification ON product_variants
FOR EACH ROW EXECUTE FUNCTION require_hub_sku_specification_for_hub_products();

COMMENT ON COLUMN products.hub_specification IS
    'Versioned product-level model, riding-use and shared position facts for dedicated hub products; separate from fitment hub catalog identities.';

COMMENT ON COLUMN product_variants.hub_variant_specification IS
    'Per-SKU front/rear axle, brake, spoke and drive configuration for dedicated hub products.';

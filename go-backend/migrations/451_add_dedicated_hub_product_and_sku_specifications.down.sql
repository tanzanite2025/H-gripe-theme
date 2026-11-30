DO $$
DECLARE
    hub_category_id BIGINT;
BEGIN
    SELECT id INTO hub_category_id FROM product_categories WHERE slug = 'hub';
    IF EXISTS (
        SELECT 1 FROM products
        WHERE product_type = 'hub' OR hub_specification IS NOT NULL
    ) OR EXISTS (
        SELECT 1 FROM product_variants WHERE hub_variant_specification IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'Cannot remove hub product support while hub product or SKU specifications exist';
    END IF;
    IF hub_category_id IS NOT NULL AND (
        EXISTS (SELECT 1 FROM products WHERE product_category_id = hub_category_id)
        OR EXISTS (SELECT 1 FROM product_categories WHERE parent_id = hub_category_id)
        OR EXISTS (SELECT 1 FROM quick_buy_step_product_categories WHERE product_category_id = hub_category_id)
    ) THEN
        RAISE EXCEPTION 'Cannot remove the hub system category while products or QUICKBUY steps reference it';
    END IF;
END $$;

DROP TRIGGER require_hub_sku_specification_for_hub_products ON product_variants;
DROP FUNCTION require_hub_sku_specification_for_hub_products();
DROP TRIGGER require_hub_product_type_and_system_category_binding ON products;
DROP FUNCTION require_hub_product_type_and_system_category_binding();
DROP TRIGGER protect_hub_system_category_identity_and_tree_position ON product_categories;
DROP FUNCTION protect_hub_system_category_identity_and_tree_position();

DROP INDEX idx_products_dedicated_hub_type;

ALTER TABLE product_variants
    DROP CONSTRAINT product_variants_hub_variant_specification_object_check,
    DROP COLUMN hub_variant_specification;

ALTER TABLE products
    DROP CONSTRAINT products_hub_type_and_specification_check,
    DROP CONSTRAINT products_dedicated_product_type_allowed_check,
    DROP CONSTRAINT products_carbon_rim_type_and_specification_check,
    DROP CONSTRAINT products_bicycle_tire_type_and_specification_check,
    DROP CONSTRAINT products_wheelset_type_and_specification_check,
    DROP CONSTRAINT products_spoke_type_and_specification_check;

DROP FUNCTION is_valid_hub_product_riding_uses(JSONB);

ALTER TABLE products
    ADD CONSTRAINT products_dedicated_product_type_allowed_check
        CHECK (product_type IN ('', 'carbon_rim', 'bicycle_tire', 'wheelset', 'spoke')),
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
        );

DELETE FROM product_category_translations
WHERE product_category_id = (SELECT id FROM product_categories WHERE slug = 'hub');
DELETE FROM product_categories WHERE slug = 'hub';
ALTER TABLE products DROP COLUMN hub_specification;

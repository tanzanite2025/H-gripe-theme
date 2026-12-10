LOCK TABLE product_categories, product_category_translations, products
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
        RAISE EXCEPTION 'The enabled wheel-components root category is required before adding spoke nipples';
    END IF;

    IF EXISTS (SELECT 1 FROM product_categories WHERE slug = 'spoke-nipples') THEN
        RAISE EXCEPTION 'The spoke-nipples category slug is already in use; resolve its identity before seeding the system category';
    END IF;
END $$;

ALTER TABLE products
    ADD COLUMN spoke_nipple_specification JSONB;

ALTER TABLE products
    DROP CONSTRAINT products_dedicated_product_type_allowed_check,
    ADD CONSTRAINT products_dedicated_product_type_allowed_check
        CHECK (product_type IN ('', 'carbon_rim', 'bicycle_tire', 'wheelset', 'spoke', 'hub', 'spoke_nipple')),
    ADD CONSTRAINT products_spoke_nipple_type_and_specification_check
        CHECK (
            (
                product_type = 'spoke_nipple'
                AND product_specification_template_id IS NULL
                AND spoke_nipple_specification IS NOT NULL
                AND jsonb_typeof(spoke_nipple_specification) = 'object'
                AND (spoke_nipple_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                AND NULLIF(BTRIM(spoke_nipple_specification->>'model_name'), '') IS NOT NULL
                AND (
                    spoke_nipple_specification->>'rim_nipple_position' IS NULL
                    OR spoke_nipple_specification->>'rim_nipple_position' IN ('internal', 'external')
                )
                AND (
                    spoke_nipple_specification->>'anti_loosening_method' IS NULL
                    OR spoke_nipple_specification->>'anti_loosening_method' IN (
                        'none',
                        'mechanical_self_locking',
                        'thread_locking_treatment',
                        'manufacturer_specific'
                    )
                )
            )
            OR (product_type <> 'spoke_nipple' AND spoke_nipple_specification IS NULL)
        );

CREATE INDEX idx_products_dedicated_spoke_nipple_type
    ON products(product_type)
    WHERE product_type = 'spoke_nipple' AND deleted_at IS NULL;

INSERT INTO product_categories (
    parent_id,
    name,
    slug,
    description,
    depth,
    sort_order,
    is_enabled,
    created_at,
    updated_at
)
SELECT
    id,
    'Spoke Nipples',
    'spoke-nipples',
    'System category for individual bicycle spoke nipple products.',
    2,
    26,
    TRUE,
    NOW(),
    NOW()
FROM product_categories
WHERE slug = 'wheel-components';

INSERT INTO product_category_translations (
    product_category_id,
    locale,
    name,
    description,
    created_at,
    updated_at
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
        ('en', 'Spoke Nipples', 'Individual bicycle spoke nipple products.'),
        ('zh_cn', '辐条帽', '独立销售的自行车辐条帽产品。')
) AS translation(locale, name, description)
WHERE category.slug = 'spoke-nipples';

CREATE OR REPLACE FUNCTION protect_system_product_category_identity_and_enabled_state()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spoke-repair-kits',
        'spokes',
        'spoke-nipples',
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
END $$;

CREATE OR REPLACE FUNCTION validate_system_product_category_paths()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    protected_system_category_slugs CONSTANT TEXT[] := ARRAY[
        'wheelset',
        'wheel-components',
        'carbon-rim',
        'tire',
        'spoke-repair-kits',
        'spokes',
        'spoke-nipples',
        'hub'
    ];
    invalid_system_category_slug TEXT;
BEGIN
    WITH RECURSIVE system_category_paths AS (
        SELECT category.id AS category_id, category.id AS ancestor_id,
               category.parent_id AS ancestor_parent_id, category.depth AS ancestor_depth,
               category.is_enabled AS ancestor_enabled, ARRAY[category.id] AS ancestor_ids,
               1 AS path_length, TRUE AS edges_valid
        FROM product_categories category
        WHERE category.slug = ANY(protected_system_category_slugs)

        UNION ALL

        SELECT path.category_id, parent.id, parent.parent_id, parent.depth,
               parent.is_enabled, path.ancestor_ids || parent.id, path.path_length + 1,
               path.edges_valid AND path.ancestor_depth = parent.depth + 1
        FROM system_category_paths path
        JOIN product_categories parent ON parent.id = path.ancestor_parent_id
        WHERE path.path_length <= 5 AND NOT parent.id = ANY(path.ancestor_ids)
    ), valid_system_category_paths AS (
        SELECT category_id
        FROM system_category_paths
        GROUP BY category_id
        HAVING BOOL_AND(ancestor_enabled) AND BOOL_AND(edges_valid)
           AND BOOL_OR(ancestor_parent_id IS NULL AND ancestor_depth = 1 AND path_length BETWEEN 1 AND 5)
    )
    SELECT category.slug INTO invalid_system_category_slug
    FROM product_categories category
    LEFT JOIN valid_system_category_paths path ON path.category_id = category.id
    WHERE category.slug = ANY(protected_system_category_slugs) AND path.category_id IS NULL
    LIMIT 1;

    IF invalid_system_category_slug IS NOT NULL THEN
        RAISE EXCEPTION 'System product category % must remain on a complete enabled category path no deeper than five levels', invalid_system_category_slug USING ERRCODE = '23514';
    END IF;

    RETURN NULL;
END $$;

CREATE FUNCTION require_spoke_nipple_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;

CREATE TRIGGER require_spoke_nipple_product_type_and_system_category_binding
BEFORE INSERT OR UPDATE OF product_category_id, product_type ON products
FOR EACH ROW EXECUTE FUNCTION require_spoke_nipple_product_type_and_system_category_binding();

COMMENT ON COLUMN products.spoke_nipple_specification IS
    'Versioned product-level manufacturer facts for spoke nipples; sale quantities, price, and stock remain on product variants.';

LOCK TABLE product_categories, products IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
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
        RAISE EXCEPTION 'Cannot roll back category visibility while system category % has a disabled or invalid ancestor path', invalid_system_category_slug;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM products product
        JOIN product_categories category ON category.id = product.product_category_id
        WHERE product.product_type IN ('wheelset', 'spoke', 'hub', 'spoke_nipple', 'carbon_spoke')
          AND category.is_enabled IS DISTINCT FROM TRUE
    ) THEN
        RAISE EXCEPTION 'Cannot roll back category visibility while dedicated products remain assigned to disabled categories';
    END IF;
END $$;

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
END $$;

CREATE OR REPLACE FUNCTION require_wheelset_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;

CREATE OR REPLACE FUNCTION require_spoke_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;

CREATE OR REPLACE FUNCTION require_hub_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'hub' OR OLD.product_type = 'hub') THEN
        RAISE EXCEPTION 'Dedicated hub product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled FROM product_categories WHERE id = NEW.product_category_id;
    IF NEW.product_type = 'hub' AND (category_slug IS DISTINCT FROM 'hub' OR category_enabled IS DISTINCT FROM TRUE) THEN
        RAISE EXCEPTION 'hub products must belong to the enabled hub system category' USING ERRCODE = '23514';
    ELSIF NEW.product_type <> 'hub' AND category_slug = 'hub' THEN
        RAISE EXCEPTION 'hub is reserved for dedicated hub products' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION require_spoke_nipple_product_type_and_system_category_binding()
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

CREATE OR REPLACE FUNCTION require_carbon_spoke_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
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
END $$;

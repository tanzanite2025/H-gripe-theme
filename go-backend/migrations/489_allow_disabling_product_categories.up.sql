LOCK TABLE product_categories, products IN SHARE ROW EXCLUSIVE MODE;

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
        HAVING BOOL_AND(edges_valid)
           AND BOOL_OR(ancestor_parent_id IS NULL AND ancestor_depth = 1 AND path_length BETWEEN 1 AND 5)
    )
    SELECT category.slug INTO invalid_system_category_slug
    FROM product_categories category
    LEFT JOIN valid_system_category_paths path ON path.category_id = category.id
    WHERE category.slug = ANY(protected_system_category_slugs)
      AND path.category_id IS NULL
    LIMIT 1;

    IF invalid_system_category_slug IS NOT NULL THEN
        RAISE EXCEPTION 'System product category % must remain on a complete category path no deeper than five levels', invalid_system_category_slug USING ERRCODE = '23514';
    END IF;

    RETURN NULL;
END $$;

CREATE OR REPLACE FUNCTION require_wheelset_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
    category_binding_changed BOOLEAN := TRUE;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        category_binding_changed := NEW.product_category_id IS DISTINCT FROM OLD.product_category_id;
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'wheelset' OR OLD.product_type = 'wheelset') THEN
        RAISE EXCEPTION 'Dedicated wheelset product type is immutable' USING ERRCODE = '23514';
    END IF;

    IF NEW.product_type = 'wheelset' THEN
        SELECT slug, is_enabled INTO category_slug, category_enabled
        FROM product_categories
        WHERE id = NEW.product_category_id;

        IF category_slug IS DISTINCT FROM 'wheelset' THEN
            RAISE EXCEPTION 'wheelset products must belong to the wheelset system category' USING ERRCODE = '23514';
        END IF;
        IF category_enabled IS DISTINCT FROM TRUE AND category_binding_changed THEN
            RAISE EXCEPTION 'new wheelset product bindings must use an enabled wheelset category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION require_spoke_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
    category_binding_changed BOOLEAN := TRUE;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        category_binding_changed := NEW.product_category_id IS DISTINCT FROM OLD.product_category_id;
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'spoke' OR OLD.product_type = 'spoke') THEN
        RAISE EXCEPTION 'Dedicated spoke product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'spoke' THEN
        IF category_slug IS DISTINCT FROM 'spokes' THEN
            RAISE EXCEPTION 'spoke products must belong to the spokes system category' USING ERRCODE = '23514';
        END IF;
        IF category_enabled IS DISTINCT FROM TRUE AND category_binding_changed THEN
            RAISE EXCEPTION 'new spoke product bindings must use an enabled spokes category' USING ERRCODE = '23514';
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
    category_binding_changed BOOLEAN := TRUE;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        category_binding_changed := NEW.product_category_id IS DISTINCT FROM OLD.product_category_id;
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'hub' OR OLD.product_type = 'hub') THEN
        RAISE EXCEPTION 'Dedicated hub product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'hub' THEN
        IF category_slug IS DISTINCT FROM 'hub' THEN
            RAISE EXCEPTION 'hub products must belong to the hub system category' USING ERRCODE = '23514';
        END IF;
        IF category_enabled IS DISTINCT FROM TRUE AND category_binding_changed THEN
            RAISE EXCEPTION 'new hub product bindings must use an enabled hub category' USING ERRCODE = '23514';
        END IF;
    ELSIF category_slug = 'hub' THEN
        RAISE EXCEPTION 'hub is reserved for dedicated hub products' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION require_spoke_nipple_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
    category_binding_changed BOOLEAN := TRUE;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        category_binding_changed := NEW.product_category_id IS DISTINCT FROM OLD.product_category_id;
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'spoke_nipple' OR OLD.product_type = 'spoke_nipple') THEN
        RAISE EXCEPTION 'Dedicated spoke nipple product type is immutable' USING ERRCODE = '23514';
    END IF;

    SELECT slug, is_enabled INTO category_slug, category_enabled
    FROM product_categories
    WHERE id = NEW.product_category_id;

    IF NEW.product_type = 'spoke_nipple' THEN
        IF category_slug IS DISTINCT FROM 'spoke-nipples' THEN
            RAISE EXCEPTION 'spoke nipple products must belong to the spoke-nipples system category' USING ERRCODE = '23514';
        END IF;
        IF category_enabled IS DISTINCT FROM TRUE AND category_binding_changed THEN
            RAISE EXCEPTION 'new spoke nipple product bindings must use an enabled spoke-nipples category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION require_carbon_spoke_product_type_and_system_category_binding()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    category_slug TEXT;
    category_enabled BOOLEAN;
    category_binding_changed BOOLEAN := TRUE;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        category_binding_changed := NEW.product_category_id IS DISTINCT FROM OLD.product_category_id;
    END IF;

    IF TG_OP = 'UPDATE'
       AND NEW.product_type IS DISTINCT FROM OLD.product_type
       AND (NEW.product_type = 'carbon_spoke' OR OLD.product_type = 'carbon_spoke') THEN
        RAISE EXCEPTION 'Dedicated carbon spoke product type is immutable' USING ERRCODE = '23514';
    END IF;

    IF NEW.product_type = 'carbon_spoke' THEN
        SELECT slug, is_enabled INTO category_slug, category_enabled
        FROM product_categories
        WHERE id = NEW.product_category_id;

        IF category_slug IS DISTINCT FROM 'carbon-spokes' THEN
            RAISE EXCEPTION 'carbon spoke products must belong to the carbon-spokes system category' USING ERRCODE = '23514';
        END IF;
        IF category_enabled IS DISTINCT FROM TRUE AND category_binding_changed THEN
            RAISE EXCEPTION 'new carbon spoke product bindings must use an enabled carbon-spokes category' USING ERRCODE = '23514';
        END IF;
    END IF;

    RETURN NEW;
END $$;

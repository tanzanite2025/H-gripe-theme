LOCK TABLE product_categories IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    wheelset_id BIGINT;
    wheel_components_id BIGINT;
BEGIN
    SELECT id INTO wheelset_id
    FROM product_categories
    WHERE slug = 'wheelset'
      AND parent_id IS NULL
      AND depth = 1
      AND is_enabled;

    SELECT id INTO wheel_components_id
    FROM product_categories
    WHERE slug = 'wheel-components'
      AND parent_id IS NULL
      AND depth = 1
      AND is_enabled;

    IF wheelset_id IS NULL OR wheel_components_id IS NULL THEN
        RAISE EXCEPTION 'The enabled wheelset and wheel-components root categories are required to restore the previous category rules';
    END IF;

    IF NOT EXISTS (SELECT 1 FROM product_categories WHERE slug = 'carbon-rim' AND parent_id = wheelset_id AND depth = 2 AND is_enabled)
       OR NOT EXISTS (SELECT 1 FROM product_categories WHERE slug = 'tire' AND parent_id = wheel_components_id AND depth = 2 AND is_enabled)
       OR NOT EXISTS (SELECT 1 FROM product_categories WHERE slug = 'spoke-repair-kits' AND parent_id = wheel_components_id AND depth = 2 AND is_enabled)
       OR NOT EXISTS (SELECT 1 FROM product_categories WHERE slug = 'spokes' AND parent_id = wheel_components_id AND depth = 2 AND is_enabled)
       OR NOT EXISTS (SELECT 1 FROM product_categories WHERE slug = 'hub' AND parent_id = wheel_components_id AND depth = 2 AND is_enabled) THEN
        RAISE EXCEPTION 'System product categories must be returned to their previous parents before rollback';
    END IF;
END $$;

DROP TRIGGER validate_system_product_category_paths ON product_categories;
DROP FUNCTION validate_system_product_category_paths();
DROP TRIGGER serialize_product_category_hierarchy_writes ON product_categories;
DROP FUNCTION serialize_product_category_hierarchy_writes();
DROP TRIGGER protect_system_product_category_identity_and_enabled_state ON product_categories;
DROP FUNCTION protect_system_product_category_identity_and_enabled_state();

CREATE FUNCTION protect_carbon_rim_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug IN ('wheel-components', 'carbon-rim') THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'System category % cannot be deleted', OLD.slug USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'System category % identity cannot be changed', OLD.slug USING ERRCODE = '23514';
        END IF;
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    IF NEW.slug = 'wheel-components' AND (NEW.parent_id IS NOT NULL OR NEW.depth <> 1 OR NOT NEW.is_enabled) THEN
        RAISE EXCEPTION 'wheel-components must remain an enabled root category' USING ERRCODE = '23514';
    END IF;
    IF NEW.slug = 'carbon-rim' AND NOT NEW.is_enabled THEN
        RAISE EXCEPTION 'carbon-rim must remain enabled' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER protect_carbon_rim_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_carbon_rim_system_category_identity_and_tree_position();

CREATE FUNCTION protect_bicycle_tire_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'tire' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The tire system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The tire system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'tire' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent
            WHERE parent.id = NEW.parent_id
              AND parent.slug = 'wheel-components'
              AND parent.parent_id IS NULL
              AND parent.depth = 1
              AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'tire must remain enabled directly under wheel-components' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE TRIGGER protect_bicycle_tire_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_bicycle_tire_system_category_identity_and_tree_position();

CREATE FUNCTION protect_wheelset_system_category_identity()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'wheelset' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The wheelset system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The wheelset system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'wheelset' AND NOT NEW.is_enabled THEN
        RAISE EXCEPTION 'The wheelset system category must remain enabled' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE TRIGGER protect_wheelset_system_category_identity
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_wheelset_system_category_identity();

CREATE FUNCTION protect_spokes_system_category_identity_and_tree_position()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.slug = 'spokes' THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'The spokes system category cannot be deleted' USING ERRCODE = '23514';
        END IF;
        IF NEW.id IS DISTINCT FROM OLD.id OR NEW.slug IS DISTINCT FROM OLD.slug THEN
            RAISE EXCEPTION 'The spokes system category identity cannot be changed' USING ERRCODE = '23514';
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    IF NEW.slug = 'spokes' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent
            WHERE parent.id = NEW.parent_id
              AND parent.slug = 'wheel-components'
              AND parent.parent_id IS NULL
              AND parent.depth = 1
              AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'spokes must remain enabled directly under wheel-components' USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END $$;

CREATE TRIGGER protect_spokes_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_spokes_system_category_identity_and_tree_position();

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

LOCK TABLE product_categories, products IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    wheelset_id BIGINT;
    wheel_components_id BIGINT;
    carbon_parent_id BIGINT;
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

    SELECT parent_id INTO carbon_parent_id
    FROM product_categories
    WHERE slug = 'carbon-rim'
      AND depth = 2
      AND is_enabled;

    IF wheelset_id IS NULL OR wheel_components_id IS NULL THEN
        RAISE EXCEPTION 'The enabled wheelset and wheel-components root categories are required to restore carbon-rim';
    END IF;
    IF carbon_parent_id IS DISTINCT FROM wheelset_id THEN
        RAISE EXCEPTION 'The enabled carbon-rim category must remain under wheelset before rollback';
    END IF;
END $$;

DROP TRIGGER protect_carbon_rim_system_category_identity_and_tree_position ON product_categories;
DROP FUNCTION protect_carbon_rim_system_category_identity_and_tree_position();

UPDATE product_categories
SET parent_id = (SELECT id FROM product_categories WHERE slug = 'wheel-components'),
    updated_at = NOW()
WHERE slug = 'carbon-rim';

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
    IF NEW.slug = 'carbon-rim' AND (
        NEW.depth <> 2 OR NOT NEW.is_enabled OR NOT EXISTS (
            SELECT 1 FROM product_categories parent WHERE parent.id = NEW.parent_id
            AND parent.slug = 'wheel-components' AND parent.parent_id IS NULL AND parent.depth = 1 AND parent.is_enabled
        )
    ) THEN
        RAISE EXCEPTION 'carbon-rim must remain enabled directly under wheel-components' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER protect_carbon_rim_system_category_identity_and_tree_position
BEFORE INSERT OR UPDATE OR DELETE ON product_categories
FOR EACH ROW EXECUTE FUNCTION protect_carbon_rim_system_category_identity_and_tree_position();

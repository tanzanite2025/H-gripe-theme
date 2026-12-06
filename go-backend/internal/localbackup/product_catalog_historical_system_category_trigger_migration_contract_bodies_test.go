package localbackup

const historicalBicycleTireCategoryTriggerFunctionBody = `BEGIN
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
END`

const historicalHubCategoryTriggerFunctionBody = `BEGIN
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
END`

const historicalSpokesCategoryTriggerFunctionBody = `BEGIN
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
END`

const historicalWheelsetCategoryTriggerFunctionBody = `BEGIN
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
END`

LOCK TABLE product_categories, storefront_redirect_rules IN SHARE ROW EXCLUSIVE MODE;

ALTER TABLE product_categories
    ADD COLUMN public_route_slug VARCHAR(120) NOT NULL DEFAULT '';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM product_categories WHERE slug = 'wheelset'
    ) THEN
        RAISE EXCEPTION 'The wheelset system category is missing';
    END IF;

    IF EXISTS (
        SELECT 1 FROM product_categories WHERE slug = 'carbon-wheelset'
    ) THEN
        RAISE EXCEPTION 'The carbon-wheelset public route segment is already a system category slug';
    END IF;
END $$;

CREATE UNIQUE INDEX product_categories_public_route_segment_unique_idx
    ON product_categories (COALESCE(NULLIF(public_route_slug, ''), slug));

UPDATE product_categories
SET public_route_slug = 'carbon-wheelset', updated_at = NOW()
WHERE slug = 'wheelset';

DELETE FROM storefront_redirect_rules
WHERE reason = 'Migration 473 moved wheelset categories below Flagship Products.';

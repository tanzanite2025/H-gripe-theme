LOCK TABLE product_categories, product_category_translations, storefront_redirect_rules
    IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    flagship_products_id BIGINT;
BEGIN
    SELECT id INTO flagship_products_id
    FROM product_categories
    WHERE slug = 'flagship-products';

    IF flagship_products_id IS NULL THEN
        RAISE EXCEPTION 'The flagship-products category is missing before this rollback';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM product_categories
        WHERE parent_id = flagship_products_id
          AND slug NOT IN ('wheelset', 'carbon-rim')
    ) THEN
        RAISE EXCEPTION 'Flagship Products has categories outside the migration-owned wheelset categories';
    END IF;

    IF EXISTS (
        SELECT 1 FROM products WHERE product_category_id = flagship_products_id
    ) THEN
        RAISE EXCEPTION 'Products are assigned directly to Flagship Products and must be reassigned before rollback';
    END IF;
END $$;

UPDATE product_categories
SET
    parent_id = NULL,
    name = 'Flagship Products',
    description = 'System category for flagship products.',
    depth = 1,
    sort_order = 10,
    updated_at = NOW()
WHERE slug = 'wheelset';

UPDATE product_categories
SET
    parent_id = (SELECT id FROM product_categories WHERE slug = 'wheelset'),
    depth = 2,
    sort_order = 30,
    updated_at = NOW()
WHERE slug = 'carbon-rim';

UPDATE product_category_translations
SET
    name = CASE locale
        WHEN 'zh_cn' THEN '旗舰产品'
        ELSE 'Flagship Products'
    END,
    description = CASE locale
        WHEN 'zh_cn' THEN '旗舰产品分类。'
        ELSE 'Flagship product category.'
    END,
    updated_at = NOW()
WHERE product_category_id = (SELECT id FROM product_categories WHERE slug = 'wheelset')
  AND locale IN ('en', 'zh_cn');

DELETE FROM storefront_redirect_rules
WHERE reason = 'Migration 473 moved wheelset categories below Flagship Products.';

DELETE FROM product_categories
WHERE slug = 'flagship-products';

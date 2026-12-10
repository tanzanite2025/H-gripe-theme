LOCK TABLE product_categories, product_category_translations, storefront_redirect_rules
    IN SHARE ROW EXCLUSIVE MODE;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM product_categories WHERE slug = 'flagship-products'
    ) THEN
        RAISE EXCEPTION 'The flagship-products category already exists before this migration';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM product_categories wheelset
        JOIN product_categories carbon_rim ON carbon_rim.parent_id = wheelset.id
        WHERE wheelset.slug = 'wheelset'
          AND wheelset.parent_id IS NULL
          AND wheelset.depth = 1
          AND wheelset.is_enabled
          AND carbon_rim.slug = 'carbon-rim'
          AND carbon_rim.depth = 2
          AND carbon_rim.is_enabled
    ) THEN
        RAISE EXCEPTION 'The enabled wheelset root and its carbon-rim child are required before this migration';
    END IF;
END $$;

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
VALUES (
    NULL,
    'Flagship Products',
    'flagship-products',
    'Top-level category for flagship bicycle products.',
    1,
    10,
    TRUE,
    NOW(),
    NOW()
);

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
        ('en', 'Flagship Products', 'Top-level category for flagship bicycle products.'),
        ('zh_cn', '旗舰产品', '旗舰自行车产品的一级分类。')
) AS translation(locale, name, description)
WHERE category.slug = 'flagship-products'
ON CONFLICT (product_category_id, locale) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = NOW();

UPDATE product_categories
SET
    parent_id = (SELECT id FROM product_categories WHERE slug = 'flagship-products'),
    name = 'Carbon Wheelsets',
    description = 'System category for complete carbon wheelsets used by guided selection and storefront filtering.',
    depth = 2,
    sort_order = 10,
    updated_at = NOW()
WHERE slug = 'wheelset';

UPDATE product_category_translations
SET
    name = CASE locale
        WHEN 'zh_cn' THEN '碳纤维轮组'
        ELSE 'Carbon Wheelsets'
    END,
    description = CASE locale
        WHEN 'zh_cn' THEN '用于轮组选择和商店筛选的完整碳纤维轮组产品。'
        ELSE 'Complete carbon wheelset products used by guided selection and storefront filtering.'
    END,
    updated_at = NOW()
WHERE product_category_id = (SELECT id FROM product_categories WHERE slug = 'wheelset')
  AND locale IN ('en', 'zh_cn');

UPDATE product_categories
SET
    parent_id = (SELECT id FROM product_categories WHERE slug = 'flagship-products'),
    depth = 2,
    sort_order = 20,
    updated_at = NOW()
WHERE slug = 'carbon-rim';

WITH locale_prefixes(locale, path_prefix) AS (
    VALUES
        ('en', ''),
        ('zh_cn', '/zh_cn'),
        ('fr', '/fr'),
        ('de', '/de'),
        ('es', '/es'),
        ('ja', '/ja'),
        ('ko', '/ko'),
        ('it', '/it'),
        ('pt', '/pt'),
        ('ru', '/ru'),
        ('ar', '/ar'),
        ('nl', '/nl'),
        ('tr', '/tr'),
        ('id', '/id'),
        ('th', '/th'),
        ('sv', '/sv'),
        ('da', '/da'),
        ('fi', '/fi'),
        ('hi', '/hi'),
        ('ms', '/ms')
), redirect_paths(source_path, target_path) AS (
    SELECT
        path_prefix || '/shop/wheelset',
        path_prefix || '/shop/flagship-products/wheelset'
    FROM locale_prefixes

    UNION ALL

    SELECT
        path_prefix || '/shop/wheelset/carbon-rim',
        path_prefix || '/shop/flagship-products/carbon-rim'
    FROM locale_prefixes
)
INSERT INTO storefront_redirect_rules (
    source_path,
    target_path,
    status_code,
    state,
    reason,
    created_by_id,
    published_at,
    created_at,
    updated_at
)
SELECT
    source_path,
    target_path,
    301,
    'published',
    'Migration 473 moved wheelset categories below Flagship Products.',
    0,
    NOW(),
    NOW(),
    NOW()
FROM redirect_paths
ON CONFLICT (source_path) DO UPDATE SET
    target_path = EXCLUDED.target_path,
    status_code = EXCLUDED.status_code,
    state = EXCLUDED.state,
    reason = EXCLUDED.reason,
    published_at = EXCLUDED.published_at,
    disabled_at = NULL,
    updated_at = NOW();

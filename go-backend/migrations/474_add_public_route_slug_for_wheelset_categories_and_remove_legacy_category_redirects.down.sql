LOCK TABLE product_categories, storefront_redirect_rules IN SHARE ROW EXCLUSIVE MODE;

DROP INDEX product_categories_public_route_segment_unique_idx;

ALTER TABLE product_categories
    DROP COLUMN public_route_slug;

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

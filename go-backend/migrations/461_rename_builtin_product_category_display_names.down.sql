-- Restore only the labels written by migration 461. Stable category identity
-- and all product/category relationships remain untouched.
UPDATE product_categories
SET
    name = CASE slug
        WHEN 'wheelset' THEN 'Wheelsets'
        WHEN 'wheel-components' THEN 'Wheel Components'
    END,
    description = CASE slug
        WHEN 'wheelset' THEN 'System category for complete wheelset products used by guided selection and storefront filtering.'
        WHEN 'wheel-components' THEN 'System category for wheel components used by storefront category filtering.'
    END,
    updated_at = NOW()
WHERE (slug = 'wheelset' AND name = 'Flagship Products')
   OR (slug = 'wheel-components' AND name = 'Components & Accessories');

UPDATE product_category_translations translation
SET
    name = CASE category.slug
        WHEN 'wheelset' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '轮组'
            ELSE 'Wheelsets'
        END
        WHEN 'wheel-components' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '轮组配件'
            ELSE 'Wheel Components'
        END
    END,
    description = CASE category.slug
        WHEN 'wheelset' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '完整轮组产品。'
            ELSE 'Complete wheelset products.'
        END
        WHEN 'wheel-components' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '轮组配件产品。'
            ELSE 'Wheel component products.'
        END
    END,
    updated_at = NOW()
FROM product_categories category
WHERE translation.product_category_id = category.id
  AND translation.locale IN ('en', 'zh_cn')
  AND ((category.slug = 'wheelset' AND translation.name = 'Flagship Products')
    OR (category.slug = 'wheel-components' AND translation.name = 'Components & Accessories'));

-- Rename the two existing built-in roots without changing their stable slugs,
-- IDs, parent relationships, product bindings, or child categories.
UPDATE product_categories
SET
    name = CASE slug
        WHEN 'wheelset' THEN 'Flagship Products'
        WHEN 'wheel-components' THEN 'Components & Accessories'
    END,
    description = CASE slug
        WHEN 'wheelset' THEN 'System category for flagship products.'
        WHEN 'wheel-components' THEN 'System category for wheel components and accessories.'
    END,
    updated_at = NOW()
WHERE slug IN ('wheelset', 'wheel-components');

UPDATE product_category_translations translation
SET
    name = CASE category.slug
        WHEN 'wheelset' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '旗舰产品'
            ELSE 'Flagship Products'
        END
        WHEN 'wheel-components' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '组件与配件'
            ELSE 'Components & Accessories'
        END
    END,
    description = CASE category.slug
        WHEN 'wheelset' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '旗舰产品分类。'
            ELSE 'Flagship product category.'
        END
        WHEN 'wheel-components' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '轮组组件与配件分类。'
            ELSE 'Wheel component and accessory category.'
        END
    END,
    updated_at = NOW()
FROM product_categories category
WHERE translation.product_category_id = category.id
  AND category.slug IN ('wheelset', 'wheel-components')
  AND translation.locale IN ('en', 'zh_cn');

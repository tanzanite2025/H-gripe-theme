UPDATE product_categories
SET name = 'Spokes', updated_at = NOW()
WHERE slug = 'spokes'
  AND name = 'Stainless Steel Spokes';

UPDATE product_category_translations translation
SET
    name = CASE translation.locale
        WHEN 'zh_cn' THEN '辐条'
        ELSE 'Spokes'
    END,
    updated_at = NOW()
FROM product_categories category
WHERE translation.product_category_id = category.id
  AND category.slug = 'spokes'
  AND translation.locale IN ('en', 'zh_cn')
  AND translation.name IN ('Stainless Steel Spokes', '不锈钢辐条');

UPDATE product_categories
SET name = 'Stainless Steel Spokes', updated_at = NOW()
WHERE slug = 'spokes';

UPDATE product_category_translations translation
SET
    name = CASE translation.locale
        WHEN 'zh_cn' THEN '不锈钢辐条'
        ELSE 'Stainless Steel Spokes'
    END,
    updated_at = NOW()
FROM product_categories category
WHERE translation.product_category_id = category.id
  AND category.slug = 'spokes'
  AND translation.locale IN ('en', 'zh_cn');

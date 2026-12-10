LOCK TABLE product_categories IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    flagship_products_id BIGINT;
BEGIN
    SELECT id INTO flagship_products_id
    FROM product_categories
    WHERE slug = 'flagship-products'
      AND parent_id IS NULL
      AND depth = 1
      AND is_enabled;

    IF flagship_products_id IS NULL THEN
        RAISE EXCEPTION 'The enabled Flagship Products root is required before adding Carbon Fiber Spokes';
    END IF;

    INSERT INTO product_categories (parent_id, name, slug, depth, sort_order)
    VALUES (flagship_products_id, 'Carbon Fiber Spokes', 'carbon-spokes', 2, 30);
END $$;

INSERT INTO product_category_translations (product_category_id, locale, name)
SELECT category.id, translation.locale, translation.name
FROM product_categories AS category
CROSS JOIN (VALUES
    ('en', 'Carbon Fiber Spokes'),
    ('zh_cn', '碳纤维辐条'),
    ('fr', 'Rayons en fibre de carbone'),
    ('de', 'Carbon-Speichen'),
    ('es', 'Radios de fibra de carbono'),
    ('ja', 'カーボンスポーク'),
    ('ko', '카본 스포크'),
    ('it', 'Raggi in fibra di carbonio'),
    ('pt', 'Raios de fibra de carbono'),
    ('ru', 'Карбоновые спицы'),
    ('ar', 'أسلاك عجلات من ألياف الكربون'),
    ('nl', 'Carbon spaken'),
    ('tr', 'Karbon fiber jant telleri'),
    ('id', 'Jari-jari serat karbon'),
    ('th', 'ซี่ลวดคาร์บอนไฟเบอร์'),
    ('sv', 'Kolfiberekrar'),
    ('da', 'Kulfibereger'),
    ('fi', 'Hiilikuitupinnat'),
    ('hi', 'कार्बन फाइबर स्पोक'),
    ('ms', 'Jejari gentian karbon')
) AS translation(locale, name)
WHERE category.slug = 'carbon-spokes';

LOCK TABLE products IN SHARE ROW EXCLUSIVE MODE;

ALTER TABLE products
    DROP CONSTRAINT products_spoke_nipple_type_and_specification_check;

UPDATE products
SET spoke_nipple_specification = jsonb_set(
    spoke_nipple_specification,
    '{schema_version}',
    '3'::jsonb,
    TRUE
)
WHERE product_type = 'spoke_nipple'
  AND spoke_nipple_specification->>'schema_version' = '2';

UPDATE products AS nipple
SET spoke_nipple_specification = jsonb_set(
    jsonb_set(
        nipple.spoke_nipple_specification,
        '{rim_side_tool_size_mm}',
        '5.5'::jsonb,
        TRUE
    ),
    '{source_urls}',
    CASE
        WHEN COALESCE(nipple.spoke_nipple_specification->'source_urls', '[]'::jsonb)
             ? 'https://sapim.eu/download/hexa-nipple-wrench-5-5/'
            THEN COALESCE(nipple.spoke_nipple_specification->'source_urls', '[]'::jsonb)
        ELSE COALESCE(nipple.spoke_nipple_specification->'source_urls', '[]'::jsonb)
             || jsonb_build_array('https://sapim.eu/download/hexa-nipple-wrench-5-5/')
    END,
    TRUE
)
FROM product_brands AS brand
WHERE nipple.brand_id = brand.id
  AND brand.slug = 'sapim'
  AND nipple.product_type = 'spoke_nipple'
  AND nipple.spoke_nipple_specification->>'schema_version' = '3'
  AND nipple.spoke_nipple_specification->>'model_name' IN ('Hexa Polyax', 'High Hexa Polyax');

ALTER TABLE products
    ADD CONSTRAINT products_spoke_nipple_type_and_specification_check
        CHECK (
            (
                product_type = 'spoke_nipple'
                AND product_specification_template_id IS NULL
                AND spoke_nipple_specification IS NOT NULL
                AND jsonb_typeof(spoke_nipple_specification) = 'object'
                AND (spoke_nipple_specification->>'schema_version') IS NOT DISTINCT FROM '3'
                AND NULLIF(BTRIM(spoke_nipple_specification->>'model_name'), '') IS NOT NULL
                AND (
                    spoke_nipple_specification->>'rim_nipple_position' IS NULL
                    OR spoke_nipple_specification->>'rim_nipple_position' IN ('internal', 'external')
                )
                AND (
                    spoke_nipple_specification->>'anti_loosening_method' IS NULL
                    OR spoke_nipple_specification->>'anti_loosening_method' IN (
                        'none',
                        'mechanical_self_locking',
                        'thread_locking_treatment',
                        'manufacturer_specific'
                    )
                )
                AND (
                    spoke_nipple_specification->>'rim_side_drive_interface' IS NULL
                    OR spoke_nipple_specification->>'rim_side_drive_interface' IN (
                        'external_hex',
                        'double_square'
                    )
                )
                AND (
                    spoke_nipple_specification->'rim_side_tool_size_mm' IS NULL
                    OR CASE
                        WHEN jsonb_typeof(spoke_nipple_specification->'rim_side_tool_size_mm') = 'number'
                            THEN (spoke_nipple_specification->>'rim_side_tool_size_mm')::NUMERIC > 0
                        ELSE FALSE
                    END
                )
            )
            OR (product_type <> 'spoke_nipple' AND spoke_nipple_specification IS NULL)
        );

COMMENT ON CONSTRAINT products_spoke_nipple_type_and_specification_check ON products IS
    'Requires version 3 spoke nipple manufacturer facts and validates optional nipple position, drive interface, and matching tool size.';

LOCK TABLE products IN SHARE ROW EXCLUSIVE MODE;

ALTER TABLE products
    DROP CONSTRAINT products_spoke_nipple_type_and_specification_check;

UPDATE products
SET spoke_nipple_specification = jsonb_set(
    spoke_nipple_specification - 'rim_side_tool_size_mm',
    '{schema_version}',
    '2'::jsonb,
    TRUE
)
WHERE product_type = 'spoke_nipple'
  AND spoke_nipple_specification->>'schema_version' = '3';

ALTER TABLE products
    ADD CONSTRAINT products_spoke_nipple_type_and_specification_check
        CHECK (
            (
                product_type = 'spoke_nipple'
                AND product_specification_template_id IS NULL
                AND spoke_nipple_specification IS NOT NULL
                AND jsonb_typeof(spoke_nipple_specification) = 'object'
                AND (spoke_nipple_specification->>'schema_version') IS NOT DISTINCT FROM '2'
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
            )
            OR (product_type <> 'spoke_nipple' AND spoke_nipple_specification IS NULL)
        );

COMMENT ON CONSTRAINT products_spoke_nipple_type_and_specification_check ON products IS
    'Requires version 2 spoke nipple manufacturer facts and validates the rim-side drive interface when supplied.';

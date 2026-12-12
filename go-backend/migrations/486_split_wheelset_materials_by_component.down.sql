DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM products
        WHERE product_type = 'wheelset'
          AND (
              NULLIF(BTRIM(wheelset_specification->'front_wheel'->>'hub_material'), '') IS NOT NULL
              OR NULLIF(BTRIM(wheelset_specification->'front_wheel'->>'spoke_material'), '') IS NOT NULL
              OR NULLIF(BTRIM(wheelset_specification->'rear_wheel'->>'hub_material'), '') IS NOT NULL
              OR NULLIF(BTRIM(wheelset_specification->'rear_wheel'->>'spoke_material'), '') IS NOT NULL
          )
    ) THEN
        RAISE EXCEPTION 'Wheelset hub or spoke material values prevent rollback to schema_version 1';
    END IF;
END $$;

ALTER TABLE products
    DROP CONSTRAINT products_wheelset_type_and_specification_check;

UPDATE products
SET wheelset_specification =
    (wheelset_specification - 'schema_version'::text - 'front_wheel'::text - 'rear_wheel'::text) || jsonb_build_object(
        'schema_version', 1,
        'front_wheel',
            ((wheelset_specification->'front_wheel') - 'rim_material'::text - 'hub_material'::text - 'spoke_material'::text - 'spoke_hole_count'::text) || CASE
                WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'rim_material') = 'string'
                    THEN jsonb_build_object('material', wheelset_specification->'front_wheel'->'rim_material')
                ELSE '{}'::jsonb
            END || jsonb_build_object('spoke_hole_counts', jsonb_build_array(wheelset_specification->'front_wheel'->'spoke_hole_count')),
        'rear_wheel',
            ((wheelset_specification->'rear_wheel') - 'rim_material'::text - 'hub_material'::text - 'spoke_material'::text - 'spoke_hole_count'::text) || CASE
                WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'rim_material') = 'string'
                    THEN jsonb_build_object('material', wheelset_specification->'rear_wheel'->'rim_material')
                ELSE '{}'::jsonb
            END || jsonb_build_object('spoke_hole_counts', jsonb_build_array(wheelset_specification->'rear_wheel'->'spoke_hole_count'))
    )
WHERE product_type = 'wheelset';

ALTER TABLE products
    ADD CONSTRAINT products_wheelset_type_and_specification_check
        CHECK (
            (
                product_type = 'wheelset'
                AND (
                    product_specification_template_id IS NULL
                    AND wheelset_specification IS NOT NULL
                    AND jsonb_typeof(wheelset_specification) = 'object'
                    AND (wheelset_specification->>'schema_version') IS NOT DISTINCT FROM '1'
                    AND jsonb_typeof(wheelset_specification->'front_wheel') = 'object'
                    AND NULLIF(BTRIM(wheelset_specification->'front_wheel'->>'wheel_size'), '') IS NOT NULL
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_hole_counts') = 'array'
                        THEN jsonb_array_length(wheelset_specification->'front_wheel'->'spoke_hole_counts') > 0
                        ELSE FALSE
                    END
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'lacing_patterns') = 'array'
                        THEN jsonb_array_length(wheelset_specification->'front_wheel'->'lacing_patterns') > 0
                        ELSE FALSE
                    END
                    AND jsonb_typeof(wheelset_specification->'rear_wheel') = 'object'
                    AND NULLIF(BTRIM(wheelset_specification->'rear_wheel'->>'wheel_size'), '') IS NOT NULL
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_hole_counts') = 'array'
                        THEN jsonb_array_length(wheelset_specification->'rear_wheel'->'spoke_hole_counts') > 0
                        ELSE FALSE
                    END
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'lacing_patterns') = 'array'
                        THEN jsonb_array_length(wheelset_specification->'rear_wheel'->'lacing_patterns') > 0
                        ELSE FALSE
                    END
                ) IS TRUE
            )
            OR (product_type <> 'wheelset' AND wheelset_specification IS NULL)
        );

COMMENT ON COLUMN products.wheelset_specification IS
    'Versioned product-level front and rear wheel facts for wheelset products; not a generic product template.';

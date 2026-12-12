ALTER TABLE products
    DROP CONSTRAINT products_wheelset_type_and_specification_check;

UPDATE products
SET wheelset_specification =
    (wheelset_specification - 'schema_version'::text - 'front_wheel'::text - 'rear_wheel'::text) || jsonb_build_object(
        'schema_version', 3,
        'front_wheel', ((wheelset_specification->'front_wheel') - 'left_side_lacing_pattern'::text - 'right_side_lacing_pattern'::text) || jsonb_build_object(
            'lacing_patterns', CASE
                WHEN wheelset_specification->'front_wheel'->>'left_side_lacing_pattern' = wheelset_specification->'front_wheel'->>'right_side_lacing_pattern'
                THEN jsonb_build_array(wheelset_specification->'front_wheel'->'left_side_lacing_pattern')
                ELSE jsonb_build_array(
                    wheelset_specification->'front_wheel'->'left_side_lacing_pattern',
                    wheelset_specification->'front_wheel'->'right_side_lacing_pattern'
                )
            END
        ),
        'rear_wheel', ((wheelset_specification->'rear_wheel') - 'left_side_lacing_pattern'::text - 'right_side_lacing_pattern'::text) || jsonb_build_object(
            'lacing_patterns', CASE
                WHEN wheelset_specification->'rear_wheel'->>'left_side_lacing_pattern' = wheelset_specification->'rear_wheel'->>'right_side_lacing_pattern'
                THEN jsonb_build_array(wheelset_specification->'rear_wheel'->'left_side_lacing_pattern')
                ELSE jsonb_build_array(
                    wheelset_specification->'rear_wheel'->'left_side_lacing_pattern',
                    wheelset_specification->'rear_wheel'->'right_side_lacing_pattern'
                )
            END
        )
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
                    AND (wheelset_specification->>'schema_version') IS NOT DISTINCT FROM '3'
                    AND jsonb_typeof(wheelset_specification->'front_wheel') = 'object'
                    AND NOT ((wheelset_specification->'front_wheel') ? 'material')
                    AND NOT ((wheelset_specification->'front_wheel') ? 'spoke_hole_counts')
                    AND NOT ((wheelset_specification->'front_wheel') ? 'hub_interface')
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_hole_count') = 'number'
                            AND (wheelset_specification->'front_wheel'->>'spoke_hole_count') ~ '^[0-9]+$'
                        THEN (wheelset_specification->'front_wheel'->>'spoke_hole_count')::integer BETWEEN 1 AND 128
                        ELSE FALSE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'front_wheel') ? 'rim_material'
                        THEN jsonb_typeof(wheelset_specification->'front_wheel'->'rim_material') = 'string'
                        ELSE TRUE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'front_wheel') ? 'hub_material'
                        THEN jsonb_typeof(wheelset_specification->'front_wheel'->'hub_material') = 'string'
                        ELSE TRUE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'front_wheel') ? 'spoke_material'
                        THEN jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_material') = 'string'
                        ELSE TRUE
                    END
                    AND NULLIF(BTRIM(wheelset_specification->'front_wheel'->>'wheel_size'), '') IS NOT NULL
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'lacing_patterns') = 'array'
                        THEN jsonb_array_length(wheelset_specification->'front_wheel'->'lacing_patterns') > 0
                        ELSE FALSE
                    END
                    AND jsonb_typeof(wheelset_specification->'rear_wheel') = 'object'
                    AND NOT ((wheelset_specification->'rear_wheel') ? 'material')
                    AND NOT ((wheelset_specification->'rear_wheel') ? 'spoke_hole_counts')
                    AND NOT ((wheelset_specification->'rear_wheel') ? 'hub_interface')
                    AND CASE
                        WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_hole_count') = 'number'
                            AND (wheelset_specification->'rear_wheel'->>'spoke_hole_count') ~ '^[0-9]+$'
                        THEN (wheelset_specification->'rear_wheel'->>'spoke_hole_count')::integer BETWEEN 1 AND 128
                        ELSE FALSE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'rear_wheel') ? 'rim_material'
                        THEN jsonb_typeof(wheelset_specification->'rear_wheel'->'rim_material') = 'string'
                        ELSE TRUE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'rear_wheel') ? 'hub_material'
                        THEN jsonb_typeof(wheelset_specification->'rear_wheel'->'hub_material') = 'string'
                        ELSE TRUE
                    END
                    AND CASE
                        WHEN (wheelset_specification->'rear_wheel') ? 'spoke_material'
                        THEN jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_material') = 'string'
                        ELSE TRUE
                    END
                    AND NULLIF(BTRIM(wheelset_specification->'rear_wheel'->>'wheel_size'), '') IS NOT NULL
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
    'Schema version 3 stores front and rear wheel facts; axle standards are maintained on each sales SKU.';

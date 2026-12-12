DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM products
        WHERE product_type = 'wheelset'
          AND (wheelset_specification->>'schema_version') IS DISTINCT FROM '1'
    ) THEN
        RAISE EXCEPTION 'All wheelset specifications must use schema_version 1 before material fields are split';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM products
        WHERE product_type = 'wheelset'
          AND (
              jsonb_typeof(wheelset_specification->'front_wheel'->'spoke_hole_counts') IS DISTINCT FROM 'array'
              OR jsonb_array_length(wheelset_specification->'front_wheel'->'spoke_hole_counts') <> 1
              OR jsonb_typeof(wheelset_specification->'rear_wheel'->'spoke_hole_counts') IS DISTINCT FROM 'array'
              OR jsonb_array_length(wheelset_specification->'rear_wheel'->'spoke_hole_counts') <> 1
          )
    ) THEN
        RAISE EXCEPTION 'Wheelset specifications with multiple or missing spoke hole counts must be corrected before migration';
    END IF;
END $$;

ALTER TABLE products
    DROP CONSTRAINT products_wheelset_type_and_specification_check;

UPDATE products
SET wheelset_specification =
    (wheelset_specification - 'schema_version'::text - 'front_wheel'::text - 'rear_wheel'::text) || jsonb_build_object(
        'schema_version', 2,
        'front_wheel',
            ((wheelset_specification->'front_wheel') - 'material'::text - 'spoke_hole_counts'::text) || CASE
                WHEN jsonb_typeof(wheelset_specification->'front_wheel'->'material') = 'string'
                    THEN jsonb_build_object('rim_material', wheelset_specification->'front_wheel'->'material')
                ELSE '{}'::jsonb
            END || jsonb_build_object('spoke_hole_count', wheelset_specification->'front_wheel'->'spoke_hole_counts'->0),
        'rear_wheel',
            ((wheelset_specification->'rear_wheel') - 'material'::text - 'spoke_hole_counts'::text) || CASE
                WHEN jsonb_typeof(wheelset_specification->'rear_wheel'->'material') = 'string'
                    THEN jsonb_build_object('rim_material', wheelset_specification->'rear_wheel'->'material')
                ELSE '{}'::jsonb
            END || jsonb_build_object('spoke_hole_count', wheelset_specification->'rear_wheel'->'spoke_hole_counts'->0)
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
                    AND (wheelset_specification->>'schema_version') IS NOT DISTINCT FROM '2'
                    AND jsonb_typeof(wheelset_specification->'front_wheel') = 'object'
                    AND NOT ((wheelset_specification->'front_wheel') ? 'material')
                    AND NOT ((wheelset_specification->'front_wheel') ? 'spoke_hole_counts')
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
    'Schema version 2 stores separate rim, hub, and spoke materials for each wheel in a wheelset product.';

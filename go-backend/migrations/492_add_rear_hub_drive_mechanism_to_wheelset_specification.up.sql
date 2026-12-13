LOCK TABLE products IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    current_constraint_definition TEXT;
    updated_constraint_definition TEXT;
BEGIN
    SELECT pg_get_constraintdef(constraint_row.oid)
    INTO current_constraint_definition
    FROM pg_constraint constraint_row
    WHERE constraint_row.conrelid = 'products'::regclass
      AND constraint_row.conname = 'products_wheelset_type_and_specification_check';

    IF current_constraint_definition IS NULL THEN
        RAISE EXCEPTION 'Wheelset specification check constraint is missing';
    END IF;

    updated_constraint_definition := replace(
        current_constraint_definition,
        '''4''::text',
        '''5''::text'
    );
    IF updated_constraint_definition = current_constraint_definition THEN
        RAISE EXCEPTION 'Wheelset specification constraint does not require schema_version 4';
    END IF;

    ALTER TABLE products
        DROP CONSTRAINT products_wheelset_type_and_specification_check;

    UPDATE products
    SET wheelset_specification = jsonb_set(
        wheelset_specification,
        '{schema_version}',
        '5'::jsonb,
        FALSE
    )
    WHERE product_type = 'wheelset'
      AND wheelset_specification->>'schema_version' = '4';

    EXECUTE 'ALTER TABLE products ADD CONSTRAINT products_wheelset_type_and_specification_check '
        || updated_constraint_definition;
END $$;

ALTER TABLE products
    ADD CONSTRAINT products_wheelset_rear_hub_drive_mechanism_check
        CHECK (
            product_type <> 'wheelset'
            OR NOT (wheelset_specification ? 'rear_hub_drive_mechanism')
            OR (
                jsonb_typeof(wheelset_specification->'rear_hub_drive_mechanism') = 'string'
                AND wheelset_specification->>'rear_hub_drive_mechanism' IN (
                    'pawl',
                    'ratchet_ring',
                    'sprag_clutch',
                    'other'
                )
            )
        );

COMMENT ON COLUMN products.wheelset_specification IS
    'Schema version 5 records the rear hub drive engagement mechanism in addition to version 4 wheel facts; axle standards are maintained on each sales SKU.';

LOCK TABLE products IN SHARE ROW EXCLUSIVE MODE;

DO $$
DECLARE
    current_constraint_definition TEXT;
    reverted_constraint_definition TEXT;
BEGIN
    IF EXISTS (
        SELECT 1
        FROM products
        WHERE product_type = 'wheelset'
          AND wheelset_specification->>'rear_hub_drive_mechanism' IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'Cannot remove rear hub drive mechanism while wheelset products use it';
    END IF;

    SELECT pg_get_constraintdef(constraint_row.oid)
    INTO current_constraint_definition
    FROM pg_constraint constraint_row
    WHERE constraint_row.conrelid = 'products'::regclass
      AND constraint_row.conname = 'products_wheelset_type_and_specification_check';

    IF current_constraint_definition IS NULL THEN
        RAISE EXCEPTION 'Wheelset specification check constraint is missing';
    END IF;

    reverted_constraint_definition := replace(
        current_constraint_definition,
        '''5''::text',
        '''4''::text'
    );
    IF reverted_constraint_definition = current_constraint_definition THEN
        RAISE EXCEPTION 'Wheelset specification constraint does not require schema_version 5';
    END IF;

    ALTER TABLE products
        DROP CONSTRAINT products_wheelset_rear_hub_drive_mechanism_check;

    ALTER TABLE products
        DROP CONSTRAINT products_wheelset_type_and_specification_check;

    UPDATE products
    SET wheelset_specification = jsonb_set(
        wheelset_specification - 'rear_hub_drive_mechanism',
        '{schema_version}',
        '4'::jsonb,
        FALSE
    )
    WHERE product_type = 'wheelset';

    EXECUTE 'ALTER TABLE products ADD CONSTRAINT products_wheelset_type_and_specification_check '
        || reverted_constraint_definition;
END $$;

COMMENT ON COLUMN products.wheelset_specification IS
    'Schema version 4 records left and right wheel lacing patterns; axle standards are maintained on each sales SKU.';

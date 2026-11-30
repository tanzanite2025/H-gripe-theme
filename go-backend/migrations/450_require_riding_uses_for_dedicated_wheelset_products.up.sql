ALTER TABLE products
    ADD CONSTRAINT products_wheelset_riding_uses_required_check
        CHECK (
            product_type <> 'wheelset'
            OR CASE
                WHEN jsonb_typeof(wheelset_specification->'riding_uses') = 'array'
                    THEN jsonb_array_length(wheelset_specification->'riding_uses') > 0
                ELSE FALSE
            END
        );

COMMENT ON COLUMN products.wheelset_specification IS
    'Versioned wheelset product facts with required riding-use classifications and independent front and rear wheel specifications.';

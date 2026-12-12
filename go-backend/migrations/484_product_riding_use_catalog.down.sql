DO $$
DECLARE
    existing_uses BOOLEAN;
BEGIN
    SELECT EXISTS (
        SELECT 1
        FROM products AS product
        CROSS JOIN LATERAL jsonb_array_elements_text(COALESCE(product.wheelset_specification->'riding_uses', '[]'::jsonb)) AS selected(code)
        WHERE selected.code NOT IN (
            'road', 'gravel', 'cyclocross', 'cross-country', 'trail', 'enduro',
            'downhill', 'triathlon-time-trial', 'touring-bikepacking', 'urban-commuting'
        )
    ) OR EXISTS (
        SELECT 1
        FROM products AS product
        CROSS JOIN LATERAL jsonb_array_elements_text(COALESCE(product.carbon_rim_specification->'riding_uses', '[]'::jsonb)) AS selected(code)
        WHERE selected.code NOT IN (
            'road', 'gravel', 'cyclocross', 'cross-country', 'trail', 'enduro',
            'downhill', 'triathlon-time-trial', 'touring-bikepacking', 'urban-commuting'
        )
    ) OR EXISTS (
        SELECT 1
        FROM product_variants AS variant
        CROSS JOIN LATERAL jsonb_array_elements_text(COALESCE(variant.hub_variant_specification->'riding_uses', '[]'::jsonb)) AS selected(code)
        WHERE selected.code NOT IN (
            'road', 'gravel', 'cyclocross', 'cross-country', 'trail', 'enduro',
            'downhill', 'triathlon-time-trial', 'touring-bikepacking', 'urban-commuting'
        )
    ) INTO existing_uses;

    IF existing_uses THEN
        RAISE EXCEPTION 'Cannot remove the riding-use catalog while products use options added after its initial version';
    END IF;
END $$;

CREATE OR REPLACE FUNCTION is_valid_hub_product_riding_uses(riding_uses JSONB)
RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE AS $$
    SELECT CASE
        WHEN jsonb_typeof(riding_uses) = 'array' THEN
            jsonb_array_length(riding_uses) > 0
            AND NOT EXISTS (
                SELECT value
                FROM jsonb_array_elements_text(riding_uses) AS item(value)
                WHERE value NOT IN (
                    'road', 'gravel', 'cyclocross', 'cross-country', 'trail', 'enduro',
                    'downhill', 'triathlon-time-trial', 'touring-bikepacking', 'urban-commuting'
                )
            )
            AND (SELECT COUNT(*) FROM jsonb_array_elements_text(riding_uses)) =
                (SELECT COUNT(DISTINCT value) FROM jsonb_array_elements_text(riding_uses) AS item(value))
        ELSE FALSE
    END
$$;

DROP TRIGGER IF EXISTS protect_product_riding_use_code_identity ON product_riding_uses;
DROP FUNCTION IF EXISTS protect_product_riding_use_code_identity();
DROP TABLE IF EXISTS product_riding_uses;

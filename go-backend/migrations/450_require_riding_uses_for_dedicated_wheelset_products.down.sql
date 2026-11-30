ALTER TABLE products
    DROP CONSTRAINT products_wheelset_riding_uses_required_check;

COMMENT ON COLUMN products.wheelset_specification IS
    'Versioned product-level front and rear wheel facts for wheelset products; not a generic product template.';

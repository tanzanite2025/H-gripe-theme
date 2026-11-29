-- Unit cost includes packaging and other costs; freight is excluded from this
-- profitability calculation. Consolidate before removing the old breakdowns.
ALTER TABLE product_profit_calculations
    ALTER COLUMN formula_version TYPE VARCHAR(64);

UPDATE product_procurement_records
SET purchase_price_minor = COALESCE(purchase_price_minor, 0)
    + COALESCE(packaging_unit_cost_minor, 0)
    + COALESCE(other_unit_cost_minor, 0)
WHERE COALESCE(packaging_unit_cost_minor, 0) <> 0
   OR COALESCE(other_unit_cost_minor, 0) <> 0;

UPDATE product_profit_calculations
SET purchase_price_minor = COALESCE(purchase_price_minor, 0)
        + COALESCE(packaging_unit_cost_minor, 0)
        + COALESCE(other_unit_cost_minor, 0),
    gross_profit_minor = effective_selling_price_minor
        - COALESCE(purchase_price_minor, 0)
        - COALESCE(packaging_unit_cost_minor, 0)
        - COALESCE(other_unit_cost_minor, 0),
    gross_margin_bps = ROUND(
        (
            effective_selling_price_minor
            - COALESCE(purchase_price_minor, 0)
            - COALESCE(packaging_unit_cost_minor, 0)
            - COALESCE(other_unit_cost_minor, 0)
        )::NUMERIC * 10000
        / NULLIF(effective_selling_price_minor, 0)
    )::INTEGER,
    warnings = CASE
        WHEN effective_selling_price_minor
            - COALESCE(purchase_price_minor, 0)
            - COALESCE(packaging_unit_cost_minor, 0)
            - COALESCE(other_unit_cost_minor, 0) < 0
            THEN jsonb_build_array('negative_gross_profit')
        ELSE '[]'::JSONB
    END,
    calculation_status = CASE
        WHEN effective_selling_price_minor
            - COALESCE(purchase_price_minor, 0)
            - COALESCE(packaging_unit_cost_minor, 0)
            - COALESCE(other_unit_cost_minor, 0) < 0
            THEN 'warning'
        ELSE 'ready'
    END,
    formula_version = 'gross-margin-v5-sku-unit-cost',
    calculated_at = NOW(),
    updated_at = NOW()
WHERE calculation_status IN ('ready', 'warning')
  AND effective_selling_price_minor > 0;

ALTER TABLE product_procurement_records
    DROP COLUMN IF EXISTS inbound_shipping_unit_cost_minor,
    DROP COLUMN IF EXISTS packaging_unit_cost_minor,
    DROP COLUMN IF EXISTS other_unit_cost_minor;

ALTER TABLE product_profit_calculations
    DROP COLUMN IF EXISTS inbound_shipping_unit_cost_minor,
    DROP COLUMN IF EXISTS packaging_unit_cost_minor,
    DROP COLUMN IF EXISTS other_unit_cost_minor,
    DROP COLUMN IF EXISTS landed_cost_minor;

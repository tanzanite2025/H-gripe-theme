-- The removed breakdown cannot be reconstructed after consolidation. A
-- rollback restores the old fields as zero while preserving the complete
-- per-SKU amount in purchase_price_minor.
ALTER TABLE product_procurement_records
    ADD COLUMN IF NOT EXISTS inbound_shipping_unit_cost_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS packaging_unit_cost_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS other_unit_cost_minor BIGINT NOT NULL DEFAULT 0;

ALTER TABLE product_profit_calculations
    ADD COLUMN IF NOT EXISTS inbound_shipping_unit_cost_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS packaging_unit_cost_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS other_unit_cost_minor BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS landed_cost_minor BIGINT NOT NULL DEFAULT 0;

UPDATE product_profit_calculations
SET landed_cost_minor = purchase_price_minor,
    formula_version = 'gross-margin-v4-catalog-price-only';

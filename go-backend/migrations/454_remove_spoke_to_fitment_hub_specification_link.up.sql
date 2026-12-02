DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM spoke_hub_models
        WHERE fitment_hub_specification_id IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'spoke hub models still reference legacy fitment specifications; review those links before removing the cross-domain relationship';
    END IF;
END;
$$;

ALTER TABLE spoke_hub_models
    DROP CONSTRAINT IF EXISTS fk_spoke_hub_models_fitment_hub_specification;

DROP INDEX IF EXISTS idx_spoke_hub_models_fitment_specification_id;

ALTER TABLE spoke_hub_models
    DROP COLUMN fitment_hub_specification_id;

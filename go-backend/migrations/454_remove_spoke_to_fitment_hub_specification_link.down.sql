ALTER TABLE spoke_hub_models
    ADD COLUMN fitment_hub_specification_id BIGINT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'fk_spoke_hub_models_fitment_hub_specification'
    ) THEN
        ALTER TABLE spoke_hub_models
            ADD CONSTRAINT fk_spoke_hub_models_fitment_hub_specification
            FOREIGN KEY (fitment_hub_specification_id)
            REFERENCES fitment_hub_specifications(id)
            ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX idx_spoke_hub_models_fitment_specification_id
    ON spoke_hub_models(fitment_hub_specification_id);

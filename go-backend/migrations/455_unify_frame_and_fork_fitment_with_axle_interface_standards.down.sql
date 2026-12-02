DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fitment_frame_axle_interface_standards)
       OR EXISTS (SELECT 1 FROM fitment_fork_axle_interface_standards) THEN
        RAISE EXCEPTION 'cannot restore legacy fitment hub specifications while axle standard relationships exist';
    END IF;
END;
$$;

DROP TRIGGER bicycle_axle_interface_standard_reference_guard ON bicycle_axle_interface_standards;
DROP TRIGGER bicycle_axle_interface_standard_activation_guard ON bicycle_axle_interface_standards;
DROP FUNCTION public.prevent_redefining_referenced_axle_interface_standard();
DROP FUNCTION public.require_verified_axle_interface_standard_before_activation();

DROP TRIGGER fitment_frame_axle_interface_standard_position_guard ON fitment_frame_axle_interface_standards;
DROP TRIGGER fitment_fork_axle_interface_standard_position_guard ON fitment_fork_axle_interface_standards;
DROP FUNCTION public.enforce_frame_axle_interface_standard_position();
DROP FUNCTION public.enforce_fork_axle_interface_standard_position();
DROP TABLE fitment_frame_axle_interface_standards;
DROP TABLE fitment_fork_axle_interface_standards;

CREATE TABLE fitment_hub_specifications (
    id BIGSERIAL PRIMARY KEY,
    spec_code VARCHAR(80) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    position VARCHAR(16) NOT NULL,
    axle_type VARCHAR(32) NOT NULL,
    axle_spacing_mm INTEGER NOT NULL,
    wr_mm DOUBLE PRECISION,
    wl_mm DOUBLE PRECISION,
    pcdr_mm DOUBLE PRECISION,
    pcdl_mm DOUBLE PRECISION,
    notes TEXT,
    is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fitment_hub_specifications_position_check CHECK (position IN ('front', 'rear')),
    CONSTRAINT fitment_hub_specifications_axle_type_check CHECK (
        axle_type IN ('quick_release', 'thru_axle', 'bolt_on', 'other')
    ),
    CONSTRAINT fitment_hub_specifications_spoke_geometry_complete_check CHECK (
        (wr_mm IS NULL AND wl_mm IS NULL AND pcdr_mm IS NULL AND pcdl_mm IS NULL)
        OR (
            wr_mm IS NOT NULL AND wl_mm IS NOT NULL AND pcdr_mm IS NOT NULL AND pcdl_mm IS NOT NULL
            AND wr_mm > 0 AND wr_mm <= 100
            AND wl_mm > 0 AND wl_mm <= 100
            AND pcdr_mm >= 10 AND pcdr_mm <= 150
            AND pcdl_mm >= 10 AND pcdl_mm <= 150
        )
    ),
    CONSTRAINT fitment_hub_specifications_spacing_check CHECK (axle_spacing_mm > 0)
);

CREATE INDEX idx_fitment_hub_specifications_position
    ON fitment_hub_specifications(position);
CREATE INDEX idx_fitment_hub_specifications_axle_type
    ON fitment_hub_specifications(axle_type);
CREATE INDEX idx_fitment_hub_specifications_enabled
    ON fitment_hub_specifications(is_enabled);
CREATE INDEX idx_fitment_hub_specifications_deleted
    ON fitment_hub_specifications(deleted_at);
CREATE UNIQUE INDEX uk_fitment_hub_specifications_code
    ON fitment_hub_specifications(LOWER(BTRIM(spec_code)))
    WHERE deleted_at IS NULL;

CREATE TABLE fitment_frame_hub_specifications (
    frame_entry_id BIGINT NOT NULL REFERENCES fitment_frame_entries(id) ON DELETE CASCADE,
    hub_specification_id BIGINT NOT NULL REFERENCES fitment_hub_specifications(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (frame_entry_id, hub_specification_id)
);
CREATE INDEX idx_fitment_frame_hub_specifications_hub
    ON fitment_frame_hub_specifications(hub_specification_id);

CREATE TABLE fitment_fork_hub_specifications (
    fork_entry_id BIGINT NOT NULL REFERENCES fitment_fork_entries(id) ON DELETE CASCADE,
    hub_specification_id BIGINT NOT NULL REFERENCES fitment_hub_specifications(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fork_entry_id, hub_specification_id)
);
CREATE INDEX idx_fitment_fork_hub_specifications_hub
    ON fitment_fork_hub_specifications(hub_specification_id);

ALTER TABLE bicycle_axle_interface_standards
    RENAME COLUMN hub_over_locknut_dimension_mm TO axle_spacing_mm;

UPDATE bicycle_axle_interface_standard_sources
SET reviewed_fields = (
    SELECT jsonb_agg(
        CASE field_value
            WHEN '"hub_over_locknut_dimension_mm"'::jsonb THEN '"axle_spacing_mm"'::jsonb
            ELSE field_value
        END
        ORDER BY field_position
    )
    FROM jsonb_array_elements(reviewed_fields) WITH ORDINALITY AS fields(field_value, field_position)
)
WHERE reviewed_fields @> '["hub_over_locknut_dimension_mm"]'::jsonb;

CREATE FUNCTION public.require_verified_axle_interface_standard_before_activation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.lifecycle_status = 'active' THEN
        IF NEW.dropout_interface_diameter_mm IS NULL THEN
            RAISE EXCEPTION 'active axle interface standards require a verified dropout interface diameter';
        END IF;
        IF NOT EXISTS (
            SELECT 1
            FROM bicycle_axle_interface_standard_sources AS source
            WHERE source.standard_id = NEW.id
              AND source.review_status = 'verified'
              AND source.verified_at IS NOT NULL
              AND source.verified_by_user_id IS NOT NULL
              AND source.reviewed_fields @> '["position", "axle_type", "axle_spacing_mm", "dropout_interface_diameter_mm"]'::jsonb
        ) THEN
            RAISE EXCEPTION 'active axle interface standards require verified source evidence for all interface fields';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE CONSTRAINT TRIGGER bicycle_axle_interface_standard_activation_guard
AFTER INSERT OR UPDATE
ON bicycle_axle_interface_standards
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION public.require_verified_axle_interface_standard_before_activation();

CREATE FUNCTION public.prevent_redefining_referenced_axle_interface_standard()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF ROW(
        NEW.standard_code,
        NEW.position,
        NEW.axle_type,
        NEW.axle_spacing_mm,
        NEW.dropout_interface_diameter_mm,
        NEW.interface_variant
    ) IS DISTINCT FROM ROW(
        OLD.standard_code,
        OLD.position,
        OLD.axle_type,
        OLD.axle_spacing_mm,
        OLD.dropout_interface_diameter_mm,
        OLD.interface_variant
    ) AND (
        OLD.lifecycle_status <> 'draft'
        OR EXISTS (
            SELECT 1
            FROM bicycle_axle_interface_standard_sources AS source
            WHERE source.standard_id = OLD.id
              AND source.review_status = 'verified'
        )
        OR EXISTS (SELECT 1 FROM fitment_frame_hub_specifications WHERE hub_specification_id = OLD.id)
        OR EXISTS (SELECT 1 FROM fitment_fork_hub_specifications WHERE hub_specification_id = OLD.id)
    ) THEN
        RAISE EXCEPTION 'referenced axle interface standard facts are immutable; create a new standard code';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER bicycle_axle_interface_standard_reference_guard
BEFORE UPDATE OF standard_code, position, axle_type, axle_spacing_mm, dropout_interface_diameter_mm, interface_variant
ON bicycle_axle_interface_standards
FOR EACH ROW
EXECUTE FUNCTION public.prevent_redefining_referenced_axle_interface_standard();

REVOKE ALL ON FUNCTION public.require_verified_axle_interface_standard_before_activation() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.prevent_redefining_referenced_axle_interface_standard() FROM PUBLIC;

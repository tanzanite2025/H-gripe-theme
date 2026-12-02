DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fitment_hub_specifications)
       OR EXISTS (SELECT 1 FROM fitment_frame_hub_specifications)
       OR EXISTS (SELECT 1 FROM fitment_fork_hub_specifications) THEN
        RAISE EXCEPTION 'cannot replace legacy fitment hub specifications until their records and relationships are reviewed';
    END IF;
END;
$$;

ALTER TABLE bicycle_axle_interface_standards
    RENAME COLUMN axle_spacing_mm TO hub_over_locknut_dimension_mm;

UPDATE bicycle_axle_interface_standard_sources
SET reviewed_fields = (
    SELECT jsonb_agg(
        CASE field_value
            WHEN '"axle_spacing_mm"'::jsonb THEN '"hub_over_locknut_dimension_mm"'::jsonb
            ELSE field_value
        END
        ORDER BY field_position
    )
    FROM jsonb_array_elements(reviewed_fields) WITH ORDINALITY AS fields(field_value, field_position)
)
WHERE reviewed_fields @> '["axle_spacing_mm"]'::jsonb;

DROP TABLE fitment_fork_hub_specifications;
DROP TABLE fitment_frame_hub_specifications;
DROP TABLE fitment_hub_specifications;

CREATE TABLE fitment_frame_axle_interface_standards (
    frame_entry_id BIGINT NOT NULL
        REFERENCES fitment_frame_entries(id) ON DELETE CASCADE,
    standard_id BIGINT NOT NULL
        REFERENCES bicycle_axle_interface_standards(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (frame_entry_id, standard_id)
);

CREATE INDEX idx_fitment_frame_axle_interface_standards_standard
    ON fitment_frame_axle_interface_standards(standard_id);

CREATE TABLE fitment_fork_axle_interface_standards (
    fork_entry_id BIGINT NOT NULL
        REFERENCES fitment_fork_entries(id) ON DELETE CASCADE,
    standard_id BIGINT NOT NULL
        REFERENCES bicycle_axle_interface_standards(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fork_entry_id, standard_id)
);

CREATE INDEX idx_fitment_fork_axle_interface_standards_standard
    ON fitment_fork_axle_interface_standards(standard_id);

CREATE FUNCTION public.enforce_frame_axle_interface_standard_position()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    standard_position VARCHAR(16);
    standard_status VARCHAR(16);
BEGIN
    SELECT position, lifecycle_status
    INTO standard_position, standard_status
    FROM bicycle_axle_interface_standards
    WHERE id = NEW.standard_id
    FOR UPDATE;

    IF standard_position IS DISTINCT FROM 'rear' THEN
        RAISE EXCEPTION 'frame fitment entries can only reference rear axle interface standards';
    END IF;
    IF standard_status NOT IN ('active', 'retired') THEN
        RAISE EXCEPTION 'frame fitment entries can only reference active or retired axle interface standards';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_frame_axle_interface_standard_position_guard
BEFORE INSERT OR UPDATE OF frame_entry_id, standard_id
ON fitment_frame_axle_interface_standards
FOR EACH ROW
EXECUTE FUNCTION public.enforce_frame_axle_interface_standard_position();

CREATE FUNCTION public.enforce_fork_axle_interface_standard_position()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    standard_position VARCHAR(16);
    standard_status VARCHAR(16);
BEGIN
    SELECT position, lifecycle_status
    INTO standard_position, standard_status
    FROM bicycle_axle_interface_standards
    WHERE id = NEW.standard_id
    FOR UPDATE;

    IF standard_position IS DISTINCT FROM 'front' THEN
        RAISE EXCEPTION 'fork fitment entries can only reference front axle interface standards';
    END IF;
    IF standard_status NOT IN ('active', 'retired') THEN
        RAISE EXCEPTION 'fork fitment entries can only reference active or retired axle interface standards';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_fork_axle_interface_standard_position_guard
BEFORE INSERT OR UPDATE OF fork_entry_id, standard_id
ON fitment_fork_axle_interface_standards
FOR EACH ROW
EXECUTE FUNCTION public.enforce_fork_axle_interface_standard_position();

DROP TRIGGER bicycle_axle_interface_standard_activation_guard ON bicycle_axle_interface_standards;
DROP FUNCTION public.require_verified_axle_interface_standard_before_activation();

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
              AND source.reviewed_fields @> '["position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"]'::jsonb
              AND (NEW.interface_variant = '' OR source.reviewed_fields @> '["interface_variant"]'::jsonb)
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

DROP TRIGGER bicycle_axle_interface_standard_reference_guard ON bicycle_axle_interface_standards;
DROP FUNCTION public.prevent_redefining_referenced_axle_interface_standard();

CREATE FUNCTION public.prevent_redefining_referenced_axle_interface_standard()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF ROW(
        NEW.standard_code,
        NEW.position,
        NEW.axle_type,
        NEW.hub_over_locknut_dimension_mm,
        NEW.dropout_interface_diameter_mm,
        NEW.interface_variant
    ) IS DISTINCT FROM ROW(
        OLD.standard_code,
        OLD.position,
        OLD.axle_type,
        OLD.hub_over_locknut_dimension_mm,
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
        OR EXISTS (
            SELECT 1 FROM fitment_frame_axle_interface_standards WHERE standard_id = OLD.id
        )
        OR EXISTS (
            SELECT 1 FROM fitment_fork_axle_interface_standards WHERE standard_id = OLD.id
        )
    ) THEN
        RAISE EXCEPTION 'referenced axle interface standard facts are immutable; create a new standard code';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER bicycle_axle_interface_standard_reference_guard
BEFORE UPDATE OF standard_code, position, axle_type, hub_over_locknut_dimension_mm, dropout_interface_diameter_mm, interface_variant
ON bicycle_axle_interface_standards
FOR EACH ROW
EXECUTE FUNCTION public.prevent_redefining_referenced_axle_interface_standard();

REVOKE ALL ON FUNCTION public.enforce_frame_axle_interface_standard_position() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.enforce_fork_axle_interface_standard_position() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.require_verified_axle_interface_standard_before_activation() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.prevent_redefining_referenced_axle_interface_standard() FROM PUBLIC;

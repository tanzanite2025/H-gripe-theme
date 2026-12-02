CREATE TABLE bicycle_axle_interface_standards (
    id BIGSERIAL PRIMARY KEY,
    standard_code VARCHAR(80) NOT NULL,
    display_name VARCHAR(160) NOT NULL,
    position VARCHAR(16) NOT NULL,
    axle_type VARCHAR(32) NOT NULL,
    axle_spacing_mm INTEGER NOT NULL,
    dropout_interface_diameter_mm NUMERIC(8, 3),
    interface_variant VARCHAR(120) NOT NULL DEFAULT '',
    lifecycle_status VARCHAR(16) NOT NULL DEFAULT 'draft',
    notes TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bicycle_axle_interface_standards_code_check CHECK (
        standard_code = LOWER(BTRIM(standard_code))
        AND standard_code ~ '^[a-z0-9][a-z0-9_-]{1,79}$'
    ),
    CONSTRAINT bicycle_axle_interface_standards_name_check CHECK (BTRIM(display_name) <> ''),
    CONSTRAINT bicycle_axle_interface_standards_position_check CHECK (position IN ('front', 'rear')),
    CONSTRAINT bicycle_axle_interface_standards_axle_type_check CHECK (
        axle_type IN ('quick_release', 'thru_axle', 'bolt_on', 'other')
    ),
    CONSTRAINT bicycle_axle_interface_standards_spacing_check CHECK (axle_spacing_mm BETWEEN 1 AND 250),
    CONSTRAINT bicycle_axle_interface_standards_interface_diameter_check CHECK (
        dropout_interface_diameter_mm IS NULL
        OR dropout_interface_diameter_mm BETWEEN 1 AND 60
    ),
    CONSTRAINT bicycle_axle_interface_standards_lifecycle_status_check CHECK (
        lifecycle_status IN ('draft', 'active', 'retired', 'withdrawn')
    ),
    CONSTRAINT bicycle_axle_interface_standards_sort_order_check CHECK (sort_order >= 0)
);

CREATE UNIQUE INDEX uk_bicycle_axle_interface_standards_code
    ON bicycle_axle_interface_standards(standard_code);
CREATE INDEX idx_bicycle_axle_interface_standards_position_status
    ON bicycle_axle_interface_standards(position, lifecycle_status, sort_order, id);
CREATE INDEX idx_bicycle_axle_interface_standards_spacing
    ON bicycle_axle_interface_standards(position, axle_spacing_mm, dropout_interface_diameter_mm);

CREATE TABLE bicycle_axle_interface_standard_sources (
    id BIGSERIAL PRIMARY KEY,
    standard_id BIGINT NOT NULL
        REFERENCES bicycle_axle_interface_standards(id) ON DELETE RESTRICT,
    source_type VARCHAR(32) NOT NULL,
    publisher_name VARCHAR(180) NOT NULL,
    document_title VARCHAR(240) NOT NULL,
    source_url TEXT NOT NULL DEFAULT '',
    document_identifier VARCHAR(160) NOT NULL DEFAULT '',
    page_reference VARCHAR(80) NOT NULL DEFAULT '',
    published_at DATE,
    source_version VARCHAR(120) NOT NULL DEFAULT '',
    reviewed_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    review_status VARCHAR(16) NOT NULL DEFAULT 'submitted',
    verified_at TIMESTAMPTZ,
    verified_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    review_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bicycle_axle_interface_standard_sources_type_check CHECK (
        source_type IN ('manufacturer_document', 'formal_standard', 'manufacturer_product_page', 'other')
    ),
    CONSTRAINT bicycle_axle_interface_standard_sources_publisher_check CHECK (BTRIM(publisher_name) <> ''),
    CONSTRAINT bicycle_axle_interface_standard_sources_title_check CHECK (BTRIM(document_title) <> ''),
    CONSTRAINT bicycle_axle_interface_standard_sources_review_status_check CHECK (
        review_status IN ('submitted', 'verified', 'rejected', 'withdrawn')
    ),
    CONSTRAINT bicycle_axle_interface_standard_sources_reviewed_fields_check CHECK (
        jsonb_typeof(reviewed_fields) = 'array'
    ),
    CONSTRAINT bicycle_axle_interface_standard_sources_verification_check CHECK (
        (review_status = 'verified' AND verified_at IS NOT NULL AND verified_by_user_id IS NOT NULL)
        OR review_status <> 'verified'
    )
);

CREATE INDEX idx_bicycle_axle_interface_standard_sources_standard_status
    ON bicycle_axle_interface_standard_sources(standard_id, review_status, id);

CREATE TABLE bicycle_axle_interface_standard_status_events (
    id BIGSERIAL PRIMARY KEY,
    standard_id BIGINT NOT NULL
        REFERENCES bicycle_axle_interface_standards(id) ON DELETE RESTRICT,
    previous_status VARCHAR(16) NOT NULL,
    new_status VARCHAR(16) NOT NULL,
    changed_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT bicycle_axle_interface_standard_status_events_previous_check CHECK (
        previous_status IN ('draft', 'active', 'retired', 'withdrawn')
    ),
    CONSTRAINT bicycle_axle_interface_standard_status_events_new_check CHECK (
        new_status IN ('draft', 'active', 'retired', 'withdrawn')
    ),
    CONSTRAINT bicycle_axle_interface_standard_status_events_change_check CHECK (previous_status <> new_status),
    CONSTRAINT bicycle_axle_interface_standard_status_events_reason_check CHECK (BTRIM(reason) <> '')
);

CREATE INDEX idx_bicycle_axle_interface_standard_status_events_standard
    ON bicycle_axle_interface_standard_status_events(standard_id, id DESC);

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

CREATE FUNCTION public.prevent_removing_last_verified_axle_interface_standard_source()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    target_standard_id BIGINT;
BEGIN
    target_standard_id := OLD.standard_id;
    IF OLD.review_status = 'verified'
       AND EXISTS (
            SELECT 1
            FROM bicycle_axle_interface_standards AS standard
            WHERE standard.id = target_standard_id
              AND standard.lifecycle_status = 'active'
       )
       AND NOT EXISTS (
            SELECT 1
            FROM bicycle_axle_interface_standard_sources AS source
            WHERE source.standard_id = target_standard_id
              AND source.id <> OLD.id
              AND source.review_status = 'verified'
              AND source.verified_at IS NOT NULL
              AND source.verified_by_user_id IS NOT NULL
              AND source.reviewed_fields @> '["position", "axle_type", "axle_spacing_mm", "dropout_interface_diameter_mm"]'::jsonb
       ) THEN
        RAISE EXCEPTION 'an active axle interface standard must retain at least one complete verified source';
    END IF;
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER bicycle_axle_interface_standard_source_guard
BEFORE DELETE OR UPDATE OF review_status, reviewed_fields, verified_at, verified_by_user_id
ON bicycle_axle_interface_standard_sources
FOR EACH ROW
EXECUTE FUNCTION public.prevent_removing_last_verified_axle_interface_standard_source();

CREATE FUNCTION public.prevent_redefining_referenced_axle_interface_standard()
RETURNS TRIGGER
LANGUAGE plpgsql
AS
$$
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
REVOKE ALL ON FUNCTION public.prevent_removing_last_verified_axle_interface_standard_source() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.prevent_redefining_referenced_axle_interface_standard() FROM PUBLIC;

ALTER TABLE fitment_frame_axle_interface_standards
    ADD COLUMN id BIGSERIAL;
ALTER TABLE fitment_frame_axle_interface_standards
    DROP CONSTRAINT fitment_frame_axle_interface_standards_pkey;
ALTER TABLE fitment_frame_axle_interface_standards
    ADD CONSTRAINT fitment_frame_axle_interface_standards_pkey PRIMARY KEY (id),
    ADD CONSTRAINT uk_fitment_frame_axle_interface_standard UNIQUE (frame_entry_id, standard_id),
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

ALTER TABLE fitment_fork_axle_interface_standards
    ADD COLUMN id BIGSERIAL;
ALTER TABLE fitment_fork_axle_interface_standards
    DROP CONSTRAINT fitment_fork_axle_interface_standards_pkey;
ALTER TABLE fitment_fork_axle_interface_standards
    ADD CONSTRAINT fitment_fork_axle_interface_standards_pkey PRIMARY KEY (id),
    ADD CONSTRAINT uk_fitment_fork_axle_interface_standard UNIQUE (fork_entry_id, standard_id),
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE TABLE fitment_frame_axle_interface_standard_evidence (
    id BIGSERIAL PRIMARY KEY,
    relation_id BIGINT NOT NULL
        REFERENCES fitment_frame_axle_interface_standards(id) ON DELETE RESTRICT,
    source_type VARCHAR(32) NOT NULL,
    publisher_name VARCHAR(180) NOT NULL,
    document_title VARCHAR(240) NOT NULL,
    source_url TEXT NOT NULL DEFAULT '',
    document_identifier VARCHAR(160) NOT NULL DEFAULT '',
    page_reference VARCHAR(80) NOT NULL DEFAULT '',
    published_at DATE,
    source_version VARCHAR(120) NOT NULL DEFAULT '',
    applicability_scope TEXT NOT NULL,
    applicability_snapshot JSONB NOT NULL,
    review_status VARCHAR(16) NOT NULL DEFAULT 'submitted',
    submitted_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    verified_at TIMESTAMPTZ,
    verified_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_type_check CHECK (
        source_type IN ('manufacturer_document', 'formal_standard', 'manufacturer_product_page', 'other')
    ),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_source_check CHECK (
        BTRIM(publisher_name) <> '' AND BTRIM(document_title) <> ''
        AND (BTRIM(source_url) <> '' OR BTRIM(document_identifier) <> '')
        AND BTRIM(applicability_scope) <> ''
    ),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_url_check CHECK (
        BTRIM(source_url) = '' OR source_url ~ '^https?://[^[:space:]]+$'
    ),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_snapshot_check CHECK (
        jsonb_typeof(applicability_snapshot) = 'object'
        AND applicability_snapshot ? 'standard_code'
    ),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_status_check CHECK (
        review_status IN ('submitted', 'verified', 'rejected', 'withdrawn')
    ),
    CONSTRAINT fitment_frame_axle_interface_standard_evidence_verification_check CHECK (
        (review_status = 'verified' AND verified_at IS NOT NULL AND verified_by_user_id IS NOT NULL)
        OR (review_status <> 'verified' AND verified_at IS NULL AND verified_by_user_id IS NULL)
    )
);
CREATE INDEX idx_fitment_frame_axle_interface_evidence_relation_status
    ON fitment_frame_axle_interface_standard_evidence(relation_id, review_status, id);

CREATE TABLE fitment_fork_axle_interface_standard_evidence (
    id BIGSERIAL PRIMARY KEY,
    relation_id BIGINT NOT NULL
        REFERENCES fitment_fork_axle_interface_standards(id) ON DELETE RESTRICT,
    source_type VARCHAR(32) NOT NULL,
    publisher_name VARCHAR(180) NOT NULL,
    document_title VARCHAR(240) NOT NULL,
    source_url TEXT NOT NULL DEFAULT '',
    document_identifier VARCHAR(160) NOT NULL DEFAULT '',
    page_reference VARCHAR(80) NOT NULL DEFAULT '',
    published_at DATE,
    source_version VARCHAR(120) NOT NULL DEFAULT '',
    applicability_scope TEXT NOT NULL,
    applicability_snapshot JSONB NOT NULL,
    review_status VARCHAR(16) NOT NULL DEFAULT 'submitted',
    submitted_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    verified_at TIMESTAMPTZ,
    verified_by_user_id BIGINT REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_type_check CHECK (
        source_type IN ('manufacturer_document', 'formal_standard', 'manufacturer_product_page', 'other')
    ),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_source_check CHECK (
        BTRIM(publisher_name) <> '' AND BTRIM(document_title) <> ''
        AND (BTRIM(source_url) <> '' OR BTRIM(document_identifier) <> '')
        AND BTRIM(applicability_scope) <> ''
    ),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_url_check CHECK (
        BTRIM(source_url) = '' OR source_url ~ '^https?://[^[:space:]]+$'
    ),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_snapshot_check CHECK (
        jsonb_typeof(applicability_snapshot) = 'object'
        AND applicability_snapshot ? 'standard_code'
    ),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_status_check CHECK (
        review_status IN ('submitted', 'verified', 'rejected', 'withdrawn')
    ),
    CONSTRAINT fitment_fork_axle_interface_standard_evidence_verification_check CHECK (
        (review_status = 'verified' AND verified_at IS NOT NULL AND verified_by_user_id IS NOT NULL)
        OR (review_status <> 'verified' AND verified_at IS NULL AND verified_by_user_id IS NULL)
    )
);
CREATE INDEX idx_fitment_fork_axle_interface_evidence_relation_status
    ON fitment_fork_axle_interface_standard_evidence(relation_id, review_status, id);

CREATE TABLE fitment_frame_axle_interface_standard_evidence_review_events (
    id BIGSERIAL PRIMARY KEY,
    evidence_id BIGINT NOT NULL REFERENCES fitment_frame_axle_interface_standard_evidence(id) ON DELETE RESTRICT,
    previous_status VARCHAR(16) NOT NULL,
    new_status VARCHAR(16) NOT NULL,
    reviewer_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reviewed_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    review_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fitment_frame_axle_interface_evidence_review_event_status_check CHECK (
        previous_status IN ('submitted', 'verified', 'rejected', 'withdrawn')
        AND new_status IN ('verified', 'rejected', 'withdrawn')
    ),
    CONSTRAINT fitment_frame_axle_interface_evidence_review_event_fields_check CHECK (
        jsonb_typeof(reviewed_fields) = 'array'
    )
);

CREATE TABLE fitment_fork_axle_interface_standard_evidence_review_events (
    id BIGSERIAL PRIMARY KEY,
    evidence_id BIGINT NOT NULL REFERENCES fitment_fork_axle_interface_standard_evidence(id) ON DELETE RESTRICT,
    previous_status VARCHAR(16) NOT NULL,
    new_status VARCHAR(16) NOT NULL,
    reviewer_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reviewed_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    review_notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fitment_fork_axle_interface_evidence_review_event_status_check CHECK (
        previous_status IN ('submitted', 'verified', 'rejected', 'withdrawn')
        AND new_status IN ('verified', 'rejected', 'withdrawn')
    ),
    CONSTRAINT fitment_fork_axle_interface_evidence_review_event_fields_check CHECK (
        jsonb_typeof(reviewed_fields) = 'array'
    )
);

CREATE FUNCTION public.enforce_current_frame_fitment_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
    parent_enabled BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF ROW(NEW.relation_id, NEW.source_type, NEW.publisher_name, NEW.document_title, NEW.source_url,
               NEW.document_identifier, NEW.page_reference, NEW.published_at, NEW.source_version,
               NEW.applicability_scope, NEW.applicability_snapshot, NEW.submitted_by_user_id)
           IS DISTINCT FROM
           ROW(OLD.relation_id, OLD.source_type, OLD.publisher_name, OLD.document_title, OLD.source_url,
               OLD.document_identifier, OLD.page_reference, OLD.published_at, OLD.source_version,
               OLD.applicability_scope, OLD.applicability_snapshot, OLD.submitted_by_user_id) THEN
            RAISE EXCEPTION 'frame source facts are immutable; append a corrected source record';
        END IF;
        IF NEW.review_status <> OLD.review_status THEN
            IF NOT (
                (OLD.review_status = 'submitted' AND NEW.review_status IN ('verified', 'rejected', 'withdrawn'))
                OR (OLD.review_status IN ('verified', 'rejected') AND NEW.review_status = 'withdrawn')
            ) THEN
                RAISE EXCEPTION 'frame evidence review status transition is not allowed';
            END IF;
            IF NOT EXISTS (
                SELECT 1 FROM fitment_frame_axle_interface_standard_evidence_review_events event
                WHERE event.evidence_id = OLD.id
                  AND event.previous_status = OLD.review_status
                  AND event.new_status = NEW.review_status
                  AND (NEW.review_status <> 'verified' OR (
                      event.reviewer_user_id = NEW.verified_by_user_id
                      AND event.reviewed_fields @> '["brand_model_identity", "model_year_scope", "market_scope", "axle_interface_standard"]'::jsonb
                  ))
            ) THEN
                RAISE EXCEPTION 'frame evidence status changes require a matching review event';
            END IF;
        ELSIF ROW(NEW.verified_at, NEW.verified_by_user_id) IS DISTINCT FROM ROW(OLD.verified_at, OLD.verified_by_user_id) THEN
            RAISE EXCEPTION 'frame verification identity changes require a review status transition';
        END IF;
    END IF;

    SELECT p.is_enabled,
           jsonb_build_object(
               'brand_name', p.brand_name,
               'model_name', p.model_name,
               'series_name', COALESCE(p.series_name, ''),
               'generation_name', COALESCE(p.generation_name, ''),
               'year_mode', p.year_mode,
               'year_from', p.year_from,
               'year_to', p.year_to,
               'market_code', COALESCE(p.market_code, ''),
               'standard_code', standard.standard_code
           )
    INTO parent_enabled, current_snapshot
    FROM fitment_frame_axle_interface_standards relation
    JOIN fitment_frame_entries p ON p.id = relation.frame_entry_id AND p.deleted_at IS NULL
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.id = NEW.relation_id AND relation.is_active;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'frame evidence must reference an active axle standard relationship';
    END IF;
    IF NEW.applicability_snapshot IS DISTINCT FROM current_snapshot THEN
        RAISE EXCEPTION 'frame evidence does not cover the current model and year scope';
    END IF;
    IF NEW.review_status = 'verified' AND (
        NEW.source_type = 'other' OR NEW.verified_at IS NULL OR NEW.verified_by_user_id IS NULL
    ) THEN
        RAISE EXCEPTION 'verified frame evidence requires a supported source and reviewer identity';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_frame_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_frame_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_frame_fitment_evidence();

CREATE FUNCTION public.enforce_current_fork_fitment_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF ROW(NEW.relation_id, NEW.source_type, NEW.publisher_name, NEW.document_title, NEW.source_url,
               NEW.document_identifier, NEW.page_reference, NEW.published_at, NEW.source_version,
               NEW.applicability_scope, NEW.applicability_snapshot, NEW.submitted_by_user_id)
           IS DISTINCT FROM
           ROW(OLD.relation_id, OLD.source_type, OLD.publisher_name, OLD.document_title, OLD.source_url,
               OLD.document_identifier, OLD.page_reference, OLD.published_at, OLD.source_version,
               OLD.applicability_scope, OLD.applicability_snapshot, OLD.submitted_by_user_id) THEN
            RAISE EXCEPTION 'fork source facts are immutable; append a corrected source record';
        END IF;
        IF NEW.review_status <> OLD.review_status THEN
            IF NOT (
                (OLD.review_status = 'submitted' AND NEW.review_status IN ('verified', 'rejected', 'withdrawn'))
                OR (OLD.review_status IN ('verified', 'rejected') AND NEW.review_status = 'withdrawn')
            ) THEN
                RAISE EXCEPTION 'fork evidence review status transition is not allowed';
            END IF;
            IF NOT EXISTS (
                SELECT 1 FROM fitment_fork_axle_interface_standard_evidence_review_events event
                WHERE event.evidence_id = OLD.id
                  AND event.previous_status = OLD.review_status
                  AND event.new_status = NEW.review_status
                  AND (NEW.review_status <> 'verified' OR (
                      event.reviewer_user_id = NEW.verified_by_user_id
                      AND event.reviewed_fields @> '["brand_model_identity", "model_year_scope", "market_scope", "axle_interface_standard"]'::jsonb
                  ))
            ) THEN
                RAISE EXCEPTION 'fork evidence status changes require a matching review event';
            END IF;
        ELSIF ROW(NEW.verified_at, NEW.verified_by_user_id) IS DISTINCT FROM ROW(OLD.verified_at, OLD.verified_by_user_id) THEN
            RAISE EXCEPTION 'fork verification identity changes require a review status transition';
        END IF;
    END IF;

    SELECT jsonb_build_object(
               'brand_name', p.brand_name,
               'model_name', p.model_name,
               'series_name', COALESCE(p.series_name, ''),
               'generation_name', COALESCE(p.generation_name, ''),
               'year_mode', p.year_mode,
               'year_from', p.year_from,
               'year_to', p.year_to,
               'market_code', COALESCE(p.market_code, ''),
               'standard_code', standard.standard_code
           )
    INTO current_snapshot
    FROM fitment_fork_axle_interface_standards relation
    JOIN fitment_fork_entries p ON p.id = relation.fork_entry_id AND p.deleted_at IS NULL
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.id = NEW.relation_id AND relation.is_active;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'fork evidence must reference an active axle standard relationship';
    END IF;
    IF NEW.applicability_snapshot IS DISTINCT FROM current_snapshot THEN
        RAISE EXCEPTION 'fork evidence does not cover the current model and year scope';
    END IF;
    IF NEW.review_status = 'verified' AND (
        NEW.source_type = 'other' OR NEW.verified_at IS NULL OR NEW.verified_by_user_id IS NULL
    ) THEN
        RAISE EXCEPTION 'verified fork evidence requires a supported source and reviewer identity';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_fork_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_fork_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_fork_fitment_evidence();

CREATE FUNCTION public.require_verified_frame_fitment_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.is_enabled AND NEW.deleted_at IS NULL AND (
        NOT EXISTS (
            SELECT 1 FROM fitment_frame_axle_interface_standards relation
            WHERE relation.frame_entry_id = NEW.id AND relation.is_active
        )
        OR EXISTS (
            SELECT 1
            FROM fitment_frame_axle_interface_standards relation
            JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
            WHERE relation.frame_entry_id = NEW.id AND relation.is_active
              AND standard.lifecycle_status IN ('active', 'retired')
              AND NOT EXISTS (
                  SELECT 1 FROM fitment_frame_axle_interface_standard_evidence evidence
                  WHERE evidence.relation_id = relation.id AND evidence.review_status = 'verified'
                    AND evidence.applicability_snapshot = jsonb_build_object(
                        'brand_name', NEW.brand_name,
                        'model_name', NEW.model_name,
                        'series_name', COALESCE(NEW.series_name, ''),
                        'generation_name', COALESCE(NEW.generation_name, ''),
                        'year_mode', NEW.year_mode,
                        'year_from', NEW.year_from,
                        'year_to', NEW.year_to,
                        'market_code', COALESCE(NEW.market_code, ''),
                        'standard_code', standard.standard_code
                    )
              )
        )
    ) THEN
        RAISE EXCEPTION 'enabled frame fitment requires current verified evidence for every axle standard relationship';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_frame_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code
ON fitment_frame_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_fitment_evidence();

CREATE FUNCTION public.require_verified_fork_fitment_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.is_enabled AND NEW.deleted_at IS NULL AND (
        NOT EXISTS (
            SELECT 1 FROM fitment_fork_axle_interface_standards relation
            WHERE relation.fork_entry_id = NEW.id AND relation.is_active
        )
        OR EXISTS (
            SELECT 1
            FROM fitment_fork_axle_interface_standards relation
            JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
            WHERE relation.fork_entry_id = NEW.id AND relation.is_active
              AND standard.lifecycle_status IN ('active', 'retired')
              AND NOT EXISTS (
                  SELECT 1 FROM fitment_fork_axle_interface_standard_evidence evidence
                  WHERE evidence.relation_id = relation.id AND evidence.review_status = 'verified'
                    AND evidence.applicability_snapshot = jsonb_build_object(
                        'brand_name', NEW.brand_name,
                        'model_name', NEW.model_name,
                        'series_name', COALESCE(NEW.series_name, ''),
                        'generation_name', COALESCE(NEW.generation_name, ''),
                        'year_mode', NEW.year_mode,
                        'year_from', NEW.year_from,
                        'year_to', NEW.year_to,
                        'market_code', COALESCE(NEW.market_code, ''),
                        'standard_code', standard.standard_code
                    )
              )
        )
    ) THEN
        RAISE EXCEPTION 'enabled fork fitment requires current verified evidence for every axle standard relationship';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_fork_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code
ON fitment_fork_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_fitment_evidence();

CREATE FUNCTION public.require_verified_frame_relationship_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
    parent_enabled BOOLEAN;
BEGIN
    SELECT p.is_enabled,
           jsonb_build_object(
               'brand_name', p.brand_name,
               'model_name', p.model_name,
               'series_name', COALESCE(p.series_name, ''),
               'generation_name', COALESCE(p.generation_name, ''),
               'year_mode', p.year_mode,
               'year_from', p.year_from,
               'year_to', p.year_to,
               'market_code', COALESCE(p.market_code, ''),
               'standard_code', standard.standard_code
           )
    INTO parent_enabled, current_snapshot
    FROM fitment_frame_entries p
    JOIN bicycle_axle_interface_standards standard ON standard.id = NEW.standard_id
    WHERE p.id = NEW.frame_entry_id AND p.deleted_at IS NULL;
    IF NOT NEW.is_active THEN
        IF TG_OP = 'UPDATE' AND OLD.is_active AND parent_enabled AND NOT EXISTS (
            SELECT 1
            FROM fitment_frame_axle_interface_standards relation
            JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
            WHERE relation.frame_entry_id = NEW.frame_entry_id
              AND relation.id <> OLD.id AND relation.is_active
              AND standard.lifecycle_status IN ('active', 'retired')
              AND EXISTS (
                  SELECT 1 FROM fitment_frame_axle_interface_standard_evidence evidence
                  WHERE evidence.relation_id = relation.id AND evidence.review_status = 'verified'
                    AND evidence.applicability_snapshot = jsonb_build_object(
                        'brand_name', p.brand_name,
                        'model_name', p.model_name,
                        'series_name', COALESCE(p.series_name, ''),
                        'generation_name', COALESCE(p.generation_name, ''),
                        'year_mode', p.year_mode,
                        'year_from', p.year_from,
                        'year_to', p.year_to,
                        'market_code', COALESCE(p.market_code, ''),
                        'standard_code', standard.standard_code
                    )
              )
        ) THEN
            RAISE EXCEPTION 'enabled frame fitment must retain a currently verified axle relationship';
        END IF;
        RETURN NEW;
    END IF;
    IF parent_enabled AND NOT EXISTS (
        SELECT 1 FROM fitment_frame_axle_interface_standard_evidence evidence
        WHERE evidence.relation_id = NEW.id AND evidence.review_status = 'verified'
          AND evidence.applicability_snapshot = current_snapshot
    ) THEN
        RAISE EXCEPTION 'enabled frame fitment cannot add an axle relationship without current verified evidence';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_frame_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, frame_entry_id
ON fitment_frame_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_relationship_evidence();

CREATE FUNCTION public.require_verified_fork_relationship_evidence()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
    parent_enabled BOOLEAN;
BEGIN
    SELECT p.is_enabled,
           jsonb_build_object(
               'brand_name', p.brand_name,
               'model_name', p.model_name,
               'series_name', COALESCE(p.series_name, ''),
               'generation_name', COALESCE(p.generation_name, ''),
               'year_mode', p.year_mode,
               'year_from', p.year_from,
               'year_to', p.year_to,
               'market_code', COALESCE(p.market_code, ''),
               'standard_code', standard.standard_code
           )
    INTO parent_enabled, current_snapshot
    FROM fitment_fork_entries p
    JOIN bicycle_axle_interface_standards standard ON standard.id = NEW.standard_id
    WHERE p.id = NEW.fork_entry_id AND p.deleted_at IS NULL;
    IF NOT NEW.is_active THEN
        IF TG_OP = 'UPDATE' AND OLD.is_active AND parent_enabled AND NOT EXISTS (
            SELECT 1
            FROM fitment_fork_axle_interface_standards relation
            JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
            WHERE relation.fork_entry_id = NEW.fork_entry_id
              AND relation.id <> OLD.id AND relation.is_active
              AND standard.lifecycle_status IN ('active', 'retired')
              AND EXISTS (
                  SELECT 1 FROM fitment_fork_axle_interface_standard_evidence evidence
                  WHERE evidence.relation_id = relation.id AND evidence.review_status = 'verified'
                    AND evidence.applicability_snapshot = jsonb_build_object(
                        'brand_name', p.brand_name,
                        'model_name', p.model_name,
                        'series_name', COALESCE(p.series_name, ''),
                        'generation_name', COALESCE(p.generation_name, ''),
                        'year_mode', p.year_mode,
                        'year_from', p.year_from,
                        'year_to', p.year_to,
                        'market_code', COALESCE(p.market_code, ''),
                        'standard_code', standard.standard_code
                    )
              )
        ) THEN
            RAISE EXCEPTION 'enabled fork fitment must retain a currently verified axle relationship';
        END IF;
        RETURN NEW;
    END IF;
    IF parent_enabled AND NOT EXISTS (
        SELECT 1 FROM fitment_fork_axle_interface_standard_evidence evidence
        WHERE evidence.relation_id = NEW.id AND evidence.review_status = 'verified'
          AND evidence.applicability_snapshot = current_snapshot
    ) THEN
        RAISE EXCEPTION 'enabled fork fitment cannot add an axle relationship without current verified evidence';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER fitment_fork_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, fork_entry_id
ON fitment_fork_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_relationship_evidence();

CREATE FUNCTION public.prevent_fitment_evidence_review_event_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'fitment evidence review events are append-only';
END;
$$;

CREATE TRIGGER fitment_frame_evidence_review_event_append_only
BEFORE UPDATE OR DELETE ON fitment_frame_axle_interface_standard_evidence_review_events
FOR EACH ROW EXECUTE FUNCTION public.prevent_fitment_evidence_review_event_mutation();
CREATE TRIGGER fitment_fork_evidence_review_event_append_only
BEFORE UPDATE OR DELETE ON fitment_fork_axle_interface_standard_evidence_review_events
FOR EACH ROW EXECUTE FUNCTION public.prevent_fitment_evidence_review_event_mutation();

ALTER TABLE fitment_frame_entries
    ADD COLUMN wheel_size VARCHAR(32) NOT NULL DEFAULT '',
    ADD CONSTRAINT fitment_frame_entries_wheel_size_check
        CHECK (wheel_size = BTRIM(wheel_size) AND CHAR_LENGTH(wheel_size) <= 32);

ALTER TABLE fitment_fork_entries
    ADD COLUMN wheel_size VARCHAR(32) NOT NULL DEFAULT '',
    ADD CONSTRAINT fitment_fork_entries_wheel_size_check
        CHECK (wheel_size = BTRIM(wheel_size) AND CHAR_LENGTH(wheel_size) <= 32);

CREATE FUNCTION public.fitment_claim_snapshot_with_optional_wheel_size(
    base_snapshot JSONB,
    wheel_size TEXT
)
RETURNS JSONB
LANGUAGE SQL
IMMUTABLE
PARALLEL SAFE
AS $$
    SELECT CASE
        WHEN BTRIM(COALESCE(wheel_size, '')) = '' THEN base_snapshot
        ELSE base_snapshot || jsonb_build_object('wheel_size', BTRIM(wheel_size))
    END;
$$;

CREATE FUNCTION public.enforce_current_frame_fitment_evidence_with_wheel_size()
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
                      AND (NOT (NEW.applicability_snapshot ? 'wheel_size') OR event.reviewed_fields @> '["wheel_size"]'::jsonb)
                  ))
            ) THEN
                RAISE EXCEPTION 'frame evidence status changes require a matching review event';
            END IF;
        ELSIF ROW(NEW.verified_at, NEW.verified_by_user_id) IS DISTINCT FROM ROW(OLD.verified_at, OLD.verified_by_user_id) THEN
            RAISE EXCEPTION 'frame verification identity changes require a review status transition';
        END IF;
    END IF;

    SELECT public.fitment_claim_snapshot_with_optional_wheel_size(
               jsonb_build_object(
                   'brand_name', parent.brand_name,
                   'model_name', parent.model_name,
                   'series_name', COALESCE(parent.series_name, ''),
                   'generation_name', COALESCE(parent.generation_name, ''),
                   'year_mode', parent.year_mode,
                   'year_from', parent.year_from,
                   'year_to', parent.year_to,
                   'market_code', COALESCE(parent.market_code, ''),
                   'standard_code', standard.standard_code
               ),
               parent.wheel_size
           )
    INTO current_snapshot
    FROM fitment_frame_axle_interface_standards relation
    JOIN fitment_frame_entries parent ON parent.id = relation.frame_entry_id AND parent.deleted_at IS NULL
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.id = NEW.relation_id AND relation.is_active;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'frame evidence must reference an active axle standard relationship';
    END IF;
    IF NEW.applicability_snapshot IS DISTINCT FROM current_snapshot THEN
        RAISE EXCEPTION 'frame evidence does not cover the current model, year, market, wheel size, and axle scope';
    END IF;
    IF NEW.review_status = 'verified' AND (
        NEW.source_type = 'other' OR NEW.verified_at IS NULL OR NEW.verified_by_user_id IS NULL
    ) THEN
        RAISE EXCEPTION 'verified frame evidence requires a supported source and reviewer identity';
    END IF;
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.enforce_current_fork_fitment_evidence_with_wheel_size()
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
                      AND (NOT (NEW.applicability_snapshot ? 'wheel_size') OR event.reviewed_fields @> '["wheel_size"]'::jsonb)
                  ))
            ) THEN
                RAISE EXCEPTION 'fork evidence status changes require a matching review event';
            END IF;
        ELSIF ROW(NEW.verified_at, NEW.verified_by_user_id) IS DISTINCT FROM ROW(OLD.verified_at, OLD.verified_by_user_id) THEN
            RAISE EXCEPTION 'fork verification identity changes require a review status transition';
        END IF;
    END IF;

    SELECT public.fitment_claim_snapshot_with_optional_wheel_size(
               jsonb_build_object(
                   'brand_name', parent.brand_name,
                   'model_name', parent.model_name,
                   'series_name', COALESCE(parent.series_name, ''),
                   'generation_name', COALESCE(parent.generation_name, ''),
                   'year_mode', parent.year_mode,
                   'year_from', parent.year_from,
                   'year_to', parent.year_to,
                   'market_code', COALESCE(parent.market_code, ''),
                   'standard_code', standard.standard_code
               ),
               parent.wheel_size
           )
    INTO current_snapshot
    FROM fitment_fork_axle_interface_standards relation
    JOIN fitment_fork_entries parent ON parent.id = relation.fork_entry_id AND parent.deleted_at IS NULL
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.id = NEW.relation_id AND relation.is_active;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'fork evidence must reference an active axle standard relationship';
    END IF;
    IF NEW.applicability_snapshot IS DISTINCT FROM current_snapshot THEN
        RAISE EXCEPTION 'fork evidence does not cover the current model, year, market, wheel size, and axle scope';
    END IF;
    IF NEW.review_status = 'verified' AND (
        NEW.source_type = 'other' OR NEW.verified_at IS NULL OR NEW.verified_by_user_id IS NULL
    ) THEN
        RAISE EXCEPTION 'verified fork evidence requires a supported source and reviewer identity';
    END IF;
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.require_verified_frame_fitment_evidence_with_wheel_size()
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
                    AND evidence.applicability_snapshot = public.fitment_claim_snapshot_with_optional_wheel_size(
                        jsonb_build_object(
                            'brand_name', NEW.brand_name,
                            'model_name', NEW.model_name,
                            'series_name', COALESCE(NEW.series_name, ''),
                            'generation_name', COALESCE(NEW.generation_name, ''),
                            'year_mode', NEW.year_mode,
                            'year_from', NEW.year_from,
                            'year_to', NEW.year_to,
                            'market_code', COALESCE(NEW.market_code, ''),
                            'standard_code', standard.standard_code
                        ),
                        NEW.wheel_size
                    )
              )
        )
    ) THEN
        RAISE EXCEPTION 'enabled frame fitment requires current verified evidence for every axle and wheel-size claim';
    END IF;
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.require_verified_fork_fitment_evidence_with_wheel_size()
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
                    AND evidence.applicability_snapshot = public.fitment_claim_snapshot_with_optional_wheel_size(
                        jsonb_build_object(
                            'brand_name', NEW.brand_name,
                            'model_name', NEW.model_name,
                            'series_name', COALESCE(NEW.series_name, ''),
                            'generation_name', COALESCE(NEW.generation_name, ''),
                            'year_mode', NEW.year_mode,
                            'year_from', NEW.year_from,
                            'year_to', NEW.year_to,
                            'market_code', COALESCE(NEW.market_code, ''),
                            'standard_code', standard.standard_code
                        ),
                        NEW.wheel_size
                    )
              )
        )
    ) THEN
        RAISE EXCEPTION 'enabled fork fitment requires current verified evidence for every axle and wheel-size claim';
    END IF;
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.require_verified_frame_relationship_evidence_with_wheel_size()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
    parent_enabled BOOLEAN;
BEGIN
    SELECT parent.is_enabled,
           public.fitment_claim_snapshot_with_optional_wheel_size(
               jsonb_build_object(
                   'brand_name', parent.brand_name,
                   'model_name', parent.model_name,
                   'series_name', COALESCE(parent.series_name, ''),
                   'generation_name', COALESCE(parent.generation_name, ''),
                   'year_mode', parent.year_mode,
                   'year_from', parent.year_from,
                   'year_to', parent.year_to,
                   'market_code', COALESCE(parent.market_code, ''),
                   'standard_code', standard.standard_code
               ),
               parent.wheel_size
           )
    INTO parent_enabled, current_snapshot
    FROM fitment_frame_entries parent
    JOIN bicycle_axle_interface_standards standard ON standard.id = NEW.standard_id
    WHERE parent.id = NEW.frame_entry_id AND parent.deleted_at IS NULL;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'frame relationship must reference a live frame and axle standard';
    END IF;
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
                    AND evidence.applicability_snapshot = public.fitment_claim_snapshot_with_optional_wheel_size(
                        jsonb_build_object(
                            'brand_name', parent.brand_name,
                            'model_name', parent.model_name,
                            'series_name', COALESCE(parent.series_name, ''),
                            'generation_name', COALESCE(parent.generation_name, ''),
                            'year_mode', parent.year_mode,
                            'year_from', parent.year_from,
                            'year_to', parent.year_to,
                            'market_code', COALESCE(parent.market_code, ''),
                            'standard_code', standard.standard_code
                        ),
                        parent.wheel_size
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

CREATE FUNCTION public.require_verified_fork_relationship_evidence_with_wheel_size()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    current_snapshot JSONB;
    parent_enabled BOOLEAN;
BEGIN
    SELECT parent.is_enabled,
           public.fitment_claim_snapshot_with_optional_wheel_size(
               jsonb_build_object(
                   'brand_name', parent.brand_name,
                   'model_name', parent.model_name,
                   'series_name', COALESCE(parent.series_name, ''),
                   'generation_name', COALESCE(parent.generation_name, ''),
                   'year_mode', parent.year_mode,
                   'year_from', parent.year_from,
                   'year_to', parent.year_to,
                   'market_code', COALESCE(parent.market_code, ''),
                   'standard_code', standard.standard_code
               ),
               parent.wheel_size
           )
    INTO parent_enabled, current_snapshot
    FROM fitment_fork_entries parent
    JOIN bicycle_axle_interface_standards standard ON standard.id = NEW.standard_id
    WHERE parent.id = NEW.fork_entry_id AND parent.deleted_at IS NULL;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'fork relationship must reference a live fork and axle standard';
    END IF;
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
                    AND evidence.applicability_snapshot = public.fitment_claim_snapshot_with_optional_wheel_size(
                        jsonb_build_object(
                            'brand_name', parent.brand_name,
                            'model_name', parent.model_name,
                            'series_name', COALESCE(parent.series_name, ''),
                            'generation_name', COALESCE(parent.generation_name, ''),
                            'year_mode', parent.year_mode,
                            'year_from', parent.year_from,
                            'year_to', parent.year_to,
                            'market_code', COALESCE(parent.market_code, ''),
                            'standard_code', standard.standard_code
                        ),
                        parent.wheel_size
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

CREATE FUNCTION public.require_fitment_wheel_size_review_field()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    applicability_snapshot JSONB;
BEGIN
    IF NEW.new_status <> 'verified' THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME = 'fitment_frame_axle_interface_standard_evidence_review_events' THEN
        SELECT evidence.applicability_snapshot INTO applicability_snapshot
        FROM fitment_frame_axle_interface_standard_evidence evidence
        WHERE evidence.id = NEW.evidence_id;
    ELSE
        SELECT evidence.applicability_snapshot INTO applicability_snapshot
        FROM fitment_fork_axle_interface_standard_evidence evidence
        WHERE evidence.id = NEW.evidence_id;
    END IF;
    IF applicability_snapshot ? 'wheel_size' AND NOT (NEW.reviewed_fields ? 'wheel_size') THEN
        RAISE EXCEPTION 'verified fitment wheel-size evidence must include the wheel_size review field';
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER fitment_frame_evidence_current_scope_guard ON fitment_frame_axle_interface_standard_evidence;
CREATE TRIGGER fitment_frame_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_frame_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_frame_fitment_evidence_with_wheel_size();

DROP TRIGGER fitment_fork_evidence_current_scope_guard ON fitment_fork_axle_interface_standard_evidence;
CREATE TRIGGER fitment_fork_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_fork_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_fork_fitment_evidence_with_wheel_size();

DROP TRIGGER fitment_frame_entry_verified_evidence_guard ON fitment_frame_entries;
CREATE TRIGGER fitment_frame_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code, wheel_size
ON fitment_frame_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_fitment_evidence_with_wheel_size();

DROP TRIGGER fitment_fork_entry_verified_evidence_guard ON fitment_fork_entries;
CREATE TRIGGER fitment_fork_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code, wheel_size
ON fitment_fork_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_fitment_evidence_with_wheel_size();

DROP TRIGGER fitment_frame_relationship_verified_evidence_guard ON fitment_frame_axle_interface_standards;
CREATE TRIGGER fitment_frame_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, frame_entry_id
ON fitment_frame_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_relationship_evidence_with_wheel_size();

DROP TRIGGER fitment_fork_relationship_verified_evidence_guard ON fitment_fork_axle_interface_standards;
CREATE TRIGGER fitment_fork_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, fork_entry_id
ON fitment_fork_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_relationship_evidence_with_wheel_size();

CREATE TRIGGER fitment_frame_wheel_size_review_field_guard
BEFORE INSERT ON fitment_frame_axle_interface_standard_evidence_review_events
FOR EACH ROW EXECUTE FUNCTION public.require_fitment_wheel_size_review_field();
CREATE TRIGGER fitment_fork_wheel_size_review_field_guard
BEFORE INSERT ON fitment_fork_axle_interface_standard_evidence_review_events
FOR EACH ROW EXECUTE FUNCTION public.require_fitment_wheel_size_review_field();

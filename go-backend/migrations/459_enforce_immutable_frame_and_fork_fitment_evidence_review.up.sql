CREATE OR REPLACE FUNCTION public.enforce_current_frame_fitment_evidence()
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

CREATE OR REPLACE FUNCTION public.enforce_current_fork_fitment_evidence()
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

CREATE OR REPLACE FUNCTION public.prevent_fitment_evidence_review_event_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'fitment evidence review events are append-only';
END;
$$;

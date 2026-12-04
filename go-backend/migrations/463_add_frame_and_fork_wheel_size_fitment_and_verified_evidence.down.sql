DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fitment_frame_entries WHERE wheel_size <> '')
       OR EXISTS (SELECT 1 FROM fitment_fork_entries WHERE wheel_size <> '')
       OR EXISTS (
           SELECT 1 FROM fitment_frame_axle_interface_standard_evidence
           WHERE applicability_snapshot ? 'wheel_size'
       )
       OR EXISTS (
           SELECT 1 FROM fitment_fork_axle_interface_standard_evidence
           WHERE applicability_snapshot ? 'wheel_size'
       ) THEN
        RAISE EXCEPTION 'cannot remove wheel-size fitment after wheel-size facts or evidence have been recorded';
    END IF;
END;
$$;

DROP TRIGGER fitment_frame_wheel_size_review_field_guard ON fitment_frame_axle_interface_standard_evidence_review_events;
DROP TRIGGER fitment_fork_wheel_size_review_field_guard ON fitment_fork_axle_interface_standard_evidence_review_events;
DROP TRIGGER fitment_frame_evidence_current_scope_guard ON fitment_frame_axle_interface_standard_evidence;
DROP TRIGGER fitment_fork_evidence_current_scope_guard ON fitment_fork_axle_interface_standard_evidence;
DROP TRIGGER fitment_frame_entry_verified_evidence_guard ON fitment_frame_entries;
DROP TRIGGER fitment_fork_entry_verified_evidence_guard ON fitment_fork_entries;
DROP TRIGGER fitment_frame_relationship_verified_evidence_guard ON fitment_frame_axle_interface_standards;
DROP TRIGGER fitment_fork_relationship_verified_evidence_guard ON fitment_fork_axle_interface_standards;

CREATE TRIGGER fitment_frame_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_frame_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_frame_fitment_evidence();
CREATE TRIGGER fitment_fork_evidence_current_scope_guard
BEFORE INSERT OR UPDATE ON fitment_fork_axle_interface_standard_evidence
FOR EACH ROW EXECUTE FUNCTION public.enforce_current_fork_fitment_evidence();
CREATE TRIGGER fitment_frame_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code
ON fitment_frame_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_fitment_evidence();
CREATE TRIGGER fitment_fork_entry_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_enabled, deleted_at, brand_name, model_name, series_name, generation_name, year_mode, year_from, year_to, market_code
ON fitment_fork_entries FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_fitment_evidence();
CREATE TRIGGER fitment_frame_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, frame_entry_id
ON fitment_frame_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_frame_relationship_evidence();
CREATE TRIGGER fitment_fork_relationship_verified_evidence_guard
BEFORE INSERT OR UPDATE OF is_active, standard_id, fork_entry_id
ON fitment_fork_axle_interface_standards
FOR EACH ROW EXECUTE FUNCTION public.require_verified_fork_relationship_evidence();

DROP FUNCTION public.require_fitment_wheel_size_review_field();
DROP FUNCTION public.require_verified_fork_relationship_evidence_with_wheel_size();
DROP FUNCTION public.require_verified_frame_relationship_evidence_with_wheel_size();
DROP FUNCTION public.require_verified_fork_fitment_evidence_with_wheel_size();
DROP FUNCTION public.require_verified_frame_fitment_evidence_with_wheel_size();
DROP FUNCTION public.enforce_current_fork_fitment_evidence_with_wheel_size();
DROP FUNCTION public.enforce_current_frame_fitment_evidence_with_wheel_size();
DROP FUNCTION public.fitment_claim_snapshot_with_optional_wheel_size(JSONB, TEXT);

ALTER TABLE fitment_fork_entries
    DROP CONSTRAINT fitment_fork_entries_wheel_size_check,
    DROP COLUMN wheel_size;
ALTER TABLE fitment_frame_entries
    DROP CONSTRAINT fitment_frame_entries_wheel_size_check,
    DROP COLUMN wheel_size;

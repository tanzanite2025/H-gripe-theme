DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM fitment_frame_axle_interface_standard_evidence)
       OR EXISTS (SELECT 1 FROM fitment_fork_axle_interface_standard_evidence)
       OR EXISTS (SELECT 1 FROM fitment_frame_axle_interface_standard_evidence_review_events)
       OR EXISTS (SELECT 1 FROM fitment_fork_axle_interface_standard_evidence_review_events)
       OR EXISTS (SELECT 1 FROM fitment_frame_axle_interface_standards WHERE NOT is_active)
       OR EXISTS (SELECT 1 FROM fitment_fork_axle_interface_standards WHERE NOT is_active) THEN
        RAISE EXCEPTION 'cannot remove fitment source evidence after evidence or retired relationships have been recorded';
    END IF;
END;
$$;

DROP TRIGGER fitment_frame_entry_verified_evidence_guard ON fitment_frame_entries;
DROP TRIGGER fitment_fork_entry_verified_evidence_guard ON fitment_fork_entries;
DROP TRIGGER fitment_frame_relationship_verified_evidence_guard ON fitment_frame_axle_interface_standards;
DROP TRIGGER fitment_fork_relationship_verified_evidence_guard ON fitment_fork_axle_interface_standards;
DROP TRIGGER fitment_frame_evidence_current_scope_guard ON fitment_frame_axle_interface_standard_evidence;
DROP TRIGGER fitment_fork_evidence_current_scope_guard ON fitment_fork_axle_interface_standard_evidence;
DROP TRIGGER fitment_frame_evidence_review_event_append_only ON fitment_frame_axle_interface_standard_evidence_review_events;
DROP TRIGGER fitment_fork_evidence_review_event_append_only ON fitment_fork_axle_interface_standard_evidence_review_events;

DROP FUNCTION public.require_verified_frame_fitment_evidence();
DROP FUNCTION public.require_verified_fork_fitment_evidence();
DROP FUNCTION public.require_verified_frame_relationship_evidence();
DROP FUNCTION public.require_verified_fork_relationship_evidence();
DROP FUNCTION public.enforce_current_frame_fitment_evidence();
DROP FUNCTION public.enforce_current_fork_fitment_evidence();
DROP FUNCTION public.prevent_fitment_evidence_review_event_mutation();

DROP TABLE fitment_frame_axle_interface_standard_evidence_review_events;
DROP TABLE fitment_fork_axle_interface_standard_evidence_review_events;
DROP TABLE fitment_frame_axle_interface_standard_evidence;
DROP TABLE fitment_fork_axle_interface_standard_evidence;

ALTER TABLE fitment_frame_axle_interface_standards
    DROP CONSTRAINT uk_fitment_frame_axle_interface_standard,
    DROP CONSTRAINT fitment_frame_axle_interface_standards_pkey,
    DROP COLUMN is_active,
    DROP COLUMN updated_at,
    DROP COLUMN id,
    ADD CONSTRAINT fitment_frame_axle_interface_standards_pkey PRIMARY KEY (frame_entry_id, standard_id);

ALTER TABLE fitment_fork_axle_interface_standards
    DROP CONSTRAINT uk_fitment_fork_axle_interface_standard,
    DROP CONSTRAINT fitment_fork_axle_interface_standards_pkey,
    DROP COLUMN is_active,
    DROP COLUMN updated_at,
    DROP COLUMN id,
    ADD CONSTRAINT fitment_fork_axle_interface_standards_pkey PRIMARY KEY (fork_entry_id, standard_id);

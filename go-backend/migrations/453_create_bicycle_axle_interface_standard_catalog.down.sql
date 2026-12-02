DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM bicycle_axle_interface_standards)
       OR EXISTS (SELECT 1 FROM bicycle_axle_interface_standard_sources) THEN
        RAISE EXCEPTION 'cannot remove the axle interface standard catalog while standards or source evidence exist';
    END IF;
    IF EXISTS (SELECT 1 FROM bicycle_axle_interface_standard_status_events) THEN
        RAISE EXCEPTION 'cannot remove the axle interface standard catalog while status audit history exists';
    END IF;
END;
$$;

DROP TRIGGER IF EXISTS bicycle_axle_interface_standard_reference_guard ON bicycle_axle_interface_standards;
DROP TRIGGER IF EXISTS bicycle_axle_interface_standard_source_guard ON bicycle_axle_interface_standard_sources;
DROP TRIGGER IF EXISTS bicycle_axle_interface_standard_activation_guard ON bicycle_axle_interface_standards;
DROP FUNCTION IF EXISTS public.prevent_redefining_referenced_axle_interface_standard();
DROP FUNCTION IF EXISTS public.prevent_removing_last_verified_axle_interface_standard_source();
DROP FUNCTION IF EXISTS public.require_verified_axle_interface_standard_before_activation();
DROP TABLE bicycle_axle_interface_standard_status_events;
DROP TABLE bicycle_axle_interface_standard_sources;
DROP TABLE bicycle_axle_interface_standards;

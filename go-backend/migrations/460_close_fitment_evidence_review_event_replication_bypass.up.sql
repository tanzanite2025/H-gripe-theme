CREATE OR REPLACE FUNCTION public.prevent_fitment_evidence_review_event_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'fitment evidence review events are append-only';
END;
$$;

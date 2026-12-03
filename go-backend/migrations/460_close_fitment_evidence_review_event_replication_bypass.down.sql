DO $$
BEGIN
    RAISE EXCEPTION 'migration 460 closes a review-history bypass and cannot be rolled back independently';
END;
$$;

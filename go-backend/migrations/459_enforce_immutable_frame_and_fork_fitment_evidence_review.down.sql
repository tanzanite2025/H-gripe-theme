DO $$
BEGIN
    RAISE EXCEPTION 'migration 459 strengthens the audit contract installed by migration 458 and cannot be rolled back independently';
END;
$$;

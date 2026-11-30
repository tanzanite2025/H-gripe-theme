DO $wheelset_primary_riding_use_rollback$
DECLARE
    target_questionnaire_id BIGINT;
    current_version_id BIGINT;
    current_version_number INTEGER;
    previous_published_version_id BIGINT;
    latest_version_number INTEGER;
BEGIN
    SELECT id
    INTO target_questionnaire_id
    FROM wheelset_fit_questionnaires
    WHERE slug = 'wheelset-fit';

    IF target_questionnaire_id IS NULL THEN
        RETURN;
    END IF;

    SELECT version.id, version.version_number
    INTO current_version_id, current_version_number
    FROM wheelset_fit_questionnaire_versions AS version
    WHERE version.questionnaire_id = target_questionnaire_id
      AND version.status = 'published'
      AND EXISTS (
          SELECT 1 FROM wheelset_fit_questions AS question
          WHERE question.questionnaire_version_id = version.id
            AND question.question_key = 'primary_riding_use'
      )
    ORDER BY version.version_number DESC, version.id DESC
    LIMIT 1;

    IF current_version_id IS NULL THEN
        RETURN;
    END IF;

    SELECT COALESCE(MAX(version_number), 0)
    INTO latest_version_number
    FROM wheelset_fit_questionnaire_versions
    WHERE wheelset_fit_questionnaire_versions.questionnaire_id = target_questionnaire_id;

    IF current_version_number <> latest_version_number THEN
        RAISE EXCEPTION 'a later wheelset-fit version exists; refusing to roll back primary_riding_use';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questionnaire_versions AS version
        WHERE version.questionnaire_id = target_questionnaire_id
          AND version.status = 'draft'
          AND version.version_number > current_version_number
    ) THEN
        RAISE EXCEPTION 'a later wheelset-fit draft exists; refusing to roll back primary_riding_use';
    END IF;

    SELECT version.id
    INTO previous_published_version_id
    FROM wheelset_fit_questionnaire_versions AS version
    WHERE version.questionnaire_id = target_questionnaire_id
      AND version.status = 'archived'
      AND version.published_at IS NOT NULL
      AND version.version_number < current_version_number
      AND EXISTS (
          SELECT 1 FROM wheelset_fit_questions AS question
          WHERE question.questionnaire_version_id = version.id
            AND question.question_key = 'riding_category'
      )
    ORDER BY version.version_number DESC, version.id DESC
    LIMIT 1;

    IF previous_published_version_id IS NULL THEN
        RAISE EXCEPTION 'archived riding_category version is missing; refusing to roll back primary_riding_use';
    END IF;

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'archived', updated_at = NOW()
    WHERE id = current_version_id;

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'published', updated_at = NOW()
    WHERE id = previous_published_version_id;

    UPDATE selection_configuration_keys
    SET is_enabled = TRUE, updated_at = NOW()
    WHERE (kind, code) IN (
        ('question_key', 'riding_category'),
        ('answer_key', 'riding_category')
    );

    -- Selection keys are shared catalog identities; rollback leaves them registered.
END
$wheelset_primary_riding_use_rollback$;

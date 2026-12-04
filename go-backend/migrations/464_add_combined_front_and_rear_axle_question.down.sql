DO $wheelset_front_rear_axle_question_rollback$
DECLARE
    target_questionnaire_id BIGINT;
    added_version_id BIGINT;
    previous_published_version_id BIGINT;
    current_version_number INTEGER;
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
    INTO added_version_id, current_version_number
    FROM wheelset_fit_questionnaire_versions AS version
    WHERE version.questionnaire_id = target_questionnaire_id
      AND version.status = 'published'
      AND EXISTS (
          SELECT 1
          FROM wheelset_fit_questions AS question
          WHERE question.questionnaire_version_id = version.id
            AND question.question_key = 'front_rear_axle_interfaces'
            AND question.input_mode = 'front_rear_axle_interface_select'
      )
    ORDER BY version.version_number DESC, version.id DESC
    LIMIT 1;

    IF added_version_id IS NULL THEN
        RAISE EXCEPTION 'published wheelset-fit version with the combined axle question is missing';
    END IF;

    SELECT COALESCE(MAX(version_number), 0)
    INTO latest_version_number
    FROM wheelset_fit_questionnaire_versions
    WHERE questionnaire_id = target_questionnaire_id;

    IF current_version_number <> latest_version_number THEN
        RAISE EXCEPTION 'a later wheelset-fit version exists; refusing to remove the combined axle question';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questionnaire_versions
        WHERE questionnaire_id = target_questionnaire_id
          AND status = 'draft'
    ) THEN
        RAISE EXCEPTION 'wheelset-fit has an open draft; resolve it before rolling back the combined axle question';
    END IF;

    SELECT version.id
    INTO previous_published_version_id
    FROM wheelset_fit_questionnaire_versions AS version
    WHERE version.questionnaire_id = target_questionnaire_id
      AND version.status = 'archived'
      AND version.published_at IS NOT NULL
      AND version.version_number < current_version_number
    ORDER BY version.version_number DESC, version.id DESC
    LIMIT 1;

    IF previous_published_version_id IS NULL THEN
        RAISE EXCEPTION 'previous published wheelset-fit version is missing';
    END IF;

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'archived', updated_at = NOW()
    WHERE id = added_version_id;

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'published', updated_at = NOW()
    WHERE id = previous_published_version_id;

    DELETE FROM wheelset_fit_questionnaire_versions
    WHERE id = added_version_id;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questions
        WHERE input_mode = 'front_rear_axle_interface_select'
    ) THEN
        RAISE EXCEPTION 'another questionnaire version still uses the combined axle input mode';
    END IF;
END
$wheelset_front_rear_axle_question_rollback$;

ALTER TABLE wheelset_fit_questions
    DROP CONSTRAINT ck_wheelset_fit_questions_input_mode,
    ADD CONSTRAINT ck_wheelset_fit_questions_input_mode
        CHECK (input_mode = 'single_choice');

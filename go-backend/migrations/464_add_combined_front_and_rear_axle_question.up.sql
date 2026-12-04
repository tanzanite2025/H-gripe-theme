ALTER TABLE wheelset_fit_questions
    DROP CONSTRAINT ck_wheelset_fit_questions_input_mode,
    ADD CONSTRAINT ck_wheelset_fit_questions_input_mode
        CHECK (input_mode IN ('single_choice', 'front_rear_axle_interface_select'));

DO $wheelset_front_rear_axle_question_migration$
DECLARE
    target_questionnaire_id BIGINT;
    published_version_id BIGINT;
    published_by_id BIGINT;
    published_at_value TIMESTAMPTZ;
    new_version_id BIGINT;
    next_version_number INTEGER;
    published_question_count INTEGER;
    expected_question_count INTEGER;
    combined_axle_question_id BIGINT;
BEGIN
    SELECT id
    INTO target_questionnaire_id
    FROM wheelset_fit_questionnaires
    WHERE slug = 'wheelset-fit';

    IF target_questionnaire_id IS NULL THEN
        RAISE EXCEPTION 'wheelset-fit questionnaire is missing; cannot add front and rear axle selection';
    END IF;

    SELECT id, published_by, published_at
    INTO published_version_id, published_by_id, published_at_value
    FROM wheelset_fit_questionnaire_versions
    WHERE questionnaire_id = target_questionnaire_id
      AND status = 'published'
    ORDER BY version_number DESC, id DESC
    LIMIT 1;

    IF published_version_id IS NULL OR published_at_value IS NULL THEN
        RAISE EXCEPTION 'wheelset-fit must have a published version with a publication timestamp';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questionnaire_versions
        WHERE questionnaire_id = target_questionnaire_id
          AND status = 'draft'
    ) THEN
        RAISE EXCEPTION 'wheelset-fit has an open draft; publish or resolve it before adding the combined axle question';
    END IF;

    SELECT COUNT(*)
    INTO published_question_count
    FROM wheelset_fit_questions
    WHERE questionnaire_version_id = published_version_id;

    SELECT COUNT(*)
    INTO expected_question_count
    FROM wheelset_fit_questions
    WHERE questionnaire_version_id = published_version_id
      AND (
          (question_key = 'primary_riding_use' AND sort_order = 10)
          OR (question_key = 'wheel_size' AND sort_order = 20)
      );

    IF published_question_count <> 2 OR expected_question_count <> 2 THEN
        RAISE EXCEPTION 'published wheelset-fit must contain only primary_riding_use at step 1 and wheel_size at step 2';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM selection_configuration_keys
        WHERE (kind, code) IN (
            ('question_key', 'front_rear_axle_interfaces'),
            ('answer_key', 'front_rear_axle_interfaces')
        )
          AND NOT is_enabled
    ) THEN
        RAISE EXCEPTION 'front_rear_axle_interfaces is already registered but disabled';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM selection_configuration_keys
        WHERE kind IN ('question_key', 'answer_key')
          AND code = 'front_rear_axle_interfaces'
          AND display_label NOT IN ('front_rear_axle_interfaces', '前轮与后轮开档')
    ) THEN
        RAISE EXCEPTION 'front_rear_axle_interfaces is already registered with a different display label';
    END IF;

    INSERT INTO selection_configuration_keys (
        kind, code, display_label, description, is_enabled, sort_order, created_at, updated_at
    )
    VALUES
        ('question_key', 'front_rear_axle_interfaces', '前轮与后轮开档', '同一步选择前后轮轴接口标准', TRUE, 30, NOW(), NOW()),
        ('answer_key', 'front_rear_axle_interfaces', '前轮与后轮开档', '前后轮轴接口标准答案', TRUE, 30, NOW(), NOW())
    ON CONFLICT (kind, code) DO NOTHING;

    UPDATE selection_configuration_keys
    SET display_label = '前轮与后轮开档',
        description = CASE kind
            WHEN 'question_key' THEN '同一步选择前后轮轴接口标准'
            ELSE '前后轮轴接口标准答案'
        END,
        is_enabled = TRUE,
        updated_at = NOW()
    WHERE kind IN ('question_key', 'answer_key')
      AND code = 'front_rear_axle_interfaces'
      AND display_label = 'front_rear_axle_interfaces';

    SELECT COALESCE(MAX(version_number), 0) + 1
    INTO next_version_number
    FROM wheelset_fit_questionnaire_versions
    WHERE questionnaire_id = target_questionnaire_id;

    INSERT INTO wheelset_fit_questionnaire_versions (
        questionnaire_id, version_number, status, published_by
    )
    VALUES (
        target_questionnaire_id, next_version_number, 'archived', published_by_id
    )
    RETURNING id INTO new_version_id;

    WITH copied_questions AS (
        INSERT INTO wheelset_fit_questions (
            questionnaire_version_id,
            question_key,
            answer_key,
            sort_order,
            input_mode,
            is_required,
            allow_unknown,
            is_enabled,
            source_revision
        )
        SELECT
            new_version_id,
            question_key,
            answer_key,
            sort_order,
            input_mode,
            is_required,
            allow_unknown,
            is_enabled,
            source_revision
        FROM wheelset_fit_questions
        WHERE questionnaire_version_id = published_version_id
        RETURNING id, question_key
    )
    INSERT INTO wheelset_fit_question_translations (
        question_id, locale, prompt, help_title, help_body, source_revision, translated_revision
    )
    SELECT
        copied_questions.id,
        translation.locale,
        translation.prompt,
        translation.help_title,
        translation.help_body,
        translation.source_revision,
        translation.translated_revision
    FROM wheelset_fit_questions AS source_question
    JOIN copied_questions ON copied_questions.question_key = source_question.question_key
    JOIN wheelset_fit_question_translations AS translation ON translation.question_id = source_question.id
    WHERE source_question.questionnaire_version_id = published_version_id;

    WITH copied_options AS (
        INSERT INTO wheelset_fit_question_options (
            question_id,
            option_key,
            answer_value,
            sort_order,
            is_unknown,
            is_enabled,
            product_filter_effects,
            source_revision
        )
        SELECT
            copied_question.id,
            source_option.option_key,
            source_option.answer_value,
            source_option.sort_order,
            source_option.is_unknown,
            source_option.is_enabled,
            source_option.product_filter_effects,
            source_option.source_revision
        FROM wheelset_fit_questions AS source_question
        JOIN wheelset_fit_questions AS copied_question
          ON copied_question.questionnaire_version_id = new_version_id
         AND copied_question.question_key = source_question.question_key
        JOIN wheelset_fit_question_options AS source_option ON source_option.question_id = source_question.id
        WHERE source_question.questionnaire_version_id = published_version_id
        RETURNING id, question_id, option_key
    )
    INSERT INTO wheelset_fit_question_option_translations (
        option_id, locale, label, description, source_revision, translated_revision
    )
    SELECT
        copied_options.id,
        translation.locale,
        translation.label,
        translation.description,
        translation.source_revision,
        translation.translated_revision
    FROM copied_options
    JOIN wheelset_fit_questions AS copied_question ON copied_question.id = copied_options.question_id
    JOIN wheelset_fit_questions AS source_question
      ON source_question.questionnaire_version_id = published_version_id
     AND source_question.question_key = copied_question.question_key
    JOIN wheelset_fit_question_options AS source_option
      ON source_option.question_id = source_question.id
     AND source_option.option_key = copied_options.option_key
    JOIN wheelset_fit_question_option_translations AS translation ON translation.option_id = source_option.id;

    INSERT INTO wheelset_fit_questions (
        questionnaire_version_id,
        question_key,
        answer_key,
        sort_order,
        input_mode,
        is_required,
        allow_unknown,
        is_enabled,
        source_revision
    )
    VALUES (
        new_version_id,
        'front_rear_axle_interfaces',
        'front_rear_axle_interfaces',
        30,
        'front_rear_axle_interface_select',
        TRUE,
        FALSE,
        TRUE,
        1
    )
    RETURNING id INTO combined_axle_question_id;

    INSERT INTO wheelset_fit_question_translations (
        question_id, locale, prompt, help_title, help_body, source_revision, translated_revision
    )
    VALUES
        (
            combined_axle_question_id,
            'zh_cn',
            '请选择前轮和后轮的开档',
            '如何确认开档？',
            '分别选择前轮和后轮的花鼓开档。选项来自轴接口标准目录，系统会同时按前轴与后轴规格筛选轮组。',
            1,
            1
        ),
        (
            combined_axle_question_id,
            'en',
            'Choose the front and rear hub spacing',
            'How do I check the spacing?',
            'Choose the front and rear hub over-locknut dimensions. Options come from the shared axle interface catalog and filter both wheel positions.',
            1,
            1
        );

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'archived', updated_at = NOW()
    WHERE id = published_version_id
      AND status = 'published';

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'published', published_at = NOW(), published_by = published_by_id, updated_at = NOW()
    WHERE id = new_version_id
      AND status = 'archived';
END
$wheelset_front_rear_axle_question_migration$;

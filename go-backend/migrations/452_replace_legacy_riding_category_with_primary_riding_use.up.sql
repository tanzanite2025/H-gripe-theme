DO $wheelset_primary_riding_use_migration$
DECLARE
    target_questionnaire_id BIGINT;
    published_version_id BIGINT;
    published_at_value TIMESTAMPTZ;
    published_by_id BIGINT;
    new_version_id BIGINT;
    next_version_number INTEGER;
    primary_question_id BIGINT;
    copied_question_id BIGINT;
    copied_option_id BIGINT;
    next_question_sort_order INTEGER := 20;
    source_question RECORD;
    source_option RECORD;
    riding_use RECORD;
BEGIN
    SELECT id
    INTO target_questionnaire_id
    FROM wheelset_fit_questionnaires
    WHERE slug = 'wheelset-fit';

    IF target_questionnaire_id IS NULL THEN
        RAISE EXCEPTION 'wheelset-fit questionnaire is missing; cannot replace riding_category';
    END IF;

    SELECT id, published_by, published_at
    INTO published_version_id, published_by_id, published_at_value
    FROM wheelset_fit_questionnaire_versions
    WHERE wheelset_fit_questionnaire_versions.questionnaire_id = target_questionnaire_id
      AND status = 'published'
    ORDER BY version_number DESC, id DESC
    LIMIT 1;

    IF published_version_id IS NULL THEN
        RAISE EXCEPTION 'wheelset-fit has no published version; cannot replace riding_category';
    END IF;

    IF published_at_value IS NULL THEN
        RAISE EXCEPTION 'wheelset-fit published version has no publication timestamp; cannot create a reversible replacement';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questionnaire_versions AS version
        WHERE version.questionnaire_id = target_questionnaire_id
          AND version.status = 'draft'
    ) THEN
        RAISE EXCEPTION 'wheelset-fit has an open draft; resolve it before replacing riding_category';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questions AS question
        WHERE question.questionnaire_version_id = published_version_id
          AND question.question_key = 'primary_riding_use'
    ) THEN
        RAISE EXCEPTION 'published wheelset-fit already contains primary_riding_use; review migration state';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM wheelset_fit_questions AS question
        WHERE question.questionnaire_version_id = published_version_id
          AND question.question_key = 'riding_category'
    ) THEN
        RAISE EXCEPTION 'published wheelset-fit does not contain riding_category; review migration state';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM selection_configuration_keys AS configuration_key
        WHERE (configuration_key.kind, configuration_key.code) IN (
            ('question_key', 'riding_category'),
            ('answer_key', 'riding_category')
        )
          AND NOT configuration_key.is_enabled
    ) THEN
        RAISE EXCEPTION 'legacy riding_category key is already disabled; resolve its shared catalog state before replacement';
    END IF;

    INSERT INTO selection_configuration_keys (
        kind, code, display_label, description, is_enabled, sort_order, created_at, updated_at
    )
    VALUES
        ('question_key', 'primary_riding_use', 'primary_riding_use', '主要骑行用途偏好问题', TRUE, 10, NOW(), NOW()),
        ('answer_key', 'preferred_use', 'preferred_use', '主要骑行用途偏好答案', TRUE, 10, NOW(), NOW())
    ON CONFLICT (kind, code) DO NOTHING;

    IF EXISTS (
        SELECT 1
        FROM selection_configuration_keys AS configuration_key
        WHERE (configuration_key.kind, configuration_key.code) IN (
            ('question_key', 'primary_riding_use'),
            ('answer_key', 'preferred_use')
        )
          AND NOT configuration_key.is_enabled
    ) THEN
        RAISE EXCEPTION 'primary_riding_use or preferred_use is already registered but disabled; resolve the shared key before publishing';
    END IF;

    SELECT COALESCE(MAX(version_number), 0) + 1
    INTO next_version_number
    FROM wheelset_fit_questionnaire_versions
    WHERE wheelset_fit_questionnaire_versions.questionnaire_id = target_questionnaire_id;

    INSERT INTO wheelset_fit_questionnaire_versions (
        questionnaire_id, version_number, status, published_by
    )
    VALUES (
        target_questionnaire_id, next_version_number, 'archived', published_by_id
    )
    RETURNING id INTO new_version_id;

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
        'primary_riding_use',
        'preferred_use',
        10,
        'single_choice',
        TRUE,
        TRUE,
        TRUE,
        1
    )
    RETURNING id INTO primary_question_id;

    INSERT INTO wheelset_fit_question_translations (
        question_id, locale, prompt, help_title, help_body, source_revision, translated_revision
    )
    VALUES
        (
            primary_question_id,
            'zh_cn',
            '你主要用这组轮组进行哪类骑行？',
            '用途偏好如何使用？',
            '此选择只用于在通过硬适配条件的轮组中排序，不代表轮径、轴、刹车、强度或承载能力的结论。',
            1,
            1
        ),
        (
            primary_question_id,
            'en',
            'What will you mainly use these wheels for?',
            'How is this preference used?',
            'This preference only ranks wheelsets that pass hard fit checks. It does not confirm wheel size, axle, brake, strength, or load compatibility.',
            1,
            1
        );

    FOR riding_use IN
        SELECT *
        FROM (VALUES
            ('road', 'road', '公路骑行', '主要在铺装公路上骑行，重视巡航效率与速度。', 'Road cycling', 'Mostly paved roads, prioritizing steady speed and efficiency.', FALSE, 10),
            ('gravel', 'gravel', 'Gravel 碎石骑行', '铺装路面与碎石路面混合骑行。', 'Gravel cycling', 'A mix of paved roads and gravel routes.', FALSE, 20),
            ('cyclocross', 'cyclocross', '公路越野 CX', '短距离、高强度的草地、泥地或越野赛道。', 'Cyclocross', 'Short, high-intensity races on grass, mud, or off-road courses.', FALSE, 30),
            ('cross_country', 'cross-country', '山地越野 XC', '以爬升效率和快速越野路段为主。', 'Cross-country MTB', 'Cross-country routes focused on climbing efficiency and fast off-road riding.', FALSE, 40),
            ('trail', 'trail', '山地林道 Trail', '有技术起伏的山地林道，兼顾爬升与下坡。', 'Trail MTB', 'Technical mountain trails with a mix of climbing and descending.', FALSE, 50),
            ('enduro', 'enduro', '山地耐力 Enduro', '长距离爬升后接技术性下坡的山地路线。', 'Enduro MTB', 'Mountain routes pairing long climbs with technical descents.', FALSE, 60),
            ('downhill', 'downhill', '山地下坡 DH', '以陡峭高速下坡、落差和跳跃为主。', 'Downhill MTB', 'Steep, fast descents with drops and jumps.', FALSE, 70),
            ('triathlon_time_trial', 'triathlon-time-trial', '铁人三项 / 计时赛', '铁人三项或计时赛，通常长时间保持稳定计时骑姿。', 'Triathlon / time trial', 'Triathlon or time-trial riding with a sustained aerodynamic position.', FALSE, 80),
            ('touring_bikepacking', 'touring-bikepacking', '旅行 / Bikepacking', '长距离旅行或 Bikepacking，可能携带行李。', 'Touring / bikepacking', 'Long-distance touring or bikepacking, sometimes carrying luggage.', FALSE, 90),
            ('urban_commuting', 'urban-commuting', '城市通勤', '城市日常通勤，包含停走和常见城市路面。', 'Urban commuting', 'Everyday city travel with frequent stops and mixed urban surfaces.', FALSE, 100),
            ('unknown', 'unknown', '我不确定', '不设置骑行用途偏好，可继续回答适配问题。', 'Not sure', 'No riding-use preference will be set; continue with the fit questions.', TRUE, 110)
        ) AS riding_uses(option_key, answer_value, zh_label, zh_description, en_label, en_description, is_unknown, sort_order)
        ORDER BY sort_order
    LOOP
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
        VALUES (
            primary_question_id,
            riding_use.option_key,
            riding_use.answer_value,
            riding_use.sort_order,
            riding_use.is_unknown,
            TRUE,
            '{}'::jsonb,
            1
        )
        RETURNING id INTO copied_option_id;

        INSERT INTO wheelset_fit_question_option_translations (
            option_id, locale, label, description, source_revision, translated_revision
        )
        VALUES
            (copied_option_id, 'zh_cn', riding_use.zh_label, riding_use.zh_description, 1, 1),
            (copied_option_id, 'en', riding_use.en_label, riding_use.en_description, 1, 1);
    END LOOP;

    FOR source_question IN
        SELECT question.*
        FROM wheelset_fit_questions AS question
        WHERE question.questionnaire_version_id = published_version_id
          AND question.question_key <> 'riding_category'
        ORDER BY question.sort_order ASC, question.id ASC
    LOOP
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
            source_question.question_key,
            source_question.answer_key,
            next_question_sort_order,
            source_question.input_mode,
            source_question.is_required,
            source_question.allow_unknown,
            source_question.is_enabled,
            source_question.source_revision
        )
        RETURNING id INTO copied_question_id;

        INSERT INTO wheelset_fit_question_translations (
            question_id, locale, prompt, help_title, help_body, source_revision, translated_revision
        )
        SELECT
            copied_question_id,
            translation.locale,
            translation.prompt,
            translation.help_title,
            translation.help_body,
            translation.source_revision,
            translation.translated_revision
        FROM wheelset_fit_question_translations AS translation
        WHERE translation.question_id = source_question.id;

        FOR source_option IN
            SELECT option.*
            FROM wheelset_fit_question_options AS option
            WHERE option.question_id = source_question.id
            ORDER BY option.sort_order ASC, option.id ASC
        LOOP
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
            VALUES (
                copied_question_id,
                source_option.option_key,
                source_option.answer_value,
                source_option.sort_order,
                source_option.is_unknown,
                source_option.is_enabled,
                source_option.product_filter_effects,
                source_option.source_revision
            )
            RETURNING id INTO copied_option_id;

            INSERT INTO wheelset_fit_question_option_translations (
                option_id, locale, label, description, source_revision, translated_revision
            )
            SELECT
                copied_option_id,
                translation.locale,
                translation.label,
                translation.description,
                translation.source_revision,
                translation.translated_revision
            FROM wheelset_fit_question_option_translations AS translation
            WHERE translation.option_id = source_option.id;
        END LOOP;

        next_question_sort_order := next_question_sort_order + 10;
    END LOOP;

    UPDATE wheelset_fit_question_options AS option
    SET source_revision = option.source_revision + 1,
        updated_at = NOW()
    FROM wheelset_fit_questions AS question
    WHERE question.id = option.question_id
      AND question.questionnaire_version_id = new_version_id
      AND question.question_key = 'wheel_size'
      AND option.answer_value IN ('20', '26', '27.5', '29', '700c')
      AND EXISTS (
          SELECT 1
          FROM wheelset_fit_question_option_translations AS translation
          WHERE translation.option_id = option.id
            AND translation.locale IN ('zh_cn', 'en')
            AND BTRIM(translation.description) = ''
      );

    UPDATE wheelset_fit_question_option_translations AS translation
    SET description = CASE
        WHEN BTRIM(translation.description) <> '' THEN translation.description
        ELSE CASE option.answer_value
        WHEN '20' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '表示轮组标称轮径为 20 英寸；请按车架、前叉或现用轮胎上的规格标注选择。'
            ELSE 'The wheelset is nominally 20 inches; choose the size marked on your frame, fork, or current tire.'
        END
        WHEN '26' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '表示轮组标称轮径为 26 英寸；请按车架、前叉或现用轮胎上的规格标注选择。'
            ELSE 'The wheelset is nominally 26 inches; choose the size marked on your frame, fork, or current tire.'
        END
        WHEN '27.5' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '表示轮组标称轮径为 27.5 英寸；请按车架、前叉或现用轮胎上的规格标注选择。'
            ELSE 'The wheelset is nominally 27.5 inches; choose the size marked on your frame, fork, or current tire.'
        END
        WHEN '29' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '表示轮组标称轮径为 29 英寸；请按车架、前叉或现用轮胎上的规格标注选择。'
            ELSE 'The wheelset is nominally 29 inches; choose the size marked on your frame, fork, or current tire.'
        END
        WHEN '700c' THEN CASE translation.locale
            WHEN 'zh_cn' THEN '表示 700C 标称轮径；请按车架、前叉或现用轮胎上的规格标注选择。'
            ELSE 'The wheelset uses the 700C nominal size; choose the size marked on your frame, fork, or current tire.'
        END
        ELSE translation.description
        END
    END,
        source_revision = option.source_revision,
        translated_revision = CASE
            WHEN BTRIM(translation.description) = '' AND translation.locale IN ('zh_cn', 'en')
                THEN option.source_revision
            ELSE translation.translated_revision
        END,
        updated_at = NOW()
    FROM wheelset_fit_question_options AS option
    JOIN wheelset_fit_questions AS question ON question.id = option.question_id
    WHERE translation.option_id = option.id
      AND question.questionnaire_version_id = new_version_id
      AND question.question_key = 'wheel_size'
      AND option.answer_value IN ('20', '26', '27.5', '29', '700c')
      AND translation.locale IN ('zh_cn', 'en')
      AND BTRIM(translation.description) = '';

    IF EXISTS (
        SELECT 1
        FROM wheelset_fit_questions AS question
        JOIN wheelset_fit_question_options AS option ON option.question_id = question.id
        LEFT JOIN wheelset_fit_question_option_translations AS translation
          ON translation.option_id = option.id AND translation.locale = 'zh_cn'
        WHERE question.questionnaire_version_id = new_version_id
          AND question.is_enabled
          AND option.is_enabled
          AND BTRIM(COALESCE(translation.description, '')) = ''
    ) THEN
        RAISE EXCEPTION 'replacement wheelset questionnaire has an enabled option without a zh_cn description';
    END IF;

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'archived', updated_at = NOW()
    WHERE id = published_version_id
      AND status = 'published';

    UPDATE wheelset_fit_questionnaire_versions
    SET status = 'published', published_at = NOW(), published_by = published_by_id, updated_at = NOW()
    WHERE id = new_version_id
      AND status = 'archived';

    UPDATE selection_configuration_keys AS configuration_key
    SET is_enabled = FALSE, updated_at = NOW()
    WHERE (configuration_key.kind, configuration_key.code) IN (
        ('question_key', 'riding_category'),
        ('answer_key', 'riding_category')
    )
      AND NOT EXISTS (
          SELECT 1
          FROM wheelset_fit_questions AS question
          JOIN wheelset_fit_questionnaire_versions AS version
            ON version.id = question.questionnaire_version_id
          WHERE version.status IN ('draft', 'published')
            AND (
                (configuration_key.kind = 'question_key' AND question.question_key = configuration_key.code)
                OR (configuration_key.kind = 'answer_key' AND question.answer_key = configuration_key.code)
            )
      );
END
$wheelset_primary_riding_use_migration$;

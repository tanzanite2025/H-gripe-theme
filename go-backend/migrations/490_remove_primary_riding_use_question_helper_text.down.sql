UPDATE wheelset_fit_question_translations AS translation
SET help_title = CASE translation.locale
        WHEN 'zh_cn' THEN '用途偏好如何使用？'
        WHEN 'en' THEN 'How is this preference used?'
    END,
    help_body = CASE translation.locale
        WHEN 'zh_cn' THEN '此选择只用于在通过硬适配条件的轮组中排序，不代表轮径、轴、刹车、强度或承载能力的结论。'
        WHEN 'en' THEN 'This preference only ranks wheelsets that pass hard fit checks. It does not confirm wheel size, axle, brake, strength, or load compatibility.'
    END,
    updated_at = NOW()
FROM wheelset_fit_questions AS question
JOIN wheelset_fit_questionnaire_versions AS version
    ON version.id = question.questionnaire_version_id
JOIN wheelset_fit_questionnaires AS questionnaire
    ON questionnaire.id = version.questionnaire_id
WHERE translation.question_id = question.id
  AND questionnaire.slug = 'wheelset-fit'
  AND version.status = 'published'
  AND question.question_key = 'primary_riding_use'
  AND translation.locale IN ('zh_cn', 'en')
  AND translation.help_title = ''
  AND translation.help_body = '';

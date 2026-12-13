UPDATE wheelset_fit_question_translations AS translation
SET help_title = '',
    help_body = '',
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
  AND (
      (translation.locale = 'zh_cn'
       AND translation.help_body = '此选择只用于在通过硬适配条件的轮组中排序，不代表轮径、轴、刹车、强度或承载能力的结论。')
      OR
      (translation.locale = 'en'
       AND translation.help_body = 'This preference only ranks wheelsets that pass hard fit checks. It does not confirm wheel size, axle, brake, strength, or load compatibility.')
  );

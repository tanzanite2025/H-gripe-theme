-- Match the original question and answer without repeating the bilingual content.
-- Leave FAQ route registrations, edited answers and administrator-created rows in place.
WITH seed_faq_fingerprints(locale, sort_order, question_and_answer_md5) AS (
    VALUES
        ('en', 10, '98331b0ee4ea351dc4bd52175cdfb8a1'),
        ('zh_cn', 10, 'd040c03e532ed9d1245690f8b5d10832'),
        ('en', 20, '0baa45b24d561b88ca75f33b4c4b76b2'),
        ('zh_cn', 20, '6b57b53230c0110c5f556ed111106693'),
        ('en', 30, 'a2f295d48e2ac7d4da7ee8c6ea62878d'),
        ('zh_cn', 30, 'e1166bd584235528511d04595c30a88e'),
        ('en', 40, '5c8f2947a5a55e533bfe909cde1d52b0'),
        ('zh_cn', 40, '1008b7280d7e3ff9dfcb18fa5a84fa2f'),
        ('en', 50, '2f95b40d1ba334c16718cc59da42190b'),
        ('zh_cn', 50, '888447560d433edb24a3fb340596341e'),
        ('en', 60, '5b5da19a08743b5708a96ded4faa63cc'),
        ('zh_cn', 60, '9711e191bf569bae1c408db8fb13cee3'),
        ('en', 70, 'e10aad30f16966d56a49c88cb1c9e4fa'),
        ('zh_cn', 70, '36d45b0c420a1f1114707fe5e0ca64ca'),
        ('en', 80, '4ed66ba1b1fc17876c1970e9aa8aed5a'),
        ('zh_cn', 80, '3ec6d71dc1361160733e6d292cf2ba61')
)
DELETE FROM faqs AS existing
USING seed_faq_fingerprints AS seed, faq_pages AS page
WHERE page.route_path = '/technology/wheel-building-quality-checks'
  AND page.locale = seed.locale
  AND page.deleted_at IS NULL
  AND existing.page_id = page.page_id
  AND existing.locale = seed.locale
  AND existing."order" = seed.sort_order
  AND MD5(existing.question || CHR(10) || existing.answer) = seed.question_and_answer_md5
  AND existing.status = 'published'
  AND existing.answer_image_url = ''
  AND existing.answer_image_alt = ''
  AND existing.answer_image_width = 0
  AND existing.answer_image_height = 0
  AND existing.updated_at = existing.created_at
  AND existing.deleted_at IS NULL;

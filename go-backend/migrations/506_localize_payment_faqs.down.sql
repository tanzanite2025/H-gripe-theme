DELETE FROM faqs
WHERE id IN (SELECT id FROM faq_payment_506_added_rows);

UPDATE faqs current_faq
SET question = original.question,
    answer = original.answer,
    "order" = original."order",
    updated_at = original.updated_at
FROM faq_payment_506_original_chinese_rows original
JOIN faq_payment_506_translations translated
  ON translated.locale = 'zh_cn'
 AND translated.sort_order = original."order"
WHERE current_faq.id = original.id
  AND current_faq.question = translated.question
  AND current_faq.answer = translated.answer;

UPDATE faq_pages page
SET title = CASE
        WHEN page.title = localized.translated_title THEN localized.original_title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN page.subtitle = localized.translated_subtitle THEN localized.original_subtitle
        ELSE page.subtitle
    END
FROM faq_payment_506_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;

DROP TABLE faq_payment_506_page_metadata;
DROP TABLE faq_payment_506_original_chinese_rows;
DROP TABLE faq_payment_506_translations;
DROP TABLE faq_payment_506_added_rows;

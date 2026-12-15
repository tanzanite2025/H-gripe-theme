DELETE FROM faqs
WHERE id IN (SELECT id FROM faq_product_feedback_510_added_rows);

UPDATE faqs current_faq
SET question = original.question,
    answer = original.answer,
    "order" = original."order",
    updated_at = original.updated_at
FROM faq_product_feedback_510_original_localized_rows original
WHERE current_faq.id = original.id
  AND current_faq.question = original.translated_question
  AND current_faq.answer = original.translated_answer;

UPDATE faq_pages page
SET title = CASE
        WHEN page.title = original.translated_title THEN original.original_title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN page.subtitle = original.translated_subtitle THEN original.original_subtitle
        ELSE page.subtitle
    END
FROM faq_product_feedback_510_original_page_metadata original
WHERE page.id = original.id;

DELETE FROM faq_pages page
WHERE page.id IN (SELECT id FROM faq_product_feedback_510_added_pages)
  AND NOT EXISTS (
      SELECT 1
      FROM faqs faq
      WHERE faq.page_id = page.page_id
        AND faq.locale = page.locale
  )
  AND EXISTS (
      SELECT 1
      FROM faq_product_feedback_510_page_translations localized
      JOIN faq_pages english_page
        ON english_page.page_id = page.page_id
       AND english_page.locale = 'en'
       AND english_page.deleted_at IS NULL
      WHERE localized.locale = page.locale
        AND page.page_id = 'support-product-feedback'
        AND page.title = localized.title
        AND page.subtitle = localized.subtitle
        AND page.route_path = english_page.route_path
        AND page.domain = english_page.domain
        AND page.sort_order = english_page.sort_order
        AND page.status = english_page.status
  );

DROP TABLE faq_product_feedback_510_original_page_metadata;
DROP TABLE faq_product_feedback_510_original_localized_rows;
DROP TABLE faq_product_feedback_510_page_translations;
DROP TABLE faq_product_feedback_510_translations;
DROP TABLE faq_product_feedback_510_added_pages;
DROP TABLE faq_product_feedback_510_added_rows;

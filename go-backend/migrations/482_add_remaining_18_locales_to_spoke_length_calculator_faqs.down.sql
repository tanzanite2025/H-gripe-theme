DELETE FROM faqs
WHERE id IN (SELECT id FROM faq_spoke_length_calculator_482_added_rows);

UPDATE faqs AS existing
SET question = original.question,
    answer = original.answer,
    answer_image_url = original.answer_image_url,
    answer_image_alt = original.answer_image_alt,
    answer_image_width = original.answer_image_width,
    answer_image_height = original.answer_image_height,
    page_id = original.page_id,
    locale = original.locale,
    parent_id = original.parent_id,
    "order" = original."order",
    status = original.status,
    view_count = original.view_count,
    created_at = original.created_at,
    updated_at = original.updated_at,
    deleted_at = original.deleted_at
FROM faq_spoke_length_calculator_482_original_rows AS original
WHERE existing.id = original.id;

DROP TABLE faq_spoke_length_calculator_482_added_rows;
DROP TABLE faq_spoke_length_calculator_482_original_rows;

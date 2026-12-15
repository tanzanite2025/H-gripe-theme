DELETE FROM faqs
WHERE id IN (SELECT id FROM faq_complete_wheelset_spoke_specs_503_added_rows);

UPDATE faq_pages page
SET title = CASE
        WHEN page.title = localized.translated_title THEN localized.original_title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN page.subtitle = localized.translated_subtitle THEN localized.original_subtitle
        ELSE page.subtitle
    END
FROM faq_complete_wheelset_spoke_specs_503_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;

DROP TABLE faq_complete_wheelset_spoke_specs_503_page_metadata;
DROP TABLE faq_complete_wheelset_spoke_specs_503_translations;
DROP TABLE faq_complete_wheelset_spoke_specs_503_added_rows;

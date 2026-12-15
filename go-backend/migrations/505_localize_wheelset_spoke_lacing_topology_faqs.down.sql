DELETE FROM faqs
WHERE id IN (SELECT id FROM faq_wheelset_lacing_topology_505_added_faqs);

DELETE FROM faq_pages
WHERE id IN (SELECT id FROM faq_wheelset_lacing_topology_505_added_pages)
  AND NOT EXISTS (
      SELECT 1
      FROM faqs existing
      WHERE existing.page_id = faq_pages.page_id
        AND existing.locale = faq_pages.locale
  );

UPDATE faq_pages page
SET title = CASE
        WHEN page.title = localized.translated_title THEN localized.original_title
        ELSE page.title
    END,
    subtitle = CASE
        WHEN page.subtitle = localized.translated_subtitle THEN localized.original_subtitle
        ELSE page.subtitle
    END
FROM faq_wheelset_lacing_topology_505_page_metadata localized
WHERE page.page_id = localized.page_id
  AND page.locale = localized.locale;

DROP TABLE faq_wheelset_lacing_topology_505_page_metadata;
DROP TABLE faq_wheelset_lacing_topology_505_translations;
DROP TABLE faq_wheelset_lacing_topology_505_added_faqs;
DROP TABLE faq_wheelset_lacing_topology_505_added_pages;

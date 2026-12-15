-- Remove untouched seed rows and restore unedited manifest headings.
DELETE FROM faqs seed
USING tire_selection_guide_faq_migration_511_changes recorded
WHERE recorded.row_type = 'answer'
  AND seed.id = recorded.row_id
  AND seed.updated_at = seed.created_at
  AND seed.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM faqs child WHERE child.parent_id = seed.id);

DELETE FROM faq_pages seed
USING tire_selection_guide_faq_migration_511_changes recorded
WHERE recorded.row_type = 'page'
  AND seed.id = recorded.row_id
  AND seed.updated_at = seed.created_at
  AND seed.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM faqs existing
      WHERE existing.page_id = seed.page_id AND existing.locale = seed.locale
  );

UPDATE faq_pages page
SET title = 'How to choose a tire FAQs',
    subtitle = recorded.original_subtitle,
    updated_at = NOW()
FROM tire_selection_guide_faq_migration_511_changes recorded
WHERE recorded.row_type = 'page_heading'
  AND page.id = recorded.row_id
  AND page.title = recorded.localized_title
  AND page.subtitle = ''
  AND page.deleted_at IS NULL;

DROP TABLE tire_selection_guide_faq_migration_511_changes;

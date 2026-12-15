-- Keep administrator-edited FAQs and entries referenced by other questions.
DELETE FROM faqs seed
USING tire_selection_guide_faq_migration_512_inserts recorded
WHERE seed.id = recorded.faq_id
  AND seed.updated_at = seed.created_at
  AND seed.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM faqs child WHERE child.parent_id = seed.id);

DROP TABLE tire_selection_guide_faq_migration_512_inserts;

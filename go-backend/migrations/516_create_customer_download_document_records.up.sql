CREATE TABLE IF NOT EXISTS customer_download_documents (
    id BIGSERIAL PRIMARY KEY,
    media_asset_id BIGINT NOT NULL UNIQUE REFERENCES media_assets(id) ON DELETE RESTRICT,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category VARCHAR(64) NOT NULL DEFAULT 'general',
    locale VARCHAR(16) NOT NULL DEFAULT 'en',
    version VARCHAR(64) NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT customer_download_documents_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT customer_download_documents_category_not_blank CHECK (btrim(category) <> ''),
    CONSTRAINT customer_download_documents_locale_not_blank CHECK (btrim(locale) <> ''),
    CONSTRAINT customer_download_documents_status_valid CHECK (status IN ('active', 'archived'))
);

CREATE INDEX IF NOT EXISTS idx_customer_download_documents_listing
    ON customer_download_documents (sort_order ASC, updated_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_customer_download_documents_locale_category
    ON customer_download_documents (locale, category, sort_order ASC, id DESC);

-- Preserve records created by the first media-only implementation. New
-- records use the independent metadata fields above.
INSERT INTO customer_download_documents (media_asset_id, title, description, category, locale, version, sort_order, status)
SELECT
    media_assets.id,
    COALESCE(NULLIF(btrim(media_assets.alt), ''), NULLIF(btrim(media_assets.original_filename), ''), media_assets.filename),
    COALESCE(media_assets.caption, ''),
    'general',
    'en',
    '',
    0,
    CASE WHEN media_assets.status = 'active' THEN 'active' ELSE 'archived' END
FROM media_assets
WHERE media_assets.media_type = 'document'
  AND media_assets.upload_purpose = 'customer_download_document'
  AND NOT EXISTS (
      SELECT 1 FROM customer_download_documents existing WHERE existing.media_asset_id = media_assets.id
  );

UPDATE settings
SET value = '/media/company/ourstory/factory/factory-premoldlayupworkshop6.webp',
    updated_at = NOW()
WHERE key = 'factory_image_url'
  AND locale = 'global'
  AND "group" = 'website_profile'
  AND value IN (
      '/company/ourstory/factory/tanzanite-factory-premoldlayupworkshop6.webp',
      '/company/ourstory/factory/factory-premoldlayupworkshop6.webp'
  );

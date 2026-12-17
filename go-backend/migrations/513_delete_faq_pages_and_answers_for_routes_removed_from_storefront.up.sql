-- The storefront route manifest is the source of truth for FAQ page
-- ownership. Route rows already marked stale or missing are no longer
-- reachable from the storefront and must not remain in the FAQ catalog.

UPDATE faqs
SET parent_id = NULL
WHERE parent_id IN (
    SELECT child.id
    FROM faqs child
    JOIN faq_pages page ON page.page_id = child.page_id AND page.locale = child.locale
    WHERE page.route_status IN ('stale', 'missing')
);

DELETE FROM faqs
WHERE (page_id, locale) IN (
    SELECT page_id, locale
    FROM faq_pages
    WHERE route_status IN ('stale', 'missing')
);

DELETE FROM faq_pages
WHERE route_status IN ('stale', 'missing');

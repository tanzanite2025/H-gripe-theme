export const SITE_HEADER_OPEN_PRODUCT_SEARCH_EVENT = 'site-header:open-product-search'

export const dispatchSiteHeaderOpenProductSearchEvent = () => {
  window.dispatchEvent(new Event(SITE_HEADER_OPEN_PRODUCT_SEARCH_EVENT))
}

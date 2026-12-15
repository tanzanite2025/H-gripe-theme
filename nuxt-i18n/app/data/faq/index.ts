/**
 * Public FAQ storefront data API.
 *
 * The Go backend owns editable FAQ pages served through the public storefront
 * API. Page-owned localized FAQ data is imported directly by its owning
 * feature and stays out of this API barrel.
 */

export {
  fetchAllFaqData,
  fetchFaqData,
  fetchFaqDataByRoutePath
} from './backend'
export {
  getPageFaqId,
  resolvePageFaqData,
  resolvePageFaqDataList,
  type ResolvedPageFaqData
} from './helpers'
export {
  filterGlobalAllFaqItems,
  flattenGlobalAllFaqItems,
  groupGlobalAllFaqItemsByPage,
  type GlobalAllFaqFlatItem,
  type GlobalAllFaqsDisplayGroup,
} from './global'
export { normalizeFaqRoutePath, resolveFaqRouteLookupPath, shouldAutoInsertFaqForRoute } from './routing'
export * from './types'

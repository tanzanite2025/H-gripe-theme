import type { Component } from 'vue'

type HeaderPrimaryNavigationShopComponents = {
  homeRideCategoryStrip: Component
  homeMainProductCategories: Component
  productRecommendations: Component
}

let headerPrimaryNavigationShopComponentsRequest: Promise<HeaderPrimaryNavigationShopComponents> | null = null

// Download component definitions without mounting them, requesting their data,
// or prefetching any destination page. Failed downloads remain retryable.
export function preloadHeaderPrimaryNavigationShopComponents(): Promise<HeaderPrimaryNavigationShopComponents> {
  headerPrimaryNavigationShopComponentsRequest ??= Promise.all([
    import('../components/home/HomeRideCategoryStrip.vue'),
    import('../components/home/HomeMainProductCategories.vue'),
    import('../components/shop/ProductRecommendations.vue'),
  ]).then(([rideCategoryStripModule, mainProductCategoriesModule, productRecommendationsModule]) => ({
    homeRideCategoryStrip: rideCategoryStripModule.default,
    homeMainProductCategories: mainProductCategoriesModule.default,
    productRecommendations: productRecommendationsModule.default,
  })).catch(error => {
    headerPrimaryNavigationShopComponentsRequest = null
    throw error
  })

  return headerPrimaryNavigationShopComponentsRequest
}

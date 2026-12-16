import { navigateTo, useLocalePath, useRoute, useState } from '#imports'
import type { Ref } from 'vue'
import type { ShopSearchPayload } from '~/composables/useShopSearchSheet'
import { useStorefrontContext } from '~/composables/useStorefrontContext'
import { majorToMinor, normalizeMoneyCurrency } from '~/utils/money'

export const shopResultsCategoryFilterQueryKey = 'filter_product_category'

export interface ShopSearchNavigationOptions {
  productCategorySlug?: string | null
  pendingState?: Ref<ShopSearchPayload | null>
  useRouteQueryForResults?: boolean
}

export const useShopSearchNavigation = () => {
  const pendingSearch = useState<ShopSearchPayload | null>('shopSearchSheetPending', () => null)
  const localePath = useLocalePath()
  const route = useRoute()
  const { displayCurrency } = useStorefrontContext()

  const submit = async (
    payload: ShopSearchPayload,
    options: ShopSearchNavigationOptions = {},
  ) => {
    const shopPath = localePath('/shop')
    const chipCategorySlug = String(payload?.chipCategorySlug || '').trim()
    const productCategorySlug = String(options.productCategorySlug || payload?.productCategorySlug || '').trim()
    const query: Record<string, string> = {}

    if (chipCategorySlug) {
      query.product_specification_template = chipCategorySlug
    }
    if (options.useRouteQueryForResults) {
      const selectedCategorySlugs = payload.productCategorySlugs || []
      if (selectedCategorySlugs.length) {
        query[shopResultsCategoryFilterQueryKey] = selectedCategorySlugs.join(',')
      }
    } else if (productCategorySlug) {
      query.product_category = productCategorySlug
    }

    const keyword = String(payload?.query || '').trim()
    if (keyword) {
      query.keyword = keyword
    }

    const ridingUses = Array.isArray(payload?.filters?.ridingUse)
      ? payload.filters.ridingUse.map(value => String(value || '').trim()).filter(Boolean)
      : [String(payload?.filters?.ridingUse || '').trim()].filter(Boolean)
    if (ridingUses.length) {
      query.riding_use = ridingUses.join(',')
    }

    const attributes = payload?.filters?.attributes
    if (attributes && typeof attributes === 'object' && Object.keys(attributes).length) {
      query.attributes = JSON.stringify(attributes)
    }

    const priceRange = payload?.filters?.priceRange
    if (Array.isArray(priceRange) && priceRange.length === 2) {
      const minimum = Number(priceRange[0])
      const maximum = Number(priceRange[1])
      if (Number.isFinite(minimum) && Number.isFinite(maximum)) {
        const currency = normalizeMoneyCurrency(payload.filters.currency || displayCurrency.value)
        query.price_min_minor = String(majorToMinor(Math.max(0, Math.min(minimum, maximum)), currency))
        query.price_max_minor = String(majorToMinor(Math.max(minimum, maximum), currency))
        query.price_currency = currency
      }
    }

    const hasSameRouteQuery = [
      'product_category',
      shopResultsCategoryFilterQueryKey,
      'product_specification_template',
      'keyword',
      'riding_use',
      'attributes',
      'price_min_minor',
      'price_max_minor',
      'price_currency',
    ].every((key) => {
      const routeValue = Array.isArray(route.query[key]) ? route.query[key][0] : route.query[key]
      return String(routeValue || '') === String(query[key] || '')
    })

    const shouldNavigate = (
      route.path !== shopPath
      || !hasSameRouteQuery
      || (options.useRouteQueryForResults && Object.keys(route.query).length !== Object.keys(query).length)
    )

    if (!options.useRouteQueryForResults || !shouldNavigate) {
      const pendingState = options.pendingState || pendingSearch
      pendingState.value = payload
    }

    if (typeof window !== 'undefined') {
      window.dispatchEvent(new CustomEvent('ui:shop-search-submit', { detail: payload }))
    }

    if (shouldNavigate) {
      await navigateTo(Object.keys(query).length ? { path: shopPath, query } : shopPath)
    }
  }

  return {
    pendingSearch,
    submit,
  }
}

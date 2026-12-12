import { computed, useAsyncData, useI18n, useRuntimeConfig } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import type {
  HomeMainProductCategoriesApiEnvelope,
  HomeMainProductCategoryApiItem,
  HomeMainProductCategoryItem,
} from '~/types/homeMainProductCategories'
import {
  createStorefrontMediaContext,
  normalizeStorefrontMediaUrl,
} from '~/utils/storefrontMedia'
import { useProductCategories } from '~/composables/useProductCategories'

const numericValue = (value: unknown, fallback: number): number => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

const normalizeCategoryItem = (
  raw: HomeMainProductCategoryApiItem,
  index: number,
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
): HomeMainProductCategoryItem | null => {
  const src = normalizeStorefrontMediaUrl(raw.image_url || raw.thumbnail_url, mediaContext)
  const targetUrl = String(raw.target_url || '').trim()
  if (!src || !targetUrl) return null

  return {
    id: String(raw.id || `api-home-main-product-category-${index + 1}`),
    src,
    altText: String(raw.alt_text || raw.title || 'Featured store pick'),
    title: String(raw.title || 'Featured store pick'),
    caption: String(raw.caption || ''),
    desktopOrder: Math.max(1, numericValue(raw.desktop_order, index + 1)),
    targetUrl,
  }
}

const categoryRouteWithinShopSection = (routePath: string): string => {
  const shopRouteIndex = routePath.indexOf('/shop/')
  if (shopRouteIndex < 0) return ''
  return routePath.slice(shopRouteIndex).replace(/\/+$/, '')
}

export async function useHomeMainProductCategories(options: { lazy?: boolean; server?: boolean } = {}) {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const runtimeConfig = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(runtimeConfig)
  const {
    categories: visibleProductCategories,
    loading: productCategoriesLoading,
    loaded: productCategoriesLoaded,
    loadCategories,
  } = useProductCategories()
  const requestKey = computed(() => `home-main-product-categories-${locale.value}`)

  const requestData = useAsyncData<HomeMainProductCategoriesApiEnvelope | null>(
    requestKey,
    () => request<HomeMainProductCategoriesApiEnvelope>(
      '/visual-showcases/home-main-product-categories',
      {
        query: { locale: locale.value },
        headers: { accept: 'application/json' },
      },
      'Failed to load home main product categories',
    ),
    { default: () => null, lazy: options.lazy, server: options.server },
  )
  if (!options.lazy) {
    await Promise.all([requestData, loadCategories()])
  } else {
    void loadCategories()
  }
  const { data, pending, status, error, refresh } = requestData

  const isHomeCategoryTargetVisible = (targetUrl: string): boolean => {
    try {
      const targetPath = new URL(targetUrl, 'https://storefront.local').pathname.replace(/\/+$/, '')
      const targetCategoryPath = categoryRouteWithinShopSection(targetPath)
      if (!targetCategoryPath) return true
      if (!productCategoriesLoaded.value) return false

      return visibleProductCategories.value.some(category => (
        categoryRouteWithinShopSection(category.routePath) === targetCategoryPath
      ))
    } catch {
      return true
    }
  }

  const configuredItems = computed(() => (
    Array.isArray(data.value?.data?.items)
      ? data.value.data.items
        .filter((item) => isHomeCategoryTargetVisible(String(item.target_url || '').trim()))
        .map((item, index) => normalizeCategoryItem(item, index, mediaContext))
        .filter((item): item is HomeMainProductCategoryItem => Boolean(item))
        .sort((left, right) => left.desktopOrder - right.desktopOrder)
      : []
  ))

  const configuredCount = computed(() => numericValue(data.value?.data?.configured_count, 0))

  return {
    homeMainProductCategoryItems: configuredItems,
    homeMainProductCategoriesIsConfigured: computed(() => configuredCount.value > 0),
    homeMainProductCategoriesIsLocaleFallback: computed(() => Boolean(data.value?.data?.fallback)),
    homeMainProductCategoriesPending: computed(() => (
      pending.value
      || productCategoriesLoading.value
      || (options.lazy === true && status.value === 'idle')
    )),
    homeMainProductCategoriesError: error,
    refreshHomeMainProductCategories: refresh,
  }
}

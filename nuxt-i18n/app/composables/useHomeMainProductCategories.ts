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

export async function useHomeMainProductCategories(options: { lazy?: boolean; server?: boolean } = {}) {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const runtimeConfig = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(runtimeConfig)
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
  if (!options.lazy) await requestData
  const { data, pending, status, error, refresh } = requestData

  const configuredItems = computed(() => (
    Array.isArray(data.value?.data?.items)
      ? data.value.data.items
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
    homeMainProductCategoriesPending: computed(() => pending.value || (options.lazy === true && status.value === 'idle')),
    homeMainProductCategoriesError: error,
    refreshHomeMainProductCategories: refresh,
  }
}

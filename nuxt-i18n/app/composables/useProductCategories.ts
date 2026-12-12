import { computed, watch } from 'vue'
import { useI18n, useRuntimeConfig, useState } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import {
  createStorefrontMediaContext,
  normalizeStorefrontMediaUrl,
} from '~/utils/storefrontMedia'
import { getDefaultStorefrontProductCategoryImageUrl } from '~/utils/defaultStorefrontProductCategoryImages'

export interface ProductCategory {
  id: number
  parentId: number | null
  name: string
  slug: string
  description: string
  metaTitle: string
  metaDescription: string
  intro: string
  routePath: string
  imageUrl: string
  depth: number
  sortOrder: number
  children: ProductCategory[]
}

export interface ProductCategoryList {
  tree: ProductCategory[]
  flat: ProductCategory[]
  maxDepth: number
}

export const isProductCategoryVisibleInStorefront = (
  categories: readonly ProductCategory[],
  categoryId: unknown,
  categorySlug: unknown,
): boolean => {
  const normalizedCategoryId = Number(categoryId)
  if (Number.isFinite(normalizedCategoryId) && normalizedCategoryId > 0) {
    return categories.some(category => category.id === normalizedCategoryId)
  }

  const normalizedCategorySlug = String(categorySlug || '').trim().toLowerCase()
  if (!normalizedCategorySlug) return true

  return categories.some(category => category.slug.toLowerCase() === normalizedCategorySlug)
}

export interface ProductCategoryLoadOptions {
  /** Abort a server-side catalog request that would otherwise block SSR. */
  timeoutMs?: number
}

interface ProductCategoryState {
  tree: ProductCategory[]
  flat: ProductCategory[]
  maxDepth: number
  loading: boolean
  loaded: boolean
  error: string | null
}

type ProductCategoryStateStore = Record<string, ProductCategoryState>

const PRODUCT_CATEGORY_SERVER_REQUEST_TIMEOUT_MS = 5000
const inFlightProductCategoryLoads = new WeakMap<ProductCategoryState, Promise<ProductCategory[]>>()

const createEmptyState = (): ProductCategoryState => ({
  tree: [],
  flat: [],
  maxDepth: 5,
  loading: false,
  loaded: false,
  error: null,
})

const normalizeCategory = (
  value: any,
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
): ProductCategory | null => {
  const id = Number(value?.id)
  const slug = String(value?.slug || '').trim()
  const name = String(value?.name || '').trim()
  if (!Number.isFinite(id) || id <= 0 || !slug || !name) return null

  const children = Array.isArray(value?.children)
    ? value.children
      .map((child: any) => normalizeCategory(child, mediaContext))
      .filter((child: ProductCategory | null): child is ProductCategory => Boolean(child))
    : []

  const imageSource = [
    value?.image_url,
    value?.imageUrl,
    value?.image,
    value?.thumbnail_url,
    value?.thumbnailUrl,
    value?.thumbnail,
    value?.cover_image,
    value?.coverImage,
    value?.featured_image,
    value?.featuredImage,
  ].find((candidate): candidate is string => {
    return typeof candidate === 'string' && candidate.trim().length > 0
  })
  const resolvedImageSource = imageSource || getDefaultStorefrontProductCategoryImageUrl(slug)

  return {
    id,
    parentId: Number.isFinite(Number(value?.parent_id)) && Number(value.parent_id) > 0
      ? Number(value.parent_id)
      : null,
    name,
    slug,
    description: String(value?.description || '').trim(),
    metaTitle: String(value?.meta_title || value?.metaTitle || '').trim(),
    metaDescription: String(value?.meta_description || value?.metaDescription || '').trim(),
    intro: String(value?.intro || value?.seo_intro || '').trim(),
    routePath: String(value?.route_path || value?.routePath || '').trim(),
    imageUrl: normalizeStorefrontMediaUrl(resolvedImageSource, mediaContext),
    depth: Math.max(1, Number(value?.depth) || 1),
    sortOrder: Number(value?.sort_order) || 0,
    children,
  }
}

const flattenCategories = (tree: ProductCategory[]): ProductCategory[] => {
  const result: ProductCategory[] = []
  const visit = (items: ProductCategory[]) => {
    for (const item of items) {
      result.push(item)
      visit(item.children)
    }
  }
  visit(tree)
  return result
}

const keepProductCategoriesWithPublicAncestorPaths = (
  categories: ProductCategory[],
): ProductCategory[] => {
  const categoriesByID = new Map<number, ProductCategory>()
  for (const category of categories) {
    categoriesByID.set(category.id, category)
  }
  const visibleCategoryIDs = new Set<number>()
  const hiddenCategoryIDs = new Set<number>()

  const hasPublicAncestorPath = (category: ProductCategory, visitedIDs: Set<number>): boolean => {
    if (visibleCategoryIDs.has(category.id)) return true
    if (hiddenCategoryIDs.has(category.id) || visitedIDs.has(category.id)) return false
    if (category.parentId === null) {
      visibleCategoryIDs.add(category.id)
      return true
    }

    visitedIDs.add(category.id)
    const parent = categoriesByID.get(category.parentId)
    const isPathVisible = Boolean(parent && hasPublicAncestorPath(parent, visitedIDs))
    visitedIDs.delete(category.id)

    if (isPathVisible) visibleCategoryIDs.add(category.id)
    else hiddenCategoryIDs.add(category.id)
    return isPathVisible
  }

  return categories.filter(category => hasPublicAncestorPath(category, new Set<number>()))
}

const buildProductCategoryTreeFromFlatCategories = (
  categories: ProductCategory[],
): ProductCategory[] => {
  const categoriesByID = new Map<number, ProductCategory>()
  for (const category of categories) {
    categoriesByID.set(category.id, { ...category, children: [] })
  }

  const roots: ProductCategory[] = []
  for (const category of categories) {
    const treeCategory = categoriesByID.get(category.id)
    if (!treeCategory) continue

    if (category.parentId === null) {
      roots.push(treeCategory)
      continue
    }

    categoriesByID.get(category.parentId)?.children.push(treeCategory)
  }

  return roots
}

const extractProductCategoryList = (
  payload: unknown,
  mediaContext: ReturnType<typeof createStorefrontMediaContext>,
): ProductCategoryList => {
  let current: any = payload
  for (let depth = 0; depth < 3; depth += 1) {
    if (!current || typeof current !== 'object') break
    if (Array.isArray(current.tree) || Array.isArray(current.flat)) {
      const tree = Array.isArray(current.tree)
        ? current.tree
          .map((item: any) => normalizeCategory(item, mediaContext))
          .filter((item: ProductCategory | null): item is ProductCategory => Boolean(item))
        : []
      const normalizedFlat = Array.isArray(current.flat)
        ? current.flat
          .map((item: any) => normalizeCategory(item, mediaContext))
          .filter((item: ProductCategory | null): item is ProductCategory => Boolean(item))
        : flattenCategories(tree)
      const flat = keepProductCategoriesWithPublicAncestorPaths(normalizedFlat.length ? normalizedFlat : flattenCategories(tree))

      return {
        tree: buildProductCategoryTreeFromFlatCategories(flat),
        flat,
        maxDepth: Math.max(1, Number(current.max_depth) || 5),
      }
    }
    current = current.data
  }

  return {
    tree: [],
    flat: [],
    maxDepth: 5,
  }
}

export const useProductCategories = () => {
  const config = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(config)
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const stateStore = useState<ProductCategoryStateStore>('product-categories-by-locale', () => ({}))
  const publicBaseURL = computed(() => (
    ((config.public as { apiBase?: string }).apiBase || '/api/v1').replace(/\/$/, '')
  ))
  const localeCode = computed(() => String(locale.value || '').trim() || 'en')
  const stateKey = computed(() => `${publicBaseURL.value}|${localeCode.value}`)
  const emptyState = createEmptyState()

  const getState = (key = stateKey.value): ProductCategoryState => {
    if (!stateStore.value[key]) stateStore.value[key] = createEmptyState()
    // Always use the same reactive entry for state updates and in-flight requests.
    return stateStore.value[key]!
  }

  const currentState = computed(() => stateStore.value[stateKey.value] || emptyState)
  const tree = computed(() => currentState.value.tree)
  const categories = computed(() => currentState.value.flat)
  const maxDepth = computed(() => currentState.value.maxDepth)
  const loading = computed(() => currentState.value.loading)
  const loaded = computed(() => currentState.value.loaded)
  const error = computed(() => currentState.value.error)

  const requestCategories = async (
    requestLocale: string,
    timeoutMs?: number,
  ): Promise<ProductCategoryList> => {
    const headers = requestLocale ? { 'Accept-Language': requestLocale } : undefined
    const abortController = timeoutMs && timeoutMs > 0 ? new AbortController() : null
    const timeoutHandle = abortController
      ? setTimeout(() => abortController.abort(), timeoutMs)
      : null

    try {
      const response = await request<unknown>(
        '/products/categories',
        {
          headers,
          ...(abortController ? { signal: abortController.signal } : {}),
        },
        'Failed to load product categories',
      )
      return extractProductCategoryList(response, mediaContext)
    } finally {
      if (timeoutHandle) clearTimeout(timeoutHandle)
    }
  }

  const fetchCategory = async (slugOrPath: string): Promise<ProductCategory | null> => {
    const rawValue = String(slugOrPath || '').trim()
    if (!rawValue) return null

    const pathWithoutQuery = (rawValue.split(/[?#]/, 1)[0] || '').replace(/\/+$/, '')
    const lastSegment = pathWithoutQuery.split('/').filter(Boolean).pop() || pathWithoutQuery
    let categorySlug = lastSegment
    try {
      categorySlug = decodeURIComponent(categorySlug)
    } catch {
      // Keep the raw segment when it is already decoded or malformed.
    }
    if (!categorySlug) return null

    const headers = localeCode.value ? { 'Accept-Language': localeCode.value } : undefined
    try {
      const response = await request<unknown>(
        `/products/categories/${encodeURIComponent(categorySlug)}`,
        { headers },
        'Failed to load product category',
      )
      let current: any = response
      for (let depth = 0; depth < 3; depth += 1) {
        if (!current || typeof current !== 'object') break
        if (current.id || current.slug) {
          return normalizeCategory(current, mediaContext)
        }
        current = current.data
      }
      return null
    } catch (error: any) {
      const status = Number(error?.statusCode || error?.status || error?.response?.status || 0)
      if (status === 404) return null
      throw error
    }
  }

  const loadCategories = async (
    options: ProductCategoryLoadOptions = {},
  ): Promise<ProductCategory[]> => {
    const state = getState()
    if (state.loaded) return state.flat
    const existingLoad = inFlightProductCategoryLoads.get(state)
    if (existingLoad) return existingLoad

    const loadPromise = (async (): Promise<ProductCategory[]> => {
      state.loading = true
      state.error = null

      try {
        const serverTimeoutMs = import.meta.server
          ? PRODUCT_CATEGORY_SERVER_REQUEST_TIMEOUT_MS
          : undefined
        const timeoutMs = options.timeoutMs ?? serverTimeoutMs
        const result = await requestCategories(localeCode.value, timeoutMs)
        state.tree = result.tree
        state.flat = result.flat
        state.maxDepth = result.maxDepth
        state.loaded = true
        return state.flat
      } catch (e: any) {
        console.error('Failed to load product categories:', e)
        state.error = e?.data?.message || e?.message || 'Failed to load product categories.'
        state.tree = []
        state.flat = []
        state.loaded = false
        return state.flat
      } finally {
        state.loading = false
        inFlightProductCategoryLoads.delete(state)
      }
    })()

    inFlightProductCategoryLoads.set(state, loadPromise)
    return loadPromise
  }

  watch(localeCode, () => {
    void loadCategories()
  })

  return {
    tree,
    categories,
    maxDepth,
    loading,
    loaded,
    error,
    loadCategories,
    fetchCategory,
  }
}

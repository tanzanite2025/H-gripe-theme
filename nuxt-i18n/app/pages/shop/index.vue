<template>
  <main class="shop-page w-full pt-0 pb-16 space-y-6">
    <h1 class="tz-page-title text-center tz-text-primary">
      {{ t('shopRootCollectionPageSeo.heading') }}
    </h1>

    <section class="shop-page-search-panel rounded-xl tz-surface-card p-4 text-sm tz-text-secondary shadow-[8px_8px_22px_rgb(15_23_42_/_0.08)]">
      <ShopProductQuickSearchForm
        density="page"
        show-filter-button
        :initial-query="currentSearch?.query || ''"
        :initial-price-range="currentSearch?.filters?.priceRange || defaultSearchPriceRange"
        @submit="handleSearch"
        @filter-click="openCategorySidebar"
      />
    </section>

    <ShopCatalogFilterDrawer
      :open="categorySidebarOpen"
      :categories="categories"
      :selected="selectedCategory"
      :loading="categoriesLoading"
      :error="categoriesError"
      :initial-query="currentSearch?.query || ''"
      :initial-price-range="currentSearch?.filters?.priceRange || defaultSearchPriceRange"
      @close="closeCategorySidebar"
      @search-submit="handleMobileSearch"
      @category-select="onMobileCategorySelect"
    />

    <section class="shop-catalog-layout">
      <!-- Desktop category rail: local component, no external dependency. -->
      <aside class="shop-category-rail" :aria-label="$t('shopPage.categoryRailLabel', 'Shop category navigation')">
        <ShopCategoryVerticalMenu
          :categories="categories"
          :selected="selectedCategory"
          :loading="categoriesLoading"
          :error="categoriesError"
          @select="onCategorySelect"
        />
      </aside>

      <!-- 右侧商品列表区域 -->
      <div class="shop-catalog-main">
<section class="shop-page-product-collection-display-card shop-products-panel rounded-xl p-2 text-sm tz-text-secondary shadow-[8px_8px_22px_rgb(15_23_42_/_0.08)] md:p-6">
          <div v-if="loading" class="shop-products-state py-12">
            <p class="tz-text-secondary text-sm">{{ $t('shopPage.products.loading', 'Loading products...') }}</p>
          </div>

          <div v-else-if="error" class="shop-products-state py-8 text-center text-red-300 text-sm">
            {{ error }}
          </div>

          <div v-else-if="products.length === 0" class="shop-products-state py-10 text-center space-y-2">
            <p class="tz-text-primary">{{ emptyProductsTitle }}</p>
            <p class="tz-text-secondary text-[14px]">
              {{ emptyProductsDescription }}
            </p>
          </div>

          <div v-else class="tz-product-card-grid content-start">
            <ShopProductDisplayCard
              v-for="product in products"
              :key="product.id"
              :product="product"
              show-wishlist-action
              show-view-action
              @wishlist="handleAddToWishlist"
            />
          </div>

          <div v-if="showPagination" class="shop-pagination">
            <button
              type="button"
              class="shop-pagination__button"
              :disabled="!canGoPrevious"
              @click="goToProductPage(productPagination.page - 1)"
            >
              <Icon name="lucide:chevron-left" />
              <span>{{ $t('common.previous', 'Previous') }}</span>
            </button>

            <span class="shop-pagination__count" :aria-label="$t('common.currentPage', 'Current page')">
              {{ productPagination.page }}
            </span>

            <button
              type="button"
              class="shop-pagination__button"
              :disabled="!canGoNext"
              @click="goToProductPage(productPagination.page + 1)"
            >
              <span>{{ $t('common.next', 'Next') }}</span>
              <Icon name="lucide:chevron-right" />
            </button>
          </div>
        </section>
      </div>
    </section>

    <ShopCatalogProductRecommendations
      surface="shop_index_bottom"
      :visible-products="products"
      :search-query="currentSearch?.query || ''"
    />

    <div class="my-8 flex justify-center">
      <StorefrontPageShareToolbar :title="t('shopRootCollectionPageSeo.heading')" />
    </div>

  </main>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, computed } from 'vue'
import { useRoute, useRouter, useAsyncData, useHead, useI18n, useLocalePath } from '#imports'
import StorefrontPageShareToolbar from '~/components/StorefrontPageShareToolbar.vue'
import ShopProductQuickSearchForm from '~/components/shop/ShopProductQuickSearchForm.vue'
import ShopCatalogFilterDrawer from '~/components/shop/ShopCatalogFilterDrawer.vue'
import ShopCategoryVerticalMenu from '~/components/shop/ShopCategoryVerticalMenu.vue'
import ShopProductDisplayCard from '~/components/shop/ShopProductDisplayCard.vue'
import ShopCatalogProductRecommendations from '~/components/shop/ShopCatalogProductRecommendations.vue'
import { useWishlist } from '~/composables/useWishlist'
import { useProductCategories } from '~/composables/useProductCategories'
import type { ProductCategory } from '~/composables/useProductCategories'
import { useShopSearchSheet, type ShopSearchFiltersPayload, type ShopSearchPayload } from '~/composables/useShopSearchSheet'
import { shopResultsCategoryFilterQueryKey } from '~/composables/useShopSearchNavigation'
import { useShopProducts } from '~/composables/useShopProducts'
import { useStorefrontContext } from '~/composables/useStorefrontContext'
import { defaultPriceRangeForCurrency, majorToMinor } from '~/utils/money'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'
import type { ShopProduct } from '~/composables/useShopProducts'
import { usePageMessages } from '~/composables/usePageMessages'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

definePageMeta({
  layout: 'products',
  pageShareToolbarInContent: true,
  feedbackThreadKey: 'shop-page',
  feedbackTitleKey: 'shopPage.feedback.title',
})

const route = useRoute()
const router = useRouter()
const localePath = useLocalePath()
const { t, locale } = useI18n()
const { loadPageMessages } = usePageMessages('shopRootCollectionPageSeo')
const { canonicalUrl } = useStorefrontSeoLinks()
const { fetchShopProducts } = useShopProducts()
const { displayCurrency } = useStorefrontContext()

const SHOP_PRODUCTS_PAGE_SIZE = 24
const defaultSearchPriceRange = computed<[number, number]>(() => (
  defaultPriceRangeForCurrency(displayCurrency.value)
))
const categorySidebarOpen = ref(false)
const currentProductPage = ref(1)
const overlayBackStack = useOverlayBackStack()

// 商品心愿单
const { addToWishlist } = useWishlist()

// 商品分类
const {
  tree: categories,
  categories: flatCategories,
  loading: categoriesLoading,
  error: categoriesError,
  loadCategories,
} = useProductCategories()

const currentSearch = ref<ShopSearchPayload | null>(null)

const createDefaultSearchFilters = (): ShopSearchFiltersPayload => ({
  priceRange: [...defaultSearchPriceRange.value] as [number, number],
  attributes: {},
})

const { pendingSearch } = useShopSearchSheet()

const readRouteProductCategorySlug = () => {
  const value = route.query.product_category
  const raw = Array.isArray(value) ? value[0] : value
  return String(raw || '').trim()
}

const selectedCategorySlug = ref(readRouteProductCategorySlug())
const selectedCategory = computed<ProductCategory | null>(() => {
  const slug = String(selectedCategorySlug.value || '').trim()
  if (!slug) return null
  return flatCategories.value.find(category => category.slug === slug) || null
})

const syncSelectedCategoryFromRoute = () => {
  selectedCategorySlug.value = readRouteProductCategorySlug()
}

const normalizePath = (value: unknown) => {
  const path = (String(value || '').split(/[?#]/, 1)[0] || '').trim()
  if (!path) return '/'
  const normalized = `/${path.replace(/^\/+|\/+$/g, '')}`
  return normalized === '//' ? '/' : normalized
}

const categoryPath = (item: ProductCategory) => {
  if (item.routePath) return item.routePath
  const base = localePath('/shop').replace(/\/+$/, '') || '/'
  return `${base}/${encodeURIComponent(item.slug)}`
}

const replaceProductCategoryRoute = async (category: ProductCategory | null) => {
  const nextPath = category ? categoryPath(category) : localePath('/shop')
  const currentCategorySlug = readRouteProductCategorySlug()
  const currentRoutePath = normalizePath(route.path)
  const targetRoutePath = normalizePath(nextPath)

  if (currentRoutePath === targetRoutePath && !currentCategorySlug) return false

  const nextQuery: Record<string, any> = { ...route.query }
  delete nextQuery.product_category

  await router.replace({
    path: nextPath,
    query: nextQuery,
  })
  return true
}

const openCategorySidebar = () => {
  categorySidebarOpen.value = true
  overlayBackStack.open('shop-category-sidebar', () => {
    categorySidebarOpen.value = false
  })
}

const closeCategorySidebar = () => {
  void overlayBackStack.close('shop-category-sidebar')
  categorySidebarOpen.value = false
}

const handleExternalCategorySidebarOpen = () => {
  openCategorySidebar()
}

const joinUniqueSearchParts = (parts: Array<string | null | undefined>) => {
  const seen = new Set<string>()
  const normalized: string[] = []

  for (const part of parts) {
    const value = String(part || '').trim()
    if (!value) continue

    const key = value.toLowerCase()
    if (seen.has(key)) continue

    seen.add(key)
    normalized.push(value)
  }

  return normalized.join(' ')
}

const buildProductKeyword = (payload?: ShopSearchPayload) => joinUniqueSearchParts([
  payload?.query,
])

const buildProductQueryParams = (payload?: ShopSearchPayload) => {
  const params: Record<string, any> = {
    page: currentProductPage.value,
    per_page: SHOP_PRODUCTS_PAGE_SIZE,
    status: 'active',
  }

  const activeCategorySlug = String(selectedCategorySlug.value || '').trim()
  if (activeCategorySlug) {
    params.product_category = activeCategorySlug
  }

  if (payload) {
    const keyword = buildProductKeyword(payload)
    if (keyword) {
      params.keyword = keyword
    }

    const priceRange = payload.filters?.priceRange
    if (Array.isArray(priceRange) && priceRange.length === 2) {
      const [min, max] = priceRange
      params.price_min_minor = majorToMinor(min, displayCurrency.value)
      params.price_max_minor = majorToMinor(max, displayCurrency.value)
      params.price_currency = displayCurrency.value
    }

    const attrs = payload.filters?.attributes
    if (attrs && typeof attrs === 'object') {
      params.attributes = JSON.stringify(attrs)
    }
  }

  return params
}

const [{ data: asyncData, pending, error: asyncError, refresh }] = await Promise.all([
  useAsyncData(
    'shop-products',
    () => {
      const params = buildProductQueryParams(currentSearch.value || undefined)
      const routeQuery = { ...route.query }
      const categoryFilter = routeQuery[shopResultsCategoryFilterQueryKey]
      delete routeQuery[shopResultsCategoryFilterQueryKey]
      delete routeQuery.currency
      Object.assign(params, routeQuery)
      if (!params.product_category && categoryFilter) {
        params.product_category = Array.isArray(categoryFilter) ? categoryFilter[0] : categoryFilter
      }

      return fetchShopProducts(params)
    },
  ),
  loadCategories(),
  loadPageMessages(locale.value),
])

watch(locale, nextLocale => {
  void loadPageMessages(nextLocale)
})

const shopRootCollectionPageStructuredData = computed(() => {
  const coreCategoryListItems = categories.value.map((category, index) => ({
    '@type': 'ListItem',
    position: index + 1,
    name: category.name,
    url: new URL(categoryPath(category), canonicalUrl.value).toString(),
  }))

  return {
    '@context': 'https://schema.org',
    '@type': 'CollectionPage',
    '@id': `${canonicalUrl.value}#shop-collection`,
    url: canonicalUrl.value,
    name: t('shopRootCollectionPageSeo.title'),
    description: t('shopRootCollectionPageSeo.description'),
    inLanguage: getStorefrontLocaleLanguageTag(locale.value),
    ...(coreCategoryListItems.length ? {
      mainEntity: {
        '@type': 'ItemList',
        numberOfItems: coreCategoryListItems.length,
        itemListElement: coreCategoryListItems,
      },
    } : {}),
  }
})

useHead(() => {
  const title = t('shopRootCollectionPageSeo.title')
  const description = t('shopRootCollectionPageSeo.description')

  return {
    title,
    meta: [
      { name: 'description', content: description },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:type', content: 'website' },
      { property: 'og:url', content: canonicalUrl.value },
      { name: 'twitter:card', content: 'summary' },
      { name: 'twitter:title', content: title },
      { name: 'twitter:description', content: description },
    ],
    script: [{ ...createSeoJsonLdScript(shopRootCollectionPageStructuredData.value), key: 'shop-root-collection-structured-data' }],
  }
})

watch(() => route.query, () => {
  syncSelectedCategoryFromRoute()
  currentProductPage.value = 1
  currentSearch.value = null
  refresh()
}, { deep: true })

const products = computed<ShopProduct[]>(() => {
  const response = asyncData.value
  if (response && Array.isArray(response.items)) {
    return response.items
  }
  return []
})

const productPagination = computed(() => {
  const raw = asyncData.value?.raw as any
  const page = Math.max(1, currentProductPage.value || 1)
  const hasMore = raw?.has_more === true

  return {
    page,
    hasMore,
  }
})
const showPagination = computed(() => productPagination.value.page > 1 || productPagination.value.hasMore)
const canGoPrevious = computed(() => productPagination.value.page > 1)
const canGoNext = computed(() => productPagination.value.hasMore)

const loading = computed(() => pending.value)
const error = computed(() => asyncError.value?.message || null)
const emptyProductsTitle = computed(() => {
  if (selectedCategory.value) {
    return t('shopPage.products.empty.categoryTitle', { category: selectedCategory.value.name })
  }

  return t('shopPage.products.empty.title')
})
const emptyProductsDescription = computed(() => {
  if (selectedCategory.value) {
    return t('shopPage.products.empty.categoryDescription')
  }

  return t('shopPage.products.empty.description')
})

const loadProducts = async (payload?: ShopSearchPayload) => {
  await refresh()
}

const handleSearch = (payload: ShopSearchPayload) => {
  const next: ShopSearchPayload = {
    ...payload,
  }

  currentProductPage.value = 1
  currentSearch.value = next
  loadProducts(next)
}

const handleMobileSearch = (payload: ShopSearchPayload) => {
  handleSearch(payload)
  closeCategorySidebar()
}

const onCategorySelect = async (category: ProductCategory | null) => {
  const base: ShopSearchPayload =
    currentSearch.value || ({
      query: '',
      filters: createDefaultSearchFilters(),
    } as ShopSearchPayload)

  const next: ShopSearchPayload = {
    ...base,
  }

  selectedCategorySlug.value = category?.slug || ''
  currentProductPage.value = 1
  currentSearch.value = next
  const routeChanged = await replaceProductCategoryRoute(category)
  if (!routeChanged) {
    loadProducts(next)
  }
}

const goToProductPage = (page: number) => {
  const nextPage = Math.max(1, page)
  if (nextPage === productPagination.value.page && nextPage === currentProductPage.value) return

  currentProductPage.value = nextPage
  loadProducts(currentSearch.value || undefined)
}

const onMobileCategorySelect = async (category: ProductCategory | null) => {
  await onCategorySelect(category)
  closeCategorySidebar()
}

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener(
      'ui:product-category-sidebar-open',
      handleExternalCategorySidebarOpen,
    )
  }

  const bootstrap = async () => {
    syncSelectedCategoryFromRoute()
    await loadCategories()

    const legacyCategorySlug = readRouteProductCategorySlug()
    if (legacyCategorySlug) {
      const legacyCategory = flatCategories.value.find(category => category.slug === legacyCategorySlug) || null
      if (legacyCategory) {
        const nextQuery: Record<string, any> = { ...route.query }
        delete nextQuery.product_category

        await router.replace({
          path: categoryPath(legacyCategory),
          query: nextQuery,
        })
        return
      }
    }

    const initialPending = pendingSearch.value
    if (initialPending) {
      pendingSearch.value = null
      handleSearch(initialPending as unknown as ShopSearchPayload)
    }
  }

  void bootstrap()
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener(
      'ui:product-category-sidebar-open',
      handleExternalCategorySidebarOpen,
    )
  }
})

watch(pendingSearch, (payload) => {
  if (!payload) return
  pendingSearch.value = null

  syncSelectedCategoryFromRoute()
  handleSearch(payload as unknown as ShopSearchPayload)
})

const handleAddToWishlist = async (product: ShopProduct) => {
  if (!product?.id) return
  try {
    await addToWishlist(product.id)
  } catch (e) {
    console.error('Failed to add to wishlist from shop:', e)
  }
}
</script>

<style scoped>
.shop-page {
  --shop-catalog-left-gutter: clamp(0.5rem, 1.2vw, 1.5rem);
  --shop-category-rail-width: clamp(16rem, 20vw, 21rem);
  --shop-catalog-gap: clamp(1rem, 2vw, 2.5rem);
  padding-inline: 1.5rem;
}

.shop-page-product-collection-display-card {
  background-color: var(--tz-card-surface);
}

.shop-catalog-layout {
  width: 100vw;
  margin-inline: calc(50% - 50vw);
  display: grid;
  grid-template-columns: var(--shop-category-rail-width) minmax(0, 1fr);
  gap: var(--shop-catalog-gap);
  align-items: stretch;
  padding-inline: var(--shop-catalog-left-gutter) clamp(1rem, 2.5vw, 3rem);
  box-sizing: border-box;
}

.shop-category-rail {
  display: flex;
  align-items: center;
  align-self: stretch;
  overflow-y: auto;
  scrollbar-width: none;
}

.shop-category-rail::-webkit-scrollbar {
  display: none;
}

.shop-catalog-main {
  min-width: 0;
}

.shop-products-panel {
  display: flex;
  flex-direction: column;
}

.shop-products-state {
  flex: 1;
  display: flex;
  min-height: 14rem;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

@media (min-width: 769px) {
  .shop-catalog-layout {
    width: 100%;
    margin-inline: 0;
    padding-inline: 0;
  }

  .shop-catalog-main {
    grid-column: 2;
  }

  .shop-category-rail {
    align-items: flex-start;
    box-sizing: border-box;
    padding: 1.5rem 0;
  }

  .shop-category-rail :deep(.shop-category-menu) {
    width: 100%;
    height: 100%;
    min-height: 0;
  }

  .shop-category-rail :deep(.shop-category-menu__state) {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    padding: 0 0.75rem;
    text-align: center;
  }
}

@media (min-width: 1024px) {
  .shop-page {
    --shop-category-rail-width: clamp(16rem, 24vw, 22rem);
    --shop-catalog-gap: clamp(1.25rem, 2vw, 2.5rem);
  }

  .shop-category-rail {
    align-items: stretch;
    overflow: hidden;
    padding: 1.25rem 0;
  }
}

@media (max-width: 768px) {
  .shop-page {
    padding-inline: 0;
  }

  .shop-page-search-panel :deep(.shop-price-range) {
    display: none;
  }

  .shop-catalog-layout {
    width: auto;
    margin-inline: 0;
    display: block;
    padding-inline: 0;
  }

  .shop-category-rail {
    display: none;
  }

  .shop-products-panel {
    min-height: 18rem;
  }
}

.shop-pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-top: auto;
  padding-top: 18px;
}

.shop-pagination__button {
  display: inline-flex;
  min-height: 34px;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border-radius: 999px;
  border: 1px solid var(--tz-border-strong);
  background: var(--tz-card-surface);
  color: var(--tz-text-secondary);
  padding: 0 12px;
  font-size: var(--tz-type-caption);
  font-weight: 800;
  transition:
    background-color 0.18s ease,
    border-color 0.18s ease,
    opacity 0.18s ease;
}

.shop-pagination__button:hover:not(:disabled) {
  border-color: var(--tz-site-accent);
  background: var(--tz-site-accent-soft-surface);
  color: var(--tz-text-primary);
}

.shop-pagination__button:disabled {
  cursor: not-allowed;
  opacity: 0.42;
}

.shop-pagination__button :deep(svg) {
  width: 15px;
  height: 15px;
}

@media (max-width: 767px) {
  .shop-pagination__button {
    min-height: var(--tz-mobile-directional-arrow-button-size);
  }
}

.shop-pagination__count {
  min-width: 4.5rem;
  text-align: center;
  font-family: var(--tz-font-ui);
  font-size: var(--tz-type-caption);
  font-weight: 850;
  color: rgba(226, 232, 240, 0.82);
}

@media (max-width: 400px) {
  .shop-page {
    padding-inline: 0;
  }
}

</style>

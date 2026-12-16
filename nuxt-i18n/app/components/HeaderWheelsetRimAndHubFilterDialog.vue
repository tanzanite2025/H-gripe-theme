<template>
  <Teleport to="body">
    <Transition name="header-wheelset-rim-and-hub-filter">
      <div
        v-if="open"
        class="header-wheelset-rim-and-hub-filter-backdrop tz-mobile-dialog-mask"
        @click.self="closeDialog"
        @wheel.self.prevent
      >
        <section
          class="header-wheelset-rim-and-hub-filter-dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="header-wheelset-rim-and-hub-filter-title"
          @click.stop
        >
          <header class="header-wheelset-rim-and-hub-filter-header">
            <span class="header-wheelset-rim-and-hub-filter-icon" aria-hidden="true">
              <Icon name="lucide:sliders-horizontal" />
            </span>
            <div class="header-wheelset-rim-and-hub-filter-heading">
              <h2 id="header-wheelset-rim-and-hub-filter-title">
                {{ t('sidebar.productSearch', 'Find products') }}
              </h2>
            </div>
            <button
              ref="closeButtonRef"
              type="button"
              class="header-wheelset-rim-and-hub-filter-close tz-global-close-btn"
              :aria-label="t('common.close', 'Close')"
              @click="closeDialog"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </header>

          <div
            ref="filterContentRef"
            class="header-wheelset-rim-and-hub-filter-content"
          >
            <section class="header-wheelset-rim-and-hub-filter-keyword-card" aria-labelledby="header-product-keyword-search-heading">
              <h3 id="header-product-keyword-search-heading">
                {{ t('sidebar.quickSearch', 'Quick Search') }}
              </h3>
              <form class="header-wheelset-rim-and-hub-filter-keyword-form" role="search" @submit.prevent="submitKeywordSearch()">
                <div ref="keywordSearchAreaRef" class="header-wheelset-rim-and-hub-filter-keyword-search-area">
                  <div class="header-wheelset-rim-and-hub-filter-keyword-field">
                    <Icon name="lucide:search" aria-hidden="true" />
                    <input
                      v-model="keywordQuery"
                      type="search"
                      role="combobox"
                      aria-autocomplete="list"
                      aria-controls="header-product-keyword-suggestions"
                      :aria-expanded="showKeywordSuggestions"
                      @focus="keywordSuggestionsDismissed = false"
                      @keydown.esc="keywordSuggestionsDismissed = true"
                      autocomplete="off"
                      :aria-label="t('sidebar.productFinder.directSearch', 'Search directly')"
                      :placeholder="t('sidebar.searchProductPlaceholder', 'Enter product name...')"
                    />
                  </div>
                  <div
                    v-if="showKeywordSuggestions"
                    id="header-product-keyword-suggestions"
                    class="header-wheelset-rim-and-hub-filter-keyword-suggestions"
                    role="listbox"
                    :aria-label="t('sidebar.quickSearch', 'Quick Search')"
                  >
                    <div v-if="keywordSuggestionsLoading" class="header-wheelset-rim-and-hub-filter-keyword-suggestion-state" role="status">
                      {{ t('chatModal.productPicker.searching', 'Searching...') }}
                    </div>
                    <div v-else-if="keywordSuggestionsError" class="header-wheelset-rim-and-hub-filter-keyword-suggestion-state" role="alert">
                      {{ t('chatModal.productPicker.error', 'Product search failed. Please try again.') }}
                    </div>
                    <template v-else-if="keywordSuggestionProducts.length">
                      <button
                        v-for="product in keywordSuggestionProducts"
                        :key="product.id"
                        type="button"
                        class="header-wheelset-rim-and-hub-filter-keyword-suggestion"
                        role="option"
                        :aria-label="`${product.title}, ${product.priceLabel}`"
                        @mousedown.prevent
                        @click="selectKeywordProductSuggestion(product)"
                      >
                        <span class="header-wheelset-rim-and-hub-filter-keyword-suggestion-image">
                          <img v-if="product.thumbnail" :src="product.thumbnail" alt="" loading="lazy">
                          <Icon v-else name="lucide:package" aria-hidden="true" />
                        </span>
                        <span class="header-wheelset-rim-and-hub-filter-keyword-suggestion-copy">
                          <span>{{ product.title }}</span>
                          <span v-if="product.sku" class="header-wheelset-rim-and-hub-filter-keyword-suggestion-sku">
                            {{ product.sku }}
                          </span>
                        </span>
                        <span class="header-wheelset-rim-and-hub-filter-keyword-suggestion-price">
                          {{ product.priceLabel }}
                        </span>
                      </button>
                    </template>
                    <div v-else class="header-wheelset-rim-and-hub-filter-keyword-suggestion-state">
                      {{ t('chatModal.productPicker.noResults', 'No products found.') }}
                    </div>
                  </div>
                </div>
                <button
                  type="submit"
                  class="header-wheelset-rim-and-hub-filter-keyword-submit"
                  :disabled="!keywordQuery.trim() && !quickSearchPriceRangeHasChanged"
                >
                  {{ t('sidebar.productFinder.directSearch', 'Search directly') }}
                </button>
              </form>
              <div
                class="header-wheelset-rim-and-hub-filter-price-range"
                role="group"
                :aria-label="`${t('filter.priceRange', 'Price Range')} (${displayCurrency})`"
              >
                <div class="header-wheelset-rim-and-hub-filter-price-heading">
                  <span>{{ t('filter.price', 'Price') }}</span>
                  <span class="header-wheelset-rim-and-hub-filter-price-currency">{{ displayCurrency }}</span>
                </div>
                <label class="header-wheelset-rim-and-hub-filter-price-field">
                  <span>{{ t('filter.from', 'From') }}</span>
                  <input
                    v-model.number="quickSearchPriceMin"
                    type="number"
                    min="0"
                    step="1"
                    inputmode="numeric"
                    :aria-label="t('filter.from', 'From')"
                    @change="normalizeQuickSearchPriceInputs"
                  />
                </label>
                <div
                  class="header-wheelset-rim-and-hub-filter-price-slider"
                  role="group"
                  :aria-label="t('filter.priceRange', 'Price Range')"
                  :style="quickSearchPriceSliderTrackStyle"
                >
                  <input
                    class="header-wheelset-rim-and-hub-filter-price-slider-input header-wheelset-rim-and-hub-filter-price-slider-input--minimum"
                    type="range"
                    min="0"
                    :max="quickSearchPriceSliderMaximum"
                    :step="quickSearchPriceStep"
                    :value="normalizedQuickSearchPriceRange[0]"
                    :aria-label="t('filter.from', 'Minimum price')"
                    :aria-valuetext="`${displayCurrency} ${normalizedQuickSearchPriceRange[0]}`"
                    @input="updateQuickSearchPriceMinimumFromSlider"
                  />
                  <input
                    class="header-wheelset-rim-and-hub-filter-price-slider-input header-wheelset-rim-and-hub-filter-price-slider-input--maximum"
                    type="range"
                    min="0"
                    :max="quickSearchPriceSliderMaximum"
                    :step="quickSearchPriceStep"
                    :value="normalizedQuickSearchPriceRange[1]"
                    :aria-label="t('filter.to', 'Maximum price')"
                    :aria-valuetext="`${displayCurrency} ${normalizedQuickSearchPriceRange[1]}`"
                    @input="updateQuickSearchPriceMaximumFromSlider"
                  />
                </div>
                <label class="header-wheelset-rim-and-hub-filter-price-field">
                  <span>{{ t('filter.to', 'To') }}</span>
                  <input
                    v-model.number="quickSearchPriceMax"
                    type="number"
                    min="0"
                    step="1"
                    inputmode="numeric"
                    :aria-label="t('filter.to', 'To')"
                    @change="normalizeQuickSearchPriceInputs"
                  />
                </label>
              </div>
              <div class="header-wheelset-rim-and-hub-filter-keywords" role="group" :aria-label="t('sidebar.quickSearch', 'Quick Search')">
                <button
                  v-for="keyword in popularProductSearchKeywords"
                  :key="keyword"
                  type="button"
                  class="header-wheelset-rim-and-hub-filter-keyword"
                  @click="submitKeywordSearch(keyword)"
                >
                  {{ keyword }}
                </button>
              </div>
            </section>

            <section
              class="header-wheelset-rim-and-hub-filter-specification-card"
              aria-labelledby="header-product-specification-filter-heading"
              :aria-busy="loading || categoriesLoading || isInitializing"
            >
              <div class="header-wheelset-rim-and-hub-filter-specification-heading">
                <h3 id="header-product-specification-filter-heading">
                  {{ t('sidebar.productFinder.title', 'Filter products by specification') }}
                </h3>
              </div>

              <div v-if="!isSelectingCategory" class="header-wheelset-rim-and-hub-filter-category-bar">
                <button type="button" class="header-wheelset-rim-and-hub-filter-back" @click="isSelectingCategory = true">
                  <Icon name="lucide:chevron-left" class="rtl:rotate-180" aria-hidden="true" />
                  {{ t('sidebar.categories', 'Categories') }}
                </button>
                <h4 ref="selectedCategoryHeadingRef" tabindex="-1">{{ selectedCategoryName }}</h4>
              </div>

              <Transition
                name="header-product-filter-stage"
                mode="out-in"
                @after-enter="focusCurrentFilterStageHeading"
              >
                <section
                  v-if="isSelectingCategory"
                  key="category-picker"
                  aria-labelledby="header-product-filter-category-heading"
                >
                  <h4 id="header-product-filter-category-heading" ref="categoryPickerHeadingRef" tabindex="-1" class="sr-only">
                    {{ t('sidebar.categories', 'Categories') }}
                  </h4>
                  <div v-if="categoriesLoading" class="header-wheelset-rim-and-hub-filter-state" role="status">
                    {{ t('shopCategoryMenu.loading', 'Loading categories...') }}
                  </div>
                  <div v-else-if="categoryLoadError" class="header-wheelset-rim-and-hub-filter-state" role="alert">
                    <span>{{ t('sidebar.productFinder.loadFailed', 'Product filters could not be loaded.') }}</span>
                    <button type="button" class="header-wheelset-rim-and-hub-filter-retry" @click="loadCategories()">
                      {{ t('sidebar.productFinder.retry', 'Try again') }}
                    </button>
                  </div>
                  <div
                    v-else
                    class="header-wheelset-rim-and-hub-filter-category-tree-card"
                    role="radiogroup"
                    :aria-label="t('sidebar.categories', 'Categories')"
                  >
                    <StorefrontProductFilterCategoryTreeBranch
                      :categories="productCategoryTree"
                      :selected-category-slug="selectedCategoryFilterSlug"
                      :selectable-category-slugs="categoriesWithProductFilterDefinitions"
                      @select="selectProductFilterCategory"
                    />
                  </div>
                </section>
                <section
                  v-else
                  key="specification-filters"
                  class="header-wheelset-rim-and-hub-filter-specification-options"
                  :aria-label="selectedCategoryName"
                >
                  <div v-if="loading" class="header-wheelset-rim-and-hub-filter-state" role="status">
                    <Icon name="lucide:loader-circle" class="animate-spin" aria-hidden="true" />
                    <span>{{ t('sidebar.productFinder.loading', 'Loading product filters…') }}</span>
                  </div>

                  <div v-else-if="error" class="header-wheelset-rim-and-hub-filter-state header-wheelset-rim-and-hub-filter-state--error" role="alert">
                    <span>{{ t('sidebar.productFinder.loadFailed', 'Product filters could not be loaded.') }}</span>
                    <button
                      type="button"
                      class="header-wheelset-rim-and-hub-filter-retry"
                      @click="load(true)"
                    >
                      {{ t('sidebar.productFinder.retry', 'Try again') }}
                    </button>
                  </div>

                  <div v-else-if="!hasAvailableFilterSections" class="header-wheelset-rim-and-hub-filter-state">
                    {{ t('sidebar.productFinder.empty', 'No filter options are available for this category yet.') }}
                  </div>
                  <ProductSpecificationFilterPanel
                    v-else
                    v-model="filterSelection"
                    :specifications="options?.specifications || []"
                    :riding-uses="ridingUseOptions"
                    :wheel-size-options="options?.wheelSizeOptions || []"
                    :wheel-size-specification-groups="wheelSizeSpecificationGroups"
                  />
                </section>
              </Transition>
            </section>
          </div>

          <footer class="header-wheelset-rim-and-hub-filter-footer">
            <button
              type="button"
              class="header-wheelset-rim-and-hub-filter-reset"
              :disabled="!selectedCategoryFilterSlug && !quickSearchPriceRangeHasChanged"
              @click="resetFilters"
            >
              {{ t('sidebar.productFinder.reset', 'Clear filters') }}
            </button>
            <button
              type="button"
              class="header-wheelset-rim-and-hub-filter-submit"
              :disabled="isSelectingCategory || isInitializing"
              @click="submitProductFilter"
            >
              {{ t('sidebar.productFinder.viewResults', 'View matching products') }}
              <Icon name="lucide:arrow-right" aria-hidden="true" />
            </button>
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { navigateTo, useI18n, useLocalePath, useRoute } from '#imports'
import { onClickOutside, useScrollLock } from '@vueuse/core'
import ProductSpecificationFilterPanel from '~/components/product-filters/ProductSpecificationFilterPanel.vue'
import StorefrontProductFilterCategoryTreeBranch from '~/components/product-filters/StorefrontProductFilterCategoryTreeBranch.vue'
import { useProductCategories } from '~/composables/useProductCategories'
import { useShopProducts, type ShopProduct } from '~/composables/useShopProducts'
import { shopResultsCategoryFilterQueryKey } from '~/composables/useShopSearchNavigation'
import { useStorefrontContext } from '~/composables/useStorefrontContext'
import { defaultPriceRangeForCurrency, majorToMinor, minorToMajor, normalizeMoneyCurrency } from '~/utils/money'
import {
  getSelectableWheelSizeSpecificationGroups,
  isWheelSizeSpecificationFilterSlug,
  normalizeWheelSizeFilterAttributes,
  useProductSpecificationFilterOptions,
} from '~/composables/useProductSpecificationFilterOptions'
import type { ShopSearchFiltersPayload, ShopSearchPayload } from '~/composables/useShopSearchSheet'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: ShopSearchPayload]
}>()

interface ProductSpecificationFilterSelection {
  attributes: Record<string, string[]>
  ridingUses?: string[]
  unknownAxlePositions?: Array<'front' | 'rear'>
}

const categoriesWithProductFilterDefinitions = new Set(['wheelset', 'carbon-rim', 'hub', 'tire'])

const { t, locale } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const { fetchPublicShopProducts } = useShopProducts()
const { displayCurrency } = useStorefrontContext()
const { tree: productCategoryTree, categories, loading: categoriesLoading, error: categoryLoadError, loadCategories } = useProductCategories()
const selectedCategoryFilterSlug = ref('')
const selectedCategoryName = computed(() => categories.value.find(category => category.slug === selectedCategoryFilterSlug.value)?.name ?? '')
const popularProductSearchKeywords = computed(() => locale.value === 'zh_cn'
  ? ['碳纤维轮组', 'Gravel', '花鼓', '700C']
  : ['Carbon wheelset', 'Gravel', 'Hub', '700C'])
const { options, loading, error, load } = useProductSpecificationFilterOptions(selectedCategoryFilterSlug)
const filterSelection = ref<ProductSpecificationFilterSelection>({ attributes: {} })
const keywordQuery = ref('')
const defaultQuickSearchPriceRange = computed<[number, number]>(() => (
  defaultPriceRangeForCurrency(displayCurrency.value)
))
const quickSearchPriceMin = ref<number | string | null>(defaultQuickSearchPriceRange.value[0])
const quickSearchPriceMax = ref<number | string | null>(defaultQuickSearchPriceRange.value[1])
const readQuickSearchPriceRange = (): [number, number] => {
  const parsePriceInput = (value: unknown, fallback: number) => {
    if (value === null || value === undefined || String(value).trim() === '') return fallback
    const parsed = Number(value)
    return Number.isFinite(parsed) ? Math.max(0, Math.round(parsed)) : fallback
  }
  const fallback = defaultQuickSearchPriceRange.value
  const minimum = parsePriceInput(quickSearchPriceMin.value, fallback[0])
  const maximum = parsePriceInput(quickSearchPriceMax.value, fallback[1])

  return minimum <= maximum ? [minimum, maximum] : [maximum, minimum]
}
const normalizedQuickSearchPriceRange = computed(() => readQuickSearchPriceRange())
const quickSearchPriceSliderMaximum = computed(() => {
  const defaultMaximum = defaultQuickSearchPriceRange.value[1]
  const [minimum, maximum] = normalizedQuickSearchPriceRange.value
  return Math.max(defaultMaximum, minimum, maximum)
})
const quickSearchPriceStep = 10
const quickSearchPriceSliderTrackStyle = computed(() => {
  const [minimum, maximum] = normalizedQuickSearchPriceRange.value
  const sliderMaximum = quickSearchPriceSliderMaximum.value
  const minimumPosition = sliderMaximum > 0 ? (minimum / sliderMaximum) * 100 : 0
  const maximumPosition = sliderMaximum > 0 ? (maximum / sliderMaximum) * 100 : 100

  return {
    '--price-range-minimum-position': `${minimumPosition}%`,
    '--price-range-maximum-position': `${maximumPosition}%`,
  }
})
const quickSearchPriceRangeHasChanged = computed(() => {
  const currentRange = normalizedQuickSearchPriceRange.value
  const defaultRange = defaultQuickSearchPriceRange.value
  return currentRange[0] !== defaultRange[0] || currentRange[1] !== defaultRange[1]
})
const keywordSuggestionProducts = ref<ShopProduct[]>([])
const keywordSuggestionsLoading = ref(false)
const keywordSuggestionsError = ref(false)
const keywordSuggestionsSearchCompleted = ref(false)
const keywordSuggestionsDismissed = ref(false)
const keywordSearchAreaRef = ref<HTMLElement | null>(null)
const showKeywordSuggestions = computed(() => (
  keywordQuery.value.trim().length >= 2
  && !keywordSuggestionsDismissed.value
  && (keywordSuggestionsLoading.value || keywordSuggestionsSearchCompleted.value)
))

const normalizeQuickSearchPriceInputs = () => {
  const [minimum, maximum] = readQuickSearchPriceRange()
  quickSearchPriceMin.value = minimum
  quickSearchPriceMax.value = maximum
}

const updateQuickSearchPriceMinimumFromSlider = (event: Event) => {
  const slider = event.target
  if (!(slider instanceof HTMLInputElement)) return

  const [, maximum] = normalizedQuickSearchPriceRange.value
  quickSearchPriceMin.value = Math.min(Number(slider.value), maximum)
}

const updateQuickSearchPriceMaximumFromSlider = (event: Event) => {
  const slider = event.target
  if (!(slider instanceof HTMLInputElement)) return

  const [minimum] = normalizedQuickSearchPriceRange.value
  quickSearchPriceMax.value = Math.max(Number(slider.value), minimum)
}
const documentBodyElement = ref<HTMLElement | null>(null)
const isDocumentBodyScrollLocked = useScrollLock(documentBodyElement)
const closeButtonRef = ref<HTMLButtonElement | null>(null)
const filterContentRef = ref<HTMLElement | null>(null)
const categoryPickerHeadingRef = ref<HTMLElement | null>(null)
const selectedCategoryHeadingRef = ref<HTMLElement | null>(null)
const isSelectingCategory = ref(true)
const isInitializing = ref(false)
let dialogInitializationSequence = 0
const categorySelectionConfirmationDelayMs = 220
let categorySelectionTransitionSequence = 0
let categorySelectionTransitionTimer: ReturnType<typeof setTimeout> | null = null
const ridingUseOptions = computed(() => selectedCategoryFilterSlug.value === 'hub' ? [] : options.value?.ridingUses || [])
const wheelSizeSpecificationGroups = computed(() => getSelectableWheelSizeSpecificationGroups(options.value))

onClickOutside(keywordSearchAreaRef, () => {
  keywordSuggestionsDismissed.value = true
})

watch([keywordQuery, quickSearchPriceMin, quickSearchPriceMax], ([rawQuery], _previousValues, onCleanup) => {
  const query = rawQuery.trim()
  keywordSuggestionProducts.value = []
  keywordSuggestionsError.value = false
  keywordSuggestionsSearchCompleted.value = false
  keywordSuggestionsDismissed.value = false

  if (query.length < 2) {
    keywordSuggestionsLoading.value = false
    return
  }

  keywordSuggestionsLoading.value = true
  const requestController = new AbortController()
  const [priceMinimum, priceMaximum] = readQuickSearchPriceRange()
  const debounceTimer = setTimeout(() => {
    void fetchPublicShopProducts({
      keyword: query,
      page: 1,
      page_size: 5,
      status: 'active',
      price_min_minor: majorToMinor(priceMinimum, displayCurrency.value),
      price_max_minor: majorToMinor(priceMaximum, displayCurrency.value),
      price_currency: displayCurrency.value,
    }, { signal: requestController.signal })
      .then((result) => {
        if (!requestController.signal.aborted) {
          keywordSuggestionProducts.value = result.items.slice(0, 5)
        }
      })
      .catch(() => {
        if (!requestController.signal.aborted) keywordSuggestionsError.value = true
      })
      .finally(() => {
        if (requestController.signal.aborted) return
        keywordSuggestionsLoading.value = false
        keywordSuggestionsSearchCompleted.value = true
      })
  }, 220)

  onCleanup(() => {
    clearTimeout(debounceTimer)
    requestController.abort()
  })
})

const cancelCategorySelectionTransition = () => {
  categorySelectionTransitionSequence += 1
  if (categorySelectionTransitionTimer === null) return
  clearTimeout(categorySelectionTransitionTimer)
  categorySelectionTransitionTimer = null
}

onMounted(() => {
  documentBodyElement.value = document.body
  isDocumentBodyScrollLocked.value = props.open
})

watch(() => props.open, (isOpen) => {
  isDocumentBodyScrollLocked.value = isOpen
  if (!isOpen) cancelCategorySelectionTransition()
})

onBeforeUnmount(() => {
  cancelCategorySelectionTransition()
  isDocumentBodyScrollLocked.value = false
})

const hasAvailableFilterSections = computed(() => Boolean(
  wheelSizeSpecificationGroups.value.length
  || ridingUseOptions.value.length
  || options.value?.specifications.some(specification => (
    !isWheelSizeSpecificationFilterSlug(specification.slug)
    && (specification.values.length > 0 || specification.options.length > 0)
  )),
))

watch(isSelectingCategory, (showCategoryPicker) => {
  if (filterContentRef.value) filterContentRef.value.scrollTop = 0
  void nextTick(focusCurrentFilterStageHeading)
}, { flush: 'post' })

const focusCurrentFilterStageHeading = () => {
  const heading = isSelectingCategory.value ? categoryPickerHeadingRef.value : selectedCategoryHeadingRef.value
  heading?.focus({ preventScroll: true })
}

const firstRouteQueryValue = (value: unknown): string => (
  Array.isArray(value) ? String(value[0] || '') : String(value || '')
)

const readCurrentRouteFilterSelection = (loadedOptions = options.value): ProductSpecificationFilterSelection => {
  const allowedFilterSlugs = new Set(loadedOptions?.specifications
    .filter(specification => !isWheelSizeSpecificationFilterSlug(specification.slug) || loadedOptions.wheelSizeOptions.length)
    .map(specification => specification.slug))
  const rawAttributes = firstRouteQueryValue(route.query.attributes)
  let attributes: Record<string, string[]> = {}
  if (rawAttributes) {
    try {
      const parsed = JSON.parse(rawAttributes)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
        attributes = Object.fromEntries(Object.entries(parsed).flatMap(([slug, rawValues]) => {
          if (!allowedFilterSlugs.has(slug)) return []
          const values = Array.isArray(rawValues)
            ? rawValues.map(value => String(value || '').trim()).filter(Boolean)
            : typeof rawValues === 'string' && rawValues.trim()
              ? [rawValues.trim()]
              : []
          return values.length ? [[slug, values]] : []
        }))
      }
    } catch {
      attributes = {}
    }
  }

  const rawRidingUses = Array.isArray(route.query.riding_use)
    ? route.query.riding_use
    : [route.query.riding_use]
  const availableRidingUseCodes = new Set(
    ridingUseOptions.value.map(option => option.code),
  )
  const selectedRidingUses = Array.from(new Set(rawRidingUses
    .flatMap(value => String(value || '').split(','))
    .map(value => value.trim())
    .filter(code => code && availableRidingUseCodes.has(code))))
  return {
    attributes: normalizeWheelSizeFilterAttributes(attributes, loadedOptions?.wheelSizeOptions || []),
    ...(selectedRidingUses.length ? { ridingUses: selectedRidingUses } : {}),
  }
}

const readCurrentRouteQuickSearchPriceRange = (): [number, number] | null => {
  const rawMinimum = firstRouteQueryValue(route.query.price_min_minor)
  const rawMaximum = firstRouteQueryValue(route.query.price_max_minor)
  const currency = normalizeMoneyCurrency(
    firstRouteQueryValue(route.query.price_currency),
    displayCurrency.value,
  )
  const minimumMinor = Number(rawMinimum)
  const maximumMinor = Number(rawMaximum)

  if (!rawMinimum || !rawMaximum || currency !== displayCurrency.value) return null
  if (!Number.isFinite(minimumMinor) || !Number.isFinite(maximumMinor)) return null

  const minimum = Math.round(minorToMajor(Math.max(0, Math.min(minimumMinor, maximumMinor)), currency))
  const maximum = Math.round(minorToMajor(Math.max(minimumMinor, maximumMinor), currency))
  return [minimum, maximum]
}

const resetFilters = () => {
  cancelCategorySelectionTransition()
  keywordQuery.value = ''
  quickSearchPriceMin.value = defaultQuickSearchPriceRange.value[0]
  quickSearchPriceMax.value = defaultQuickSearchPriceRange.value[1]
  selectedCategoryFilterSlug.value = ''
  filterSelection.value = { attributes: {}, unknownAxlePositions: [] }
  isSelectingCategory.value = true
}

const selectProductFilterCategory = (categorySlug: string) => {
  if (!categoriesWithProductFilterDefinitions.has(categorySlug)) return
  cancelCategorySelectionTransition()
  const transitionSequence = categorySelectionTransitionSequence
  if (selectedCategoryFilterSlug.value !== categorySlug) {
    filterSelection.value = { attributes: {}, unknownAxlePositions: [] }
    selectedCategoryFilterSlug.value = categorySlug
    void load()
  } else if (!options.value && !loading.value) {
    void load()
  }
  categorySelectionTransitionTimer = setTimeout(() => {
    categorySelectionTransitionTimer = null
    if (transitionSequence !== categorySelectionTransitionSequence || !props.open) return
    isSelectingCategory.value = false
  }, categorySelectionConfirmationDelayMs)
}

const closeDialog = () => {
  emit('close')
}

const submitKeywordSearch = (rawKeyword = keywordQuery.value) => {
  const query = rawKeyword.trim()
  if (!query && !quickSearchPriceRangeHasChanged.value) return

  emit('submit', {
    query,
    filters: {
      priceRange: readQuickSearchPriceRange(),
      currency: displayCurrency.value,
      attributes: {},
    },
  })
}

const selectKeywordProductSuggestion = async (product: ShopProduct) => {
  const productUrl = String(product.url || '').trim()
  if (!productUrl) return

  emit('close')
  await navigateTo(localePath(productUrl))
}

const submitProductFilter = () => {
  if (isSelectingCategory.value || !selectedCategoryFilterSlug.value || isInitializing.value) return
  const attributes = normalizeWheelSizeFilterAttributes(
    filterSelection.value.attributes,
    options.value?.wheelSizeOptions || [],
  )
  const filters: ShopSearchFiltersPayload = {
    priceRange: readQuickSearchPriceRange(),
    currency: displayCurrency.value,
    attributes: Object.fromEntries(Object.entries(attributes)
      .filter(([, values]) => values.length)
      .map(([slug, values]) => [slug, [...values]])),
    ...(filterSelection.value.ridingUses?.length ? { ridingUse: [...filterSelection.value.ridingUses] } : {}),
  }
  emit('submit', {
    query: '',
    filters,
    productCategorySlugs: [selectedCategoryFilterSlug.value],
  })
}

watch(defaultQuickSearchPriceRange, (range, previousRange) => {
  if (!previousRange) return
  const currentRange = readQuickSearchPriceRange()
  if (currentRange[0] === previousRange[0] && currentRange[1] === previousRange[1]) {
    quickSearchPriceMin.value = range[0]
    quickSearchPriceMax.value = range[1]
  }
})

watch(
  [() => props.open, locale],
  async ([isOpen]) => {
    const initializationSequence = ++dialogInitializationSequence
    if (!isOpen) {
      isInitializing.value = false
      keywordQuery.value = ''
      keywordSuggestionProducts.value = []
      keywordSuggestionsLoading.value = false
      keywordSuggestionsSearchCompleted.value = false
      return
    }

    isInitializing.value = true
    cancelCategorySelectionTransition()
    resetFilters()

    try {
      await nextTick()
      if (initializationSequence !== dialogInitializationSequence) return
      closeButtonRef.value?.focus()

      const categories = await loadCategories()
      if (initializationSequence !== dialogInitializationSequence) return

      if (route.path === localePath('/shop') && !route.query.product_category) {
        const routePriceRange = readCurrentRouteQuickSearchPriceRange()
        if (routePriceRange) {
          quickSearchPriceMin.value = routePriceRange[0]
          quickSearchPriceMax.value = routePriceRange[1]
        }

        if (selectedCategoryFilterSlug.value) return
        const categorySlug = route.query[shopResultsCategoryFilterQueryKey]
        if (typeof categorySlug !== 'string' || !categoriesWithProductFilterDefinitions.has(categorySlug)) return
        if (!categories.some(category => category.slug === categorySlug)) return

        selectedCategoryFilterSlug.value = categorySlug
        isSelectingCategory.value = false
        const loadedOptions = await load()
        if (loadedOptions && initializationSequence === dialogInitializationSequence && selectedCategoryFilterSlug.value === categorySlug) {
          filterSelection.value = readCurrentRouteFilterSelection(loadedOptions)
        }
      }
    } finally {
      if (initializationSequence === dialogInitializationSequence) {
        isInitializing.value = false
      }
    }
  },
  { immediate: true, flush: 'post' },
)

</script>

<style scoped>
.header-wheelset-rim-and-hub-filter-backdrop {
  position: fixed;
  inset: 0;
  z-index: 14500;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  overflow: hidden;
  padding: calc(var(--site-header-overlay-offset, 64px) + 1rem) 1rem 1.5rem;
  background: rgba(12, 22, 32, 0.48);
  backdrop-filter: blur(8px);
}

.header-wheelset-rim-and-hub-filter-dialog {
  box-sizing: border-box;
  display: flex;
  width: min(100%, 64rem);
  height: min(82vh, 56rem);
  height: min(82svh, 56rem);
  max-height: calc(100vh - var(--site-header-overlay-offset, 64px) - 2.5rem);
  max-height: calc(100svh - var(--site-header-overlay-offset, 64px) - 2.5rem);
  flex-direction: column;
  overflow: hidden;
  border: 1px solid rgba(20, 32, 43, 0.14);
  border-radius: 1.25rem;
  background: var(--tz-card-surface, #fff);
  color: var(--tz-text-primary, #18212b);
  box-shadow: 0 28px 90px rgba(8, 18, 28, 0.3);
}

.header-wheelset-rim-and-hub-filter-header {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.9rem;
  padding: 0.45rem 1.4rem 0.4rem;
  background: rgba(15, 23, 42, 0.035);
  border-bottom: 1px solid rgba(20, 32, 43, 0.08);
}

.header-wheelset-rim-and-hub-filter-icon {
  display: inline-flex;
  width: 2.25rem;
  height: 2.25rem;
  flex: 0 0 2.25rem;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(5, 150, 105, 0.16);
  border-radius: 0.95rem;
  background: rgba(5, 150, 105, 0.08);
  color: #059669;
}

.header-wheelset-rim-and-hub-filter-icon :deep(svg) {
  width: 1.1rem;
  height: 1.1rem;
}

.header-wheelset-rim-and-hub-filter-heading {
  min-width: 0;
  flex: 1;
}

.header-wheelset-rim-and-hub-filter-heading h2 {
  margin: 0;
  color: var(--tz-text-primary, #18212b);
  font-size: 1.08rem;
  font-weight: 720;
  line-height: 1.3;
}

.header-wheelset-rim-and-hub-filter-heading p {
  margin: 0.28rem 0 0;
  color: var(--tz-text-muted, #77818c);
  font-size: 0.82rem;
  line-height: 1.4;
}

.header-wheelset-rim-and-hub-filter-close {
  flex: 0 0 auto;
}

.header-wheelset-rim-and-hub-filter-content {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 1rem;
  overflow-y: auto;
  scrollbar-gutter: stable;
  padding: 1.2rem 3px;
  overscroll-behavior: contain;
}

.header-wheelset-rim-and-hub-filter-keyword-card,
.header-wheelset-rim-and-hub-filter-specification-card {
  min-width: 0;
  padding: 1.1rem;
  border: 1px solid rgba(20, 32, 43, 0.14);
  border-radius: 1rem;
  background: var(--tz-card-surface, #fff);
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.055), 0 12px 28px rgba(15, 23, 42, 0.075);
}

.header-wheelset-rim-and-hub-filter-keyword-card {
  border-color: color-mix(in srgb, var(--tz-site-accent) 18%, var(--tz-border-subtle));
  background: color-mix(in srgb, var(--tz-site-accent) 2%, var(--tz-card-surface));
}

.header-wheelset-rim-and-hub-filter-specification-card {
  border-color: color-mix(in srgb, var(--tz-text-secondary) 18%, var(--tz-border-subtle));
  background: color-mix(in srgb, var(--tz-text-primary) 2%, var(--tz-card-surface));
}

.header-wheelset-rim-and-hub-filter-keyword-card > h3,
.header-wheelset-rim-and-hub-filter-specification-heading h3 {
  margin: 0;
  color: var(--tz-text-primary, #18212b);
  font-size: 1rem;
  font-weight: 720;
  line-height: 1.35;
}

.header-wheelset-rim-and-hub-filter-specification-options {
  margin-inline: -1.1rem;
}

.header-wheelset-rim-and-hub-filter-keyword-form {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 0.65rem;
  margin-top: 0.8rem;
}

.header-wheelset-rim-and-hub-filter-keyword-search-area {
  position: relative;
  z-index: 20;
  min-width: 0;
}

.header-wheelset-rim-and-hub-filter-keyword-field {
  box-sizing: border-box;
  display: flex;
  min-height: 2.5rem;
  align-items: center;
  gap: 0.7rem;
  padding: 0 0.9rem;
  border: 1px solid rgba(20, 32, 43, 0.14);
  border-radius: 0.85rem;
  background: var(--tz-surface-subtle, #f8fafb);
  color: var(--tz-text-muted, #77818c);
}

.header-wheelset-rim-and-hub-filter-keyword-field:focus-within {
  border-color: rgba(5, 150, 105, 0.65);
  box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.1);
}

.header-wheelset-rim-and-hub-filter-keyword-field :deep(svg) {
  width: 1.05rem;
  height: 1.05rem;
  flex: 0 0 auto;
}

.header-wheelset-rim-and-hub-filter-keyword-field input {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  height: 2.35rem;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--tz-text-primary, #18212b);
  font: inherit;
  font-size: 0.92rem;
}

.header-wheelset-rim-and-hub-filter-keyword-field input::placeholder {
  color: var(--tz-text-muted, #77818c);
}

.header-wheelset-rim-and-hub-filter-keyword-suggestions {
  position: absolute;
  z-index: 30;
  inset-inline: 0;
  top: calc(100% + 0.35rem);
  max-height: min(18rem, 42vh);
  overflow-y: auto;
  border: 1px solid var(--tz-border-strong, #cbd5e1);
  border-radius: 0.8rem;
  background: var(--tz-card-surface, #fff);
  box-shadow: 0 14px 34px rgba(15, 23, 42, 0.18);
  scrollbar-gutter: stable;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-state {
  padding: 0.8rem 0.9rem;
  color: var(--tz-text-muted, #77818c);
  font-size: 0.84rem;
  line-height: 1.4;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion {
  display: flex;
  width: 100%;
  min-height: 3.7rem;
  align-items: center;
  gap: 0.7rem;
  padding: 0.5rem 0.7rem;
  border: 0;
  border-bottom: 1px solid var(--tz-border-subtle, #e2e8f0);
  background: transparent;
  color: var(--tz-text-primary, #18212b);
  text-align: start;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion:last-child {
  border-bottom: 0;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion:hover,
.header-wheelset-rim-and-hub-filter-keyword-suggestion:focus-visible {
  outline: none;
  background: var(--tz-surface-subtle, #f2f5f6);
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-image {
  display: grid;
  width: 2.7rem;
  height: 2.7rem;
  flex: 0 0 2.7rem;
  place-items: center;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle, #e2e8f0);
  border-radius: 0.55rem;
  background: var(--tz-surface-subtle, #f2f5f6);
  color: var(--tz-text-muted, #77818c);
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-image :deep(svg) {
  width: 1.2rem;
  height: 1.2rem;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-copy {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 0.18rem;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-copy span:first-child {
  overflow: hidden;
  font-size: 0.86rem;
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-sku {
  color: var(--tz-text-muted, #77818c);
  font-size: 0.74rem;
}

.header-wheelset-rim-and-hub-filter-keyword-suggestion-price {
  flex: 0 0 auto;
  color: #047857;
  font-size: 0.82rem;
  font-weight: 700;
  white-space: nowrap;
}

.header-wheelset-rim-and-hub-filter-keyword-submit {
  box-sizing: border-box;
  min-width: 7.5rem;
  min-height: 2.5rem;
  padding: 0.25rem 0.85rem;
  border: 0;
  border-radius: 999px;
  background: #059669;
  color: #fff;
  font-size: 0.88rem;
  font-weight: 720;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-keyword-submit:disabled {
  cursor: default;
  opacity: 0.55;
}

.header-wheelset-rim-and-hub-filter-price-range {
  display: grid;
  grid-template-columns: auto minmax(5.2rem, 7rem) minmax(5rem, 1fr) minmax(5.2rem, 7rem);
  align-items: center;
  gap: 0.55rem;
  margin-top: 0.7rem;
}

.header-wheelset-rim-and-hub-filter-price-heading {
  display: inline-flex;
  width: fit-content;
  align-items: center;
  gap: 0.4rem;
  color: var(--tz-text-secondary, #536273);
  font-size: 0.78rem;
  font-weight: 750;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  white-space: nowrap;
}

.header-wheelset-rim-and-hub-filter-price-currency {
  border: 1px solid rgba(5, 150, 105, 0.28);
  border-radius: 999px;
  padding: 0.12rem 0.38rem;
  background: rgba(5, 150, 105, 0.08);
  color: var(--tz-text-primary, #18212b);
  font-size: 0.76rem;
  letter-spacing: 0.02em;
}

.header-wheelset-rim-and-hub-filter-price-field {
  display: flex;
  min-width: 0;
  min-height: 2.4rem;
  align-items: center;
  gap: 0.35rem;
  border: 1px solid rgba(20, 32, 43, 0.1);
  border-radius: 0.7rem;
  padding: 0.2rem 0.55rem;
  background: var(--tz-surface-subtle, #f8fafb);
  color: var(--tz-text-secondary, #536273);
  font-size: 0.76rem;
  white-space: nowrap;
}

.header-wheelset-rim-and-hub-filter-price-field input {
  width: 100%;
  min-width: 0;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--tz-text-primary, #18212b);
  font: inherit;
  font-size: 0.88rem;
}

.header-wheelset-rim-and-hub-filter-price-slider {
  position: relative;
  min-width: 0;
  height: 2.4rem;
  touch-action: pan-y;
}

.header-wheelset-rim-and-hub-filter-price-slider::before {
  position: absolute;
  top: 50%;
  right: 0;
  left: 0;
  height: 0.28rem;
  border-radius: 999px;
  background: linear-gradient(
    to right,
    #dbe3e8 0%,
    #dbe3e8 var(--price-range-minimum-position),
    #059669 var(--price-range-minimum-position),
    #059669 var(--price-range-maximum-position),
    #dbe3e8 var(--price-range-maximum-position),
    #dbe3e8 100%
  );
  content: '';
  transform: translateY(-50%);
}

.header-wheelset-rim-and-hub-filter-price-slider-input {
  position: absolute;
  z-index: 2;
  inset: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  appearance: none;
  background: transparent;
  pointer-events: none;
}

.header-wheelset-rim-and-hub-filter-price-slider-input--maximum {
  z-index: 3;
}

.header-wheelset-rim-and-hub-filter-price-slider-input::-webkit-slider-runnable-track {
  height: 0.28rem;
  background: transparent;
}

.header-wheelset-rim-and-hub-filter-price-slider-input::-moz-range-track {
  height: 0.28rem;
  background: transparent;
}

.header-wheelset-rim-and-hub-filter-price-slider-input::-webkit-slider-thumb {
  width: 1rem;
  height: 1rem;
  margin-top: -0.36rem;
  appearance: none;
  border: 2px solid #059669;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.18);
  cursor: grab;
  pointer-events: auto;
}

.header-wheelset-rim-and-hub-filter-price-slider-input::-moz-range-thumb {
  width: 0.72rem;
  height: 0.72rem;
  border: 2px solid #059669;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 4px rgba(15, 23, 42, 0.18);
  cursor: grab;
  pointer-events: auto;
}

.header-wheelset-rim-and-hub-filter-price-slider-input:focus-visible::-webkit-slider-thumb {
  outline: 3px solid rgba(5, 150, 105, 0.22);
  outline-offset: 2px;
}

.header-wheelset-rim-and-hub-filter-price-slider-input:focus-visible::-moz-range-thumb {
  outline: 3px solid rgba(5, 150, 105, 0.22);
  outline-offset: 2px;
}

.header-wheelset-rim-and-hub-filter-keywords {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.55rem;
  margin-top: 0.75rem;
}

.header-wheelset-rim-and-hub-filter-keyword {
  box-sizing: border-box;
  min-width: 0;
  min-height: 2.1rem;
  padding: 0.2rem 0.55rem;
  overflow: hidden;
  border: 1px solid rgba(5, 150, 105, 0.22);
  border-radius: 999px;
  background: rgba(5, 150, 105, 0.06);
  color: #047857;
  font-size: 0.8rem;
  font-weight: 660;
  text-overflow: ellipsis;
  white-space: nowrap;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-keyword:hover {
  border-color: rgba(5, 150, 105, 0.5);
  background: rgba(5, 150, 105, 0.13);
}

.header-wheelset-rim-and-hub-filter-keyword:focus-visible,
.header-wheelset-rim-and-hub-filter-keyword-submit:focus-visible {
  outline: 2px solid #059669;
  outline-offset: 2px;
}

.header-wheelset-rim-and-hub-filter-category-bar {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.8rem;
  padding: 0.25rem clamp(0.9rem, 3vw, 1.4rem);
  border-bottom: 1px solid rgba(20, 32, 43, 0.08);
}

.header-wheelset-rim-and-hub-filter-category-bar h4 {
  margin: 0;
  color: var(--tz-text-primary, #18212b);
  font-size: 0.95rem;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.header-wheelset-rim-and-hub-filter-category-tree-card {
  margin: 0.25rem -0.75rem 0;
  padding: 0.8rem 0.9rem;
  border: 1px solid var(--tz-border-strong, #cbd5e1);
  border-radius: 0.9rem;
  background: #f1f5f9;
}

.header-wheelset-rim-and-hub-filter-back {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  gap: 0.45rem;
  padding: 0.35rem 0.3rem;
  border: 0;
  background: transparent;
  color: #047857;
  font-size: 0.83rem;
  font-weight: 680;
  text-align: start;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-back :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.header-wheelset-rim-and-hub-filter-state {
  display: flex;
  min-height: 9rem;
  align-items: center;
  justify-content: center;
  gap: 0.65rem;
  color: var(--tz-text-secondary, #637080);
  font-size: 0.9rem;
}

.header-wheelset-rim-and-hub-filter-state :deep(svg) {
  width: 1.1rem;
  height: 1.1rem;
  color: #059669;
}

.header-wheelset-rim-and-hub-filter-state--error {
  flex-direction: column;
  gap: 0.85rem;
  color: #a53434;
}

.header-wheelset-rim-and-hub-filter-retry {
  min-height: 2.4rem;
  padding: 0.4rem 0.85rem;
  border: 1px solid rgba(5, 150, 105, 0.32);
  border-radius: 0.7rem;
  background: rgba(5, 150, 105, 0.08);
  color: #047857;
  font-size: 0.85rem;
  font-weight: 700;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-footer {
  display: flex;
  min-height: 4.1rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.8rem;
  padding: 0.65rem 1.4rem;
  border-top: 1px solid rgba(20, 32, 43, 0.08);
  background: var(--tz-card-surface, #fff);
}

.header-wheelset-rim-and-hub-filter-reset {
  min-height: 2.65rem;
  padding: 0.4rem 0.75rem;
  border: 0;
  border-radius: 0.65rem;
  background: transparent;
  color: var(--tz-text-secondary, #637080);
  font-size: 0.86rem;
  font-weight: 650;
  cursor: pointer;
}

.header-wheelset-rim-and-hub-filter-reset:disabled {
  color: var(--tz-text-muted, #77818c);
  cursor: default;
  opacity: 0.6;
}

.header-wheelset-rim-and-hub-filter-submit {
  display: inline-flex;
  min-height: 2.8rem;
  align-items: center;
  justify-content: center;
  gap: 0.55rem;
  padding: 0.45rem 1rem;
  border: 0;
  border-radius: 999px;
  background: #059669;
  color: #fff;
  font-size: 0.88rem;
  font-weight: 720;
  cursor: pointer;
  transition: background-color 160ms ease, opacity 160ms ease;
}

.header-wheelset-rim-and-hub-filter-submit:hover:not(:disabled) {
  background: #047857;
}

.header-wheelset-rim-and-hub-filter-submit:disabled {
  cursor: default;
  opacity: 0.48;
}

.header-wheelset-rim-and-hub-filter-submit :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.header-product-filter-stage-enter-active,
.header-product-filter-stage-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.header-product-filter-stage-enter-from {
  opacity: 0;
  transform: translateX(1.25rem);
}

.header-product-filter-stage-leave-to {
  opacity: 0;
  transform: translateX(-0.5rem);
}

@media (prefers-reduced-motion: reduce) {
  .header-product-filter-stage-enter-active,
  .header-product-filter-stage-leave-active {
    transition-duration: 1ms;
  }
}

.header-wheelset-rim-and-hub-filter-enter-active,
.header-wheelset-rim-and-hub-filter-leave-active {
  transition: opacity 160ms ease-out;
}

.header-wheelset-rim-and-hub-filter-enter-active .header-wheelset-rim-and-hub-filter-dialog,
.header-wheelset-rim-and-hub-filter-leave-active .header-wheelset-rim-and-hub-filter-dialog {
  transition: transform 280ms ease-in-out, opacity 280ms ease-in-out;
}

.header-wheelset-rim-and-hub-filter-enter-from,
.header-wheelset-rim-and-hub-filter-leave-to {
  opacity: 0;
}

.header-wheelset-rim-and-hub-filter-enter-from .header-wheelset-rim-and-hub-filter-dialog,
.header-wheelset-rim-and-hub-filter-leave-to .header-wheelset-rim-and-hub-filter-dialog {
  transform: translateY(-0.6rem) scale(0.99);
  opacity: 0;
}

@media (max-width: 767px) {
  .header-wheelset-rim-and-hub-filter-backdrop {
    align-items: stretch;
    justify-content: flex-start;
    padding: var(--tz-safe-area-top, 0px) 0 0;
    background: rgb(15 23 42 / 0.2);
    backdrop-filter: blur(4px);
  }

  .header-wheelset-rim-and-hub-filter-backdrop .header-wheelset-rim-and-hub-filter-dialog {
    box-sizing: border-box;
    width: 85vw;
    height: var(--tz-mobile-safe-viewport-height, 100dvh);
    max-height: var(--tz-mobile-safe-viewport-height, 100dvh);
    align-self: flex-start;
    border-color: var(--tz-border-subtle, #e2e8f0);
    border-radius: 0 1rem 1rem 0;
    box-shadow: 0 4px 12px rgba(15, 23, 42, 0.14);
  }

  .header-wheelset-rim-and-hub-filter-enter-from .header-wheelset-rim-and-hub-filter-dialog,
  .header-wheelset-rim-and-hub-filter-leave-to .header-wheelset-rim-and-hub-filter-dialog {
    transform: translateX(-100%);
  }

  .header-wheelset-rim-and-hub-filter-header {
    gap: 0.65rem;
    padding: 0.35rem 0.9rem 0.3rem;
  }

  .header-wheelset-rim-and-hub-filter-icon {
    width: 2rem;
    height: 2rem;
    flex-basis: 2rem;
  }

  .header-wheelset-rim-and-hub-filter-heading h2 {
    font-size: 1rem;
  }

  .header-wheelset-rim-and-hub-filter-heading p {
    font-size: 0.75rem;
  }

  .header-wheelset-rim-and-hub-filter-content {
    gap: 0.75rem;
    padding: 1rem 3px;
  }

  .header-wheelset-rim-and-hub-filter-keyword-card,
  .header-wheelset-rim-and-hub-filter-specification-card {
    padding: 0.85rem;
  }

  .header-wheelset-rim-and-hub-filter-specification-options {
    margin-inline: -0.85rem;
  }

  .header-wheelset-rim-and-hub-filter-category-tree-card {
    margin-inline: -0.5rem;
    padding: 0.65rem 0.7rem;
  }

  .header-wheelset-rim-and-hub-filter-keywords {
    display: flex;
    flex-wrap: nowrap;
    gap: 0.45rem;
    overflow-x: auto;
    overscroll-behavior-inline: contain;
    scrollbar-width: none;
    -webkit-overflow-scrolling: touch;
  }

  .header-wheelset-rim-and-hub-filter-keywords::-webkit-scrollbar {
    display: none;
  }

  .header-wheelset-rim-and-hub-filter-keyword {
    flex: 0 0 auto;
    min-width: max-content;
  }

  .header-wheelset-rim-and-hub-filter-keyword-form {
    gap: 0.45rem;
  }

  .header-wheelset-rim-and-hub-filter-keyword-suggestions {
    max-height: min(14rem, 36vh);
  }

  .header-wheelset-rim-and-hub-filter-keyword-submit {
    min-width: 6.5rem;
    padding-inline: 0.75rem;
    font-size: 0.82rem;
  }

  .header-wheelset-rim-and-hub-filter-price-range {
    grid-template-columns: auto minmax(4.7rem, 1fr) minmax(1.5rem, 0.8fr) minmax(4.7rem, 1fr);
    gap: 0.3rem;
  }

  .header-wheelset-rim-and-hub-filter-price-field {
    gap: 0.25rem;
    padding-inline: 0.4rem;
    font-size: 0.7rem;
  }

  .header-wheelset-rim-and-hub-filter-price-field input {
    font-size: 0.8rem;
  }

  .header-wheelset-rim-and-hub-filter-footer {
    gap: 0.5rem;
    padding: 0.55rem 0.75rem calc(0.55rem + env(safe-area-inset-bottom));
  }

  .header-wheelset-rim-and-hub-filter-submit {
    flex: 1 1 auto;
    padding-inline: 0.7rem;
    font-size: 0.82rem;
  }
}
</style>

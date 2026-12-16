<template>
  <div
    class="home-ride-category-strip__group"
    :class="{ 'home-ride-category-strip__group--mobile-category-card-swipe-peek': props.showMobileCategoryCardSwipePeek }"
  >
    <header class="home-ride-category-strip__group-header">
      <h2 v-if="parentCategory" :id="categoryHeadingId" class="home-ride-category-strip__heading">
        <NuxtLink
          :to="resolveHomeCategoryRoute(parentCategory)"
          class="home-ride-category-strip__parent-link"
          @click="emit('navigate')"
        >
          {{ parentCategory.name }}
        </NuxtLink>
      </h2>
      <span v-else class="home-ride-category-strip__skeleton-heading motion-safe:animate-pulse" />

      <div
        v-if="childCategories.length > 1"
        class="home-ride-category-strip__page-controls home-ride-category-strip__page-controls--hide-on-mobile"
        :class="{
          'home-ride-category-strip__page-controls--mobile-only': childCategories.length <= 3,
        }"
        role="group"
        :aria-labelledby="categoryHeadingId"
      >
        <button
          type="button"
          class="tz-directional-arrow tz-directional-arrow--compact"
          :aria-controls="categoryCardRowId"
          :aria-label="t('header.mobilePrimaryNavigation.previousCategories')"
          :disabled="!canGoToPreviousCategoryPage"
          @click="goToAdjacentCategoryPage(-1)"
        >
          <Icon name="lucide:chevron-left" aria-hidden="true" />
        </button>
        <div class="home-ride-category-strip__page-numbers">
          <button
            v-for="pageNumber in childCategories.length"
            :key="pageNumber"
            type="button"
            class="home-ride-category-strip__page-number"
            :aria-controls="categoryCardRowId"
            :aria-current="pageNumber === activeCategoryPage ? 'page' : undefined"
            @click="scrollToCategoryPage(pageNumber)"
          >
            {{ pageNumber }}
          </button>
        </div>
        <button
          type="button"
          class="tz-directional-arrow tz-directional-arrow--compact"
          :aria-controls="categoryCardRowId"
          :aria-label="t('header.mobilePrimaryNavigation.nextCategories')"
          :disabled="!canGoToNextCategoryPage"
          @click="goToAdjacentCategoryPage(1)"
        >
          <Icon name="lucide:chevron-right" aria-hidden="true" />
        </button>
      </div>
    </header>

    <div v-if="parentCategory && childCategories.length" class="home-ride-category-strip__cards-viewport">
      <ul
        :id="categoryCardRowId"
        ref="categoryCardRow"
        class="home-ride-category-strip__cards"
        :aria-labelledby="categoryHeadingId"
        @scroll.passive="updateCategoryPageAvailability"
      >
        <li
          v-for="childCategory in childCategories"
          :key="childCategory.id"
          class="home-ride-category-strip__item"
        >
          <NuxtLink
            :to="resolveHomeCategoryRoute(childCategory)"
            class="home-ride-category-strip__card"
            @click="emit('navigate')"
          >
            <span
              v-if="resolveCategoryImageSource(childCategory) && !failedCategoryImageIds.has(childCategory.id)"
              ref="categoryImageFrames"
              :data-category-image-id="childCategory.id"
              class="home-ride-category-strip__media"
              aria-hidden="true"
            >
              <StorefrontImage
                v-if="visibleCategoryImageIds.has(childCategory.id) || useNativeCategoryImageLoading"
                :src="resolveCategoryImageSource(childCategory)"
                preset="thumbnail"
                sizes="xs:100vw sm:100vw 767px:100vw md:16vw xl:16vw 2xl:16vw"
                :loading="useNativeCategoryImageLoading ? 'lazy' : 'eager'"
                fetchpriority="low"
                class="home-ride-category-strip__image"
                @error="handleCategoryImageError(childCategory)"
              />
            </span>
            <span class="home-ride-category-strip__name">{{ childCategory.name }}</span>
          </NuxtLink>
        </li>
      </ul>

      <div
        v-if="childCategories.length > 1"
        class="home-ride-category-strip__page-controls home-ride-category-strip__page-controls--mobile-image-overlay"
        role="group"
        :aria-labelledby="categoryHeadingId"
      >
        <button
          type="button"
          class="tz-directional-arrow tz-directional-arrow--compact"
          :aria-controls="categoryCardRowId"
          :aria-label="t('header.mobilePrimaryNavigation.previousCategories')"
          :disabled="!canGoToPreviousCategoryPage"
          @click="goToAdjacentCategoryPage(-1)"
        >
          <Icon name="lucide:chevron-left" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="tz-directional-arrow tz-directional-arrow--compact"
          :aria-controls="categoryCardRowId"
          :aria-label="t('header.mobilePrimaryNavigation.nextCategories')"
          :disabled="!canGoToNextCategoryPage"
          @click="goToAdjacentCategoryPage(1)"
        >
          <Icon name="lucide:chevron-right" aria-hidden="true" />
        </button>
      </div>
    </div>

    <div v-if="!parentCategory" class="home-ride-category-strip__cards home-ride-category-strip__cards--skeleton">
      <div v-for="card in 3" :key="card" class="home-ride-category-strip__item">
        <div class="home-ride-category-strip__card home-ride-category-strip__skeleton-card motion-safe:animate-pulse">
          <span class="home-ride-category-strip__skeleton-name" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, useTemplateRef, watch } from 'vue'
import { useIntersectionObserver } from '@vueuse/core'
import { useI18n, useLocalePath } from '#imports'
import StorefrontImage from '~/components/StorefrontImage.vue'
import type { ProductCategory } from '~/composables/useProductCategories'
import { getDefaultStorefrontProductCategoryImageUrl } from '~/utils/defaultStorefrontProductCategoryImages'

const props = withDefaults(defineProps<{
  parentCategory?: ProductCategory
  childCategories?: ProductCategory[]
  categoryGroupIdPrefix?: string
  showMobileCategoryCardSwipePeek?: boolean
}>(), {
  childCategories: () => [],
  categoryGroupIdPrefix: 'home-ride-category',
  showMobileCategoryCardSwipePeek: false,
})

const emit = defineEmits<{
  navigate: []
}>()

const { t } = useI18n()
const localePath = useLocalePath()
const categoryHeadingId = computed(() => props.parentCategory && `${props.categoryGroupIdPrefix}-heading-${props.parentCategory.id}`)
const categoryCardRowId = computed(() => props.parentCategory && `${props.categoryGroupIdPrefix}-cards-${props.parentCategory.id}`)
const categoryCardRow = ref<HTMLUListElement | null>(null)
const activeCategoryPage = ref(1)
const canGoToPreviousCategoryPage = ref(false)
const canGoToNextCategoryPage = ref(true)
const categoryImageVisibilityThreshold = 0.01
const categoryImageFrames = useTemplateRef<HTMLSpanElement[]>('categoryImageFrames')
const categoryImageObserverTargets = computed(() => categoryImageFrames.value ?? [])
const visibleCategoryImageIds = reactive(new Set<number>())
const useNativeCategoryImageLoading = ref(false)
const fallbackCategoryImageSources = reactive(new Map<number, string>())
const failedCategoryImageIds = reactive(new Set<number>())

// The viewport and the row's overflow clip both apply to each card.
const { isSupported: supportsCategoryImageIntersectionObserver } = useIntersectionObserver(
  categoryImageObserverTargets,
  (entries, observer) => {
    for (const entry of entries) {
      if (!entry.isIntersecting || entry.intersectionRatio < categoryImageVisibilityThreshold) continue
      const imageFrame = entry.target as HTMLSpanElement
      visibleCategoryImageIds.add(Number(imageFrame.dataset.categoryImageId))
      observer.unobserve(imageFrame)
    }
  },
  { threshold: categoryImageVisibilityThreshold },
)

onMounted(() => {
  useNativeCategoryImageLoading.value = !supportsCategoryImageIntersectionObserver.value
})

const resolveHomeCategoryRoute = (category: ProductCategory): string => (
  category.routePath || localePath({ path: '/shop', query: { product_category: category.slug } })
)

const resolveCategoryImageSource = (category: ProductCategory): string => (
  fallbackCategoryImageSources.get(category.id) || category.imageUrl
)

const handleCategoryImageError = (category: ProductCategory): void => {
  const currentSource = resolveCategoryImageSource(category)
  const fallbackSource = getDefaultStorefrontProductCategoryImageUrl(category.slug)

  if (fallbackSource && currentSource !== fallbackSource) {
    fallbackCategoryImageSources.set(category.id, fallbackSource)
    return
  }

  failedCategoryImageIds.add(category.id)
}

const updateCategoryPageAvailability = () => {
  const row = categoryCardRow.value
  if (!row?.clientWidth) return

  const scrollDistance = Math.abs(row.scrollLeft)
  const lastPageDistance = row.scrollWidth - row.clientWidth
  const cardGap = Number.parseFloat(getComputedStyle(row).columnGap) || 0
  activeCategoryPage.value = Math.round(scrollDistance / (row.clientWidth + cardGap)) + 1
  canGoToPreviousCategoryPage.value = scrollDistance > 2
  canGoToNextCategoryPage.value = scrollDistance < lastPageDistance - 2
}

const scrollToCategoryPage = (pageNumber: number) => {
  const row = categoryCardRow.value
  if (!row) return

  const rowStyle = getComputedStyle(row)
  const cardGap = Number.parseFloat(rowStyle.columnGap) || 0
  const pageWidth = row.clientWidth + cardGap
  const scrollDirection = rowStyle.direction === 'rtl' ? -1 : 1

  row.scrollTo({ left: (pageNumber - 1) * pageWidth * scrollDirection })
  updateCategoryPageAvailability()
}

const goToAdjacentCategoryPage = (pageDirection: -1 | 1) => {
  scrollToCategoryPage(activeCategoryPage.value + pageDirection)
}

watch(categoryCardRow, (row, _, onCleanup) => {
  if (!row) return

  updateCategoryPageAvailability()
  if (typeof ResizeObserver === 'undefined') return

  const rowResizeObserver = new ResizeObserver(updateCategoryPageAvailability)
  rowResizeObserver.observe(row)
  onCleanup(() => rowResizeObserver.disconnect())
}, { flush: 'post' })

watch(() => props.childCategories.length, updateCategoryPageAvailability, { flush: 'post' })
</script>

<style scoped>
.home-ride-category-strip__group {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-content: start;
  gap: 0.5rem;
}

.home-ride-category-strip__group-header {
  display: flex;
  min-height: 2rem;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.home-ride-category-strip__heading {
  min-width: 0;
  margin: 0;
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.25;
  overflow-wrap: anywhere;
}

.home-ride-category-strip__parent-link {
  display: inline-flex;
  min-height: 2rem;
  align-items: center;
  padding: 0.2rem 0.75rem;
  border: 1px solid var(--tz-border-strong);
  border-radius: 999px;
  background: var(--tz-card-surface);
  color: inherit;
}

.home-ride-category-strip__parent-link:hover,
.home-ride-category-strip__parent-link:focus-visible {
  border-color: var(--tz-site-accent);
  color: var(--tz-site-accent);
}

.home-ride-category-strip__page-controls {
  display: flex;
  flex: none;
  align-items: center;
  gap: 1.25rem;
}

.home-ride-category-strip__page-numbers {
  display: none;
}

.home-ride-category-strip__page-number {
  display: grid;
  min-width: 2rem;
  height: 2rem;
  place-items: center;
  padding-inline: 0.25rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 999px;
  background: var(--tz-card-surface);
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.home-ride-category-strip__page-number:hover {
  border-color: var(--tz-site-accent);
}

.home-ride-category-strip__page-number:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 1px;
}

.home-ride-category-strip__page-number[aria-current='page'] {
  border-color: var(--tz-action-primary);
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
}

.home-ride-category-strip__page-controls .tz-directional-arrow {
  border-color: transparent;
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
  box-shadow: 0 2px 5px rgb(15 23 42 / 0.18);
}

.home-ride-category-strip__page-controls .tz-directional-arrow:hover:not(:disabled) {
  border-color: var(--tz-action-primary-hover);
  background: var(--tz-action-primary-hover);
  box-shadow: 0 3px 9px rgb(15 23 42 / 0.24);
}

.home-ride-category-strip__page-controls .tz-directional-arrow:disabled {
  background: transparent;
  color: var(--tz-text-muted);
  box-shadow: none;
  cursor: default;
  opacity: 1;
}

.home-ride-category-strip__page-controls:dir(rtl) :deep(svg) {
  transform: scaleX(-1);
}

.home-ride-category-strip__cards {
  --home-category-card-gap: 0.5rem;
  --home-category-visible-cards: 1;
  --home-category-card-step: calc((100% + var(--home-category-card-gap)) / var(--home-category-visible-cards));
  display: flex;
  flex-wrap: nowrap;
  gap: var(--home-category-card-gap);
  margin: 0;
  padding: 0;
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scrollbar-width: none;
  scroll-snap-type: x mandatory;
  list-style: none;
}

.home-ride-category-strip__cards-viewport {
  position: relative;
  min-width: 0;
}

.home-ride-category-strip__page-controls--mobile-image-overlay {
  display: none;
}

.home-ride-category-strip__cards::-webkit-scrollbar {
  display: none;
}

.home-ride-category-strip__item {
  display: flex;
  flex: 0 0 calc(var(--home-category-card-step) - var(--home-category-card-gap));
  min-width: 0;
  scroll-snap-stop: always;
}

.home-ride-category-strip__card {
  --home-ride-category-card-title-height: 1.9rem;
  position: relative;
  display: block;
  width: 100%;
  aspect-ratio: 1 / 1;
  overflow: hidden;
  border: 0;
  border-radius: 0.875rem;
  background: transparent;
  color: inherit;
}

.home-ride-category-strip__card::before {
  position: absolute;
  z-index: 1;
  inset: auto 0 0;
  height: 33.3333%;
  border-radius: 0.875rem 0.875rem 0 0;
  background: #f8fafc;
  box-shadow:
    0 -6px 18px -10px rgb(15 23 42 / 0.34),
    0 8px 16px -12px rgb(15 23 42 / 0.38);
  content: '';
}

.home-ride-category-strip__card:focus-visible {
  outline: 2px solid var(--tz-site-accent);
  outline-offset: -2px;
}

.home-ride-category-strip__media {
  position: absolute;
  z-index: 3;
  inset: 0;
  display: block;
  overflow: visible;
  background: transparent;
  pointer-events: none;
}

.home-ride-category-strip__image {
  --tz-image-loading-surface: transparent;
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
  object-position: center center;
}

.home-ride-category-strip__name {
  position: absolute;
  z-index: 2;
  inset: auto 0 0;
  display: flex;
  height: var(--home-ride-category-card-title-height);
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: #080b12;
  color: #ffffff;
  padding: 0.4rem 0.5rem;
  font-size: 0.875rem;
  font-weight: 600;
  line-height: 1.25;
  overflow-wrap: anywhere;
  text-align: center;
}

.home-ride-category-strip__skeleton-heading,
.home-ride-category-strip__skeleton-card {
  background: var(--tz-border-subtle);
}

.home-ride-category-strip__skeleton-heading {
  width: 7rem;
  height: 2rem;
  border-radius: 999px;
}

.home-ride-category-strip__skeleton-name {
  width: 55%;
  height: 0.75rem;
  margin: 0.625rem 0.5rem;
  border-radius: 999px;
  background: var(--tz-border-strong);
}

.home-ride-category-strip__cards--skeleton {
  overflow: hidden;
}

@media (width < 768px) {
  .home-ride-category-strip__group--mobile-category-card-swipe-peek .home-ride-category-strip__cards {
    --home-category-visible-cards: 1.2;
  }

  .home-ride-category-strip__group--mobile-category-card-swipe-peek .home-ride-category-strip__page-controls--mobile-image-overlay {
    display: none;
  }

  .home-ride-category-strip__group-header {
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  .home-ride-category-strip__page-controls {
    flex: 0 1 auto;
    min-width: 0;
    margin-inline-start: auto;
    gap: 0.5rem;
  }

  .home-ride-category-strip__page-controls--hide-on-mobile {
    display: none;
  }

  .home-ride-category-strip__page-controls--mobile-image-overlay {
    position: absolute;
    z-index: 1;
    inset-inline: 0.25rem;
    top: calc(50% - 2.25rem);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0;
    margin: 0;
    pointer-events: none;
  }

  .home-ride-category-strip__page-controls--mobile-image-overlay .tz-directional-arrow {
    --tz-directional-arrow-icon-size: 1.125rem;
    pointer-events: auto;
  }

  .home-ride-category-strip__page-numbers {
    display: flex;
    min-width: 0;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0.1875rem;
  }

  .home-ride-category-strip__cards--skeleton .home-ride-category-strip__item:not(:first-child) {
    display: none;
  }

  .home-ride-category-strip__item {
    scroll-snap-align: start;
  }
}

@media (min-width: 768px) {
  .home-ride-category-strip__page-controls--mobile-only {
    display: none;
  }

  .home-ride-category-strip__cards {
    --home-category-card-gap: 0.75rem;
    --home-category-visible-cards: 3;
  }

  .home-ride-category-strip__item:nth-child(3n + 1) {
    scroll-snap-align: start;
  }

  /* Let a partial final page align at the start. */
  .home-ride-category-strip__item:last-child:nth-child(3n + 1) {
    margin-inline-end: calc(2 * var(--home-category-card-step));
  }

  .home-ride-category-strip__item:last-child:nth-child(3n + 2) {
    margin-inline-end: var(--home-category-card-step);
  }
}
</style>

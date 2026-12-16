<template>
  <section :id="sectionAnchorId" class="bg-transparent py-6 tz-text-primary lg:py-8">
    <div class="page-content-shell px-0 md:px-6">
      <div
        v-if="props.showEyebrow || props.showShopAllLink"
        class="home-main-product-categories__header"
      >
        <div class="home-main-product-categories__heading">
          <span v-if="props.showEyebrow" class="home-main-product-categories__eyebrow">
            <Icon name="lucide:star" class="h-3.5 w-3.5" aria-hidden="true" />
            {{ mainProductsCopy.eyebrow }}
          </span>
          <h2
            :id="featuredCardsHeadingId"
            :class="showHeading
              ? 'mt-3 text-2xl font-semibold leading-tight tz-text-primary sm:text-3xl'
              : 'sr-only'"
          >
            {{ mainProductsCopy.heading }}
          </h2>
        </div>

        <NuxtLink
          v-if="props.showShopAllLink"
          :to="localePath('/shop')"
          class="home-main-product-categories__shop-all premium-button premium-button--active w-full justify-center sm:w-auto"
        >
          <Icon name="lucide:shopping-bag" class="mr-2 h-4 w-4" aria-hidden="true" />
          {{ mainProductsCopy.shopAll }}
        </NuxtLink>
      </div>
      <h2
        v-else
        :id="featuredCardsHeadingId"
        class="sr-only"
      >
        {{ mainProductsCopy.heading }}
      </h2>

      <StorefrontDataNotice
        v-if="homeMainProductCategoriesIsLocaleFallback && items.length"
        class="mt-5"
        :title="mainProductsCopy.localeFallbackTitle"
        :description="mainProductsCopy.localeFallbackDescription"
      />

      <div
        v-if="paginateCards && homeMainProductCategoriesPending && !items.length"
        class="mt-5"
        aria-busy="true"
      >
        <p class="sr-only" role="status">{{ mainProductsCopy.loadingTitle }}</p>
        <div
          class="home-main-product-categories__paged-grid"
          :class="{ 'home-main-product-categories__paged-grid--mobile-swipe-peek': props.showMobileCategoryCardSwipePeek }"
          aria-hidden="true"
        >
          <div
            v-for="cardIndex in desktopFeaturedCardsPerPage"
            :key="cardIndex"
            class="home-main-product-categories__card home-main-product-categories__skeleton-card premium-card"
          >
            <div class="home-main-product-categories__image-wrap" />
            <div class="home-main-product-categories__content">
              <span class="home-main-product-categories__skeleton-line" />
              <span class="home-main-product-categories__skeleton-line home-main-product-categories__skeleton-line--short" />
            </div>
          </div>
        </div>
      </div>

      <StorefrontDataNotice
        v-else-if="homeMainProductCategoriesPending && !items.length"
        class="mt-5"
        tone="empty"
        :title="mainProductsCopy.loadingTitle"
        :description="mainProductsCopy.loadingDescription"
      />

      <StorefrontDataNotice
        v-else-if="homeMainProductCategoriesError"
        class="mt-5"
        tone="error"
        role="alert"
        :title="mainProductsCopy.errorTitle"
        :description="mainProductsCopy.errorDescription"
      >
        <template #actions>
          <button
            type="button"
            class="storefront-data-notice-action"
            :disabled="homeMainProductCategoriesPending"
            @click="retryHomeMainProductCategories"
          >
            <Icon name="lucide:refresh-cw" aria-hidden="true" />
            {{ props.retryLabel || t('common.retry') }}
          </button>
        </template>
      </StorefrontDataNotice>

      <template v-else-if="items.length">
        <nav
          v-if="paginateCards && featuredCardPageCount > 1 && !isMobileCategoryCardSwipePeekEnabled"
          class="home-main-product-categories__page-controls mt-5"
          :class="{ 'home-main-product-categories__page-controls--mobile-swipe-peek': props.showMobileCategoryCardSwipePeek }"
          :aria-labelledby="featuredCardsHeadingId"
        >
          <button
            type="button"
            class="tz-directional-arrow tz-directional-arrow--compact"
            :aria-label="t('fitmentCatalog.pagination.previous')"
            :aria-controls="featuredCardsGridId"
            :disabled="activeFeaturedCardPage === 1"
            @click="activeFeaturedCardPage--"
          >
            <Icon name="lucide:chevron-left" aria-hidden="true" />
          </button>
          <div class="home-main-product-categories__page-numbers">
            <button
              v-for="pageNumber in displayedFeaturedCardPageNumbers"
              :key="pageNumber"
              type="button"
              class="home-main-product-categories__page-number"
              :aria-label="t('fitmentCatalog.pagination.page', { page: pageNumber, totalPages: featuredCardPageCount })"
              :aria-controls="featuredCardsGridId"
              :aria-current="activeFeaturedCardPage === pageNumber ? 'page' : undefined"
              @click="activeFeaturedCardPage = pageNumber"
            >
              {{ pageNumber }}
            </button>
          </div>
          <button
            type="button"
            class="tz-directional-arrow tz-directional-arrow--compact"
            :aria-label="t('fitmentCatalog.pagination.next')"
            :aria-controls="featuredCardsGridId"
            :disabled="activeFeaturedCardPage === featuredCardPageCount"
            @click="activeFeaturedCardPage++"
          >
            <Icon name="lucide:chevron-right" aria-hidden="true" />
          </button>
        </nav>
        <div
          :id="featuredCardsGridId"
          class="mt-5 grid"
          :class="[
            paginateCards ? 'home-main-product-categories__paged-grid' : 'gap-4 md:grid-cols-2 xl:grid-cols-3',
            { 'home-main-product-categories__paged-grid--mobile-swipe-peek': isMobileCategoryCardSwipePeekEnabled },
          ]"
          @touchstart.passive="paginateCards && !isMobileCategoryCardSwipePeekEnabled ? featuredCardSwipe.handleTouchStart : undefined"
          @touchend.passive="paginateCards && !isMobileCategoryCardSwipePeekEnabled ? featuredCardSwipe.handleTouchEnd : undefined"
          @touchcancel="paginateCards && !isMobileCategoryCardSwipePeekEnabled ? featuredCardSwipe.handleTouchCancel : undefined"
          @click.capture="paginateCards && !isMobileCategoryCardSwipePeekEnabled ? featuredCardSwipe.suppressClickAfterSwipe : undefined"
        >
          <NuxtLink
            v-for="item in visibleFeaturedCards"
            :key="item.id"
            :to="targetFor(item)"
            class="home-main-product-categories__card premium-card group"
          >
            <div class="home-main-product-categories__image-wrap">
              <StorefrontImage
                :src="item.src"
                :alt="item.altText"
                preset="card"
                :sizes="paginateCards ? 'xs:100vw sm:100vw md:100vw lg:16vw' : 'xs:100vw sm:50vw lg:33vw'"
                class="home-main-product-categories__image"
              />
              <span class="home-main-product-categories__order" aria-hidden="true">
                {{ String(item.desktopOrder).padStart(2, '0') }}
              </span>
            </div>
            <div class="home-main-product-categories__content">
              <div class="min-w-0">
                <h3 class="home-main-product-categories__title">{{ item.title }}</h3>
                <p v-if="item.caption" class="home-main-product-categories__caption">{{ item.caption }}</p>
              </div>
              <span class="home-main-product-categories__action">
                {{ mainProductsCopy.cardAction }}
                <Icon name="lucide:arrow-up-right" class="h-4 w-4" aria-hidden="true" />
              </span>
            </div>
          </NuxtLink>
        </div>
      </template>

      <StorefrontDataNotice
        v-else
        class="mt-5"
        :title="emptyStateTitle"
        :description="emptyStateCopy"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n, useLocalePath } from '#imports'
import StorefrontDataNotice from '~/components/StorefrontDataNotice.vue'
import type { HomeMainProductCategoryItem } from '~/types/homeMainProductCategories'
import { useHomeMainProductCategories } from '~/composables/useHomeMainProductCategories'
import { useHorizontalSwipeForMobilePaginatedCards } from '~/composables/useHorizontalSwipeForMobilePaginatedCards'

const props = withDefaults(defineProps<{
  sectionAnchorId?: string
  paginateCards?: boolean
  desktopFeaturedCardsPerPage?: number
  showHeading?: boolean
  showEyebrow?: boolean
  showShopAllLink?: boolean
  showMobileCategoryCardSwipePeek?: boolean
  retryLabel?: string
}>(), {
  sectionAnchorId: 'home-main-product-categories',
  desktopFeaturedCardsPerPage: 6,
  showHeading: true,
  showEyebrow: true,
  showShopAllLink: true,
  showMobileCategoryCardSwipePeek: false,
})

const showHeading = computed(() => props.showHeading)

const { t } = useI18n()
const localePath = useLocalePath()
const featuredCardsHeadingId = computed(() => `${props.sectionAnchorId}-heading`)
const featuredCardsGridId = computed(() => `${props.sectionAnchorId}-cards`)
const mobileFeaturedCardsPerPage = 2
const hasDesktopFeaturedCardsLayout = useMediaQuery('(min-width: 1024px)', { ssrWidth: 1024 })
const isMobileCategoryCardSwipeViewport = useMediaQuery('(max-width: 767px)', { ssrWidth: 1024 })
const isMobileCategoryCardSwipePeekEnabled = computed(() => (
  props.showMobileCategoryCardSwipePeek && isMobileCategoryCardSwipeViewport.value
))
const featuredCardsPerPage = computed(() => (
  hasDesktopFeaturedCardsLayout.value ? props.desktopFeaturedCardsPerPage : mobileFeaturedCardsPerPage
))

const {
  homeMainProductCategoryItems: items,
  homeMainProductCategoriesIsConfigured,
  homeMainProductCategoriesIsLocaleFallback,
  homeMainProductCategoriesPending,
  homeMainProductCategoriesError,
  refreshHomeMainProductCategories,
} = await useHomeMainProductCategories({
  lazy: props.paginateCards,
  server: props.paginateCards ? false : undefined,
})

const activeFeaturedCardPage = ref(1)
const featuredCardPageCount = computed(() => Math.ceil(items.value.length / featuredCardsPerPage.value))
const featuredCardSwipe = useHorizontalSwipeForMobilePaginatedCards((direction) => {
  const pageDirection = direction === 'next' ? 1 : -1
  activeFeaturedCardPage.value = Math.max(
    1,
    Math.min(activeFeaturedCardPage.value + pageDirection, featuredCardPageCount.value),
  )
})
const displayedFeaturedCardPageNumbers = computed(() => {
  const visiblePageCount = Math.min(5, featuredCardPageCount.value)
  const firstVisiblePage = Math.max(1, Math.min(
    activeFeaturedCardPage.value - Math.floor(visiblePageCount / 2),
    featuredCardPageCount.value - visiblePageCount + 1,
  ))
  return Array.from({ length: visiblePageCount }, (_, index) => firstVisiblePage + index)
})
const visibleFeaturedCards = computed(() => {
  if (!props.paginateCards || isMobileCategoryCardSwipePeekEnabled.value) return items.value
  const startIndex = (activeFeaturedCardPage.value - 1) * featuredCardsPerPage.value
  return items.value.slice(startIndex, startIndex + featuredCardsPerPage.value)
})

watch([items, featuredCardsPerPage], () => {
  activeFeaturedCardPage.value = 1
})

const mainProductsCopy = computed(() => ({
  eyebrow: t('home.mainProductCategories.eyebrow'),
  heading: t('home.mainProductCategories.heading'),
  shopAll: t('home.mainProductCategories.shopAll'),
  cardAction: t('home.mainProductCategories.cardAction'),
  localeFallbackTitle: t('home.mainProductCategories.localeFallbackTitle'),
  localeFallbackDescription: t('home.mainProductCategories.localeFallbackDescription'),
  loadingTitle: t('home.mainProductCategories.loadingTitle'),
  loadingDescription: t('home.mainProductCategories.loadingDescription'),
  errorTitle: t('home.mainProductCategories.errorTitle'),
  errorDescription: t('home.mainProductCategories.errorDescription'),
  emptyConfiguredTitle: t('home.mainProductCategories.emptyConfiguredTitle'),
  emptyConfiguredDescription: t('home.mainProductCategories.emptyConfiguredDescription'),
  emptyUnconfiguredTitle: t('home.mainProductCategories.emptyUnconfiguredTitle'),
  emptyUnconfiguredDescription: t('home.mainProductCategories.emptyUnconfiguredDescription'),
}))

const emptyStateTitle = computed(() => (
  homeMainProductCategoriesIsConfigured.value
    ? mainProductsCopy.value.emptyConfiguredTitle
    : mainProductsCopy.value.emptyUnconfiguredTitle
))

const emptyStateCopy = computed(() => (
  homeMainProductCategoriesIsConfigured.value
    ? mainProductsCopy.value.emptyConfiguredDescription
    : mainProductsCopy.value.emptyUnconfiguredDescription
))

const targetFor = (item: HomeMainProductCategoryItem): string => {
  return localePath(item.targetUrl)
}

const retryHomeMainProductCategories = () => {
  void refreshHomeMainProductCategories()
}
</script>

<style scoped>
#home-main-product-categories {
  scroll-margin-top: calc(var(--tz-site-header-spacer-height) + 1rem);
}

.home-main-product-categories__header {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  align-items: center;
  gap: 1rem;
}

.home-main-product-categories__heading {
  width: 100%;
  max-width: 48rem;
  justify-self: center;
  text-align: center;
}

.home-main-product-categories__shop-all {
  width: 100%;
  justify-self: center;
}

.home-main-product-categories__eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  border: 1px solid rgba(5, 150, 105, 0.3);
  border-radius: 999px;
  padding: 0.25rem 0.75rem;
  background: rgba(5, 150, 105, 0.1);
  color: var(--tz-site-accent);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.16em;
  line-height: 1.25;
  text-transform: uppercase;
}

@media (min-width: 640px) {
  .home-main-product-categories__shop-all {
    width: fit-content;
  }
}

@media (min-width: 1024px) {
  .home-main-product-categories__header {
    grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  }

  .home-main-product-categories__heading {
    grid-column: 2;
  }

  .home-main-product-categories__shop-all {
    grid-column: 3;
    justify-self: end;
  }
}

.home-main-product-categories__card {
  display: grid;
  min-width: 0;
  overflow: hidden;
  border-radius: 1rem;
  color: inherit;
  text-decoration: none;
  transition: transform 180ms ease;
}

.home-main-product-categories__card:hover {
  transform: translateY(-2px);
}

.home-main-product-categories__card:focus-visible {
  outline: 2px solid rgba(5, 150, 105, 0.92);
  outline-offset: 3px;
}

.home-main-product-categories__image-wrap {
  position: relative;
  aspect-ratio: 1;
  overflow: hidden;
  background: var(--tz-card-surface);
}

.home-main-product-categories__image {
  --tz-image-loading-surface: var(--tz-card-surface);
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.home-main-product-categories__order {
  position: absolute;
  z-index: 1;
  top: 0.75rem;
  left: 0.75rem;
  color: rgba(255, 255, 255, 0.82);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.16em;
  border-radius: 0.375rem;
  background: color-mix(in srgb, var(--tz-text-primary) 70%, transparent);
  padding: 0.2rem 0.4rem;
}

.home-main-product-categories__content {
  display: flex;
  min-width: 0;
  align-items: flex-end;
  justify-content: space-between;
  gap: 1rem;
  padding: 1rem;
}

.home-main-product-categories__title {
  overflow: hidden;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-card-title);
  font-weight: 700;
  line-height: 1.2;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.home-main-product-categories__caption {
  display: -webkit-box;
  margin-top: 0.35rem;
  overflow: hidden;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-caption);
  line-height: 1.45;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.home-main-product-categories__action {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.3rem;
  color: var(--tz-site-accent);
  font-size: 14px;
  font-weight: 700;
  line-height: 1.2;
  white-space: nowrap;
}

.home-main-product-categories__paged-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.75rem;
  touch-action: pan-y;
}

.home-main-product-categories__paged-grid .home-main-product-categories__card {
  grid-template-rows: auto 1fr;
}

.home-main-product-categories__paged-grid .home-main-product-categories__image-wrap {
  aspect-ratio: 1;
  background: color-mix(in srgb, var(--tz-text-primary) 10%, var(--tz-card-surface));
}

.home-main-product-categories__paged-grid .home-main-product-categories__content {
  min-height: 4rem;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.5rem;
  padding: 0.75rem;
}

.home-main-product-categories__paged-grid .home-main-product-categories__content > div {
  max-width: 100%;
}

.home-main-product-categories__paged-grid .home-main-product-categories__action {
  max-width: 100%;
  white-space: normal;
  overflow-wrap: anywhere;
}

.home-main-product-categories__skeleton-card {
  border-style: solid;
  border-color: color-mix(in srgb, var(--tz-text-primary) 16%, var(--tz-card-surface));
  box-shadow: none;
}

.home-main-product-categories__skeleton-card .home-main-product-categories__image-wrap {
  animation: home-main-product-categories-skeleton-pulse 1.4s ease-in-out infinite alternate;
}

.home-main-product-categories__skeleton-line {
  width: 70%;
  height: 0.75rem;
  border-radius: 999px;
  background: color-mix(in srgb, var(--tz-text-primary) 18%, var(--tz-card-surface));
  animation: home-main-product-categories-skeleton-pulse 1.4s ease-in-out infinite alternate;
  animation-delay: 120ms;
}

.home-main-product-categories__skeleton-line--short {
  width: 45%;
}

.home-main-product-categories__page-controls,
.home-main-product-categories__page-numbers {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
}

.home-main-product-categories__page-numbers {
  min-width: 0;
  flex-wrap: wrap;
  gap: 0.25rem;
}

.home-main-product-categories__page-number {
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

.home-main-product-categories__page-number:hover {
  border-color: var(--tz-site-accent);
}

.home-main-product-categories__page-number:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 1px;
}

.home-main-product-categories__page-number[aria-current='page'],
.home-main-product-categories__page-controls .tz-directional-arrow:not(:disabled) {
  border-color: var(--tz-action-primary);
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
}

.home-main-product-categories__page-controls .tz-directional-arrow:hover:not(:disabled) {
  border-color: var(--tz-action-primary-hover);
  background: var(--tz-action-primary-hover);
}

.home-main-product-categories__page-controls:dir(rtl) :deep(svg) {
  transform: scaleX(-1);
}

@media (max-width: 767px) {
  .home-main-product-categories__paged-grid--mobile-swipe-peek {
    display: flex;
    gap: 0.75rem;
    overflow-x: auto;
    overflow-y: hidden;
    padding: 0.25rem 0.25rem 0.75rem;
    overscroll-behavior-inline: contain;
    scroll-snap-type: x mandatory;
    scrollbar-width: none;
    touch-action: pan-x pan-y;
    -webkit-overflow-scrolling: touch;
  }

  .home-main-product-categories__paged-grid--mobile-swipe-peek::-webkit-scrollbar {
    display: none;
  }

  .home-main-product-categories__paged-grid--mobile-swipe-peek > .home-main-product-categories__card {
    flex: 0 0 82%;
    min-width: 0;
    scroll-snap-align: start;
    scroll-snap-stop: always;
  }

  .home-main-product-categories__paged-grid--mobile-swipe-peek:not([aria-hidden]) > :nth-child(n + 3) {
    display: grid;
  }

  .home-main-product-categories__page-controls--mobile-swipe-peek {
    display: none;
  }
}

@keyframes home-main-product-categories-skeleton-pulse {
  from {
    opacity: 0.55;
  }
  to {
    opacity: 1;
  }
}

@media (width < 1024px) {
  /* Match the mobile page size before the server-rendered section hydrates. */
  .home-main-product-categories__paged-grid > :nth-child(n + 3) {
    display: none;
  }
}

@media (min-width: 1024px) {
  .home-main-product-categories__paged-grid {
    grid-template-columns: repeat(v-bind('props.desktopFeaturedCardsPerPage'), minmax(0, 1fr));
  }
}

@media (prefers-reduced-motion: reduce) {
  .home-main-product-categories__skeleton-card .home-main-product-categories__image-wrap,
  .home-main-product-categories__skeleton-line {
    animation: none;
  }
}

@media (max-width: 420px) {
  .home-main-product-categories__content {
    align-items: flex-start;
    flex-direction: column;
    gap: 0.65rem;
  }

}

@media (prefers-reduced-motion: reduce) {
  .home-main-product-categories__card {
    transition: none;
  }
}
</style>

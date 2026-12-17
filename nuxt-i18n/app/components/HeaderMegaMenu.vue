<template>
  <transition
    name="header-mega"
    :duration="section?.id === 'tools' && isMobileViewport ? 280 : 360"
    appear
  >
    <div
      v-if="section"
      :id="panelId"
      class="header-mega"
      :class="{
        'header-mega--products': section.id === 'products',
        'tz-mobile-dialog-mask': section.id !== 'tools',
        'header-mega--tools-drawer': section.id === 'tools',
      }"
      data-mobile-page-scroll-lock="true"
      role="dialog"
      :aria-modal="section.id === 'tools' && isMobileViewport ? 'true' : undefined"
      :aria-label="`${sectionLabel} menu`"
      @click.stop
    >
      <div
        class="header-mega__below-panel-backdrop"
        aria-hidden="true"
        @click="closePanel"
      ></div>

      <div
        class="header-mega__shell"
        :class="{
          'tz-mobile-dialog-surface': section.id !== 'tools',
          'tz-mobile-safe-full-height': section.id !== 'tools',
        }"
      >
        <header class="header-mega__mobile-header">
          <h2 class="text-base font-semibold">{{ sectionLabel }}</h2>
          <button
            type="button"
            class="tz-global-close-btn"
            :aria-label="t('common.close', 'Close')"
            @click="emit('close')"
          >
            <Icon name="lucide:x" aria-hidden="true" />
          </button>
        </header>

        <div class="header-mega__content">
          <div v-if="section.id === 'products'" class="header-mega__products-grid">
            <div
              v-if="!shopComponents || shopTranslationsLoadedLocale !== currentLocale"
              class="header-mega__shop-loading"
              :aria-busy="!shopComponentsLoadFailed"
            >
              <NuxtLink :to="localePath('/shop')" @click="scheduleNavigateClose">
                {{ sectionLabel }}
              </NuxtLink>
              <p :role="shopComponentsLoadFailed ? 'alert' : 'status'">
                {{ shopComponentsLoadFailed
                  ? t('header.primaryNavigation.loadFailed', 'The menu could not be loaded. Please try again.')
                  : t('header.primaryNavigation.loading', 'Loading menu…') }}
              </p>
              <button v-if="shopComponentsLoadFailed" type="button" @click="loadShopMenuComponents">
                {{ t('common.retry', 'Retry') }}
              </button>
            </div>
            <template v-else>
              <div
                :id="mobileProductsTabIds.tabList"
                class="header-mega__products-tabs"
                role="tablist"
                :aria-label="sectionLabel"
              >
                <button
                  :id="mobileProductsTabIds.storePicks"
                  type="button"
                  role="tab"
                  :aria-controls="mobileProductsTabIds.storePicksPanel"
                  :aria-selected="activeMobileProductsTab === 'storePicks'"
                  :tabindex="activeMobileProductsTab === 'storePicks' ? 0 : -1"
                  data-products-tab="storePicks"
                  @click="activeMobileProductsTab = 'storePicks'"
                  @keydown="handleMobileProductsTabKeydown($event, 'storePicks')"
                >
                  {{ t('home.mainProductCategories.eyebrow', 'Store picks') }}
                </button>
                <button
                  :id="mobileProductsTabIds.categories"
                  type="button"
                  role="tab"
                  :aria-controls="mobileProductsTabIds.categoriesPanel"
                  :aria-selected="activeMobileProductsTab === 'categories'"
                  :tabindex="activeMobileProductsTab === 'categories' ? 0 : -1"
                  data-products-tab="categories"
                  @click="activeMobileProductsTab = 'categories'"
                  @keydown="handleMobileProductsTabKeydown($event, 'categories')"
                >
                  {{ t('shopCategoryMenu.ariaLabel', 'Product categories') }}
                </button>
              </div>

              <div
                :id="mobileProductsTabIds.storePicksPanel"
                class="header-mega__products-column header-mega__products-column--main-products"
                :hidden="activeMobileProductsTab !== 'storePicks'"
                role="tabpanel"
                :aria-labelledby="mobileProductsTabIds.storePicks"
                tabindex="0"
              >
                <Suspense v-if="activeMobileProductsTab === 'storePicks'">
                  <component
                    :is="shopComponents.homeMainProductCategories"
                    section-anchor-id="header-mega-main-product-categories"
                    :show-heading="false"
                    :paginate-cards="!isMobileViewport"
                    :desktop-featured-cards-per-page="3"
                    class="header-mega__products-main-categories"
                  />
                  <template #fallback>
                    <p role="status">{{ t('header.primaryNavigation.loading', 'Loading menu…') }}</p>
                  </template>
                </Suspense>
              </div>

              <div
                :id="mobileProductsTabIds.categoriesPanel"
                class="header-mega__products-column header-mega__products-column--categories"
                :hidden="activeMobileProductsTab !== 'categories'"
                role="tabpanel"
                :aria-labelledby="mobileProductsTabIds.categories"
                tabindex="0"
              >
                <component
                  v-if="activeMobileProductsTab === 'categories'"
                  :is="shopComponents.homeRideCategoryStrip"
                  class="header-mega__products-category-groups"
                  section-anchor-id="header-mega-product-category-groups"
                  :category-group-columns="1"
                  category-group-id-prefix="header-mega-product-category"
                  :all-categories-label="t('shopCategoryMenu.all', 'All categories')"
                  show-category-data-states
                  @navigate="scheduleNavigateClose"
                  @open-product-filter="emit('open-wheelset-rim-and-hub-filter')"
                />
              </div>

              <component
                :is="shopComponents.productRecommendations"
                v-show="activeMobileProductsTab === 'storePicks'"
                class="header-mega__products-recommendations"
                surface="header_mega_products"
                :title="t('recommendations.shopTitle', 'Recommended products')"
                :limit="5"
                density="compact"
              />

            </template>
          </div>
          <PrimaryToolNavigationCards
            v-else-if="section.id === 'tools'"
            :cards="section.cards"
            @navigate="scheduleNavigateClose"
          />
          <div
            v-else
            class="header-mega__grid"
            :class="[
              `header-mega__grid--${section.id}`,
              {
                'header-mega__grid--separated-columns': shouldUseSeparatedColumns,
                'header-mega__grid--flat-columns': !shouldUseSeparatedColumns,
              },
            ]"
            :style="{ '--header-mega-flat-menu-row-count': Math.max(1, Math.ceil(cardsWithChildren.length / 3)) }"
          >
            <div
              v-for="column in menuColumns"
              :key="column.id"
              class="header-mega__column"
              :class="`header-mega__column--${column.kind}`"
            >
              <article
                v-for="{ card, children, displaySize } in column.cards"
                :key="card.id"
                class="header-mega-card"
                :class="[
                  `header-mega-card--${displaySize}`,
                  `header-mega-card--${card.accent}`,
                  `header-mega-card--card-${card.id}`,
                  { 'header-mega-card--has-children': children.length > 0 },
                ]"
              >
                <span class="header-mega-card__glow" aria-hidden="true"></span>

                <NuxtLink
                  class="header-mega-card__main"
                  :to="localizedTo(card.to)"
                  @click="scheduleNavigateClose"
                >
                  <span class="header-mega-card__icon" aria-hidden="true">
                    <Icon :name="card.icon" />
                  </span>

                  <span class="header-mega-card__body">
                    <span v-if="shouldShowCardLabel(card)" class="header-mega-card__label">
                      {{ cardLabel(card) }}
                    </span>
                    <span class="header-mega-card__title">{{ cardTitle(card) }}</span>
                  </span>

                  <span
                    v-if="!children.length"
                    class="header-mega-card__arrow"
                    aria-hidden="true"
                  >
                    <Icon name="lucide:arrow-up-right" />
                  </span>
                </NuxtLink>

                <div
                  v-if="children.length"
                  class="header-mega-card__children"
                  :aria-label="`${cardTitle(card)} sections`"
                >
                  <NuxtLink
                    v-for="child in children"
                    :key="child.id"
                    class="header-mega-card__child"
                    :to="localizedTo(child.to)"
                    :aria-label="childAccessibleLabel(child)"
                    @click.stop="scheduleNavigateClose"
                  >
                    <span class="header-mega-card__child-label">{{ childLabel(child) }}</span>
                    <span class="header-mega-card__child-arrow" aria-hidden="true">
                      <Icon name="lucide:arrow-up-right" />
                    </span>
                  </NuxtLink>
                </div>
              </article>
            </div>
          </div>
        </div>

        <button
          type="button"
          class="header-mega__collapse"
          aria-label="Close menu"
          @click="closePanel"
        >
          <Icon name="lucide:chevron-up" />
        </button>
      </div>
    </div>
  </transition>
</template>

<script setup lang="ts">
import { computed, shallowRef, ref, unref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n, useLocalePath } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import { preloadHeaderPrimaryNavigationShopComponents } from '~/utils/headerPrimaryNavigationShopComponentPreloading'
import PrimaryToolNavigationCards from '~/components/PrimaryToolNavigationCards.vue'
import type {
  PrimaryMegaNavCard,
  PrimaryMegaNavCardSize,
  PrimaryMegaNavSection,
} from '~/utils/primaryMegaNav'
import {
  getPrimaryMegaNavCardChildren,
  type PageSubNavigationChild,
} from '~/utils/pageSubNavigation'

const props = defineProps<{
  section: PrimaryMegaNavSection | null
  panelId: string
}>()

const emit = defineEmits<{
  close: []
  navigate: []
  'open-wheelset-rim-and-hub-filter': []
}>()

type MegaMenuCardItem = {
  card: PrimaryMegaNavCard
  children: PageSubNavigationChild[]
  displaySize: PrimaryMegaNavCardSize
}

type MegaMenuColumn = {
  id: string
  kind: 'flat' | 'standalone' | 'nested'
  cards: MegaMenuCardItem[]
}

type MobileProductsTabId = 'categories' | 'storePicks'

const separatedColumnSectionIds = new Set<PrimaryMegaNavSection['id']>([
  'technology',
  'resources',
  'support',
  'company',
  'guides',
])

const { t, te, locales } = useI18n() as any
const { locale } = useI18n()
const localePath = useLocalePath()
const isMobileViewport = useMediaQuery('(max-width: 767px)')
const shopComponents = shallowRef<Awaited<ReturnType<typeof preloadHeaderPrimaryNavigationShopComponents>> | null>(null)
const shopComponentsLoadFailed = ref(false)
const shopTranslationsLoadedLocale = ref('')
const activeMobileProductsTab = ref<MobileProductsTabId>('storePicks')
const { loadPageMessages: loadHomePageMessages } = usePageMessages('home')

const currentLocale = computed(() => String(locale.value || 'en'))
const mobileProductsTabIds = computed(() => ({
  tabList: props.panelId + '-products-tabs',
  categories: props.panelId + '-products-categories-tab',
  storePicks: props.panelId + '-products-store-picks-tab',
  categoriesPanel: props.panelId + '-products-categories-panel',
  storePicksPanel: props.panelId + '-products-store-picks-panel',
}))

async function loadShopMenuComponents(): Promise<void> {
  const requestedLocale = currentLocale.value
  shopComponentsLoadFailed.value = false
  shopTranslationsLoadedLocale.value = ''
  try {
    await loadHomePageMessages(requestedLocale)
    if (currentLocale.value !== requestedLocale) return
    shopTranslationsLoadedLocale.value = requestedLocale
    if (!shopComponents.value) {
      shopComponents.value = await preloadHeaderPrimaryNavigationShopComponents()
    }
  } catch {
    if (currentLocale.value !== requestedLocale) return
    shopComponentsLoadFailed.value = true
  }
}

watch([() => props.section?.id, currentLocale], ([sectionId]) => {
  if (sectionId === 'products') void loadShopMenuComponents()
}, { immediate: true })

function handleMobileProductsTabKeydown(event: KeyboardEvent, currentTab: MobileProductsTabId): void {
  const isRtl = getComputedStyle(event.currentTarget as HTMLElement).direction === 'rtl'
  const nextTabKey = isRtl ? 'ArrowLeft' : 'ArrowRight'
  const previousTabKey = isRtl ? 'ArrowRight' : 'ArrowLeft'
  let nextTab: MobileProductsTabId

  if (event.key === nextTabKey || event.key === previousTabKey) {
    nextTab = currentTab === 'categories' ? 'storePicks' : 'categories'
  } else if (event.key === 'Home') {
    nextTab = 'storePicks'
  } else if (event.key === 'End') {
    nextTab = 'categories'
  } else {
    return
  }

  event.preventDefault()
  activeMobileProductsTab.value = nextTab
  const tabList = (event.currentTarget as HTMLElement).closest('[role="tablist"]')
  tabList?.querySelector<HTMLButtonElement>('[data-products-tab="' + nextTab + '"]')?.focus()
}

const localeCodes = computed(() => {
  return (unref(locales) || [])
    .map((item: any) => (typeof item === 'string' ? item : item?.code))
    .filter(Boolean)
})

const sectionLabel = computed(() => {
  const section = props.section
  if (!section) return ''
  return t(section.labelKey, section.labelFallback) as string
})

const localizedTo = (to: string) => {
  if (/^https?:\/\//i.test(to)) return to

  const hashIndex = to.indexOf('#')
  const withoutHash = hashIndex >= 0 ? to.slice(0, hashIndex) : to
  const hash = hashIndex >= 0 ? to.slice(hashIndex) : ''

  const queryIndex = withoutHash.indexOf('?')
  const path = queryIndex >= 0 ? withoutHash.slice(0, queryIndex) : withoutHash
  const query = queryIndex >= 0 ? withoutHash.slice(queryIndex) : ''

  return `${localePath(path || '/')}${query}${hash}`
}

const scheduleNavigateClose = () => {
  if (typeof window === 'undefined') return
  window.setTimeout(() => {
    emit('navigate')
  }, 0)
}

const closePanel = () => {
  emit('navigate')
}

const displaySizeForCard = (
  card: PrimaryMegaNavCard,
  children: PageSubNavigationChild[],
): PrimaryMegaNavCardSize => {
  if (children.length > 0 && (card.size === 'compact' || card.size === 'standard')) {
    return 'wide'
  }

  return card.size
}

const cardsWithChildren = computed<MegaMenuCardItem[]>(() => {
  const section = props.section
  if (!section) return []

  return section.cards.map((card) => {
    const children = getPrimaryMegaNavCardChildren(section, card, localeCodes.value)

    return {
      card,
      children,
      displaySize: displaySizeForCard(card, children),
    }
  })
})

const shouldUseSeparatedColumns = computed(() => {
  const sectionId = props.section?.id
  return sectionId ? separatedColumnSectionIds.has(sectionId) : false
})

const menuColumns = computed<MegaMenuColumn[]>(() => {
  const cards = cardsWithChildren.value

  if (!shouldUseSeparatedColumns.value) {
    return [{ id: 'flat', kind: 'flat', cards }]
  }

  const standaloneCards = cards.filter(({ children }) => {
    return !children.length
  })
  const nestedColumns: [MegaMenuCardItem[], MegaMenuCardItem[]] = [[], []]

  cards
    .filter(({ children }) => {
      return children.length > 0
    })
    .forEach((item, index) => {
      const targetColumn = index % 2 === 0 ? nestedColumns[0] : nestedColumns[1]
      targetColumn.push(item)
    })

  const columns: MegaMenuColumn[] = []

  if (standaloneCards.length > 0) {
    columns.push({ id: 'standalone', kind: 'standalone', cards: standaloneCards })
  }

  if (nestedColumns[0].length > 0) {
    columns.push({ id: 'nested-a', kind: 'nested', cards: nestedColumns[0] })
  }

  if (nestedColumns[1].length > 0) {
    columns.push({ id: 'nested-b', kind: 'nested', cards: nestedColumns[1] })
  }

  return columns
})

const cardLabel = (card: PrimaryMegaNavCard) => {
  return te(card.labelKey) ? t(card.labelKey) as string : card.labelFallback
}

const cardTitle = (card: PrimaryMegaNavCard) => {
  return card.title || cardLabel(card)
}

const normalizeLabel = (value: string) => {
  return value.trim().replace(/\s+/g, ' ').toLowerCase()
}

const shouldShowCardLabel = (card: PrimaryMegaNavCard) => {
  return normalizeLabel(cardLabel(card)) !== normalizeLabel(cardTitle(card))
}

const childLabel = (child: PageSubNavigationChild) => {
  if (child.labelKey && te(child.labelKey)) return t(child.labelKey) as string
  return child.label || child.fallback || child.id
}

const childDescription = (child: PageSubNavigationChild) => {
  if (child.descriptionKey && te(child.descriptionKey)) return t(child.descriptionKey) as string
  return child.description || ''
}

const childAccessibleLabel = (child: PageSubNavigationChild) => {
  const label = childLabel(child)
  const description = childDescription(child)
  return description ? `${label}: ${description}` : label
}
</script>

<style scoped>
.header-mega {
  position: absolute;
  left: 50%;
  top: calc(var(--tz-site-header-desktop-mainbar-height, 64px) - 1px);
  width: 100vw;
  max-width: none;
  transform: translateX(-50%);
  transform-origin: top center;
  z-index: 116;
  pointer-events: auto;
  will-change: opacity, transform;
}

.header-mega__below-panel-backdrop {
  position: absolute;
  top: 100%;
  right: 0;
  left: 0;
  z-index: 0;
  height: 100vh;
  background: rgba(15, 23, 42, 0.18);
  pointer-events: auto;
}

.header-mega__shell {
  position: relative;
  display: flex;
  flex-direction: column;
  z-index: 1;
  --header-mega-edge: var(--tz-text-accent, #059669);
  --header-mega-max-height: min(560px, calc(var(--tz-mobile-safe-viewport-height, 100vh) - var(--tz-site-header-desktop-mainbar-height, 64px) - 18px));
  --header-mega-collapse-reserved-height: 44px;

  max-height: var(--header-mega-max-height);
  overflow: hidden;
  clip-path: inset(0 0 0 0);
  border-radius: 0;
  border: 1px solid var(--header-mega-edge);
  background: var(--tz-card-surface);
  box-shadow:
    0 30px 80px -28px rgba(20, 32, 43, 0.2),
    0 0 0 1px color-mix(in srgb, var(--header-mega-edge) 18%, transparent),
    inset 0 1px 0 rgba(255, 255, 255, 0.8),
    inset 0 -1px 0 color-mix(in srgb, var(--header-mega-edge) 28%, transparent);
}

.header-mega--products .header-mega__shell {
  height: var(--header-mega-max-height);
  box-sizing: border-box;
}

.header-mega__shell::before {
  display: none;
}

.header-mega__shell::after {
  display: none;
}

.header-mega__mobile-header {
  display: none;
}

.header-mega__content {
  position: relative;
  flex: 1 1 auto;
  min-height: 0;
  z-index: 1;
  box-sizing: border-box;
  height: auto;
  max-height: calc(var(--header-mega-max-height) - var(--header-mega-collapse-reserved-height) - 2px);
  overflow-x: hidden;
  overflow-y: auto;
  padding: 18px clamp(16px, 3.4vw, 48px);
  scrollbar-width: thin;
  scrollbar-color: rgba(100, 116, 139, 0.7) transparent;
}

.header-mega__collapse {
  position: relative;
  inset: auto;
  z-index: 4;
  display: flex;
  box-sizing: border-box;
  width: 100%;
  height: var(--header-mega-collapse-reserved-height);
  flex: 0 0 var(--header-mega-collapse-reserved-height);
  align-self: stretch;
  align-items: center;
  justify-content: center;
  transform: none;
  margin-bottom: -1px;
  border: 0;
  border-top: 1px solid var(--tz-border-subtle);
  border-radius: 0;
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  box-shadow: none;
  cursor: pointer;
  transition:
    background-color 0.18s ease,
    color 0.18s ease;
}

.header-mega__collapse:hover,
.header-mega__collapse:focus-visible {
  background: color-mix(in srgb, var(--tz-site-accent) 8%, var(--tz-card-surface));
  color: var(--tz-text-primary);
}

.header-mega__collapse:focus-visible {
  outline: 2px solid rgba(4, 120, 87, 0.42);
  outline-offset: 2px;
}

.header-mega__collapse :deep(svg) {
  width: 1rem;
  height: 1rem;
  stroke-width: 2.4;
}

.header-mega__content::-webkit-scrollbar {
  width: 8px;
}

.header-mega__content::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: rgba(100, 116, 139, 0.68);
}

.header-mega__grid {
  column-count: 3;
  column-gap: 16px;
}

.header-mega__column {
  min-width: 0;
}

.header-mega__column--flat {
  display: contents;
}

.header-mega__products-grid {
  display: grid;
  height: auto;
  min-height: 0;
  grid-template-areas: 'tabs' 'featured' 'recommendations' 'browsing';
  grid-template-columns: minmax(0, 1fr);
  align-items: start;
  align-content: start;
  column-count: initial;
  column-gap: normal;
  gap: 14px;
}

@media (min-width: 768px) {
  .header-mega__products-grid {
    row-gap: 0;
  }

  .header-mega__products-column:not([hidden]) {
    margin-top: 14px;
  }

  .header-mega__products-category-groups :deep(section) {
    padding-block: 0;
  }
}

.header-mega__products-tabs {
  display: grid;
  grid-area: tabs;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  margin-bottom: 4px;
  padding: 4px;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 14px;
  background: var(--tz-surface-subtle);
}

.header-mega__products-tabs [role='tab'] {
  min-width: 0;
  min-height: 44px;
  border: 1px solid transparent;
  border-radius: 10px;
  background: transparent;
  padding: 8px 10px;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 700;
  text-align: center;
}

.header-mega__products-tabs [role='tab'][aria-selected='true'] {
  border-color: var(--tz-border-subtle);
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  box-shadow: 0 2px 8px -4px rgba(20, 32, 43, 0.28);
}

.header-mega__products-tabs [role='tab']:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 2px;
}

.header-mega__products-column {
  min-width: 0;
}

.header-mega__products-column--main-products {
  grid-area: featured;
}

.header-mega__products-column--categories {
  grid-area: browsing;
}

.header-mega__products-recommendations {
  grid-area: recommendations;
  min-width: 0;
  margin-top: 14px;
}

.header-mega__products-recommendations :deep(.product-recommendations__grid) {
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
}

.header-mega__products-recommendations :deep(.product-recommendations__card) {
  width: 100%;
}

.header-mega__products-recommendations :deep(.shop-product-display-card__add-to-cart-action),
.header-mega__products-recommendations :deep(.shop-product-display-card__share-group) {
  display: none;
}

.header-mega__products-recommendations :deep(.shop-product-display-card__content) {
  padding: 8px;
}

.header-mega__products-recommendations :deep(.shop-product-display-card__title) {
  font-size: 13px;
}

.header-mega__shop-loading {
  grid-column: 1 / -1;
  min-height: 120px;
  display: grid;
  justify-items: start;
  align-content: center;
  gap: 12px;
}

.header-mega__shop-loading a,
.header-mega__shop-loading button {
  color: var(--tz-site-accent, #059669);
  text-decoration: underline;
}

.header-mega__products-main-categories {
  min-width: 0;
  padding: 0;
}

.header-mega__products-main-categories :deep(.page-content-shell) {
  width: 100%;
  padding: 0;
}

.header-mega__products-main-categories :deep(.page-content-shell > .flex) {
  align-items: flex-start;
  gap: 12px;
}

.header-mega__products-main-categories :deep(h2) {
  margin-top: 0;
}

.header-mega__products-main-categories :deep(.premium-button) {
  flex: 0 0 auto;
  width: auto;
  white-space: nowrap;
}

.header-mega__products-main-categories :deep(.mt-5) {
  margin-top: 12px;
}

.header-mega__products-main-categories :deep(.grid) {
  gap: 8px;
}

.header-mega__products-main-categories :deep(.home-main-product-categories__card) {
  min-width: 0;
}

.header-mega__products-main-categories :deep(.home-main-product-categories__image-wrap) {
  aspect-ratio: 16 / 7;
}

.header-mega__products-main-categories :deep(.home-main-product-categories__content) {
  gap: 8px;
  padding: 10px 0 0;
}

.header-mega__products-main-categories :deep(.home-main-product-categories__title) {
  font-size: 15px;
}

.header-mega__grid--resources {
  display: grid;
  height: auto;
  min-height: 0;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-items: start;
  align-content: start;
  column-count: initial;
  column-gap: normal;
  gap: 14px;
}

.header-mega__grid--support,
.header-mega__grid--company,
.header-mega__grid--guides {
  display: grid;
  height: auto;
  min-height: 0;
  align-items: start;
  align-content: start;
  column-count: initial;
  column-gap: normal;
  gap: 14px;
}

.header-mega__grid--separated-columns {
  grid-template-columns: minmax(220px, 0.64fr) repeat(2, minmax(0, 1fr));
  grid-template-rows: none;
  gap: 12px clamp(20px, 3vw, 40px);
}

.header-mega__grid--separated-columns .header-mega__column {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: stretch;
}

.header-mega__grid--separated-columns .header-mega__column--standalone {
  gap: 10px;
}

.header-mega__grid--separated-columns .header-mega__column--nested {
  gap: 28px;
}

.header-mega__grid--resources .header-mega__column--nested {
  gap: 8px;
}

.header-mega__grid--separated-columns .header-mega-card {
  height: auto;
  min-height: 0;
  margin: 0;
  break-inside: avoid;
  overflow: visible;
}

.header-mega__grid--separated-columns .header-mega-card--has-children .header-mega-card__children {
  display: grid;
  box-sizing: border-box;
  width: 100%;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  justify-content: start;
  align-items: start;
  column-gap: 12px;
  row-gap: 8px;
}

.header-mega__grid--resources .header-mega-card--has-children .header-mega-card__children {
  padding-bottom: 0;
}

.header-mega__grid--separated-columns .header-mega-card__child-label {
  white-space: nowrap;
  overflow-wrap: normal;
}

.header-mega__products-category-groups {
  width: 100%;
  min-width: 0;
  flex: 1 1 auto;
  min-height: 0;
  overflow: visible;
  padding: 0;
}

.header-mega__products-category-groups :deep(.page-content-shell) {
  padding: 0;
}

.header-mega__products-category-groups :deep(.home-ride-category-strip__groups) {
  grid-template-columns: minmax(0, 1fr);
}

.header-mega__products-category-groups :deep(.home-ride-category-strip__group) {
  min-width: 0;
}

.header-mega__products-category-groups :deep(.home-ride-category-strip__cards) {
  --home-category-visible-cards: 3;
}

@media (min-width: 768px) {
  .header-mega__products-category-groups :deep(.home-ride-category-strip__navigation) {
    justify-content: flex-end;
    gap: 0.5rem;
    margin-block-end: 0.75rem;
    background: transparent;
    outline: none;
  }

  .header-mega__products-category-groups :deep(.home-ride-category-strip__all-categories),
  .header-mega__products-category-groups :deep(.home-ride-category-strip__product-filter) {
    flex: 0 0 auto;
    width: fit-content;
  }
}

.header-mega-card {
  --mega-accent: #059669;
  --mega-accent-soft: rgba(5, 150, 105, 0.14);
  --mega-accent-shadow: rgba(5, 150, 105, 0.35);
  --mega-card-padding: 16px;
  --mega-card-child-offset: 74px;
  --mega-card-title-size: 18px;
  --mega-card-title-line-height: 1;
  --mega-card-child-title-size: 16px;
  --mega-card-child-line-height: 1;
  --mega-main-link-width: 260px;
  --mega-child-width: 184px;

  position: relative;
  display: flex;
  flex-direction: column;
  align-self: start;
  break-inside: avoid;
  min-width: 0;
  width: 100%;
  min-height: 0;
  margin: 0 0 14px;
  overflow: visible;
  vertical-align: top;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: inherit;
  box-shadow: none;
}

.header-mega-card::before {
  display: none;
}

.header-mega-card__main {
  position: relative;
  z-index: 1;
  display: flex;
  flex: 1 1 auto;
  width: 100%;
  min-width: 0;
  min-height: inherit;
  align-items: center;
  gap: 12px;
  border-radius: 10px;
  padding: var(--mega-card-padding);
  color: inherit;
  text-decoration: none;
  transition:
    background-color 0.18s ease,
    color 0.18s ease;
}

.header-mega-card__main:hover,
.header-mega-card__main:focus-visible {
  background: var(--tz-surface-subtle);
}

.header-mega-card__main:focus-visible {
  outline: 1px solid rgba(5, 150, 105, 0.58);
  outline-offset: 2px;
}

.header-mega-card--has-children .header-mega-card__main {
  flex: 0 0 auto;
  min-height: 0;
  padding-bottom: 10px;
}

.header-mega-card__glow {
  display: none;
}

.header-mega-card__icon {
  display: inline-flex;
  width: 26px;
  height: 26px;
  flex: 0 0 26px;
  align-items: center;
  justify-content: center;
  color: var(--mega-accent);
}

.header-mega-card__icon :deep(svg) {
  width: 20px;
  height: 20px;
  stroke-width: 2.2;
}

.header-mega-card__body {
  position: relative;
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  flex-direction: column;
}

.header-mega-card__label {
  color: var(--mega-accent);
  font-size: var(--tz-type-micro-label);
  font-weight: 850;
  letter-spacing: 0.14em;
  line-height: 1.2;
  text-transform: uppercase;
}

.header-mega-card__title {
  margin-top: 6px;
  color: var(--tz-text-primary);
  font-size: var(--mega-card-title-size);
  font-weight: 800;
  line-height: var(--mega-card-title-line-height);
  letter-spacing: 0;
}

.header-mega-card__body > .header-mega-card__title:first-child {
  margin-top: 0;
}

.header-mega-card__arrow {
  position: relative;
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  margin-left: auto;
  border-radius: 999px;
  color: var(--tz-text-muted);
  transition: all 0.22s ease;
}

.header-mega-card__arrow :deep(svg) {
  width: 16px;
  height: 16px;
}

.header-mega-card__main:hover .header-mega-card__arrow,
.header-mega-card__main:focus-visible .header-mega-card__arrow {
  color: var(--tz-text-primary);
  transform: translate(3px, -3px);
}

.header-mega-card__children {
  position: relative;
  z-index: 2;
  display: grid;
  width: fit-content;
  grid-template-columns: repeat(2, minmax(0, var(--mega-child-width)));
  justify-content: start;
  align-content: flex-start;
  gap: 8px 16px;
  margin-top: 0;
  padding: 0 var(--mega-card-padding) var(--mega-card-padding);
}

.header-mega-card__child {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  min-height: 34px;
  align-items: center;
  justify-content: stretch;
  gap: 8px;
  border-radius: 8px;
  border: 0;
  background: transparent;
  padding: 0.45rem 0.52rem;
  color: var(--tz-text-secondary);
  font-size: var(--mega-card-child-title-size);
  font-weight: 800;
  line-height: var(--mega-card-child-line-height);
  text-decoration: none;
  transform-origin: left center;
  transition:
    background-color 0.18s ease,
    color 0.18s ease,
    transform 0.18s ease;
}

.header-mega-card__child:hover {
  background: var(--tz-surface-subtle);
  color: var(--tz-text-primary);
  transform: translateX(2px);
}

.header-mega-card__child:focus-visible {
  outline: none;
}

.header-mega-card__child-label {
  position: relative;
  display: block;
  min-width: 0;
  max-width: 100%;
  color: var(--tz-text-secondary);
  font-size: var(--mega-card-child-title-size);
  line-height: var(--mega-card-child-line-height);
  overflow: visible;
  overflow-wrap: anywhere;
  text-overflow: clip;
  text-align: left;
  white-space: normal;
  transition: color 0.18s ease;
}

.header-mega-card__child-label::after {
  position: absolute;
  bottom: -0.28rem;
  left: 0;
  width: 0;
  height: 2px;
  border-radius: 999px;
  background: var(--mega-accent);
  box-shadow: 0 0 8px rgba(5, 150, 105, 0.58);
  content: '';
  opacity: 0;
  transition:
    width 0.28s cubic-bezier(0.4, 0, 0.2, 1),
    opacity 0.18s ease;
}

.header-mega-card__child:hover .header-mega-card__child-label,
.header-mega-card__child:focus-visible .header-mega-card__child-label {
  color: var(--tz-text-primary);
}

.header-mega-card__child:hover .header-mega-card__child-label::after,
.header-mega-card__child:focus-visible .header-mega-card__child-label::after {
  width: 100%;
  opacity: 1;
}

.header-mega-card__child-description {
  display: none;
}

.header-mega-card__child:hover .header-mega-card__child-description {
  color: var(--tz-text-muted);
}

.header-mega-card__child-arrow {
  display: inline-flex;
  flex: 0 0 14px;
  align-items: center;
  justify-content: center;
  justify-self: end;
  margin-left: 0;
  color: var(--tz-text-muted);
  transition:
    color 0.18s ease,
    transform 0.18s ease;
}

.header-mega-card__child-arrow :deep(svg) {
  width: 14px;
  height: 14px;
}

.header-mega-card__child:hover .header-mega-card__child-arrow,
.header-mega-card__child:focus-visible .header-mega-card__child-arrow {
  color: var(--tz-text-primary);
}

.header-mega-card--feature {
  --mega-card-padding: 20px;
  --mega-card-child-offset: 90px;
}

.header-mega-card--compact {
  --mega-card-child-offset: 68px;
}

.header-mega-card--compact .header-mega-card__main {
  align-items: center;
}

.header-mega-card--emerald {
  --mega-accent: #059669;
  --mega-accent-soft: rgba(5, 150, 105, 0.13);
  --mega-accent-shadow: rgba(5, 150, 105, 0.36);
}

@media (min-width: 1280px) {
  .header-mega__products-category-groups :deep(.home-ride-category-strip__groups) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 20px;
  }

  .header-mega__products-category-groups :deep(.home-ride-category-strip__cards) {
    --home-category-visible-cards: 5;
  }

  .header-mega__products-category-groups :deep(.home-ride-category-strip__item:nth-child(3n + 1)) {
    scroll-snap-align: none;
  }

  .header-mega__products-category-groups :deep(.home-ride-category-strip__item:nth-child(4n + 1)) {
    scroll-snap-align: none;
  }

  .header-mega__products-category-groups :deep(.home-ride-category-strip__item:nth-child(5n + 1)) {
    scroll-snap-align: start;
  }

  .header-mega__grid--flat-columns {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    grid-template-rows: repeat(var(--header-mega-flat-menu-row-count), auto);
    grid-auto-flow: column;
    align-items: start;
    align-content: start;
    column-count: initial;
    column-gap: 16px;
    row-gap: 0;
  }

  .header-mega__grid--separated-columns .header-mega__column--standalone {
    gap: 0;
  }

  .header-mega-card:not(.header-mega-card--has-children) {
    margin: 0;
  }

  .header-mega-card:not(.header-mega-card--has-children):lang(zh-CN) {
    --mega-card-title-size: 16px;
  }

  .header-mega-card:not(.header-mega-card--has-children) .header-mega-card__main {
    padding: 8px 16px;
  }
}

.header-mega-enter-active,
.header-mega-leave-active {
  transition:
    opacity 0.24s ease,
    transform 0.36s cubic-bezier(0.2, 0.8, 0.2, 1);
}

.header-mega-enter-active .header-mega__shell,
.header-mega-leave-active .header-mega__shell {
  transition: clip-path 0.36s cubic-bezier(0.2, 0.8, 0.2, 1);
}

.header-mega-enter-from,
.header-mega-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(-16px);
}

.header-mega-enter-from .header-mega__shell,
.header-mega-leave-to .header-mega__shell {
  clip-path: inset(0 0 100% 0);
}

.header-mega-enter-to,
.header-mega-leave-from {
  opacity: 1;
  transform: translateX(-50%) translateY(0);
}

.header-mega-enter-to .header-mega__shell,
.header-mega-leave-from .header-mega__shell {
  clip-path: inset(0 0 0 0);
}

@media (max-width: 1100px) {
  .header-mega__grid {
    column-count: 2;
  }

  .header-mega__grid--resources {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }

  .header-mega__grid--separated-columns {
    grid-template-columns: minmax(200px, 0.68fr) repeat(2, minmax(0, 1fr));
    gap: 12px clamp(16px, 2.8vw, 36px);
  }

  .header-mega__grid--separated-columns .header-mega__column--standalone {
    gap: 8px;
  }

  .header-mega__grid--separated-columns .header-mega__column--nested {
    gap: 24px;
  }

  .header-mega__grid--separated-columns .header-mega-card--has-children .header-mega-card__children {
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    column-gap: 10px;
    row-gap: 6px;
  }

  .header-mega__grid--separated-columns .header-mega-card__child {
    width: 100%;
    justify-content: stretch;
  }

  .header-mega__grid--separated-columns .header-mega-card__child-label {
    text-align: left;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .header-mega__grid--support,
  .header-mega__grid--company,
  .header-mega__grid--guides {
    height: auto;
    min-height: 0;
    grid-template-columns: minmax(200px, 0.68fr) repeat(2, minmax(0, 1fr));
    grid-template-rows: none;
    align-items: start;
    align-content: start;
    gap: 12px clamp(16px, 2.8vw, 36px);
  }
}

@media (max-width: 1279px) {
  .header-mega {
    position: fixed;
    /* Match the desktop header-bottom anchor and let content determine height. */
    inset: calc(var(--site-header-overlay-offset, 7rem) - 1px) 2px auto;
    width: auto;
    transform: none;
    z-index: 10010;
  }

  .header-mega__below-panel-backdrop {
    right: -2px;
    left: -2px;
  }

  .header-mega__shell {
    --header-mega-max-height: calc(var(--tz-mobile-safe-viewport-height, 100vh) - var(--site-header-overlay-offset, 7rem) - 18px);
    --header-mega-collapse-reserved-height: 50px;

    max-height: var(--header-mega-max-height);
    padding-bottom: 0;
    border: 1px solid var(--header-mega-edge);
    border-radius: 14px;
    box-sizing: border-box;
    box-shadow:
      0 24px 64px -28px rgba(20, 32, 43, 0.18),
      inset 0 1px 0 rgba(255, 255, 255, 0.8);
  }

  .header-mega__content {
    flex: 1 1 auto;
    min-height: 0;
    height: auto;
    max-height: none;
    padding: 10px;
  }

  .header-mega__collapse {
    border-radius: 0 0 13px 13px;
  }

  .header-mega__grid {
    column-count: 1;
    column-gap: 0;
  }

  .header-mega__products-grid {
    display: block;
  }

  .header-mega__products-column[hidden] {
    display: none;
  }

  .header-mega__products-recommendations {
    margin-top: 14px;
  }

  .header-mega__products-recommendations :deep(.product-recommendations__grid) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .header-mega__products-column + .header-mega__products-column {
    margin-top: 14px;
  }

  .header-mega__grid--resources {
    display: block;
    column-count: 1;
    column-gap: 0;
  }

  .header-mega__grid--separated-columns,
  .header-mega__grid--support,
  .header-mega__grid--company,
  .header-mega__grid--guides {
    display: block;
    height: auto;
    column-count: 1;
    column-gap: 0;
  }

  .header-mega__grid--separated-columns .header-mega__column {
    display: block;
  }

  .header-mega__grid--separated-columns .header-mega__column--standalone,
  .header-mega__grid--separated-columns .header-mega__column--nested {
    gap: 0;
  }

  .header-mega__grid--support .header-mega-card,
  .header-mega__grid--company .header-mega-card,
  .header-mega__grid--guides .header-mega-card {
    margin: 0 0 5px;
  }

  .header-mega__products-category-groups {
    padding: 0;
    overflow: visible;
  }

  .header-mega-card {
    --mega-card-padding: 8px;
    --mega-card-child-offset: 12px;
    --mega-card-title-size: 14px;
    --mega-card-child-title-size: var(--mega-card-title-size);
    min-height: 0;
    width: 100%;
    margin: 0 0 5px;
    break-inside: avoid;
    border-radius: 10px;
  }

  .header-mega-card__main {
    gap: 7px;
    align-items: center;
    padding: 8px;
  }

  .header-mega-card--has-children .header-mega-card__main,
  .header-mega-card--card-shop .header-mega-card__main {
    padding-bottom: 4px;
  }

  .header-mega-card__title,
  .header-mega-card--feature .header-mega-card__title {
    font-size: var(--mega-card-title-size);
  }

  .header-mega-card__children {
    width: 100%;
    margin-top: 0;
    padding-top: 0;
    padding-right: 8px;
    padding-bottom: 5px;
    padding-left: 8px;
    gap: 3px 6px;
  }

  .header-mega-card__child {
    min-height: 25px;
    justify-content: stretch;
    width: 100%;
    gap: 6px;
    padding: 0.2rem 0.3rem;
    background: transparent;
    font-size: var(--mega-card-child-title-size);
    font-weight: 600;
    line-height: 1.1;
  }

  .header-mega-card__child-label {
    min-width: 0;
    max-width: 100%;
    font-size: var(--mega-card-child-title-size);
    font-weight: 600;
    line-height: 1.1;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .header-mega-card__title {
    white-space: normal;
    overflow-wrap: anywhere;
    font-weight: 600;
    line-height: 1;
  }

  .header-mega-card__child-arrow {
    display: inline-flex;
    flex: 0 0 12px;
    justify-self: end;
    margin-left: 0;
    color: var(--tz-text-muted);
  }

  .header-mega-card__child-arrow :deep(svg) {
    width: 12px;
    height: 12px;
  }

  .header-mega__grid--separated-columns .header-mega-card--has-children .header-mega-card__children {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    column-gap: 6px;
    row-gap: 2px;
  }
}

@media (max-width: 767px) {
  .header-mega {
    inset: 0;
    display: grid;
    align-items: center;
  }

  .header-mega__below-panel-backdrop {
    inset: 0;
    height: auto;
  }

  .header-mega__shell {
    --header-mega-max-height: var(--tz-mobile-dialog-max-height);

    display: flex;
    flex-direction: column;
    padding-bottom: 0;
    border-color: var(--tz-border-subtle);
  }

  .header-mega__mobile-header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--tz-border-subtle);
  }

  .header-mega__content {
    flex: 1 1 auto;
    min-height: 0;
    max-height: none;
    overscroll-behavior-y: contain;
  }

  .header-mega__products-tabs {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px;
    margin-bottom: 14px;
    padding: 4px;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 14px;
    background: var(--tz-surface-subtle);
  }

  .header-mega__products-tabs [role='tab'] {
    min-width: 0;
    min-height: 44px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    padding: 8px 10px;
    color: var(--tz-text-secondary);
    font-size: 0.875rem;
    font-weight: 700;
    line-height: 1.25;
    overflow-wrap: anywhere;
    text-align: center;
  }

  .header-mega__products-tabs [role='tab'][aria-selected='true'] {
    border-color: var(--tz-border-subtle);
    background: var(--tz-card-surface);
    color: var(--tz-text-primary);
    box-shadow: 0 2px 8px -4px rgba(20, 32, 43, 0.28);
  }

  .header-mega__products-tabs [role='tab']:focus-visible {
    outline: 2px solid var(--tz-form-control-focus-border);
    outline-offset: 2px;
  }

  .header-mega__products-column--main-products {
    margin-top: 0;
  }

  .header-mega__products-main-categories :deep(.grid) {
    grid-template-columns: minmax(0, 1fr);
  }

  .header-mega__products-column--categories {
    margin-top: 0;
  }

  .header-mega--tools-drawer {
    position: fixed;
    inset: 0;
    display: block;
    transform: none;
    opacity: 1;
  }

  .header-mega--tools-drawer.header-mega-enter-active,
  .header-mega--tools-drawer.header-mega-leave-active {
    transition: none;
  }

  .header-mega--tools-drawer.header-mega-enter-from,
  .header-mega--tools-drawer.header-mega-enter-to,
  .header-mega--tools-drawer.header-mega-leave-from,
  .header-mega--tools-drawer.header-mega-leave-to {
    transform: none;
    opacity: 1;
  }

  .header-mega--tools-drawer .header-mega__below-panel-backdrop {
    position: absolute;
    inset: 0;
    height: auto;
    background: rgba(15, 23, 42, 0.2);
    backdrop-filter: blur(4px);
    transition: opacity 160ms ease-out;
  }

  .header-mega--tools-drawer.header-mega-enter-from .header-mega__below-panel-backdrop,
  .header-mega--tools-drawer.header-mega-leave-to .header-mega__below-panel-backdrop {
    opacity: 0;
  }

  .header-mega--tools-drawer .header-mega__shell {
    position: absolute;
    top: var(--tz-safe-area-top, 0px);
    bottom: auto;
    left: 0;
    width: 85vw;
    max-width: none;
    height: var(--tz-mobile-safe-viewport-height, 100vh);
    max-height: var(--tz-mobile-safe-viewport-height, 100vh);
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    padding-bottom: 0;
    overflow: hidden;
    border-radius: 0 1rem 1rem 0;
    transform: translateX(0);
    transform-origin: left center;
    transition: transform 280ms cubic-bezier(0.4, 0, 0.2, 1);
    will-change: transform;
  }

  .header-mega--tools-drawer .header-mega__collapse {
    border-radius: 0;
  }

  .header-mega--tools-drawer.header-mega-enter-from .header-mega__shell,
  .header-mega--tools-drawer.header-mega-leave-to .header-mega__shell {
    transform: translateX(-100%);
  }

  .header-mega--tools-drawer .header-mega__mobile-header {
    display: flex;
    flex-shrink: 0;
  }

  .header-mega--tools-drawer .header-mega__content {
    flex: 1 1 auto;
    min-height: 0;
    max-height: none;
    overflow-x: hidden;
    overflow-y: auto;
    overscroll-behavior-y: contain;
    padding-bottom: 12px;
  }

}

.header-mega__grid--separated-columns .header-mega-card--has-children .header-mega-card__children {
  grid-template-columns: minmax(0, 1fr);
}

.header-mega__grid--separated-columns .header-mega-card__child-label {
  white-space: normal;
  overflow-wrap: anywhere;
}
</style>

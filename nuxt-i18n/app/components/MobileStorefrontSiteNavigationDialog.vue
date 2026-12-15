<template>
  <Teleport to="body">
    <div
      class="sidebar-backdrop fixed inset-0 bg-slate-900/20 backdrop-blur-sm z-[9998]"
      data-mobile-page-scroll-lock="true"
      :class="{ 'sidebar-backdrop--open': panelIsOpen }"
      :aria-hidden="!panelIsOpen"
      @click="emit('close')"
    />

    <aside
      class="fixed left-0 top-0 sidepanel-shell pointer-events-none z-[9999]"
      :aria-label="navigationTitle"
      :aria-hidden="!panelIsOpen"
    >
      <section
        ref="dialogElement"
        :id="dialogId"
        class="sidebar-panel relative w-[85vw] md:w-[45vw] h-full flex border tz-border-subtle rounded-none md:rounded-2xl shadow-md pointer-events-auto transition-transform duration-[280ms] ease-in-out"
        :class="panelIsOpen ? 'translate-x-0' : '-translate-x-full'"
        role="dialog"
        aria-modal="true"
        :aria-labelledby="dialogTitleId"
        tabindex="-1"
        @click.stop
        @keydown="handleDialogKeydown"
      >
        <div class="w-full h-full box-border m-0 relative overflow-y-auto pt-3 px-2 pb-0 md:pt-4 md:px-4 md:pb-4 rounded-none md:rounded-2xl">
          <h2 :id="dialogTitleId" class="sr-only">
            {{ navigationTitle }}
          </h2>

          <div
            class="mobile-storefront-site-navigation-dialog__navigation-controls"
            role="group"
            :aria-label="navigationTitle"
            @touchstart.passive="navigationSectionSwipe.handleTouchStart"
            @touchend.passive="navigationSectionSwipe.handleTouchEnd"
            @touchcancel="navigationSectionSwipe.handleTouchCancel"
            @click.capture="navigationSectionSwipe.suppressClickAfterSwipe"
          >
            <button
              class="tz-directional-arrow tz-directional-arrow--compact mobile-storefront-site-navigation-dialog__page-button"
              type="button"
              :aria-label="previousCategoriesLabel"
              :aria-controls="navigationTabListId"
              :disabled="currentNavigationSectionPage === 0"
              @click="goToNavigationSectionPage(currentNavigationSectionPage - 1)"
            >
              <Icon name="lucide:chevron-left" aria-hidden="true" />
            </button>

            <div
              :id="navigationTabListId"
              class="mobile-storefront-site-navigation-dialog__tabs"
              :class="{ 'mobile-storefront-site-navigation-dialog__tabs--single': visibleNavigationSections.length === 1 }"
              role="tablist"
              :aria-label="navigationTitle"
            >
              <button
                v-for="section in visibleNavigationSections"
                :id="sectionTabId(section.id)"
                :key="section.id"
                type="button"
                role="tab"
                class="mobile-storefront-site-navigation-dialog__tab"
                :class="{ 'mobile-storefront-site-navigation-dialog__tab--active': activeNavigationSectionId === section.id }"
                :tabindex="activeNavigationSectionId === section.id ? 0 : -1"
                :aria-selected="activeNavigationSectionId === section.id"
                :aria-controls="sectionPanelId(section.id)"
                @click="activateNavigationSection(section.id)"
                @keydown="handleSectionTabKeydown($event, section.id)"
              >
                <span>{{ t(section.titleKey, section.fallback || section.id) }}</span>
              </button>
            </div>

            <button
              class="tz-directional-arrow tz-directional-arrow--compact mobile-storefront-site-navigation-dialog__page-button"
              type="button"
              :aria-label="nextCategoriesLabel"
              :aria-controls="navigationTabListId"
              :disabled="currentNavigationSectionPage >= navigationSectionPageCount - 1"
              @click="goToNavigationSectionPage(currentNavigationSectionPage + 1)"
            >
              <Icon name="lucide:chevron-right" aria-hidden="true" />
            </button>
          </div>

          <section
            v-for="section in navigationSections"
            :id="sectionPanelId(section.id)"
            :key="section.id"
            class="mobile-storefront-site-navigation-dialog__section-panel"
            role="tabpanel"
            :aria-labelledby="sectionTabId(section.id)"
            :aria-hidden="activeNavigationSectionId !== section.id"
            v-show="activeNavigationSectionId === section.id"
          >
            <template v-if="section.id === 'shop'">
              <div
                v-if="!shopNavigationComponents || shopNavigationTranslationsLoadedLocale !== String(locale || 'en')"
                class="mobile-storefront-site-navigation-dialog__shop-state"
                :aria-busy="!shopNavigationComponentsLoadFailed"
              >
                <NuxtLink
                  class="mobile-storefront-site-navigation-dialog__section-title-link"
                  :to="localePath(section.titleLinkTo || '/shop')"
                  @click="emit('navigate')"
                >
                  {{ t(section.titleKey, section.fallback || section.id) }}
                </NuxtLink>
                <p :role="shopNavigationComponentsLoadFailed ? 'alert' : 'status'">
                  {{ shopNavigationComponentsLoadFailed
                    ? t('header.primaryNavigation.loadFailed', 'The shop menu could not be loaded. Please try again.')
                    : t('header.primaryNavigation.loading', 'Loading menu…') }}
                </p>
                <button
                  v-if="shopNavigationComponentsLoadFailed"
                  type="button"
                  @click="loadShopNavigationComponents"
                >
                  {{ t('common.retry', 'Retry') }}
                </button>
              </div>

              <template v-else>
                <div
                  :id="mobileShopTabListId"
                  class="mobile-storefront-site-navigation-dialog__shop-tabs"
                  role="tablist"
                  :aria-label="t(section.titleKey, section.fallback || section.id)"
                >
                  <button
                    :id="mobileShopTabId('featured')"
                    type="button"
                    role="tab"
                    class="mobile-storefront-site-navigation-dialog__shop-tab"
                    :class="{ 'mobile-storefront-site-navigation-dialog__shop-tab--active': activeMobileShopTab === 'featured' }"
                    :tabindex="activeMobileShopTab === 'featured' ? 0 : -1"
                    :aria-selected="activeMobileShopTab === 'featured'"
                    :aria-controls="mobileShopPanelId('featured')"
                    @click="activeMobileShopTab = 'featured'"
                    @keydown="handleMobileShopTabKeydown($event, 'featured')"
                  >
                    {{ t('home.mainProductCategories.eyebrow', 'Featured') }}
                  </button>
                  <button
                    :id="mobileShopTabId('categories')"
                    type="button"
                    role="tab"
                    class="mobile-storefront-site-navigation-dialog__shop-tab"
                    :class="{ 'mobile-storefront-site-navigation-dialog__shop-tab--active': activeMobileShopTab === 'categories' }"
                    :tabindex="activeMobileShopTab === 'categories' ? 0 : -1"
                    :aria-selected="activeMobileShopTab === 'categories'"
                    :aria-controls="mobileShopPanelId('categories')"
                    @click="activeMobileShopTab = 'categories'"
                    @keydown="handleMobileShopTabKeydown($event, 'categories')"
                  >
                    {{ t('shopCategoryMenu.ariaLabel', 'Categories') }}
                  </button>
                </div>

                <div
                  :id="mobileShopPanelId('featured')"
                  class="mobile-storefront-site-navigation-dialog__shop-panel"
                  role="tabpanel"
                  :aria-labelledby="mobileShopTabId('featured')"
                  :hidden="activeMobileShopTab !== 'featured'"
                  :tabindex="activeMobileShopTab === 'featured' ? 0 : undefined"
                >
                  <Suspense v-if="activeMobileShopTab === 'featured'">
                    <component
                      :is="shopNavigationComponents.homeMainProductCategories"
                      section-anchor-id="mobile-storefront-navigation-main-product-categories"
                      :show-heading="false"
                    />
                    <template #fallback>
                      <p role="status">{{ t('header.primaryNavigation.loading', 'Loading menu…') }}</p>
                    </template>
                  </Suspense>
                </div>

                <div
                  :id="mobileShopPanelId('categories')"
                  class="mobile-storefront-site-navigation-dialog__shop-panel"
                  role="tabpanel"
                  :aria-labelledby="mobileShopTabId('categories')"
                  :hidden="activeMobileShopTab !== 'categories'"
                  :tabindex="activeMobileShopTab === 'categories' ? 0 : undefined"
                >
                  <component
                    v-if="activeMobileShopTab === 'categories'"
                    :is="shopNavigationComponents.homeRideCategoryStrip"
                    section-anchor-id="mobile-storefront-navigation-product-categories"
                    :category-group-columns="1"
                    category-group-id-prefix="mobile-storefront-navigation-product-category"
                    :all-categories-label="t('shopCategoryMenu.all', 'All')"
                    show-category-data-states
                    @navigate="emit('navigate')"
                    @open-product-filter="emit('open-product-filter')"
                  />
                </div>
              </template>
            </template>
            <template v-else>
              <NuxtLink
                v-if="section.titleLinkTo && section.id !== 'tools'"
                class="mobile-storefront-site-navigation-dialog__section-title-link"
                :to="localePath(section.titleLinkTo)"
                @click="emit('navigate')"
              >
                {{ t(section.titleKey, section.fallback || section.id) }}
              </NuxtLink>
              <PrimaryToolNavigationCards
                v-if="section.id === 'tools'"
                :cards="primaryToolsNavigationCards"
                compact
                @navigate="emit('navigate')"
              />
              <FooterMenus
                v-if="section.id !== 'tools'"
                :menus="[section]"
                initially-open
                hide-section-titles
                :wait-for-translations="false"
                :id-prefix="`mobile-storefront-navigation-${section.id}`"
                @navigate="emit('navigate')"
              />
            </template>
          </section>
        </div>
      </section>
    </aside>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, shallowRef, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import FooterMenus from '~/components/FooterMenus.vue'
import PrimaryToolNavigationCards from '~/components/PrimaryToolNavigationCards.vue'
import { useHorizontalSwipeForMobilePaginatedCards } from '~/composables/useHorizontalSwipeForMobilePaginatedCards'
import { usePageMessages } from '~/composables/usePageMessages'
import { useStorefrontFooterNavigationSections } from '~/composables/useStorefrontFooterNavigationSections'
import { preloadHeaderPrimaryNavigationShopComponents } from '~/utils/headerPrimaryNavigationShopComponentPreloading'
import { primaryMegaNavSections } from '~/utils/primaryMegaNav'

const props = defineProps<{
  open: boolean
  dialogId: string
}>()

const emit = defineEmits<{
  close: []
  navigate: []
  'open-product-filter': []
}>()

type MobileShopTabId = 'categories' | 'featured'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages: loadHomePageMessages } = usePageMessages('home')
const {
  allFooterNavigationSections,
  loadProductCategories,
} = useStorefrontFooterNavigationSections()
const primaryToolsNavigationCards = primaryMegaNavSections.find(section => section.id === 'tools')?.cards || []
const dialogElement = ref<HTMLElement | null>(null)
const panelIsOpen = ref(false)
const activeNavigationSectionId = ref('shop')
const activeMobileShopTab = ref<MobileShopTabId>('featured')
const currentNavigationSectionPage = ref(0)
const mobileNavigationSectionsPerPage = 2
const shopNavigationComponents = shallowRef<Awaited<ReturnType<typeof preloadHeaderPrimaryNavigationShopComponents>> | null>(null)
const shopNavigationComponentsLoadFailed = ref(false)
const shopNavigationTranslationsLoadedLocale = ref('')
const dialogTitleId = computed(() => `${props.dialogId}-title`)
const navigationTabListId = computed(() => `${props.dialogId}-tab-list`)
const mobileShopTabListId = computed(() => `${props.dialogId}-shop-tab-list`)
const navigationTitle = computed(() => t('header.mobilePrimaryNavigation.ariaLabel', 'Site navigation') as string)
const previousCategoriesLabel = computed(() => (
  t('header.mobilePrimaryNavigation.previousCategories', 'Previous categories') as string
))
const nextCategoriesLabel = computed(() => (
  t('header.mobilePrimaryNavigation.nextCategories', 'Next categories') as string
))
const navigationSections = computed(() => (
  [...allFooterNavigationSections.value].sort((left, right) => {
    if (left.id === 'shop') return -1
    if (right.id === 'shop') return 1
    return 0
  })
))
const navigationSectionPageCount = computed(() => (
  Math.ceil(navigationSections.value.length / mobileNavigationSectionsPerPage)
))
const visibleNavigationSections = computed(() => {
  const firstSectionIndex = currentNavigationSectionPage.value * mobileNavigationSectionsPerPage
  return navigationSections.value.slice(
    firstSectionIndex,
    firstSectionIndex + mobileNavigationSectionsPerPage,
  )
})
const navigationSectionSwipe = useHorizontalSwipeForMobilePaginatedCards((direction) => {
  const pageChange = direction === 'next' ? 1 : -1
  goToNavigationSectionPage(currentNavigationSectionPage.value + pageChange)
})

watch(navigationSections, (sections) => {
  const activeSectionIndex = sections.findIndex(section => section.id === activeNavigationSectionId.value)
  if (activeSectionIndex < 0) {
    activeNavigationSectionId.value = sections[0]?.id || ''
    currentNavigationSectionPage.value = 0
    return
  }

  currentNavigationSectionPage.value = Math.floor(activeSectionIndex / mobileNavigationSectionsPerPage)
}, { immediate: true })

const sectionTabId = (sectionId: string) => `${props.dialogId}-section-tab-${sectionId}`
const sectionPanelId = (sectionId: string) => `${props.dialogId}-section-panel-${sectionId}`
const mobileShopTabId = (tabId: MobileShopTabId) => `${props.dialogId}-shop-tab-${tabId}`
const mobileShopPanelId = (tabId: MobileShopTabId) => `${props.dialogId}-shop-panel-${tabId}`

async function loadShopNavigationComponents(): Promise<void> {
  const requestedLocale = String(locale.value || 'en')
  shopNavigationComponentsLoadFailed.value = false
  shopNavigationTranslationsLoadedLocale.value = ''

  try {
    await loadHomePageMessages(requestedLocale)
    if (String(locale.value || 'en') !== requestedLocale) return
    shopNavigationTranslationsLoadedLocale.value = requestedLocale
    if (!shopNavigationComponents.value) {
      shopNavigationComponents.value = await preloadHeaderPrimaryNavigationShopComponents()
    }
  } catch {
    if (String(locale.value || 'en') !== requestedLocale) return
    shopNavigationComponentsLoadFailed.value = true
  }
}

function handleMobileShopTabKeydown(event: KeyboardEvent, currentTab: MobileShopTabId): void {
  const isRightToLeft = document.documentElement.dir === 'rtl'
  const nextKey = isRightToLeft ? 'ArrowLeft' : 'ArrowRight'
  const previousKey = isRightToLeft ? 'ArrowRight' : 'ArrowLeft'
  let nextTab: MobileShopTabId

  if (event.key === nextKey || event.key === previousKey) {
    nextTab = currentTab === 'categories' ? 'featured' : 'categories'
  } else if (event.key === 'Home') {
    nextTab = 'featured'
  } else if (event.key === 'End') {
    nextTab = 'categories'
  } else {
    return
  }

  event.preventDefault()
  activeMobileShopTab.value = nextTab
  void nextTick(() => {
    document.getElementById(mobileShopTabId(nextTab))?.focus()
  })
}

function activateNavigationSection(sectionId: string): void {
  const sectionIndex = navigationSections.value.findIndex(section => section.id === sectionId)
  if (sectionIndex < 0) return

  activeNavigationSectionId.value = sectionId
  currentNavigationSectionPage.value = Math.floor(sectionIndex / mobileNavigationSectionsPerPage)
}

function goToNavigationSectionPage(page: number): void {
  const lastPage = Math.max(0, navigationSectionPageCount.value - 1)
  const nextPage = Math.max(0, Math.min(page, lastPage))
  currentNavigationSectionPage.value = nextPage

  const firstSectionOnPage = navigationSections.value[
    nextPage * mobileNavigationSectionsPerPage
  ]
  if (firstSectionOnPage) activeNavigationSectionId.value = firstSectionOnPage.id
}

function handleSectionTabKeydown(event: KeyboardEvent, currentSectionId: string): void {
  const currentIndex = navigationSections.value.findIndex(section => section.id === currentSectionId)
  if (currentIndex < 0) return

  const isRightToLeft = document.documentElement.dir === 'rtl'
  const nextIndex = event.key === 'Home'
    ? 0
    : event.key === 'End'
      ? navigationSections.value.length - 1
      : event.key === (isRightToLeft ? 'ArrowLeft' : 'ArrowRight')
        ? (currentIndex + 1) % navigationSections.value.length
        : event.key === (isRightToLeft ? 'ArrowRight' : 'ArrowLeft')
          ? (currentIndex - 1 + navigationSections.value.length) % navigationSections.value.length
          : -1

  if (nextIndex < 0) return

  event.preventDefault()
  const nextSection = navigationSections.value[nextIndex]
  if (!nextSection) return

  activateNavigationSection(nextSection.id)
  void nextTick(() => {
    document.getElementById(sectionTabId(nextSection.id))?.focus()
  })
}

watch(() => props.open, (nextOpen) => {
  if (!nextOpen) {
    panelIsOpen.value = false
    return
  }

  void nextTick(() => {
    panelIsOpen.value = true
  })
}, { immediate: true })

watch([() => props.open, activeNavigationSectionId, locale], ([nextOpen, nextSectionId]) => {
  if (nextOpen && nextSectionId === 'shop') void loadShopNavigationComponents()
}, { immediate: true })

// The footer can remain deferred until it becomes visible. Start the shared
// category request when this menu opens so the SHOP branch can converge on
// the same links even when the footer has not hydrated yet.
if (import.meta.client) {
  void loadProductCategories()
}

function handleDialogKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Tab') return

  const focusableElements = Array.from(
    dialogElement.value?.querySelectorAll<HTMLElement>(
      'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])',
    ) || [],
  ).filter(element => element.getClientRects().length > 0)
  const firstFocusableElement = focusableElements[0]
  const lastFocusableElement = focusableElements.at(-1)

  if (event.shiftKey && (
    document.activeElement === firstFocusableElement ||
    document.activeElement === dialogElement.value
  )) {
    event.preventDefault()
    lastFocusableElement?.focus()
  } else if (!event.shiftKey && document.activeElement === lastFocusableElement) {
    event.preventDefault()
    firstFocusableElement?.focus()
  }
}

onMounted(() => {
  void nextTick(() => {
    dialogElement.value?.focus()
  })
})
</script>

<style scoped>
.sidebar-panel {
  background: var(--tz-card-surface);
}

.sidebar-backdrop {
  opacity: 0;
  pointer-events: none;
  transition: opacity 160ms ease-out;
}

.sidebar-backdrop--open {
  opacity: 1;
  pointer-events: auto;
}

.sidepanel-shell {
  height: var(--tz-mobile-safe-viewport-height, 100vh);
}

@supports (height: 100svh) {
  .sidepanel-shell {
    height: var(--tz-mobile-safe-viewport-height, 100svh);
  }
}

@supports (height: 100dvh) {
  .sidepanel-shell {
    height: var(--tz-mobile-safe-viewport-height, 100dvh);
  }
}

@media (max-width: 767px) {
  .sidepanel-shell {
    top: var(--tz-safe-area-top, 0px);
  }

  .sidepanel-shell > .sidebar-panel > div {
    padding-bottom: var(--tz-mobile-modal-safe-padding-bottom, 0.75rem);
  }
}

.mobile-storefront-site-navigation-dialog__navigation-controls {
  display: grid;
  grid-template-columns: var(--tz-mobile-directional-arrow-button-size, 2.5rem) minmax(0, 1fr) var(--tz-mobile-directional-arrow-button-size, 2.5rem);
  align-items: center;
  gap: 0.4rem;
  margin: 0 -0.5rem 0.75rem;
  padding: 0.25rem 0.5rem 0.35rem;
  border-block: 1px solid color-mix(in srgb, var(--tz-border-strong) 72%, var(--tz-site-accent, #059669) 28%);
  background: color-mix(in srgb, var(--tz-card-surface) 95%, var(--tz-site-accent, #059669) 5%);
  touch-action: pan-y;
}

.mobile-storefront-site-navigation-dialog__page-button:not(:disabled),
.mobile-storefront-site-navigation-dialog__page-button:not(:disabled):hover {
  border-color: #000;
  background: #000;
  color: #fff;
}

.mobile-storefront-site-navigation-dialog__tabs {
  display: grid;
  min-width: 0;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.25rem;
}

.mobile-storefront-site-navigation-dialog__tabs--single .mobile-storefront-site-navigation-dialog__tab {
  grid-column: 1 / -1;
}

.mobile-storefront-site-navigation-dialog__tab {
  position: relative;
  display: flex;
  height: 3.25rem;
  min-width: 0;
  align-items: center;
  justify-content: center;
  padding: 0.4rem 0.3rem;
  border: 0;
  border-bottom: 3px solid transparent;
  background: transparent;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  font-weight: 700;
  -webkit-text-stroke: 0.35px currentColor;
  line-height: 1.25;
  overflow-wrap: anywhere;
  text-align: center;
  white-space: normal;
}

.mobile-storefront-site-navigation-dialog__tab span {
  display: -webkit-box;
  min-width: 0;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.mobile-storefront-site-navigation-dialog__tab--active {
  border-bottom-color: var(--tz-site-accent, #059669);
  color: var(--tz-text-accent, #059669);
}

.mobile-storefront-site-navigation-dialog__tab:focus-visible {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: -2px;
}

.mobile-storefront-site-navigation-dialog__section-title-link {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  color: var(--tz-text-accent, #059669);
  font-weight: 700;
  text-decoration: none;
}

.mobile-storefront-site-navigation-dialog__shop-tabs {
  display: flex;
  gap: 0.15rem;
  margin: 0.15rem 0 0.85rem;
  padding: 0.15rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 9999px;
  background: var(--tz-surface-subtle);
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scrollbar-width: none;
  scroll-snap-type: x proximity;
}

.mobile-storefront-site-navigation-dialog__shop-tabs::-webkit-scrollbar {
  display: none;
}

.mobile-storefront-site-navigation-dialog__shop-tab {
  flex: 1 0 max-content;
  min-width: 0;
  min-height: 2.25rem;
  padding: 0.25rem 0.9rem;
  border: 1px solid transparent;
  border-radius: 9999px;
  background: transparent;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 700;
  line-height: 1.25;
  text-align: center;
  white-space: nowrap;
  scroll-snap-align: start;
}

.mobile-storefront-site-navigation-dialog__shop-tab--active {
  border-color: var(--tz-border-subtle);
  background: var(--tz-card-surface);
  color: var(--tz-text-accent, #059669);
  box-shadow: 0 2px 8px -4px rgba(20, 32, 43, 0.28);
}

.mobile-storefront-site-navigation-dialog__shop-tab:focus-visible {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: 1px;
}

.mobile-storefront-site-navigation-dialog__shop-panel {
  min-width: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel[hidden] {
  display: none;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.page-content-shell) {
  padding-inline: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(#mobile-storefront-navigation-product-categories) {
  padding-block: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-ride-category-strip__groups) {
  grid-template-columns: minmax(0, 1fr);
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-main-product-categories) {
  padding-block: 0;
}

.mobile-storefront-site-navigation-dialog__shop-panel :deep(.home-main-product-categories__paged-grid) {
  grid-template-columns: minmax(0, 1fr);
}

.mobile-storefront-site-navigation-dialog__shop-state {
  color: var(--tz-text-secondary);
}

.mobile-storefront-site-navigation-dialog__shop-state p {
  margin: 0.5rem 0;
}

.mobile-storefront-site-navigation-dialog__shop-state button {
  min-height: 2.5rem;
  padding: 0.45rem 0.85rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.6rem;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  font-weight: 700;
}

.mobile-storefront-site-navigation-dialog__section-panel[aria-hidden='true'] {
  display: none;
}

</style>

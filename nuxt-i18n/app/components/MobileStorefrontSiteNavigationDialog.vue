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
        <div
          class="w-full h-full box-border m-0 relative overflow-y-auto pt-0 px-2 pb-0 md:pt-4 md:px-4 md:pb-4 rounded-none md:rounded-2xl"
          :class="{ 'mobile-storefront-site-navigation-dialog__content--shop-detail': isSectionDetailOpen && activeNavigationSection?.id === 'shop' }"
        >
          <h2 :id="dialogTitleId" class="sr-only">
            {{ navigationTitle }}
          </h2>

          <div
            class="mobile-storefront-site-navigation-dialog__navigation-controls"
            role="group"
            :aria-label="navigationTitle"
          >
            <button
              ref="backToCategoriesButton"
              v-if="isSectionDetailOpen"
              class="mobile-storefront-site-navigation-dialog__back-button"
              type="button"
              :aria-label="backToCategoriesLabel"
              @click="returnToNavigationOverview"
            >
              <Icon name="lucide:arrow-left" aria-hidden="true" />
              <span>{{ backToCategoriesLabel }}</span>
            </button>
            <button
              class="mobile-storefront-site-navigation-dialog__close-button"
              :class="{ 'mobile-storefront-site-navigation-dialog__close-button--detail': isSectionDetailOpen }"
              type="button"
              :aria-label="closeNavigationLabel"
              @click="emit('close')"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </div>

          <section
            v-if="!isSectionDetailOpen"
            class="mobile-storefront-site-navigation-dialog__overview"
            :aria-label="navigationTitle"
          >
            <button
              v-for="section in navigationSections"
              :id="navigationSectionButtonId(section.id)"
              :key="section.id"
              class="mobile-storefront-site-navigation-dialog__category"
              type="button"
              @click="activateNavigationSection(section.id)"
            >
              <span>{{ t(section.titleKey, section.fallback || section.id) }}</span>
              <Icon name="lucide:chevron-right" aria-hidden="true" />
            </button>
          </section>

          <Transition name="mobile-storefront-site-navigation-dialog__section-transition" mode="out-in">
            <section
              v-if="isSectionDetailOpen && activeNavigationSection"
              :id="sectionPanelId(activeNavigationSection.id)"
              :key="activeNavigationSection.id"
              class="mobile-storefront-site-navigation-dialog__section-panel"
              :class="{ 'mobile-storefront-site-navigation-dialog__section-panel--shop': activeNavigationSection.id === 'shop' }"
              :aria-label="t(activeNavigationSection.titleKey, activeNavigationSection.fallback || activeNavigationSection.id)"
            >
            <template v-if="activeNavigationSection.id === 'shop'">
              <div
                v-if="!shopNavigationComponents || shopNavigationTranslationsLoadedLocale !== String(locale || 'en')"
                class="mobile-storefront-site-navigation-dialog__shop-state"
                :aria-busy="!shopNavigationComponentsLoadFailed"
              >
                <NuxtLink
                  class="mobile-storefront-site-navigation-dialog__section-title-link"
                  :to="localePath(activeNavigationSection.titleLinkTo || '/shop')"
                  @click="emit('navigate')"
                >
                  {{ t(activeNavigationSection.titleKey, activeNavigationSection.fallback || activeNavigationSection.id) }}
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
                  {{ t('header.mobilePrimaryNavigation.retry', 'Retry') }}
                </button>
              </div>

              <template v-else>
                <div
                  :id="mobileShopTabListId"
                  class="mobile-storefront-site-navigation-dialog__shop-tabs"
                  role="tablist"
                  :aria-label="t(activeNavigationSection.titleKey, activeNavigationSection.fallback || activeNavigationSection.id)"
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
                      :show-eyebrow="false"
                      :show-shop-all-link="false"
                      :retry-label="t('header.mobilePrimaryNavigation.retry', 'Retry')"
                    />
                    <template #fallback>
                      <p role="status">{{ t('header.primaryNavigation.loading', 'Loading menu…') }}</p>
                    </template>
                  </Suspense>
                </div>

                <div
                  :id="mobileShopPanelId('categories')"
                  class="mobile-storefront-site-navigation-dialog__shop-panel mobile-storefront-site-navigation-dialog__shop-panel--categories"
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
                    pin-navigation-actions-to-bottom
                    show-mobile-category-card-swipe-peek
                    show-category-data-states
                    @navigate="emit('navigate')"
                    @open-product-filter="emit('open-product-filter')"
                  />
                </div>
              </template>
            </template>
            <template v-else>
              <NuxtLink
                v-if="activeNavigationSection.titleLinkTo && activeNavigationSection.id !== 'tools'"
                class="mobile-storefront-site-navigation-dialog__section-title-link"
                :to="localePath(activeNavigationSection.titleLinkTo)"
                @click="emit('navigate')"
              >
                {{ t(activeNavigationSection.titleKey, activeNavigationSection.fallback || activeNavigationSection.id) }}
              </NuxtLink>
              <PrimaryToolNavigationCards
                v-if="activeNavigationSection.id === 'tools'"
                :cards="primaryToolsNavigationCards"
                compact
                @navigate="emit('navigate')"
              />
              <FooterMenus
                v-if="activeNavigationSection.id !== 'tools'"
                :menus="[activeNavigationSection]"
                initially-open
                hide-section-titles
                show-page-navigation-icons
                :wait-for-translations="false"
                :id-prefix="`mobile-storefront-navigation-${activeNavigationSection.id}`"
                @navigate="emit('navigate')"
              />
            </template>
            </section>
          </Transition>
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
const backToCategoriesButton = ref<HTMLButtonElement | null>(null)
const panelIsOpen = ref(false)
const activeNavigationSectionId = ref('shop')
const activeMobileShopTab = ref<MobileShopTabId>('featured')
const isSectionDetailOpen = ref(false)
const shopNavigationComponents = shallowRef<Awaited<ReturnType<typeof preloadHeaderPrimaryNavigationShopComponents>> | null>(null)
const shopNavigationComponentsLoadFailed = ref(false)
const shopNavigationTranslationsLoadedLocale = ref('')
const dialogTitleId = computed(() => `${props.dialogId}-title`)
const mobileShopTabListId = computed(() => `${props.dialogId}-shop-tab-list`)
const navigationTitle = computed(() => t('header.mobilePrimaryNavigation.ariaLabel', 'Site navigation') as string)
const closeNavigationLabel = computed(() => (
  t('header.mobilePrimaryNavigation.close', 'Close navigation') as string
))
const backToCategoriesLabel = computed(() => t('header.mobilePrimaryNavigation.backToCategories', 'Back to categories') as string)
const navigationSections = computed(() => (
  [...allFooterNavigationSections.value].sort((left, right) => {
    if (left.id === 'shop') return -1
    if (right.id === 'shop') return 1
    return 0
  })
))
const activeNavigationSection = computed(() => (
  navigationSections.value.find(section => section.id === activeNavigationSectionId.value) || null
))
watch(navigationSections, (sections) => {
  const activeSectionIndex = sections.findIndex(section => section.id === activeNavigationSectionId.value)
  if (activeSectionIndex < 0) {
    activeNavigationSectionId.value = sections[0]?.id || ''
    return
  }
}, { immediate: true })

const navigationSectionButtonId = (sectionId: string) => `${props.dialogId}-overview-category-${sectionId}`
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
  if (!navigationSections.value.some(section => section.id === sectionId)) return

  activeNavigationSectionId.value = sectionId
  isSectionDetailOpen.value = true
  void nextTick(() => backToCategoriesButton.value?.focus())
}

function returnToNavigationOverview(): void {
  isSectionDetailOpen.value = false
  void nextTick(() => {
    document.getElementById(navigationSectionButtonId(activeNavigationSectionId.value))?.focus()
  })
}

watch(() => props.open, (nextOpen) => {
  if (!nextOpen) {
    panelIsOpen.value = false
    isSectionDetailOpen.value = false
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
  top: 0;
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
    top: 0;
  }

  .sidepanel-shell > .sidebar-panel > div {
    padding-bottom: var(--tz-mobile-modal-safe-padding-bottom, 0.75rem);
  }

  .mobile-storefront-site-navigation-dialog__content--shop-detail {
    display: flex;
    min-height: 0;
    flex-direction: column;
    overflow: hidden;
  }

  .mobile-storefront-site-navigation-dialog__section-panel--shop {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
    overflow: hidden;
  }

  .mobile-storefront-site-navigation-dialog__shop-tabs {
    flex: 0 0 auto;
  }

  .mobile-storefront-site-navigation-dialog__shop-panel:not([hidden]) {
    min-height: 0;
    flex: 1 1 0;
    overflow-y: auto;
    overscroll-behavior: contain;
  }

  .mobile-storefront-site-navigation-dialog__shop-panel--categories:not([hidden]) {
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .mobile-storefront-site-navigation-dialog__shop-panel--categories:not([hidden]) :deep(#mobile-storefront-navigation-product-categories) {
    min-height: 0;
    flex: 1 1 auto;
  }
}

.mobile-storefront-site-navigation-dialog__navigation-controls {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 3.25rem;
  margin: 0 -0.5rem 0.75rem;
  padding: 0.25rem 0.5rem 0.35rem;
  border-block: 1px solid var(--tz-border-subtle);
  background: var(--tz-surface-subtle);
}

.mobile-storefront-site-navigation-dialog__close-button,
.mobile-storefront-site-navigation-dialog__back-button {
  position: absolute;
  display: inline-flex;
  min-height: 2.5rem;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 9999px;
  background: transparent;
  color: var(--tz-text-primary);
  box-shadow: none;
  transition: transform 180ms ease, background-color 180ms ease;
}

.mobile-storefront-site-navigation-dialog__close-button {
  left: 50%;
  width: 2.5rem;
  background: #000;
  color: #fff;
  transform: translateX(-50%);
  transition: left 220ms ease, right 220ms ease, transform 220ms ease, background-color 180ms ease;
}

.mobile-storefront-site-navigation-dialog__close-button--detail {
  left: calc(100% - 3rem);
  transform: none;
}

.mobile-storefront-site-navigation-dialog__back-button {
  left: 0.5rem;
  gap: 0.35rem;
  padding-inline: 0.75rem;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 700;
}

.mobile-storefront-site-navigation-dialog__close-button:hover,
.mobile-storefront-site-navigation-dialog__back-button:hover,
.mobile-storefront-site-navigation-dialog__back-button:focus-visible {
  background: transparent;
  transform: translateY(-1px);
}

.mobile-storefront-site-navigation-dialog__close-button:hover,
.mobile-storefront-site-navigation-dialog__close-button:focus-visible {
  background: #111;
}

.mobile-storefront-site-navigation-dialog__close-button:not(.mobile-storefront-site-navigation-dialog__close-button--detail):hover,
.mobile-storefront-site-navigation-dialog__close-button:not(.mobile-storefront-site-navigation-dialog__close-button--detail):focus-visible {
  transform: translate(-50%, -1px);
}

.mobile-storefront-site-navigation-dialog__close-button:focus-visible,
.mobile-storefront-site-navigation-dialog__back-button:focus-visible,
.mobile-storefront-site-navigation-dialog__category:focus-visible {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: 2px;
}

.mobile-storefront-site-navigation-dialog__overview {
  display: grid;
  gap: 0.3rem;
  padding: 0.25rem 0 1rem;
}

.mobile-storefront-site-navigation-dialog__category {
  display: flex;
  width: 100%;
  box-sizing: border-box;
  min-height: 2.75rem;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.3rem 0.75rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.8rem;
  background: var(--tz-surface-subtle);
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 750;
  text-align: start;
  transition: border-color 180ms ease, background-color 180ms ease, transform 180ms ease;
}

.mobile-storefront-site-navigation-dialog__category:hover {
  border-color: color-mix(in srgb, var(--tz-site-accent, #059669) 42%, var(--tz-border-subtle));
  background: color-mix(in srgb, var(--tz-surface-subtle) 82%, var(--tz-site-accent, #059669) 18%);
  transform: translateX(2px);
}

.mobile-storefront-site-navigation-dialog__category svg {
  flex: 0 0 auto;
  color: var(--tz-text-accent, #059669);
}

.mobile-storefront-site-navigation-dialog__section-transition-enter-active,
.mobile-storefront-site-navigation-dialog__section-transition-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.mobile-storefront-site-navigation-dialog__section-transition-enter-from {
  opacity: 0;
  transform: translateX(1rem);
}

.mobile-storefront-site-navigation-dialog__section-transition-leave-to {
  opacity: 0;
  transform: translateX(-1rem);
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

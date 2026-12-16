<template>
  <div class="faqs-page">
    <header class="faqs-page__header">
      <div class="faqs-page__header-main">
        <h1 class="faqs-page__title">{{ t('supportFaqs.title') }}</h1>
      </div>
      <p class="faqs-page__intro">
        {{ t('supportFaqs.ui.pageIntro') }}
      </p>
    </header>

    <StorefrontFaqLoadingAndFailurePlaceholder
      :loading="pending"
      :failed="Boolean(error)"
      :has-saved-answers="allPages.length > 0"
      :empty="!pending && !error && allPages.length === 0"
      @retry="refreshAllFaqData()"
    />

    <!-- 搜索框 -->
    <div v-if="allPages.length > 0" class="faqs-search">
      <input
        v-model="searchQuery"
        type="text"
        :placeholder="t('supportFaqs.ui.searchPlaceholder')"
        class="faqs-search__input"
      />
      <span v-if="searchQuery" class="faqs-search__clear" @click="searchQuery = ''">✕</span>
    </div>

    <div v-if="allPages.length > 0" class="faqs-layout">
      <!-- FAQ page filters -->
      <aside class="faqs-sidebar" :aria-label="t('supportFaqs.ui.pagesAriaLabel', 'FAQ pages')">
        <div class="faqs-sidebar__label">{{ t('supportFaqs.ui.pagesLabel', 'FAQ pages') }}</div>
        <div ref="mobilePageSelector" class="faqs-mobile-page-selector">
          <button
            ref="mobilePageSelectorButton"
            type="button"
            class="faqs-mobile-page-select"
            :aria-label="t('supportFaqs.ui.pagesAriaLabel', 'FAQ pages')"
            aria-haspopup="listbox"
            :aria-expanded="mobilePageSelectorOpen"
            :aria-controls="mobilePageSelectorOpen ? 'faqs-mobile-page-options' : undefined"
            @click="toggleMobilePageSelector"
          >
            <span class="faqs-mobile-page-select__label">{{ activePageTitle }}</span>
            <svg
              class="faqs-mobile-page-select__chevron"
              :class="{ 'is-open': mobilePageSelectorOpen }"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
              aria-hidden="true"
            >
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="m6 9 6 6 6-6" />
            </svg>
          </button>
          <Transition name="faqs-mobile-page-options">
            <div
              v-if="mobilePageSelectorOpen"
              id="faqs-mobile-page-options"
              class="faqs-mobile-page-select__options"
              :class="{ 'is-above': mobilePageSelectorOpensAbove }"
              :style="{ maxHeight: `${mobilePageSelectorMaxHeight}px` }"
              role="listbox"
              :aria-label="t('supportFaqs.ui.pagesAriaLabel', 'FAQ pages')"
            >
              <button
                v-for="page in mobilePageOptions"
                :key="page.id"
                :ref="(element) => setMobilePageOptionElement(element, page.id)"
                type="button"
                class="faqs-mobile-page-select__option"
                :class="{ 'is-active': activePageId === page.id }"
                role="option"
                :aria-selected="activePageId === page.id"
                @click="selectMobileFaqPage(page.id)"
              >
                {{ page.title }}
              </button>
            </div>
          </Transition>
        </div>
        <div class="faqs-tabs">
          <button
            type="button"
            class="premium-button faqs-tabs__button"
            :class="{ 'premium-button--active': activePageId === 'all' }"
            @click="activePageId = 'all'"
          >
            <span class="faqs-tabs__label">{{ t('supportFaqs.ui.all') }}</span>
            <span class="faqs-tabs__dot" aria-hidden="true" />
          </button>
          <button
            v-for="(page, index) in allPages"
            :key="page.pageId"
            type="button"
            class="premium-button faqs-tabs__button"
            :class="{ 'premium-button--active': activePageId === page.pageId }"
            @click="activePageId = page.pageId"
          >
            <span class="faqs-tabs__label">
              <span class="faqs-tabs__index">{{ formatPageIndex(index) }}.</span>
              {{ page.title || page.pageId }}
            </span>
            <span class="faqs-tabs__dot" aria-hidden="true" />
          </button>
        </div>
      </aside>

    <!-- FAQ 内容 -->
    <div v-if="filteredItems.length > 0" class="faqs-content">
      <Transition
        enter-active-class="transition-opacity duration-300 ease-out"
        leave-active-class="transition-opacity duration-200 ease-in"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
        mode="out-in"
      >
        <div :key="activePageId + searchQuery" class="faqs-content__results">
          <GlobalAllFaqsDesktopGroupedSearchResultsPanel
            :groups="displayedGroups"
            :expanded-items="expandedItems"
            @toggle-item="toggleItem"
          />
          <GlobalAllFaqsMobileGroupedSearchResultsPanel
            :groups="displayedGroups"
            :expanded-items="expandedItems"
            @toggle-item="toggleItem"
          />
        </div>
      </Transition>

    </div>

    <!-- 无结果 -->
    <div v-else class="faqs-empty">
      <p>{{ t('supportFaqs.ui.noResults', { query: searchQuery }) }}</p>
    </div>
    </div>

    <div
      v-if="hasMoreGroups && activePageId === 'all' && !searchQuery"
      class="faqs-load-more flex justify-center mt-4 mb-8"
    >
      <button
        type="button"
          class="tz-pill-button-standard-size gap-2 px-8 rounded-full text-sm font-bold bg-[var(--tz-action-primary)] text-white hover:bg-[var(--tz-action-primary-hover)] hover:shadow-[0_8px_18px_rgba(15,23,42,0.16)] transition-all"
        @click="loadMoreGroups"
      >
        {{ t('supportFaqs.ui.viewMoreContent') }}
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
        </svg>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ComponentPublicInstance } from 'vue'
import { useHead, useI18n } from '#imports'
import GlobalAllFaqsDesktopGroupedSearchResultsPanel from '~/components/faq/GlobalAllFaqsDesktopGroupedSearchResultsPanel.vue'
import GlobalAllFaqsMobileGroupedSearchResultsPanel from '~/components/faq/GlobalAllFaqsMobileGroupedSearchResultsPanel.vue'
import StorefrontFaqLoadingAndFailurePlaceholder from '~/components/faq/StorefrontFaqLoadingAndFailurePlaceholder.vue'
import { useGlobalAllFaqsSearchAndGroupedResults } from '~/composables/useGlobalAllFaqsSearchAndGroupedResults'
import { usePageMessages } from '~/composables/usePageMessages'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import { createFaqPageJsonLd, createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

definePageMeta({
  layout: 'support',
  footerLabelKey: 'support.nav.faqs',
  footerLabelFallback: 'All FAQs',
})

const { locale, t } = useI18n()
const { canonicalUrl } = useStorefrontSeoLinks()
const { loadPageMessages } = usePageMessages('supportFaqs')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const {
  allPages,
  pending,
  error,
  refreshAllFaqData,
  searchQuery,
  activePageId,
  expandedItems,
  filteredItems,
  displayedGroups,
  hasMoreGroups,
  toggleItem,
  loadMoreGroups,
} = await useGlobalAllFaqsSearchAndGroupedResults()

const mobilePageSelector = ref<HTMLDivElement | null>(null)
const mobilePageSelectorButton = ref<HTMLButtonElement | null>(null)
const mobilePageSelectorOpen = ref(false)
const mobilePageSelectorOpensAbove = ref(false)
const mobilePageSelectorMaxHeight = ref(0)
const mobilePageOptionElements = new Map<string, HTMLButtonElement>()

const mobilePageOptions = computed(() => [
  { id: 'all', title: t('supportFaqs.ui.all') },
  ...allPages.value.map(page => ({ id: page.pageId, title: page.title || page.pageId })),
])

const activePageTitle = computed(() => (
  mobilePageOptions.value.find(page => page.id === activePageId.value)?.title || t('supportFaqs.ui.all')
))

const setMobilePageOptionElement = (
  element: Element | ComponentPublicInstance | null,
  pageId: string,
) => {
  const optionElement = element instanceof HTMLButtonElement
    ? element
    : null

  if (optionElement) mobilePageOptionElements.set(pageId, optionElement)
  else mobilePageOptionElements.delete(pageId)
}

const updateMobilePageSelectorPosition = () => {
  const button = mobilePageSelectorButton.value
  if (!button) return

  const buttonBounds = button.getBoundingClientRect()
  const viewportHeight = window.visualViewport?.height || window.innerHeight
  const availableSpaceAbove = Math.max(0, buttonBounds.top - 12)
  const availableSpaceBelow = Math.max(0, viewportHeight - buttonBounds.bottom - 12)

  mobilePageSelectorOpensAbove.value = availableSpaceAbove > availableSpaceBelow
  mobilePageSelectorMaxHeight.value = Math.min(
    384,
    mobilePageSelectorOpensAbove.value ? availableSpaceAbove : availableSpaceBelow,
  )
}

const toggleMobilePageSelector = () => {
  mobilePageSelectorOpen.value = !mobilePageSelectorOpen.value
  if (mobilePageSelectorOpen.value) updateMobilePageSelectorPosition()
}

const selectMobileFaqPage = (pageId: string) => {
  activePageId.value = pageId
  mobilePageSelectorOpen.value = false
  mobilePageSelectorButton.value?.focus()
}

const handleMobilePageSelectorOutsidePointerDown = (event: PointerEvent) => {
  if (!mobilePageSelector.value?.contains(event.target as Node)) {
    mobilePageSelectorOpen.value = false
  }
}

const handleMobilePageSelectorKeydown = (event: KeyboardEvent) => {
  if (!mobilePageSelector.value?.contains(event.target as Node)) return

  if (event.key === 'Escape' && mobilePageSelectorOpen.value) {
    event.preventDefault()
    mobilePageSelectorOpen.value = false
    mobilePageSelectorButton.value?.focus()
    return
  }

  if (!mobilePageSelectorOpen.value) return

  const activePageIndex = mobilePageOptions.value.findIndex(page => page.id === activePageId.value)
  const focusedPageIndex = mobilePageOptions.value.findIndex(({ id }) => (
    mobilePageOptionElements.get(id) === document.activeElement
  ))
  const currentIndex = focusedPageIndex >= 0 ? focusedPageIndex : Math.max(activePageIndex, 0)
  let nextIndex = currentIndex

  if (event.key === 'ArrowDown') nextIndex = Math.min(currentIndex + 1, mobilePageOptions.value.length - 1)
  else if (event.key === 'ArrowUp') nextIndex = Math.max(currentIndex - 1, 0)
  else if (event.key === 'Home') nextIndex = 0
  else if (event.key === 'End') nextIndex = mobilePageOptions.value.length - 1
  else return

  event.preventDefault()
  const nextPageOption = mobilePageOptions.value[nextIndex]
  if (nextPageOption) mobilePageOptionElements.get(nextPageOption.id)?.focus()
}

const handleMobilePageSelectorViewportResize = () => {
  if (mobilePageSelectorOpen.value) updateMobilePageSelectorPosition()
}

onMounted(() => {
  document.addEventListener('pointerdown', handleMobilePageSelectorOutsidePointerDown)
  document.addEventListener('keydown', handleMobilePageSelectorKeydown)
  window.addEventListener('resize', handleMobilePageSelectorViewportResize)
  window.visualViewport?.addEventListener('resize', handleMobilePageSelectorViewportResize)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', handleMobilePageSelectorOutsidePointerDown)
  document.removeEventListener('keydown', handleMobilePageSelectorKeydown)
  window.removeEventListener('resize', handleMobilePageSelectorViewportResize)
  window.visualViewport?.removeEventListener('resize', handleMobilePageSelectorViewportResize)
})

const displayedFaqPageStructuredData = computed(() => createFaqPageJsonLd({
  canonicalUrl: canonicalUrl.value,
  pageId: 'support-faqs',
  inLanguage: getStorefrontLocaleLanguageTag(locale.value),
  visibleQuestionsAndAnswers: displayedGroups.value.flatMap(group => group.items),
}))

useHead(() => ({
  title: t('supportFaqs.ui.allFaqsMetaTitle'),
  meta: [{ name: 'description', content: t('supportFaqs.metaDescription') }],
  script: displayedFaqPageStructuredData.value
    ? [{ ...createSeoJsonLdScript(displayedFaqPageStructuredData.value), key: 'support-faqs-structured-data' }]
    : [],
}))

const formatPageIndex = (index: number) => String(index + 1).padStart(2, '0')
</script>

<style scoped>
.faqs-page {
  width: 100%;
  max-width: none;
  margin: 0 auto;
  padding-inline: 6px;
  box-sizing: border-box;
}

.faqs-page__status-badge,
.faqs-sidebar__label,
.faqs-tabs__index,
.faqs-tabs__dot {
  display: none;
}

.faqs-mobile-page-select {
  display: none;
}

.faqs-mobile-page-selector {
  position: relative;
  z-index: 20;
}

.faqs-page__title {
  margin: 0 0 0.5rem;
  color: var(--tz-text-primary);
  font-size: 1.25rem;
  font-weight: 900;
  line-height: 1.2;
  text-align: center;
  text-transform: uppercase;
}

.faqs-page__intro {
  margin: 0 auto 1.5rem;
  font-size: 0.95rem;
  color: var(--tz-text-secondary);
  max-width: 600px;
  text-align: center;
}

.faqs-search {
  position: relative;
  margin-bottom: 2rem;
  max-width: 600px;
  margin-left: auto;
  margin-right: auto;
}

.faqs-search__input {
  width: 100%;
  box-sizing: border-box;
  min-height: 3rem;
  padding: 0.625rem 2.5rem 0.625rem 1rem;
  border-radius: 9999px;
  border: 1px solid rgba(148, 163, 184, 0.1);
  background: var(--tz-input-surface);
  color: var(--tz-text-primary);
  font-size: 0.95rem;
  transition: all 0.2s;
}

.faqs-search__input::placeholder {
  color: var(--tz-text-muted);
}

.faqs-search__input:focus {
  outline: none;
  border-color: var(--tz-form-control-focus-border);
  background: var(--tz-input-surface);
  box-shadow: 0 0 0 4px var(--tz-form-control-focus-ring);
}

.faqs-search__clear {
  position: absolute;
  right: 1.25rem;
  top: 50%;
  transform: translateY(-50%);
  color: var(--tz-text-muted);
  cursor: pointer;
  font-size: 14px;
}

.faqs-search__clear:hover {
  color: #e2e8f0;
}

.faqs-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: 2.5rem;
  justify-content: center;
}

.faqs-empty {
  text-align: center;
  padding: 4rem 1rem;
  color: var(--tz-text-muted);
  font-size: 1rem;
  background: var(--tz-form-panel-surface);
  border-radius: 1rem;
  border: 1px dashed rgba(148, 163, 184, 0.2);
}

@media (min-width: 768px) {
  .faqs-page {
    padding: 2rem 1.25rem 2.25rem;
    border-radius: 1.25rem;
    background-color: var(--tz-card-surface);
    background-image: radial-gradient(rgba(20, 32, 43, 0.04) 1px, transparent 0);
    background-size: 24px 24px;
    color: var(--tz-text-primary);
  }

  .faqs-page__header {
    margin-bottom: 1rem;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid rgba(20, 32, 43, 0.12);
  }

  .faqs-page__header-main {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
  }

  .faqs-page__title {
    margin: 0;
    text-align: left;
  }

  .faqs-page__status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.4rem;
    flex-shrink: 0;
    padding: 0.18rem 0.65rem;
    border-radius: 999px;
    border: 1px solid rgba(4, 120, 87, 0.28);
    background: rgba(5, 150, 105, 0.2);
    color: var(--tz-text-accent);
    font-size: 14px;
    font-weight: 900;
    line-height: 1.2;
    text-transform: uppercase;
  }

  .faqs-page__status-dot {
    width: 0.38rem;
    height: 0.38rem;
    border-radius: 999px;
    background: #059669;
    box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.22);
    animation: faqs-page-status-pulse 1s ease-in-out infinite alternate;
  }

  .faqs-page__intro {
    max-width: none;
    margin: 0.25rem 0 0;
    color: var(--tz-text-secondary);
    font-size: 14px;
    text-align: left;
  }

  .faqs-search {
    max-width: none;
    margin-bottom: 1.5rem;
  }

  .faqs-search__input {
    padding: 0.78rem 2.5rem 0.78rem 1rem;
    border-radius: 0.9rem;
    border-color: rgba(20, 32, 43, 0.14);
    background: var(--tz-card-surface);
    font-size: 14px;
  }

  .faqs-search__input:focus {
    border-color: var(--tz-form-control-focus-border);
    background: var(--tz-input-surface);
    box-shadow: 0 0 0 4px var(--tz-form-control-focus-ring);
  }

  .faqs-layout {
    display: grid;
    grid-template-columns: clamp(15rem, 21vw, 18rem) minmax(0, 1fr);
    gap: 1.5rem;
    align-items: stretch;
  }

  .faqs-sidebar {
    position: sticky;
    top: calc(112px + 1rem);
    display: grid;
    align-content: start;
    min-width: 0;
    max-width: 100%;
    gap: 0.25rem;
    box-sizing: border-box;
    padding: 0.75rem;
    border: 1px solid rgba(20, 32, 43, 0.14);
    border-radius: 1rem;
    background: var(--tz-card-surface);
    overflow: hidden;
  }

  .faqs-sidebar__label {
    display: block;
    padding: 0.25rem 0.75rem 0.35rem;
    color: var(--tz-text-muted);
    font-size: 14px;
    font-weight: 900;
    line-height: 1.2;
    text-transform: uppercase;
  }

  .faqs-tabs {
    display: grid;
    min-width: 0;
    width: 100%;
    gap: 0.25rem;
    justify-content: stretch;
    margin-bottom: 0;
  }

  .faqs-tabs__button.premium-button {
    display: flex;
    justify-content: space-between;
    width: 100%;
    min-width: 0;
    max-width: 100%;
    min-height: 2.35rem;
    box-sizing: border-box;
    padding: 0.68rem 0.85rem;
    border: 0;
    border-radius: 0.75rem;
    background: transparent !important;
    box-shadow: none !important;
    color: var(--tz-text-secondary);
    font-size: 14px;
    font-weight: 900;
    line-height: 1.25;
    text-align: left;
    text-transform: uppercase;
  }

  .faqs-tabs__button.premium-button:hover {
    color: var(--tz-text-primary);
    background: rgba(20, 32, 43, 0.04) !important;
    transform: none;
  }

  .faqs-tabs__button.premium-button--active {
    color: #ffffff !important;
    background: var(--tz-text-primary) !important;
    box-shadow: 0 8px 18px rgba(20, 32, 43, 0.16) !important;
  }

  .faqs-tabs__label {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .faqs-tabs__index {
    display: inline;
  }

  .faqs-tabs__dot {
    display: block;
    width: 0.42rem;
    height: 0.42rem;
    flex: 0 0 auto;
    border-radius: 999px;
    background: #cbd5e1;
  }

  .faqs-tabs__button.premium-button--active .faqs-tabs__dot {
    background: #059669;
    box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.2);
  }

  .faqs-content {
    display: flex;
    min-width: 0;
    flex-direction: column;
  }

  .faqs-content__results {
    height: 100%;
    min-height: 0;
  }

  .faqs-content__results :deep(.global-all-faqs-desktop-grouped-search-results-panel) {
    height: 100%;
    min-height: 100%;
  }

  .faqs-content__results :deep(.desktop-faq-master-detail__list),
  .faqs-content__results :deep(.desktop-faq-master-detail__detail-content) {
    max-height: none;
    overflow: visible;
  }

  .faqs-load-more {
    margin-left: calc(clamp(15rem, 21vw, 18rem) + 1.5rem);
  }

  .faqs-empty {
    grid-column: 2;
    background: var(--tz-card-surface);
    border-color: rgba(20, 32, 43, 0.14);
  }
}

@media (max-width: 767px) {
  .faqs-sidebar {
    margin-bottom: 1.25rem;
  }

  .faqs-mobile-page-select {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    width: 100%;
    box-sizing: border-box;
    min-height: 3rem;
    padding: 0.5rem 1rem;
    border: 1px solid rgba(148, 163, 184, 0.35);
    border-radius: 9999px;
    background: var(--tz-card-surface);
    color: var(--tz-text-primary);
    font-size: 1rem;
    font-weight: 700;
    line-height: 1.25;
    text-align: left;
    cursor: pointer;
  }

  .faqs-mobile-page-select:focus-visible {
    outline: 2px solid var(--tz-form-control-focus-border);
    outline-offset: 2px;
  }

  .faqs-mobile-page-select__label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .faqs-mobile-page-select__chevron {
    width: 1.1rem;
    height: 1.1rem;
    flex: 0 0 auto;
    transition: transform 0.2s ease;
  }

  .faqs-mobile-page-select__chevron.is-open {
    transform: rotate(180deg);
  }

  .faqs-mobile-page-select__options {
    position: absolute;
    right: 0;
    left: 0;
    top: calc(100% + 0.5rem);
    display: grid;
    gap: 0.15rem;
    padding: 0.35rem;
    overflow-y: auto;
    overscroll-behavior: contain;
    border: 1px solid rgba(148, 163, 184, 0.45);
    border-radius: 1rem;
    background: var(--tz-card-surface);
    box-shadow: 0 14px 30px rgba(15, 23, 42, 0.2);
  }

  .faqs-mobile-page-select__options.is-above {
    top: auto;
    bottom: calc(100% + 0.5rem);
  }

  .faqs-mobile-page-select__option {
    width: 100%;
    min-height: 2.75rem;
    padding: 0.65rem 0.75rem;
    border: 0;
    border-radius: 0.7rem;
    background: transparent;
    color: var(--tz-text-primary);
    font: inherit;
    line-height: 1.3;
    text-align: left;
    cursor: pointer;
  }

  .faqs-mobile-page-select__option:hover,
  .faqs-mobile-page-select__option:focus-visible {
    background: rgba(20, 32, 43, 0.06);
    outline: none;
  }

  .faqs-mobile-page-select__option.is-active {
    background: var(--tz-action-primary);
    color: #ffffff;
  }

  .faqs-mobile-page-options-enter-active,
  .faqs-mobile-page-options-leave-active {
    transition: opacity 0.15s ease, transform 0.15s ease;
  }

  .faqs-mobile-page-options-enter-from,
  .faqs-mobile-page-options-leave-to {
    opacity: 0;
    transform: translateY(-0.35rem);
  }

  .faqs-mobile-page-select__options.is-above.faqs-mobile-page-options-enter-from,
  .faqs-mobile-page-select__options.is-above.faqs-mobile-page-options-leave-to {
    transform: translateY(0.35rem);
  }

  .faqs-tabs {
    display: none;
  }
}

@media (min-width: 768px) and (max-width: 980px) {
  .faqs-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .faqs-sidebar {
    position: static;
  }

  .faqs-load-more {
    margin-left: 0;
  }

  .faqs-tabs {
    grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr));
  }

  .faqs-empty {
    grid-column: auto;
  }
}

@keyframes faqs-page-status-pulse {
  from {
    opacity: 0.45;
    transform: scale(0.86);
  }

  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>

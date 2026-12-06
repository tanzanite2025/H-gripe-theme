<template>
  <Teleport to="body">
    <Transition name="header-product-quick-search">
      <div
        v-if="open"
        class="header-product-quick-search-backdrop"
        @click.self="closeDialog"
      >
        <section
          class="header-product-quick-search-dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="header-product-quick-search-title"
          @click.stop
        >
          <header class="header-product-quick-search-header">
            <span class="header-product-quick-search-icon" aria-hidden="true">
              <Icon name="lucide:search" />
            </span>
            <div class="header-product-quick-search-heading">
              <h2 id="header-product-quick-search-title">
                {{ t('sidebar.searchProducts', 'Search Products') }}
              </h2>
            </div>
            <button
              type="button"
              class="header-product-quick-search-close tz-global-close-btn"
              :aria-label="t('common.close', 'Close')"
              @click="closeDialog"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </header>

          <form
            class="header-product-quick-search-form"
            role="search"
            @submit.prevent="submitProductQuickSearch"
          >
            <label class="sr-only" for="header-product-quick-search-input">
              {{ t('sidebar.searchProductPlaceholder', 'Enter product name...') }}
            </label>
            <Icon
              name="lucide:search"
              class="header-product-quick-search-form-icon"
              aria-hidden="true"
            />
            <input
              id="header-product-quick-search-input"
              ref="searchInputRef"
              v-model="searchQuery"
              class="header-product-quick-search-input"
              type="search"
              autocomplete="off"
              :placeholder="t('sidebar.searchProductPlaceholder', 'Enter product name...')"
            >
            <button
              v-if="searchQuery"
              type="button"
              class="header-product-quick-search-clear"
              :aria-label="t('filter.clearSearch', 'Clear search')"
              @click="clearProductQuickSearchInput"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
            <button
              class="header-product-quick-search-submit"
              type="submit"
              :disabled="!trimmedSearchQuery"
            >
              {{ t('sidebar.search', 'Search') }}
            </button>
          </form>

          <section
            v-if="matchingPopularSearchKeywords.length > 0"
            class="header-product-quick-search-suggestions"
            :aria-label="t('search.popularAriaLabel', 'Popular searches')"
          >
            <h3>{{ t('search.popularTitle', 'Popular searches') }}</h3>
            <div class="header-product-quick-search-keywords">
              <button
                v-for="keyword in matchingPopularSearchKeywords"
                :key="keyword"
                type="button"
                class="header-product-quick-search-keyword"
                @click="selectPopularSearchKeyword(keyword)"
              >
                {{ keyword }}
              </button>
            </div>
          </section>

          <footer class="header-product-quick-search-footer">
            <span>{{ t('sidebar.searchProductPlaceholder', 'Enter product name...') }}</span>
            <span class="header-product-quick-search-enter-hint">
              <kbd>Enter</kbd>
              <span>{{ t('sidebar.search', 'Search') }}</span>
            </span>
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from '#imports'
import { popularSearchKeywords } from '~/utils/popularSearchKeywords'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [query: string]
}>()

const { t } = useI18n()
const searchInputRef = ref<HTMLInputElement | null>(null)
const searchQuery = ref('')

const trimmedSearchQuery = computed(() => searchQuery.value.trim())
const matchingPopularSearchKeywords = computed(() => {
  const normalizedQuery = trimmedSearchQuery.value.toLowerCase()
  if (!normalizedQuery) return popularSearchKeywords

  return popularSearchKeywords.filter(keyword => (
    keyword.toLowerCase().includes(normalizedQuery)
  ))
})

const focusProductQuickSearchInput = async () => {
  await nextTick()
  searchInputRef.value?.focus()
}

const clearProductQuickSearchInput = () => {
  searchQuery.value = ''
  void focusProductQuickSearchInput()
}

const selectPopularSearchKeyword = (keyword: string) => {
  searchQuery.value = keyword
  void focusProductQuickSearchInput()
}

const closeDialog = () => {
  emit('close')
}

const submitProductQuickSearch = async () => {
  const query = trimmedSearchQuery.value
  if (!query) {
    await focusProductQuickSearchInput()
    return
  }

	emit('submit', query)
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    searchQuery.value = ''
    void focusProductQuickSearchInput()
  },
  { immediate: true, flush: 'post' },
)
</script>

<style scoped>
.header-product-quick-search-backdrop {
  position: fixed;
  inset: 0;
  z-index: 14500;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  overflow-y: auto;
  padding: calc(var(--site-header-overlay-offset, 64px) + 1rem) 1rem 2rem;
  background: rgba(12, 22, 32, 0.48);
  backdrop-filter: blur(8px);
}

.header-product-quick-search-dialog {
  width: min(100%, 42rem);
  overflow: hidden;
  border: 1px solid rgba(5, 150, 105, 0.28);
  border-radius: 1.25rem;
  background: var(--tz-card-surface, #fff);
  color: var(--tz-text-primary, #18212b);
  box-shadow: 0 28px 90px rgba(8, 18, 28, 0.3);
}

.header-product-quick-search-header {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  padding: 1.25rem 1.4rem 0.8rem;
}

.header-product-quick-search-icon {
  display: inline-flex;
  width: 2.7rem;
  height: 2.7rem;
  flex: 0 0 2.7rem;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(5, 150, 105, 0.16);
  border-radius: 0.95rem;
  background: rgba(5, 150, 105, 0.08);
  color: #059669;
}

.header-product-quick-search-icon :deep(svg) {
  width: 1.2rem;
  height: 1.2rem;
}

.header-product-quick-search-heading {
  min-width: 0;
  flex: 1;
}

.header-product-quick-search-heading h2 {
  margin: 0;
  color: var(--tz-text-primary, #18212b);
  font-size: 1.08rem;
  font-weight: 720;
  line-height: 1.3;
}

.header-product-quick-search-close {
  flex: 0 0 auto;
}

.header-product-quick-search-form {
  display: flex;
  min-height: 3.6rem;
  align-items: center;
  gap: 0.7rem;
  margin: 0.6rem 1.4rem 1.25rem;
  padding: 0.4rem 0.45rem 0.4rem 1rem;
  border: 1px solid rgba(20, 32, 43, 0.14);
  border-radius: 0.95rem;
  background: var(--tz-input-surface, #f7f9fa);
  box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.04);
  transition: border-color 160ms ease, box-shadow 160ms ease;
}

.header-product-quick-search-form:focus-within {
  border-color: rgba(5, 150, 105, 0.7);
  box-shadow: 0 0 0 4px rgba(5, 150, 105, 0.1);
}

.header-product-quick-search-form-icon {
  width: 1.2rem;
  height: 1.2rem;
  flex: 0 0 1.2rem;
  color: #059669;
}

.header-product-quick-search-input {
  width: 100%;
  min-width: 0;
  height: 2.65rem;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--tz-text-primary, #18212b);
  font-size: 1rem;
}

.header-product-quick-search-input::placeholder {
  color: var(--tz-text-muted, #77818c);
}

.header-product-quick-search-clear {
  display: inline-flex;
  width: 2rem;
  height: 2rem;
  flex: 0 0 2rem;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--tz-text-secondary, #637080);
  cursor: pointer;
}

.header-product-quick-search-clear:hover {
  background: rgba(20, 32, 43, 0.07);
}

.header-product-quick-search-clear :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.header-product-quick-search-submit {
  min-height: 2.75rem;
  flex: 0 0 auto;
  padding: 0 1.05rem;
  border: 0;
  border-radius: 0.72rem;
  background: #059669;
  color: #fff;
  font-size: 0.9rem;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 160ms ease, opacity 160ms ease;
}

.header-product-quick-search-submit:hover:not(:disabled) {
  background: #047857;
}

.header-product-quick-search-submit:disabled {
  cursor: default;
  opacity: 0.48;
}

.header-product-quick-search-suggestions {
  padding: 0 1.4rem 1.25rem;
}

.header-product-quick-search-suggestions h3 {
  margin: 0 0 0.7rem;
  color: var(--tz-text-secondary, #637080);
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.header-product-quick-search-keywords {
  display: flex;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.header-product-quick-search-keyword {
  min-height: 2.2rem;
  padding: 0.35rem 0.75rem;
  border: 1px solid rgba(20, 32, 43, 0.11);
  border-radius: 999px;
  background: var(--tz-surface-subtle, #f2f5f6);
  color: var(--tz-text-secondary, #637080);
  font-size: 14px;
  cursor: pointer;
  transition: border-color 150ms ease, color 150ms ease, background-color 150ms ease;
}

.header-product-quick-search-keyword:hover,
.header-product-quick-search-keyword:focus-visible {
  border-color: rgba(5, 150, 105, 0.48);
  background: rgba(5, 150, 105, 0.08);
  color: #047857;
  outline: none;
}

.header-product-quick-search-footer {
  display: flex;
  min-height: 2.8rem;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.55rem 1.4rem;
  border-top: 1px solid rgba(20, 32, 43, 0.08);
  color: var(--tz-text-muted, #77818c);
  font-size: 14px;
}

.header-product-quick-search-enter-hint {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  white-space: nowrap;
}

.header-product-quick-search-enter-hint kbd {
  padding: 0.15rem 0.4rem;
  border: 1px solid rgba(20, 32, 43, 0.15);
  border-bottom-width: 2px;
  border-radius: 0.35rem;
  background: var(--tz-input-surface, #f7f9fa);
  color: var(--tz-text-secondary, #637080);
  font: inherit;
}

.header-product-quick-search-enter-hint span {
  color: var(--tz-text-secondary, #637080);
}

.header-product-quick-search-enter-active,
.header-product-quick-search-leave-active {
  transition: opacity 180ms ease;
}

.header-product-quick-search-enter-active .header-product-quick-search-dialog,
.header-product-quick-search-leave-active .header-product-quick-search-dialog {
  transition: transform 180ms ease, opacity 180ms ease;
}

.header-product-quick-search-enter-from,
.header-product-quick-search-leave-to {
  opacity: 0;
}

.header-product-quick-search-enter-from .header-product-quick-search-dialog,
.header-product-quick-search-leave-to .header-product-quick-search-dialog {
  transform: translateY(-0.6rem) scale(0.99);
  opacity: 0;
}

@media (max-width: 600px) {
  .header-product-quick-search-backdrop {
    padding: calc(var(--site-header-overlay-offset, 64px) + 0.5rem) 0.75rem 1rem;
  }

  .header-product-quick-search-dialog {
    border-radius: 1rem;
  }

  .header-product-quick-search-header {
    gap: 0.65rem;
    padding: 1rem 1rem 0.7rem;
  }

  .header-product-quick-search-form {
    gap: 0.45rem;
    margin: 0.55rem 1rem 1rem;
    padding-left: 0.75rem;
  }

  .header-product-quick-search-submit {
    padding: 0 0.75rem;
  }

  .header-product-quick-search-suggestions {
    padding: 0 1rem 1rem;
  }

  .header-product-quick-search-footer {
    padding-inline: 1rem;
  }
}
</style>

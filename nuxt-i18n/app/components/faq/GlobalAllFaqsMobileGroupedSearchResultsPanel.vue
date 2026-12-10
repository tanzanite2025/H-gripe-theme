<template>
  <div class="global-all-faqs-mobile-grouped-search-results-panel">
    <div
      v-for="group in groups"
      :key="group.pageId"
      class="global-all-faqs-mobile-grouped-search-results-panel__group"
    >
      <div class="global-all-faqs-mobile-grouped-search-results-panel__group-header">
        <h3 class="tz-faq-page-title tz-text-primary">
          {{ group.pageTitle }}
        </h3>
      </div>

      <div class="global-all-faqs-mobile-grouped-search-results-panel__list">
        <div
          v-for="item in group.items"
          :key="item.id"
          class="global-all-faqs-mobile-grouped-search-results-panel__item"
          :class="{ 'is-expanded': expandedItems.has(item.id) }"
        >
          <button
            type="button"
            class="global-all-faqs-mobile-grouped-search-results-panel__item-button"
            :class="{ 'is-expanded': expandedItems.has(item.id) }"
            @click="emit('toggle-item', item.id)"
          >
            <span class="global-all-faqs-mobile-grouped-search-results-panel__question">
              {{ item.question }}
            </span>
            <span
              class="global-all-faqs-mobile-grouped-search-results-panel__icon"
              :class="{ 'is-expanded': expandedItems.has(item.id) }"
              aria-hidden="true"
            >
              <svg
                class="global-all-faqs-mobile-grouped-search-results-panel__chevron"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M19 9l-7 7-7-7"
                />
              </svg>
            </span>
          </button>

          <Transition
            enter-active-class="transition-all duration-200 ease-out"
            leave-active-class="transition-all duration-150 ease-in"
            enter-from-class="opacity-0 max-h-0"
            enter-to-class="opacity-100 max-h-none"
            leave-from-class="opacity-100 max-h-none"
            leave-to-class="opacity-0 max-h-0"
          >
            <div
              v-show="expandedItems.has(item.id)"
              class="global-all-faqs-mobile-grouped-search-results-panel__answer-wrap"
            >
              <div class="global-all-faqs-mobile-grouped-search-results-panel__answer">
                <FaqAnswerContent
                  :answer="item.answer"
                  :image-url="item.answerImageUrl"
                  :image-alt="item.answerImageAlt"
                  :image-width="item.answerImageWidth"
                  :image-height="item.answerImageHeight"
                />
                <a
                  v-if="item.sourcePagePath"
                  :href="localePath(item.sourcePagePath)"
                  class="global-all-faqs-mobile-grouped-search-results-panel__source-page"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  {{ t('faq.ui.viewSourcePage') }}: {{ item.pageTitle }}
                  <Icon name="lucide:external-link" aria-hidden="true" />
                </a>
              </div>
            </div>
          </Transition>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import FaqAnswerContent from '~/components/FaqAnswerContent.vue'
import { useI18n, useLocalePath } from '#imports'
import type { GlobalAllFaqsDisplayGroup } from '~/data/faq'

defineProps<{
  groups: GlobalAllFaqsDisplayGroup[]
  expandedItems: ReadonlySet<string>
}>()

const { t } = useI18n()
const localePath = useLocalePath()

const emit = defineEmits<{
  'toggle-item': [itemId: string]
}>()
</script>

<style scoped>
.global-all-faqs-mobile-grouped-search-results-panel {
  display: block;
  min-width: 0;
}

.global-all-faqs-mobile-grouped-search-results-panel__group {
  margin-bottom: 2rem;
  padding: 1rem;
  border-radius: 1.25rem;
  background: var(--tz-card-surface);
  box-shadow: 0 8px 30px rgba(20, 32, 43, 0.1);
}

.global-all-faqs-mobile-grouped-search-results-panel__group-header {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 1rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid rgba(20, 32, 43, 0.12);
}

.global-all-faqs-mobile-grouped-search-results-panel__group-header h3 {
  margin: 0;
  text-align: center;
}

.global-all-faqs-mobile-grouped-search-results-panel__list {
  overflow: hidden;
  border: 1px solid rgba(20, 32, 43, 0.12);
  border-radius: 1rem;
  background: var(--tz-card-surface);
  box-shadow: 0 4px 16px rgba(20, 32, 43, 0.08);
}

.global-all-faqs-mobile-grouped-search-results-panel__item {
  border-bottom: 1px solid rgba(20, 32, 43, 0.1);
}

.global-all-faqs-mobile-grouped-search-results-panel__item:last-child {
  border-bottom: 0;
}

.global-all-faqs-mobile-grouped-search-results-panel__item-button {
  display: flex;
  width: 100%;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.9rem 1rem;
  border: 0;
  background: transparent;
  color: var(--tz-text-primary);
  text-align: left;
  cursor: pointer;
  transition: background 0.2s ease;
}

.global-all-faqs-mobile-grouped-search-results-panel__item-button:hover,
.global-all-faqs-mobile-grouped-search-results-panel__item-button.is-expanded {
  background: rgba(20, 32, 43, 0.04);
}

.global-all-faqs-mobile-grouped-search-results-panel__question {
  min-width: 0;
  flex: 1;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-faq-question);
  line-height: 1.45;
}

.global-all-faqs-mobile-grouped-search-results-panel__icon {
  display: inline-flex;
  width: 1.25rem;
  height: 1.25rem;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  color: var(--tz-text-muted);
  transition: transform 0.2s ease, color 0.2s ease;
}

.global-all-faqs-mobile-grouped-search-results-panel__icon.is-expanded {
  color: var(--tz-text-accent);
  transform: rotate(180deg);
}

.global-all-faqs-mobile-grouped-search-results-panel__chevron {
  width: 1rem;
  height: 1rem;
}

.global-all-faqs-mobile-grouped-search-results-panel__answer-wrap {
  overflow: hidden;
  background:
    linear-gradient(0deg, rgba(20, 32, 43, 0.025), rgba(20, 32, 43, 0.025)),
    var(--tz-card-surface);
}

.global-all-faqs-mobile-grouped-search-results-panel__answer {
  padding: 0.25rem 0.9rem 1rem;
  color: var(--tz-text-secondary);
  line-height: 1.7;
}

.global-all-faqs-mobile-grouped-search-results-panel__source-page {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.85rem;
  color: var(--tz-text-accent);
  font-size: 14px;
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.15em;
}

.global-all-faqs-mobile-grouped-search-results-panel__source-page :deep(svg) {
  width: 0.9rem;
  height: 0.9rem;
  flex: 0 0 auto;
}

@media (min-width: 768px) {
  .global-all-faqs-mobile-grouped-search-results-panel {
    display: none;
  }
}
</style>

<template>
  <div class="global-all-faqs-mobile-search-accordion">
    <div
      v-for="item in items"
      :key="item.id"
      class="global-all-faqs-mobile-search-accordion__item"
      :class="{ 'is-expanded': expandedItems.has(item.id) }"
    >
      <button
        type="button"
        class="global-all-faqs-mobile-search-accordion__button"
        :class="{ 'is-expanded': expandedItems.has(item.id) }"
        :aria-expanded="expandedItems.has(item.id)"
        :aria-controls="answerId(item.id)"
        @click="emit('toggle-item', item.id)"
      >
        <span class="global-all-faqs-mobile-search-accordion__main">
          <span class="global-all-faqs-mobile-search-accordion__question">
            {{ item.question }}
          </span>
        </span>
        <Icon
          name="lucide:chevron-down"
          class="global-all-faqs-mobile-search-accordion__icon"
          :class="{ 'is-expanded': expandedItems.has(item.id) }"
          aria-hidden="true"
        />
      </button>

      <Transition
        enter-active-class="transition-all duration-300 ease-out"
        leave-active-class="transition-all duration-200 ease-in"
        enter-from-class="opacity-0 max-h-0"
        enter-to-class="opacity-100 max-h-[60rem]"
        leave-from-class="opacity-100 max-h-[60rem]"
        leave-to-class="opacity-0 max-h-0"
      >
        <div
          v-if="expandedItems.has(item.id)"
          :id="answerId(item.id)"
          class="global-all-faqs-mobile-search-accordion__answer-wrap"
          role="region"
          :aria-label="item.question"
        >
          <div class="global-all-faqs-mobile-search-accordion__answer">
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
              class="global-all-faqs-mobile-search-accordion__source-page"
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
</template>

<script setup lang="ts">
import FaqAnswerContent from '~/components/FaqAnswerContent.vue'
import { useI18n, useLocalePath } from '#imports'
import type { GlobalAllFaqFlatItem } from '~/data/faq'

defineProps<{
  items: GlobalAllFaqFlatItem[]
  expandedItems: ReadonlySet<string>
}>()

const emit = defineEmits<{
  'toggle-item': [itemId: string]
}>()

const { t } = useI18n()
const localePath = useLocalePath()

const answerId = (itemId: string) => (
  `global-faq-mobile-answer-${itemId.replace(/[^a-zA-Z0-9_-]/g, '-')}`
)
</script>

<style scoped>
.global-all-faqs-mobile-search-accordion {
  display: grid;
  gap: 0.45rem;
}

.global-all-faqs-mobile-search-accordion__item {
  overflow: hidden;
  border: 1px solid transparent;
  border-radius: 0.7rem;
  background: var(--tz-card-surface, #ffffff);
}

.global-all-faqs-mobile-search-accordion__item.is-expanded {
  border-color: rgba(5, 150, 105, 0.48);
}

.global-all-faqs-mobile-search-accordion__button {
  display: flex;
  width: 100%;
  min-width: 0;
  align-items: center;
  gap: 0.7rem;
  padding: 0.9rem 1rem;
  border: 0;
  background: transparent;
  color: var(--tz-text-primary);
  text-align: left;
  cursor: pointer;
}

.global-all-faqs-mobile-search-accordion__main {
  display: block;
  min-width: 0;
  flex: 1;
  gap: 0.28rem;
}

.global-all-faqs-mobile-search-accordion__question {
  min-width: 0;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-faq-question);
  line-height: 1.45;
}

.global-all-faqs-mobile-search-accordion__icon {
  width: 0.9rem;
  height: 0.9rem;
  flex: 0 0 auto;
  color: var(--tz-text-muted);
  transition: transform 0.25s ease, color 0.25s ease;
}

.global-all-faqs-mobile-search-accordion__icon.is-expanded {
  color: var(--tz-text-accent);
  transform: rotate(180deg);
}

.global-all-faqs-mobile-search-accordion__answer-wrap {
  max-height: 60rem;
  overflow: hidden;
  background:
    linear-gradient(0deg, rgba(20, 32, 43, 0.025), rgba(20, 32, 43, 0.025)),
    var(--tz-card-surface, #ffffff);
}

.global-all-faqs-mobile-search-accordion__answer {
  padding: 0.25rem 0.7rem 0.8rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.65;
}

.global-all-faqs-mobile-search-accordion__source-page {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.75rem;
  color: var(--tz-text-accent);
  font-size: 14px;
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.15em;
}

.global-all-faqs-mobile-search-accordion__source-page :deep(svg) {
  width: 0.9rem;
  height: 0.9rem;
  flex: 0 0 auto;
}
</style>

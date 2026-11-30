<template>
  <div
    class="wheelset-selection-staged-layout"
    :class="{ 'wheelset-selection-staged-layout--results-visible': showResults }"
  >
    <section
      class="wheelset-selection-staged-layout__pane wheelset-selection-staged-layout__pane--question"
      :class="{
        'wheelset-selection-staged-layout__pane--mobile-expanded': isQuestionExpanded,
        'wheelset-selection-staged-layout__pane--mobile-collapsed': !isQuestionExpanded,
      }"
    >
      <slot name="question" />
    </section>

    <section
      v-if="showResults"
      class="wheelset-selection-staged-layout__pane wheelset-selection-staged-layout__pane--results wheelset-selection-staged-layout__pane--mobile-expanded"
    >
      <slot name="results" />
    </section>
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { provideWheelsetSelectionAccordion } from '~/composables/useWheelsetSelectionAccordion'

const props = defineProps<{ showResults: boolean }>()
const accordion = provideWheelsetSelectionAccordion('question')
const isQuestionExpanded = accordion.isExpanded('question')

watch(() => props.showResults, (visible) => {
  accordion.toggle(visible ? 'results' : 'question')
}, { immediate: true })
</script>

<style scoped>
.wheelset-selection-staged-layout {
  display: grid;
  width: 100%;
  height: 100%;
  min-height: 0;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 0.75rem;
  overflow: hidden;
}

.wheelset-selection-staged-layout--results-visible {
  grid-template-rows: auto minmax(0, 1fr);
}

.wheelset-selection-staged-layout__pane {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
  border-radius: 0.5rem;
  background: var(--quickbuy-panel-surface-soft, var(--tz-surface-subtle));
}

.wheelset-selection-staged-layout__pane--mobile-expanded {
  min-height: 0;
}

@media (max-width: 767px) {
  .wheelset-selection-staged-layout {
    display: flex;
    flex-direction: column;
  }

  .wheelset-selection-staged-layout__pane--question {
    flex: 1 1 0;
  }

  .wheelset-selection-staged-layout--results-visible
    .wheelset-selection-staged-layout__pane--question {
    flex: 0 0 auto;
  }

  .wheelset-selection-staged-layout__pane--results {
    flex: 1 1 0;
  }
}
</style>

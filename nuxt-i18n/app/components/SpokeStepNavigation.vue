<template>
  <div
    class="spoke-step-navigation"
    :class="{ 'spoke-step-navigation--has-trailing-slot': $slots.trailing }"
  >
    <button
      v-if="showPrevious"
      type="button"
      class="spoke-step-navigation__button spoke-step-navigation__button--previous"
      :aria-label="previousLabel || t('resourcesSpokeCalculator.calculator.physicalCorrections.stepPrevious', '上一步')"
      @click="emit('previous')"
    >
      <span aria-hidden="true">←</span>
      <span class="spoke-step-navigation__label">
        {{ previousLabel || t('resourcesSpokeCalculator.calculator.physicalCorrections.stepPrevious', '上一步') }}
      </span>
    </button>
    <span v-else class="spoke-step-navigation__spacer" aria-hidden="true" />

    <SpokeStepProgress
      :current-step="currentStep"
      @select="emit('select', $event)"
    />

    <div class="spoke-step-navigation__trailing">
      <slot name="trailing">
        <button
          v-if="showNext"
          type="button"
          class="spoke-step-navigation__button spoke-step-navigation__button--next"
          :aria-label="nextLabel || t('resourcesSpokeCalculator.calculator.physicalCorrections.stepNext', '下一步')"
          @click="emit('next')"
        >
          <span class="spoke-step-navigation__label">
            {{ nextLabel || t('resourcesSpokeCalculator.calculator.physicalCorrections.stepNext', '下一步') }}
          </span>
          <span aria-hidden="true">→</span>
        </button>
        <span v-else class="spoke-step-navigation__spacer" aria-hidden="true" />
      </slot>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'
import SpokeStepProgress from '~/components/SpokeStepProgress.vue'

withDefaults(defineProps<{
  currentStep: number
  showPrevious?: boolean
  showNext?: boolean
  previousLabel?: string
  nextLabel?: string
}>(), {
  showPrevious: false,
  showNext: true,
  previousLabel: '',
  nextLabel: '',
})

const emit = defineEmits<{
  select: [step: number]
  previous: []
  next: []
}>()

const { t } = useI18n()
</script>

<style scoped>
.spoke-step-navigation {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: center;
  gap: 0.75rem;
  width: 100%;
  margin-bottom: 12px;
}

.spoke-step-navigation__button,
.spoke-step-navigation__spacer {
  min-width: 0;
}

.spoke-step-navigation__trailing {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: flex-end;
}

.spoke-step-navigation__button {
  display: inline-flex;
  min-height: 2.25rem;
  align-items: center;
  gap: 0.45rem;
  padding: 0.45rem 0.8rem;
  border: 1px solid rgba(15, 23, 42, 0.14);
  border-radius: 9999px;
  background: rgba(255, 255, 255, 0.86);
  color: #334155;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 800;
  line-height: 1;
  cursor: pointer;
  transition: transform 0.18s ease, border-color 0.18s ease, background-color 0.18s ease, box-shadow 0.18s ease;
}

.spoke-step-navigation__button--previous {
  justify-self: start;
}

.spoke-step-navigation__button--next {
  justify-self: end;
  background: #0f172a;
  border-color: #0f172a;
  color: #ffffff;
}

.spoke-step-navigation__button:hover {
  border-color: #475569;
  box-shadow: 0 6px 14px rgba(15, 23, 42, 0.12);
  transform: translateY(-1px);
}

.spoke-step-navigation__button--next:hover {
  background: #1e293b;
}

.spoke-step-navigation__button:focus-visible {
  outline: 2px solid #475569;
  outline-offset: 3px;
}

@media (max-width: 767px) {
  .spoke-step-navigation {
    grid-template-columns:
      var(--tz-mobile-directional-arrow-button-size)
      minmax(0, 1fr)
      var(--tz-mobile-directional-arrow-button-size);
    gap: 0.3rem;
  }

  .spoke-step-navigation--has-trailing-slot {
    grid-template-columns:
      var(--tz-mobile-directional-arrow-button-size)
      minmax(0, 1fr)
      minmax(0, auto);
  }

  .spoke-step-navigation__button {
    width: var(--tz-mobile-directional-arrow-button-size);
    height: var(--tz-mobile-directional-arrow-button-size);
    min-height: var(--tz-mobile-directional-arrow-button-size);
    justify-content: center;
    padding: 0;
    font-size: 1rem;
  }

  .spoke-step-navigation__label {
    display: none;
  }

  .spoke-step-navigation :deep(.spoke-step-progress) {
    gap: 0.2rem;
  }

  .spoke-step-navigation :deep(.spoke-step-progress__item) {
    width: 1.6rem;
    height: 1.6rem;
  }

  .spoke-step-navigation :deep(.spoke-step-progress__button) {
    width: 1.3rem;
    height: 1.3rem;
  }
}
</style>

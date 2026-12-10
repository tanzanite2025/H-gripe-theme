<template>
  <section class="spoke-physical-corrections-step" aria-labelledby="spoke-physical-corrections-step-title">
    <SpokeStepNavigation
      :current-step="currentStep"
      :show-previous="true"
      :previous-label="previousNavigationLabel"
      :next-label="nextNavigationLabel"
      @select="emit('select-step', $event)"
      @previous="handlePreviousNavigation"
      @next="handleNextNavigation"
    />

    <div class="spoke-physical-corrections-step__intro">
      <span class="spoke-physical-corrections-step__eyebrow">04</span>
      <div>
        <h2 id="spoke-physical-corrections-step-title" class="spoke-physical-corrections-step__title">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourPrompt') }}
        </h2>
        <p class="spoke-physical-corrections-step__subtitle">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourSubtitle') }}
        </p>
      </div>
    </div>

    <div class="spoke-physical-corrections-step__slide-viewport">
      <div
        class="spoke-physical-corrections-step__slide-track"
        :class="{
          'spoke-physical-corrections-step__slide-track--interlacing-active': activeCorrectionSlide === 'interlacing',
          'spoke-physical-corrections-step__slide-track--compensation-active': activeCorrectionSlide === 'compensation',
        }"
      >
        <section
          id="spoke-physical-corrections-hole-slide"
          class="spoke-physical-corrections-step__slide"
          tabindex="-1"
          :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.holeInputKicker', '第 4-1 步 · 法兰孔径')"
          :aria-hidden="activeCorrectionSlide !== 'hole'"
          :inert="activeCorrectionSlide !== 'hole'"
        >
          <SpokeHoleEngagementStep
            embedded
            :front-hole-diameter="props.frontHoleDiameter"
            :rear-hole-diameter="props.rearHoleDiameter"
            @update:front-hole-diameter="emit('update:frontHoleDiameter', $event)"
            @update:rear-hole-diameter="emit('update:rearHoleDiameter', $event)"
          />
          <button
            class="spoke-physical-corrections-step__continue-button"
            type="button"
            @click="handleNextNavigation"
          >
            <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourHoleContinueButton', '填写完成，继续 4-2：选择是否压条') }}</span>
            <span aria-hidden="true">→</span>
          </button>
        </section>

        <section
          id="spoke-physical-corrections-interlacing-slide"
          class="spoke-physical-corrections-step__slide"
          tabindex="-1"
          :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.interlacingInputKicker', '第 4-2 步 · 选择是否压条')"
          :aria-hidden="activeCorrectionSlide !== 'interlacing'"
          :inert="activeCorrectionSlide !== 'interlacing'"
        >
          <SpokeInterlacingStep
            embedded
            stage="interlacing"
            :front-interlacing="props.frontInterlacing"
            :rear-interlacing="props.rearInterlacing"
            :front-compensation="props.frontCompensation"
            :rear-compensation="props.rearCompensation"
            :spoke-elongation-compensation="props.spokeElongationCompensation"
            :front-crossing="props.frontCrossing"
            :rear-crossing="props.rearCrossing"
            @update:front-interlacing="emit('update:frontInterlacing', $event)"
            @update:rear-interlacing="emit('update:rearInterlacing', $event)"
            @update:front-compensation="emit('update:frontCompensation', $event)"
            @update:rear-compensation="emit('update:rearCompensation', $event)"
            @update:spoke-elongation-compensation="emit('update:spokeElongationCompensation', $event)"
          />
          <button
            class="spoke-physical-corrections-step__continue-button"
            type="button"
            @click="handleNextNavigation"
          >
            <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourInterlacingContinueButton', '选择完成，继续 4-3：填写补偿') }}</span>
            <span aria-hidden="true">→</span>
          </button>
        </section>

        <section
          id="spoke-physical-corrections-compensation-slide"
          class="spoke-physical-corrections-step__slide"
          tabindex="-1"
          :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.compensationInputKicker', '第 4-3 步 · 填写补偿')"
          :aria-hidden="activeCorrectionSlide !== 'compensation'"
          :inert="activeCorrectionSlide !== 'compensation'"
        >
          <SpokeInterlacingStep
            embedded
            stage="compensation"
            :front-interlacing="props.frontInterlacing"
            :rear-interlacing="props.rearInterlacing"
            :front-compensation="props.frontCompensation"
            :rear-compensation="props.rearCompensation"
            :spoke-elongation-compensation="props.spokeElongationCompensation"
            :front-crossing="props.frontCrossing"
            :rear-crossing="props.rearCrossing"
            @update:front-interlacing="emit('update:frontInterlacing', $event)"
            @update:rear-interlacing="emit('update:rearInterlacing', $event)"
            @update:front-compensation="emit('update:frontCompensation', $event)"
            @update:rear-compensation="emit('update:rearCompensation', $event)"
            @update:spoke-elongation-compensation="emit('update:spokeElongationCompensation', $event)"
          />
          <button
            class="spoke-physical-corrections-step__continue-button"
            type="button"
            @click="handleNextNavigation"
          >
            <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourCompensationFinishButton', '补偿填写完成，继续第 5 步：辐条帽') }}</span>
            <span aria-hidden="true">→</span>
          </button>
        </section>
      </div>
    </div>

    <SpokePhysicsDiagrams class="spoke-physical-corrections-step__reference" />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from '#imports'
import SpokeHoleEngagementStep from '~/components/SpokeHoleEngagementStep.vue'
import SpokeInterlacingStep from '~/components/SpokeInterlacingStep.vue'
import SpokePhysicsDiagrams from '~/components/SpokePhysicsDiagrams.vue'
import SpokeStepNavigation from '~/components/SpokeStepNavigation.vue'
import type { SpokeInterlacing } from '~/types/spokeCalculator'

const { t } = useI18n()
const props = withDefaults(defineProps<{
  currentStep?: number
  frontHoleDiameter?: number | null
  rearHoleDiameter?: number | null
  frontInterlacing?: SpokeInterlacing
  rearInterlacing?: SpokeInterlacing
  frontCompensation?: number | null
  rearCompensation?: number | null
  spokeElongationCompensation?: number | null
  frontCrossing?: number
  rearCrossing?: number
}>(), {
  currentStep: 4,
  frontHoleDiameter: 2.5,
  rearHoleDiameter: 2.5,
  frontInterlacing: 'off',
  rearInterlacing: 'off',
  frontCompensation: null,
  rearCompensation: null,
  spokeElongationCompensation: null,
  frontCrossing: 3,
  rearCrossing: 3,
})

const emit = defineEmits<{
  'select-step': [step: number]
  'update:frontHoleDiameter': [value: number | null]
  'update:rearHoleDiameter': [value: number | null]
  'update:frontInterlacing': [value: SpokeInterlacing]
  'update:rearInterlacing': [value: SpokeInterlacing]
  'update:frontCompensation': [value: number | null]
  'update:rearCompensation': [value: number | null]
  'update:spokeElongationCompensation': [value: number | null]
  previous: []
  next: []
}>()

type PhysicalCorrectionSlide = 'hole' | 'interlacing' | 'compensation'

const activeCorrectionSlide = ref<PhysicalCorrectionSlide>('hole')

const previousNavigationLabel = computed(() => {
  if (activeCorrectionSlide.value === 'compensation') {
    return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourBackToInterlacing', '返回 4-2：是否压条')
  }

  if (activeCorrectionSlide.value === 'interlacing') {
    return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourBackToHoleDiameter', '返回 4-1：法兰孔径')
  }

  return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepPrevious', '上一步')
})

const nextNavigationLabel = computed(() => {
  if (activeCorrectionSlide.value === 'hole') {
    return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourContinueToInterlacing', '继续 4-2：选择是否压条')
  }

  if (activeCorrectionSlide.value === 'interlacing') {
    return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepFourContinueToCompensation', '继续 4-3：填写压条补偿')
  }

  return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepNext', '下一步')
})

const handlePreviousNavigation = () => {
  if (activeCorrectionSlide.value === 'compensation') {
    void showInterlacingSlide()
    return
  }

  if (activeCorrectionSlide.value === 'interlacing') {
    void showHoleDiameterSlide()
    return
  }

  emit('previous')
}

const handleNextNavigation = () => {
  if (activeCorrectionSlide.value === 'hole') {
    void showInterlacingSlide()
    return
  }

  if (activeCorrectionSlide.value === 'interlacing') {
    void showCompensationSlide()
    return
  }

  emit('next')
}

const showInterlacingSlide = async () => {
  activeCorrectionSlide.value = 'interlacing'
  await nextTick()
  document.getElementById('spoke-physical-corrections-interlacing-slide')?.focus({ preventScroll: true })
}

const showCompensationSlide = async () => {
  activeCorrectionSlide.value = 'compensation'
  await nextTick()
  document.getElementById('spoke-physical-corrections-compensation-slide')?.focus({ preventScroll: true })
}

const showHoleDiameterSlide = async () => {
  activeCorrectionSlide.value = 'hole'
  await nextTick()
  document.getElementById('spoke-physical-corrections-hole-slide')?.focus({ preventScroll: true })
}
</script>

<style scoped>
.spoke-physical-corrections-step {
  --corrections-step-text: #0f172a;
  --corrections-step-muted: #475569;
  width: 100%;
  margin-bottom: 1.5rem;
  padding: 20px;
  border: 1px dashed rgba(15, 23, 42, 0.16);
  border-radius: 24px;
  background:
    linear-gradient(rgba(15, 23, 42, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(15, 23, 42, 0.035) 1px, transparent 1px),
    #f8fafc;
  background-size: 28px 28px;
  color: var(--corrections-step-text);
}

.spoke-physical-corrections-step__intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 14px;
}

.spoke-physical-corrections-step__eyebrow {
  display: inline-flex;
  width: 1.7rem;
  height: 1.7rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  background: #059669;
  color: #ffffff;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 900;
}

.spoke-physical-corrections-step__title {
  margin: 0;
  color: var(--corrections-step-text);
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-physical-corrections-step__subtitle {
  max-width: 70rem;
  margin: 3px 0 0;
  color: var(--corrections-step-muted);
  font-size: 14px;
  line-height: 1.5;
}

.spoke-physical-corrections-step__slide-viewport {
  width: 100%;
  overflow: hidden;
}

.spoke-physical-corrections-step__slide-track {
  display: flex;
  width: 300%;
  align-items: stretch;
  gap: 0;
  transform: translateX(0);
  transition: transform 320ms cubic-bezier(0.22, 0.61, 0.36, 1);
}

.spoke-physical-corrections-step__slide {
  display: flex;
  flex: 0 0 33.333333%;
  flex-direction: column;
  box-sizing: border-box;
  width: 33.333333%;
  min-width: 0;
}

.spoke-physical-corrections-step__slide-track--interlacing-active {
  transform: translateX(-33.333333%);
}

.spoke-physical-corrections-step__slide-track--compensation-active {
  transform: translateX(-66.666667%);
}

.spoke-physical-corrections-step__continue-button {
  display: flex;
  width: 100%;
  min-height: 46px;
  align-items: center;
  justify-content: center;
  gap: 10px;
  margin-top: 14px;
  padding: 11px 16px;
  border: 1px solid #059669;
  border-radius: 9999px;
  background: #059669;
  color: #ffffff;
  font-size: 14px;
  font-weight: 800;
  line-height: 1.35;
  text-align: center;
  cursor: pointer;
  transition: background-color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
}

.spoke-physical-corrections-step__continue-button:hover {
  background: #047857;
  box-shadow: 0 6px 14px rgba(5, 150, 105, 0.16);
  transform: translateY(-1px);
}

.spoke-physical-corrections-step__continue-button:focus-visible {
  outline: 2px solid #059669;
  outline-offset: 3px;
}

.spoke-physical-corrections-step__reference {
  margin-top: 18px;
}

.spoke-physical-corrections-step__reference :deep(.schematic-nav),
.spoke-physical-corrections-step__reference :deep(.diagram-panel:not(#diagram-hole):not(#diagram-interlace):not(#diagram-stretch)) {
  display: none !important;
}

.spoke-physical-corrections-step__reference :deep(.diagram-panel#diagram-hole),
.spoke-physical-corrections-step__reference :deep(.diagram-panel#diagram-interlace),
.spoke-physical-corrections-step__reference :deep(.diagram-panel#diagram-stretch) {
  display: grid !important;
}

@media (max-width: 767px) {
  .spoke-physical-corrections-step {
    padding: 16px;
    border-radius: 20px;
  }

  .spoke-physical-corrections-step__slide {
    width: 33.333333%;
  }
}

@media (prefers-reduced-motion: reduce) {
  .spoke-physical-corrections-step__slide-track {
    transition: none;
  }
}
</style>

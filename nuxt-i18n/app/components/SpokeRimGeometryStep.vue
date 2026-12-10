<template>
  <section
    class="spoke-rim-geometry-step"
    :aria-labelledby="isRimOffsetSlideActive ? 'spoke-rim-geometry-offset-slide-title' : 'spoke-rim-geometry-step-title'"
  >
    <SpokeStepNavigation
      :current-step="currentStep"
      :show-previous="true"
      @select="emit('select-step', $event)"
      :previous-label="previousNavigationLabel"
      :next-label="nextNavigationLabel"
      @previous="handlePreviousNavigation"
      @next="handleNextNavigation"
    />

    <div class="spoke-rim-geometry-step__slide-viewport">
      <div
        class="spoke-rim-geometry-step__slide-track"
        :class="{ 'spoke-rim-geometry-step__slide-track--offset-active': isRimOffsetSlideActive }"
      >
        <section
          class="spoke-rim-geometry-step__slide"
          aria-labelledby="spoke-rim-geometry-step-title"
          :aria-hidden="isMobileViewport && isRimOffsetSlideActive"
          :inert="isMobileViewport && isRimOffsetSlideActive"
        >
          <div class="spoke-rim-geometry-step__intro">
            <span class="spoke-rim-geometry-step__eyebrow">2-1</span>
            <div>
              <h2 id="spoke-rim-geometry-step-title" class="spoke-rim-geometry-step__title" tabindex="-1">
                {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoErdSlideTitle', '填写前后轮 ERD') }}
              </h2>
              <p class="spoke-rim-geometry-step__subtitle">
                {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoErdSlideSubtitle', '参照下方示意图，填写前轮和后轮 ERD。') }}
              </p>
            </div>
          </div>

          <section class="spoke-rim-geometry-step__input-group" aria-labelledby="spoke-rim-geometry-erd-heading">
            <div class="spoke-rim-geometry-step__section-heading">
              <h3 id="spoke-rim-geometry-erd-heading" class="spoke-rim-geometry-step__section-title">
                {{ t('resourcesSpokeCalculator.parameter.items.erd.title') }}
              </h3>
              <div
                v-if="props.currentStep === 2 && !isRimOffsetSlideActive"
                class="spoke-rim-geometry-step__erd-help"
              >
                <QuickBuyLocalizedHelpQuestionMarkDialog
                  :title="t('resourcesSpokeCalculator.calculator.physicalCorrections.erdMeasurementHelpDialogTitle')"
                  :content="t('resourcesSpokeCalculator.calculator.physicalCorrections.erdMeasurementNote')"
                  :trigger-aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.erdMeasurementHelpDialogTrigger')"
                  :close-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.closeHelpDialog', '关闭')"
                  show-mobile-backdrop
                />
              </div>
            </div>
            <figure class="spoke-rim-geometry-step__erd-diagram">
              <img
                src="/technical/spoke-calculator/erd/what-is-erd.webp"
                :alt="t('resourcesSpokeCalculator.calculator.physicalCorrections.erdMeasurementDiagramAlt', 'ERD 测量示意图，辐条端部到达两侧辐条帽头部的一字槽底部。')"
                width="600"
                height="300"
                loading="lazy"
                decoding="async"
              />
            </figure>
            <SpokeERDStep
              presentation="inputs"
              :front-erd="props.frontErd"
              :rear-erd="props.rearErd"
              @update:front-erd="emit('update:frontErd', $event)"
              @update:rear-erd="emit('update:rearErd', $event)"
            />
          </section>

          <button
            v-if="props.currentStep === 2 && !isRimOffsetSlideActive"
            type="button"
            class="spoke-rim-geometry-step__continue-to-offsets-button"
            @click="handleNextNavigation"
          >
            {{ stepTwoContinueToOffsetsLabel }}
          </button>
        </section>

        <section
          class="spoke-rim-geometry-step__slide spoke-rim-geometry-step__slide--offset"
          aria-labelledby="spoke-rim-geometry-offset-slide-title"
          :aria-hidden="isMobileViewport && !isRimOffsetSlideActive"
          :inert="isMobileViewport && !isRimOffsetSlideActive"
        >
          <div class="spoke-rim-geometry-step__intro">
            <span class="spoke-rim-geometry-step__eyebrow">2-2</span>
            <div>
              <h2 id="spoke-rim-geometry-offset-slide-title" class="spoke-rim-geometry-step__title" tabindex="-1">
                {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.rimGeometryOffsetHeading') }}
              </h2>
              <p class="spoke-rim-geometry-step__subtitle">
                {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.rimGeometryOffsetSubtitle') }}
              </p>
            </div>
          </div>

          <section class="spoke-rim-geometry-step__input-group" aria-labelledby="spoke-rim-geometry-offset-slide-title">
            <SpokeAlternatingDrillingStep
              presentation="inputs"
              :front-offset="props.frontOffset"
              :rear-offset="props.rearOffset"
              :front-rim-offset="props.frontRimOffset"
              :rear-rim-offset="props.rearRimOffset"
              @update:front-offset="emit('update:frontOffset', $event)"
              @update:rear-offset="emit('update:rearOffset', $event)"
              @update:front-rim-offset="emit('update:frontRimOffset', $event)"
              @update:rear-rim-offset="emit('update:rearRimOffset', $event)"
            />
          </section>

          <button
            v-if="props.currentStep === 2 && isRimOffsetSlideActive"
            type="button"
            class="spoke-rim-geometry-step__continue-to-hub-geometry-button"
            @click="handleNextNavigation"
          >
            {{ nextNavigationLabel }}
          </button>
        </section>
      </div>
    </div>

    <div class="spoke-rim-geometry-step__guidance">
      <SpokeAlternatingDrillingStep presentation="guidance" />
    </div>

    <SpokePhysicsDiagrams class="spoke-rim-geometry-step__reference" />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from '#imports'
import SpokeAlternatingDrillingStep from '~/components/SpokeAlternatingDrillingStep.vue'
import SpokeERDStep from '~/components/SpokeERDStep.vue'
import SpokePhysicsDiagrams from '~/components/SpokePhysicsDiagrams.vue'
import SpokeStepNavigation from '~/components/SpokeStepNavigation.vue'
import QuickBuyLocalizedHelpQuestionMarkDialog from '~/components/quick-buy/QuickBuyLocalizedHelpQuestionMarkDialog.vue'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  currentStep?: number
  frontErd?: number | null
  rearErd?: number | null
  frontOffset?: number | null
  rearOffset?: number | null
  frontRimOffset?: number | null
  rearRimOffset?: number | null
}>(), {
  currentStep: 2,
  frontErd: null,
  rearErd: null,
  frontOffset: 0,
  rearOffset: 0,
  frontRimOffset: 0,
  rearRimOffset: 0,
})

const emit = defineEmits<{
  'select-step': [step: number]
  'update:frontErd': [value: number | null]
  'update:rearErd': [value: number | null]
  'update:frontOffset': [value: number | null]
  'update:rearOffset': [value: number | null]
  'update:frontRimOffset': [value: number | null]
  'update:rearRimOffset': [value: number | null]
  previous: []
  next: []
}>()

const isRimOffsetSlideActive = ref(false)
const isMobileViewport = ref(false)
let mobileViewportMediaQuery: MediaQueryList | null = null

const previousNavigationLabel = computed(() => {
  if (isMobileViewport.value && props.currentStep === 2) {
    return isRimOffsetSlideActive.value
      ? t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoBackToErd', '返回 2-1 ERD')
      : t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoBackToHeadType', '返回第 1 步辐条类型')
  }

  return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepPrevious', '上一步')
})

const stepTwoContinueToOffsetsLabel = computed(() => (
  t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoContinueToOffsets', '继续 2-2：填写偏心量与交错钻孔偏移')
))

const nextNavigationLabel = computed(() => {
  if (isMobileViewport.value && props.currentStep === 2) {
    return isRimOffsetSlideActive.value
      ? t('resourcesSpokeCalculator.calculator.physicalCorrections.stepTwoContinueToHubGeometry', '继续第 3 步：填写轮圈孔数、编法与花鼓尺寸')
      : stepTwoContinueToOffsetsLabel.value
  }

  return t('resourcesSpokeCalculator.calculator.physicalCorrections.stepNext', '下一步')
})

const updateMobileViewportState = (event: MediaQueryListEvent) => {
  isMobileViewport.value = event.matches
}

onMounted(() => {
  mobileViewportMediaQuery = window.matchMedia('(max-width: 767px)')
  isMobileViewport.value = mobileViewportMediaQuery.matches
  mobileViewportMediaQuery.addEventListener('change', updateMobileViewportState)
})

onBeforeUnmount(() => {
  mobileViewportMediaQuery?.removeEventListener('change', updateMobileViewportState)
})

const openErdSlide = async () => {
  isRimOffsetSlideActive.value = false
  await nextTick()
  document.getElementById('spoke-rim-geometry-step-title')?.focus({ preventScroll: true })
}

const openRimOffsetSlide = async () => {
  isRimOffsetSlideActive.value = true
  await nextTick()
  document.getElementById('spoke-rim-geometry-offset-slide-title')?.focus({ preventScroll: true })
}

const continueToNextSpokeWizardStep = () => {
  emit('next')
}

const handlePreviousNavigation = async () => {
  if (isMobileViewport.value && props.currentStep === 2 && isRimOffsetSlideActive.value) {
    await openErdSlide()
    return
  }

  emit('previous')
}

const handleNextNavigation = async () => {
  if (isMobileViewport.value && props.currentStep === 2 && !isRimOffsetSlideActive.value) {
    await openRimOffsetSlide()
    return
  }

  await continueToNextSpokeWizardStep()
}

</script>

<style scoped>
.spoke-rim-geometry-step {
  --rim-geometry-step-text: #0f172a;
  --rim-geometry-step-muted: #475569;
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
  color: var(--rim-geometry-step-text);
}

.spoke-rim-geometry-step__intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 16px;
}

.spoke-rim-geometry-step__eyebrow {
  display: inline-flex;
  min-width: 1.7rem;
  height: 1.7rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  padding-inline: 0.35rem;
  border-radius: 9999px;
  background: #059669;
  color: #ffffff;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 900;
}

.spoke-rim-geometry-step__title {
  margin: 0;
  color: var(--rim-geometry-step-text);
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-rim-geometry-step__subtitle {
  max-width: 70rem;
  margin: 3px 0 0;
  color: var(--rim-geometry-step-muted);
  font-size: 14px;
  line-height: 1.5;
}

.spoke-rim-geometry-step__slide-track {
  display: grid;
  gap: 18px;
  width: 100%;
}

.spoke-rim-geometry-step__slide {
  display: grid;
  align-content: start;
  min-width: 0;
  gap: 0;
}

.spoke-rim-geometry-step__input-group {
  display: grid;
  gap: 9px;
  min-width: 0;
  padding: 14px 16px;
  border: 1px solid rgba(5, 150, 105, 0.22);
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.72);
}

.spoke-rim-geometry-step__erd-diagram {
  width: 100%;
  max-width: 440px;
  margin: 0 auto;
  overflow: hidden;
  border-radius: 14px;
  background: #ffffff;
}

.spoke-rim-geometry-step__erd-diagram img {
  display: block;
  width: 100%;
  height: auto;
}

.spoke-rim-geometry-step__continue-to-offsets-button {
  display: none;
}

.spoke-rim-geometry-step__section-heading {
  display: flex;
  align-items: center;
  gap: 8px;
}

.spoke-rim-geometry-step__erd-help {
  display: inline-flex;
  flex: 0 0 auto;
}

.spoke-rim-geometry-step__erd-help :deep(.quickbuy-localized-help-question-trigger) {
  border: 1px solid rgba(217, 119, 6, 0.28);
  color: #b45309;
  background: rgba(245, 158, 11, 0.12);
  box-shadow: inset 0 0 0 1px rgba(217, 119, 6, 0.08);
  animation: none;
  cursor: pointer;
}

.spoke-rim-geometry-step__erd-help :deep(.quickbuy-localized-help-question-trigger:hover) {
  color: #ffffff;
  background: #b45309;
}

.spoke-rim-geometry-step__erd-help :deep(.quickbuy-localized-help-question-trigger__icon) {
  background: rgba(217, 119, 6, 0.16);
}

.spoke-rim-geometry-step__erd-help :deep(.quickbuy-localized-help-question-trigger:hover .quickbuy-localized-help-question-trigger__icon) {
  background: rgba(255, 255, 255, 0.2);
}

.spoke-rim-geometry-step__guidance {
  display: grid;
  gap: 16px;
  margin-top: 20px;
}

.spoke-rim-geometry-step__reference {
  margin-top: 16px;
}

.spoke-rim-geometry-step__reference :deep(.schematic-nav),
.spoke-rim-geometry-step__reference :deep(.diagram-panel:not(#diagram-drill)) {
  display: none !important;
}

.spoke-rim-geometry-step__reference :deep(.diagram-panel#diagram-drill) {
  display: grid !important;
}

@media (max-width: 767px) {
  .spoke-rim-geometry-step {
    padding: 16px;
    border-radius: 20px;
  }

  .spoke-rim-geometry-step__input-group {
    gap: 7px;
    padding: 12px;
  }

  .spoke-rim-geometry-step__slide--offset .spoke-rim-geometry-step__subtitle {
    display: none;
  }

  .spoke-rim-geometry-step__slide--offset .spoke-rim-geometry-step__intro {
    margin-bottom: 8px;
  }

  .spoke-rim-geometry-step :deep(.spoke-erd-step--embedded .spoke-erd-step__input-fields) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .spoke-rim-geometry-step__slide-viewport {
    width: 100%;
    overflow: hidden;
  }

  .spoke-rim-geometry-step__slide-track {
    display: flex;
    width: 200%;
    align-items: stretch;
    gap: 0;
    transform: translateX(0);
    transition: transform 320ms cubic-bezier(0.22, 0.61, 0.36, 1);
  }

  .spoke-rim-geometry-step__slide-track--offset-active {
    transform: translateX(-50%);
  }

  .spoke-rim-geometry-step__slide {
    flex: 0 0 50%;
    box-sizing: border-box;
    width: 50%;
    padding-inline: 0;
  }

  .spoke-rim-geometry-step__continue-to-offsets-button {
    display: flex;
    width: 100%;
    min-height: 48px;
    align-items: center;
    justify-content: center;
    margin-top: 12px;
    padding: 12px 16px;
    border: 1px solid #059669;
    border-radius: 14px;
    background: #059669;
    color: #ffffff;
    font-family: var(--tz-font-ui);
    font-size: 14px;
    font-weight: 800;
    line-height: 1.4;
    text-align: center;
    cursor: pointer;
  }

  .spoke-rim-geometry-step__continue-to-hub-geometry-button {
    display: flex;
    width: 100%;
    min-height: 48px;
    align-items: center;
    justify-content: center;
    margin-top: 12px;
    padding: 12px 16px;
    border: 1px solid #059669;
    border-radius: 14px;
    background: #059669;
    color: #ffffff;
    font-family: var(--tz-font-ui);
    font-size: 14px;
    font-weight: 800;
    line-height: 1.4;
    text-align: center;
    cursor: pointer;
  }

  .spoke-rim-geometry-step__continue-to-offsets-button:focus-visible {
    outline: 2px solid #047857;
    outline-offset: 3px;
  }

  .spoke-rim-geometry-step__continue-to-hub-geometry-button:focus-visible {
    outline: 2px solid #047857;
    outline-offset: 3px;
  }

}

@media (min-width: 768px) {
  .spoke-rim-geometry-step__slide-track {
    display: grid;
    width: 100%;
    gap: 18px;
    transform: none !important;
  }

  .spoke-rim-geometry-step__slide {
    width: 100%;
  }

}

@media (prefers-reduced-motion: reduce) {
  .spoke-rim-geometry-step__slide-track {
    transition: none;
  }
}
</style>

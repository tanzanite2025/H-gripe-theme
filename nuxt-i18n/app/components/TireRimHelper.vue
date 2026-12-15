<template>
  <!-- Shared tire/rim width calculator. The small text link below the controls changes the lookup direction. -->
  <div
    class="tire-rim-helper-card mt-5 rounded-2xl bg-[var(--tz-form-panel-surface)] p-3 text-center md:p-4"
    :class="{ 'tire-rim-helper-card--split-layout': splitResultsLayout }"
  >
    <h3 class="mb-2 text-sm font-semibold tz-text-primary">
      {{ title || t('guidesTireRimHelper.title') }}
    </h3>
    <p class="mb-3 text-[14px] tz-text-secondary">
      {{ description || t('guidesTireRimHelper.description') }}
    </p>
    <div
      class="tire-rim-helper__controls mx-auto flex w-full max-w-xl flex-col gap-3 items-stretch sm:flex-row sm:items-end"
      :class="{ 'tire-rim-helper__controls--rim-mode': calculationMode === 'rim' }"
    >
      <div v-if="calculationMode === 'rim'" class="tire-rim-helper__rim-system-control w-full shrink-0">
        <div class="tire-rim-helper__rim-system-label mb-1 text-[14px] font-medium tz-text-secondary">
          <span>{{ t('guidesTireRimHelper.rimSystemLabel') }}</span>
          <button
            type="button"
            class="tire-rim-helper__rim-system-help inline-flex items-center justify-center rounded-full"
            :aria-label="t('guidesTireRimHelper.rimSystemHelpButton')"
            :aria-expanded="tireRimSystemHelpOpen"
            aria-haspopup="dialog"
            @click="openTireRimSystemHelp"
          >
            <Icon name="lucide:circle-help" class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
        <div class="tire-rim-helper__toggle-group inline-flex rounded-full bg-[var(--tz-form-control-surface)] p-0.5">
          <button
            type="button"
            class="tire-rim-helper__toggle rounded-full px-3 py-1 tz-caption transition-colors"
            :class="{ 'tire-rim-helper__toggle--active': rimType === 'hookless' }"
            @click="rimType = 'hookless'"
          >
            {{ t('guidesTireRimHelper.hookless') }}
          </button>
          <button
            type="button"
            class="tire-rim-helper__toggle rounded-full px-3 py-1 tz-caption transition-colors"
            :class="{ 'tire-rim-helper__toggle--active': rimType === 'hooked' }"
            @click="rimType = 'hooked'"
          >
            {{ t('guidesTireRimHelper.hooked') }}
          </button>
        </div>
      </div>

      <div v-if="calculationMode === 'tire'" class="w-full min-w-0 sm:flex-1">
        <label class="block text-left text-[14px] font-medium tz-text-secondary" for="tire-width-input">
            {{ t('guidesTireRimHelper.tireWidthLabel') }}
        </label>
        <button
          id="tire-width-input"
          type="button"
          class="tire-rim-helper__picker-trigger mt-1 flex w-full items-center justify-between gap-3 rounded-md px-3 py-0 text-left text-[14px] outline-none transition-colors focus-visible:ring-2"
          aria-haspopup="dialog"
          :aria-expanded="tireWidthPickerOpen"
          @click="openTireWidthPicker"
        >
          <span class="min-w-0 flex-1">
            <span class="block truncate font-medium tz-text-primary">
              {{ selectedTireWidthSummary }}
            </span>
          </span>
          <Icon name="lucide:chevron-down" class="h-4 w-4 shrink-0 tz-text-secondary" aria-hidden="true" />
        </button>
      </div>

      <div v-if="calculationMode === 'rim'" class="w-full min-w-0 sm:flex-1">
        <div class="flex items-center justify-between gap-3">
          <label id="rim-inner-width-label" class="block text-left text-[14px] font-medium tz-text-secondary" for="rim-inner-width-input">
            {{ t('guidesTireRimHelper.rimInnerWidthLabel') }}
          </label>
          <output id="rim-inner-width-output" class="min-w-[4.25rem] shrink-0 text-right text-[14px] font-semibold tz-text-primary" for="rim-inner-width-input">
            {{ selectedRimInnerWidthSummary }}
          </output>
        </div>
        <input
          id="rim-inner-width-input"
          v-model.number="rimInnerWidthSliderValue"
          @change="commitSelectedRimInnerWidth"
          class="tire-rim-helper__rim-width-slider mt-2 w-full"
          type="range"
          :min="TIRE_RIM_ENGINEERING_MIN_RIM_INNER_WIDTH_MM"
          :max="TIRE_RIM_ENGINEERING_MAX_RIM_INNER_WIDTH_MM"
          step="1"
          aria-labelledby="rim-inner-width-label"
          aria-describedby="rim-inner-width-output"
          :aria-valuetext="selectedRimInnerWidthSummary"
        >
        <div class="mt-1 flex justify-between text-xs tz-text-muted" aria-hidden="true">
          <span>{{ TIRE_RIM_ENGINEERING_MIN_RIM_INNER_WIDTH_MM }} mm</span>
          <span>{{ TIRE_RIM_ENGINEERING_MAX_RIM_INNER_WIDTH_MM }} mm</span>
        </div>
      </div>

      <div v-if="calculationMode === 'tire'" class="tire-rim-helper__rim-system-control w-full shrink-0 sm:w-52">
        <div class="tire-rim-helper__rim-system-label mb-1 text-[14px] font-medium tz-text-secondary">
          <span>{{ t('guidesTireRimHelper.rimSystemLabel') }}</span>
          <button
            type="button"
            class="tire-rim-helper__rim-system-help inline-flex items-center justify-center rounded-full"
            :aria-label="t('guidesTireRimHelper.rimSystemHelpButton')"
            :aria-expanded="tireRimSystemHelpOpen"
            aria-haspopup="dialog"
            @click="openTireRimSystemHelp"
          >
            <Icon name="lucide:circle-help" class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
        <div
          class="tire-rim-helper__toggle-group inline-flex rounded-full bg-[var(--tz-form-control-surface)] p-0.5"
        >
          <button
            type="button"
            class="tire-rim-helper__toggle rounded-full px-3 py-1 tz-caption transition-colors"
            :class="{ 'tire-rim-helper__toggle--active': rimType === 'hookless' }"
            @click="rimType = 'hookless'"
          >
            {{ t('guidesTireRimHelper.hookless') }}
          </button>
          <button
            type="button"
            class="tire-rim-helper__toggle rounded-full px-3 py-1 tz-caption transition-colors"
            :class="{ 'tire-rim-helper__toggle--active': rimType === 'hooked' }"
            @click="rimType = 'hooked'"
          >
            {{ t('guidesTireRimHelper.hooked') }}
          </button>
        </div>
      </div>
    </div>

    <div class="tire-rim-helper__direction-switch mt-2">
      <button
        type="button"
        class="tire-rim-helper__direction-link text-[14px] font-medium"
        @click="toggleCalculationMode"
      >
        {{ t(calculationMode === 'tire'
          ? 'guidesTireRimHelper.reverseLookupLink'
          : 'guidesTireRimHelper.forwardLookupLink') }}
      </button>
    </div>

    <div class="tire-rim-helper__results-panel mt-3" :aria-busy="activeRecommendationPending || undefined">
      <p v-if="calculationMode === 'tire' && tireWidthOutOfRange" class="text-[14px] tz-text-muted">{{ t('guidesTireRimHelper.outOfRange') }}</p>
      <div
        v-else-if="activeSuggestion"
        class="tire-rim-helper__results-with-status"
        :class="{ 'tire-rim-helper__results-with-status--split': compactResults && splitResultsLayout }"
      >
        <p v-if="activeRecommendationError" role="alert" class="mb-2 text-[14px] tz-text-secondary">
          {{ t('guidesTireRimHelper.requestError') }}
        </p>
        <TireRimLayeredFitmentResults
          :suggestion="activeSuggestion"
          :compact="compactResults"
          :split-layout="splitResultsLayout"
          :compact-best-fitment-aero-note="compactBestFitmentAeroNote"
          :compact-best-fitment-general-note="compactBestFitmentGeneralNote"
          :compact-normal-range-note="compactNormalRangeNote"
        />
        <div v-if="activeRecommendationPending" class="tire-rim-helper__updating-status" role="status">
          <Icon name="lucide:loader-circle" class="h-3.5 w-3.5 animate-spin" aria-hidden="true" />
          <span>{{ t('guidesTireRimHelper.loading') }}</span>
        </div>
      </div>
      <div
        v-else-if="activeRecommendationPending || (reverseLookupEnabled && !activeSuggestion && !activeRecommendationError)"
        class="tire-rim-helper__results-skeleton"
        :class="{ 'tire-rim-helper__results-skeleton--split': compactResults && splitResultsLayout }"
        :role="activeRecommendationPending ? 'status' : undefined"
      >
        <span v-if="activeRecommendationPending" class="sr-only">{{ t('guidesTireRimHelper.loading') }}</span>
        <div class="tire-rim-helper__skeleton-card tire-rim-helper__skeleton-card--best" aria-hidden="true">
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--heading" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--value" />
          <span class="tire-rim-helper__skeleton-line" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--wide" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--medium" />
        </div>
        <div class="tire-rim-helper__skeleton-card tire-rim-helper__skeleton-card--normal" aria-hidden="true">
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--heading" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--medium" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--wide" />
          <span class="tire-rim-helper__skeleton-line" />
          <span class="tire-rim-helper__skeleton-line tire-rim-helper__skeleton-line--medium" />
        </div>
      </div>
      <p v-else-if="calculationMode === 'tire' && tireWidthHasNoPublishedBracket" class="text-[14px] tz-text-muted">{{ t('guidesTireRimHelper.noPublishedBracket') }}</p>
      <p v-else-if="activeRecommendationError" role="alert" class="text-[14px] tz-text-secondary">{{ t('guidesTireRimHelper.requestError') }}</p>
      <p v-else class="text-[14px] tz-text-muted">{{ t(calculationMode === 'tire' ? 'guidesTireRimHelper.empty' : 'guidesTireRimHelper.reverseEmpty') }}</p>
    </div>

    <div v-if="!hideSearchButton" class="mt-4 flex justify-center">
      <button
        type="button"
        class="tire-rim-helper__search inline-flex items-center justify-center rounded-full px-4 py-1.5 text-[14px] font-semibold shadow-md transition-all"
        @click="tireRimSearchSheetOpen = true"
      >
        {{ t('guidesTireRimHelper.search') }}
      </button>
    </div>

    <TireRimProductSearchSheet v-model="tireRimSearchSheetOpen" />
  </div>

  <slot name="calculation-guidance" :suggestion="activeSuggestion" />

  <TireRimWidthSelectionDialog
    v-model="tireWidthPickerOpen"
    kind="tire"
    :selected-tire-width-preset-id="selectedTireWidthPreset?.id"
    :selected-tire-width-mm="parsedTireWidth"
    @select-tire-width-preset="selectTireWidthPreset"
    @select-tire-width-millimeters="selectTireWidthMillimetersFromDialog"
  />
  <Teleport to="body">
    <div
      v-if="tireRimSystemHelpOpen"
      class="tire-rim-helper__system-help-mask fixed inset-0 z-[14000] flex items-center justify-center p-2 md:p-5 tz-mobile-safe-modal-mask tz-mobile-dialog-mask"
      role="presentation"
      @click.self="closeTireRimSystemHelp"
      @keydown.esc.stop.prevent="closeTireRimSystemHelp"
    >
      <section
        class="tire-rim-helper__system-help tz-mobile-dialog-surface w-full max-w-5xl overflow-hidden rounded-2xl p-4 md:p-8"
        role="dialog"
        aria-modal="true"
        aria-labelledby="tire-rim-system-help-title"
        @click.stop
      >
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 id="tire-rim-system-help-title" class="text-base font-semibold tz-text-primary md:text-lg">
              {{ t('guidesTireRimHelper.rimSystemHelpTitle') }}
            </h2>
            <p class="mt-1 text-[14px] leading-relaxed tz-text-secondary">
              {{ t('guidesTireRimHelper.rimSystemHelpIntro') }}
            </p>
          </div>
          <button
            type="button"
            class="tz-global-close-btn shrink-0"
            :aria-label="t('guidesTireRimHelper.rimSystemHelpClose')"
            @click="closeTireRimSystemHelp"
          >
            <Icon name="lucide:x" class="h-3.5 w-3.5" aria-hidden="true" />
          </button>
        </div>

        <div class="tire-rim-helper__system-help-grid mt-4 grid grid-cols-2 gap-3">
          <article class="tire-rim-helper__system-help-card rounded-xl p-3">
            <h3 class="text-sm font-semibold tz-text-primary">
              {{ t('guidesTireRimHelper.rimSystemHelpHookedTitle') }}
            </h3>
            <div class="tire-rim-helper__system-help-diagram">
              <img
                class="tire-rim-helper__system-help-image"
                src="/images/guides/tireguides/choose/hooked-rim-cross-section.webp"
                :alt="t('guidesTireRimHelper.rimSystemHelpHookedDiagram')"
                loading="lazy"
                decoding="async"
              >
            </div>
            <p class="mt-1 text-[14px] leading-relaxed tz-text-secondary">
              {{ t('guidesTireRimHelper.rimSystemHelpHookedBody') }}
            </p>
          </article>

          <article class="tire-rim-helper__system-help-card rounded-xl p-3">
            <h3 class="text-sm font-semibold tz-text-primary">
              {{ t('guidesTireRimHelper.rimSystemHelpHooklessTitle') }}
            </h3>
            <div class="tire-rim-helper__system-help-diagram">
              <img
                class="tire-rim-helper__system-help-image"
                src="/images/guides/tireguides/choose/hookless-rim-cross-section.webp"
                :alt="t('guidesTireRimHelper.rimSystemHelpHooklessDiagram')"
                loading="lazy"
                decoding="async"
              >
            </div>
            <p class="mt-1 text-[14px] leading-relaxed tz-text-secondary">
              {{ t('guidesTireRimHelper.rimSystemHelpHooklessBody') }}
            </p>
          </article>
        </div>

        <div class="tire-rim-helper__system-help-note mt-4 rounded-xl p-3">
          <h3 class="text-sm font-semibold tz-text-primary">
            {{ t('guidesTireRimHelper.rimSystemHelpUseTitle') }}
          </h3>
          <p class="mt-1 text-[14px] leading-relaxed tz-text-secondary">
            {{ t('guidesTireRimHelper.rimSystemHelpUseBody') }}
          </p>
        </div>

        <p class="mt-3 text-[14px] leading-relaxed tz-text-muted">
          {{ t('guidesTireRimHelper.rimSystemHelpSafety') }}
        </p>

        <div class="mt-4 border-t tz-border-subtle pt-3">
          <p class="text-[14px] font-semibold uppercase tracking-wide tz-text-muted">
            {{ t('guidesTireRimHelper.rimSystemHelpSourcesTitle') }}
          </p>
          <ul class="mt-2 space-y-1 text-[14px] tz-text-secondary">
            <li>
              {{ t('guidesTireRimHelper.rimSystemHelpSourceZipp') }}
            </li>
            <li>
              {{ t('guidesTireRimHelper.rimSystemHelpSourceZipp303') }}
            </li>
            <li>
              {{ t('guidesTireRimHelper.rimSystemHelpSourceEnve') }}
            </li>
          </ul>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import {
  mapTireRimReverseSuggestion,
  useTireRimWidthReferenceRecommendation,
  useTireRimWidthReferenceRecommendationForKnownRimInnerWidth,
  useTireRimReverseRecommendationRequest,
  type RimType,
  type TireRimReverseSuggestion,
} from '~/composables/useTireRimWidthReferenceRecommendation'
import { tireSelectionGuideDefaultRimRecommendationInput } from '~/data/tireguides/tireSelectionGuideDefaultRimRecommendationInput'
import type { TireRimReverseSuggestion as TireRimReverseSuggestionResponse } from '~/data/tireguides/tireRimWidthReferencePresentation'
import {
  commonTireWidthInputPresets,
  stripTireWidthInputUnitSuffix,
  type TireWidthInputPreset,
  type TireWidthInputUnit,
} from '~/data/tireguides/tireRimWidthInputConversion'
import TireRimProductSearchSheet from '~/components/TireRimProductSearchSheet.vue'
import TireRimLayeredFitmentResults from '~/components/tireguides/TireRimLayeredFitmentResults.vue'
import TireRimWidthSelectionDialog from '~/components/tireguides/TireRimWidthSelectionDialog.vue'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import {
  TIRE_RIM_ENGINEERING_MAX_RIM_INNER_WIDTH_MM,
  TIRE_RIM_ENGINEERING_MIN_RIM_INNER_WIDTH_MM,
} from '~/data/tireguides/tireRimEngineeringReferenceUiOptions'

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('guidesTireRimHelper')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const props = withDefaults(defineProps<{
  hideSearchButton?: boolean
  compactResults?: boolean
  splitResultsLayout?: boolean
  compactBestFitmentAeroNote?: string
  compactBestFitmentGeneralNote?: string
  compactNormalRangeNote?: string
  initialRimType?: RimType
  initialCalculationMode?: 'tire' | 'rim'
  serverRenderInitialRimRecommendation?: boolean
  title?: string
  description?: string
}>(), {
  hideSearchButton: false,
  compactResults: false,
  splitResultsLayout: false,
  compactBestFitmentAeroNote: '',
  compactBestFitmentGeneralNote: '',
  compactNormalRangeNote: '',
  initialRimType: tireSelectionGuideDefaultRimRecommendationInput.rim_system,
  initialCalculationMode: 'tire',
  serverRenderInitialRimRecommendation: false,
  title: '',
  description: '',
})

const tireWidthInput = ref<string>('')
const tireWidthInputUnit = ref<TireWidthInputUnit>('mm')
const tireWidthPickerOpen = ref(false)
const tireRimSystemHelpOpen = ref(false)
const tireRimSearchSheetOpen = ref(false)
const rimType = ref<RimType>(props.initialRimType)
const calculationMode = ref<'tire' | 'rim'>(props.initialCalculationMode)
const initialRimInnerWidthMm = tireSelectionGuideDefaultRimRecommendationInput.rim_inner_width_mm
const rimInnerWidthInput = ref(initialRimInnerWidthMm)
const rimInnerWidthSliderValue = ref(initialRimInnerWidthMm)
const reverseApplicationProfile = ref(tireSelectionGuideDefaultRimRecommendationInput.application_profile)

let initialRimRecommendation: TireRimReverseSuggestion | null = null
if (
  props.serverRenderInitialRimRecommendation
  && props.initialCalculationMode === 'rim'
  && props.initialRimType === tireSelectionGuideDefaultRimRecommendationInput.rim_system
) {
  const requestTireRimReverseRecommendation = useTireRimReverseRecommendationRequest()
  const { data } = await useAsyncData(
    'tire-selection-guide-default-rim-recommendation',
    async (_nuxtApp, { signal }) => {
      if (import.meta.server) {
        const recommendation = await $fetch<TireRimReverseSuggestionResponse>(
          '/_internal/tire-selection-guide-default-rim-recommendation',
          { signal },
        )
        return mapTireRimReverseSuggestion(recommendation)
      }

      return requestTireRimReverseRecommendation(
        initialRimInnerWidthMm,
        props.initialRimType,
        reverseApplicationProfile.value,
        signal,
      )
    },
    { timeout: 2000 },
  )
  initialRimRecommendation = data.value ?? null
}

const forwardLookupEnabled = computed(() => calculationMode.value === 'tire')
const reverseLookupEnabled = computed(() => calculationMode.value === 'rim')
const {
  parsedTireWidth,
  tireRimSuggestion,
  recommendationPending,
  recommendationError,
  tireWidthOutOfRange,
  tireWidthHasNoPublishedBracket,
} = useTireRimWidthReferenceRecommendation(
  tireWidthInput,
  rimType,
  tireWidthInputUnit,
  undefined,
  forwardLookupEnabled,
)
const {
  tireRimReverseSuggestion: reverseTireRimSuggestion,
  recommendationPending: reverseRecommendationPending,
  recommendationError: reverseRecommendationError,
} = useTireRimWidthReferenceRecommendationForKnownRimInnerWidth(
  rimInnerWidthInput,
  rimType,
  reverseLookupEnabled,
  reverseApplicationProfile,
  initialRimRecommendation,
)

const activeSuggestion = computed(() => calculationMode.value === 'tire' ? tireRimSuggestion.value : reverseTireRimSuggestion.value)
const activeRecommendationPending = computed(() => calculationMode.value === 'tire' ? recommendationPending.value : reverseRecommendationPending.value)
const activeRecommendationError = computed(() => calculationMode.value === 'tire' ? recommendationError.value : reverseRecommendationError.value)

const formatTireWidthInches = (widthInMillimeters: number): string => (
  String(Number((widthInMillimeters / 25.4).toFixed(2)))
)

const selectedTireWidthPreset = computed(() => {
  const currentWidth = parsedTireWidth.value
  if (currentWidth === null) return undefined

  const currentInput = stripTireWidthInputUnitSuffix(tireWidthInput.value)
  return commonTireWidthInputPresets.find(preset => (
    preset.millimeters === currentWidth
      && preset.inputUnit === tireWidthInputUnit.value
      && preset.inputValue === currentInput
  ))
})

const selectedTireWidthSummary = computed(() => {
  const currentInput = tireWidthInput.value.trim()
  const currentWidth = parsedTireWidth.value
  if (!currentInput || currentWidth === null) {
    return t('guidesTireRimHelper.tireWidthPickerPlaceholder')
  }

  const primaryLabel = selectedTireWidthPreset.value?.label
    || (tireWidthInputUnit.value === 'inch'
      ? `${stripTireWidthInputUnitSuffix(currentInput)}″`
      : `${currentWidth} mm`)

  return `${primaryLabel} · ${currentWidth} mm · ${formatTireWidthInches(currentWidth)}″`
})

const selectedRimInnerWidthSummary = computed(() => (
  `${rimInnerWidthSliderValue.value} mm`
))

const commitSelectedRimInnerWidth = (): void => {
  rimInnerWidthInput.value = rimInnerWidthSliderValue.value
}

const toggleCalculationMode = (): void => {
  calculationMode.value = calculationMode.value === 'tire' ? 'rim' : 'tire'
  tireWidthPickerOpen.value = false
}

const openTireWidthPicker = (): void => {
  tireWidthPickerOpen.value = true
}

const closeTireWidthPicker = (): void => {
  tireWidthPickerOpen.value = false
}

const openTireRimSystemHelp = (): void => {
  tireRimSystemHelpOpen.value = true
}

const closeTireRimSystemHelp = (): void => {
  tireRimSystemHelpOpen.value = false
}

useVisibleOverlayBackRegistration('tire-rim-system-help', () => tireRimSystemHelpOpen.value, closeTireRimSystemHelp)

const handleTireRimHelperEscapeKey = (event: KeyboardEvent): void => {
  if (event.key !== 'Escape') return

  if (tireRimSystemHelpOpen.value) {
    closeTireRimSystemHelp()
    return
  }

  if (tireWidthPickerOpen.value) {
    closeTireWidthPicker()
    return
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleTireRimHelperEscapeKey)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleTireRimHelperEscapeKey)
})

const selectTireWidthPreset = (preset: TireWidthInputPreset): void => {
  tireWidthInput.value = preset.inputValue
  tireWidthInputUnit.value = preset.inputUnit
  closeTireWidthPicker()
}

const selectTireWidthMillimetersFromDialog = (widthMm: number): void => {
  tireWidthInput.value = String(widthMm)
  tireWidthInputUnit.value = 'mm'
  closeTireWidthPicker()
}

</script>

<style scoped>
.tire-rim-helper-card {
  border: 1px solid rgba(5, 150, 105, 0.14);
  background-color: var(--tz-form-panel-surface) !important;
  background-image: none !important;
  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08);
}

.tire-rim-helper-card--split-layout {
  display: grid;
  grid-template-columns: minmax(15rem, 0.8fr) minmax(0, 1.2fr);
  column-gap: 1.25rem;
  row-gap: 0.5rem;
  text-align: left;
}

.tire-rim-helper-card--split-layout > h3,
.tire-rim-helper-card--split-layout > p {
  grid-column: 1 / -1;
}

.tire-rim-helper-card--split-layout > .tire-rim-helper__controls,
.tire-rim-helper-card--split-layout > .tire-rim-helper__direction-switch {
  grid-column: 1;
}

.tire-rim-helper-card--split-layout > .tire-rim-helper__results-panel {
  grid-column: 2;
  grid-row: 3 / span 2;
  margin-top: 0;
}

.tire-rim-helper__controls.tire-rim-helper__controls--rim-mode {
  flex-direction: column;
  align-items: stretch;
}

.tire-rim-helper__controls--rim-mode > div {
  width: 100%;
}

.tire-rim-helper__controls--rim-mode > .tire-rim-helper__rim-system-control {
  flex: 0 0 auto;
}

@media (max-width: 700px) {
  .tire-rim-helper-card--split-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .tire-rim-helper-card--split-layout > .tire-rim-helper__controls,
  .tire-rim-helper-card--split-layout > .tire-rim-helper__direction-switch,
  .tire-rim-helper-card--split-layout > .tire-rim-helper__results-panel {
    grid-column: 1;
    grid-row: auto;
  }
}

@media (max-width: 640px) {
  .tire-rim-helper__results-with-status--split,
  .tire-rim-helper__results-skeleton--split {
    min-height: 22rem;
  }

  .tire-rim-helper__results-skeleton--split {
    grid-template-columns: minmax(0, 1fr);
  }
}

.tire-rim-helper__input {
  border: 1px solid var(--tz-form-control-border);
  background-color: var(--tz-form-control-surface) !important;
  background-image: none !important;
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.06);
}

.tire-rim-helper__input:focus {
  border-color: var(--tz-site-accent);
}

.tire-rim-helper__picker-trigger {
  height: 42px;
  min-height: 42px;
  padding-top: 0;
  padding-bottom: 0;
  border: 1px solid var(--tz-form-control-border);
  background-color: var(--tz-form-control-surface) !important;
  background-image: none !important;
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.06);
}

.tire-rim-helper__picker-trigger:hover,
.tire-rim-helper__picker-trigger:focus-visible {
  border-color: var(--tz-site-accent);
  outline: none;
}

.tire-rim-helper__rim-width-slider {
  accent-color: var(--tz-site-accent);
  cursor: pointer;
}

.tire-rim-helper__results-with-status {
  position: relative;
}

.tire-rim-helper__results-with-status--split,
.tire-rim-helper__results-skeleton--split {
  min-height: 14rem;
}

.tire-rim-helper__updating-status {
  position: absolute;
  top: -0.5rem;
  right: 0.5rem;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 9999px;
  background: var(--tz-form-panel-surface);
  padding: 0.2rem 0.55rem;
  color: var(--tz-text-muted);
  font-size: 0.75rem;
}

.tire-rim-helper__results-skeleton {
  display: grid;
  gap: 0.75rem;
}

.tire-rim-helper__results-skeleton--split {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.tire-rim-helper__results-skeleton:not(.tire-rim-helper__results-skeleton--split) > .tire-rim-helper__skeleton-card--best {
  min-height: 14rem;
}

.tire-rim-helper__results-skeleton:not(.tire-rim-helper__results-skeleton--split) > .tire-rim-helper__skeleton-card--normal {
  min-height: 17rem;
}

.tire-rim-helper__skeleton-card {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.8rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.85rem;
  background: var(--tz-form-panel-surface);
  padding: 1rem;
}

.tire-rim-helper__skeleton-card--best {
  border-color: color-mix(in srgb, var(--tz-site-accent) 40%, transparent);
  background: color-mix(in srgb, var(--tz-site-accent) 7%, var(--tz-form-panel-surface));
}

.tire-rim-helper__skeleton-line {
  display: block;
  width: 72%;
  height: 0.8rem;
  border-radius: 9999px;
  background: color-mix(in srgb, var(--tz-text-muted) 16%, transparent);
  animation: tire-rim-helper-skeleton-pulse 1.4s ease-in-out infinite alternate;
}

.tire-rim-helper__skeleton-line--heading {
  width: 48%;
  height: 1rem;
}

.tire-rim-helper__skeleton-line--value {
  width: 28%;
  height: 2.4rem;
}

.tire-rim-helper__skeleton-line--wide {
  width: 92%;
}

.tire-rim-helper__skeleton-line--medium {
  width: 60%;
}

@keyframes tire-rim-helper-skeleton-pulse {
  from { opacity: 0.45; }
  to { opacity: 1; }
}

@media (prefers-reduced-motion: reduce) {
  .tire-rim-helper__skeleton-line {
    animation: none;
  }
}

.tire-rim-helper__rim-system-label {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
}

.tire-rim-helper__rim-system-help {
  width: 1.5rem;
  height: 1.5rem;
  flex: 0 0 auto;
  border: 1px solid var(--tz-site-accent);
  background: var(--tz-site-accent);
  color: var(--tz-action-primary-foreground);
  box-shadow: 0 3px 10px rgba(5, 150, 105, 0.28);
  transition: color 160ms ease, background-color 160ms ease, border-color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
}

.tire-rim-helper__rim-system-help:hover,
.tire-rim-helper__rim-system-help:focus-visible {
  border-color: var(--tz-site-accent-hover);
  background: var(--tz-site-accent-hover);
  color: var(--tz-action-primary-foreground);
  box-shadow: 0 5px 14px rgba(5, 150, 105, 0.36);
  outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 45%, transparent);
  outline-offset: 2px;
  transform: scale(1.06);
}


.tire-rim-helper__system-help-mask {
  background: rgba(15, 23, 42, 0.38);
  backdrop-filter: blur(3px);
}

.tire-rim-helper__system-help {
  max-height: min(960px, 94vh);
  border: 1px solid var(--tz-form-control-border);
  background: var(--tz-form-panel-surface);
  box-shadow: 0 24px 70px rgba(15, 23, 42, 0.24);
}

.tire-rim-helper__system-help-card {
  border: 1px solid var(--tz-form-control-border);
  background: var(--tz-form-control-surface);
}

.tire-rim-helper__system-help-diagram {
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 0.75rem;
  background: #171717;
}

.tire-rim-helper__system-help-image {
  display: block;
  width: 100%;
  max-width: 20rem;
  height: auto;
}

.tire-rim-helper__system-help-note {
  border: 1px solid rgba(5, 150, 105, 0.24);
  background: rgba(5, 150, 105, 0.06);
}

@media (max-width: 767px) {
  .tire-rim-helper__system-help {
    max-height: calc(var(--tz-mobile-safe-viewport-height, 100dvh) - var(--tz-mobile-dialog-inset, 2px) * 2);
  }

}


.tire-rim-helper__toggle-group {
  display: inline-flex;
  height: 42px;
  align-items: stretch;
  background-color: var(--tz-form-control-surface) !important;
  background-image: none !important;
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.06);
}

.tire-rim-helper__result {
  color: var(--tz-site-accent);
}

.tire-rim-helper__physics {
  border-top: 1px solid var(--tz-form-control-border);
  padding-top: 0.5rem;
  line-height: 1.55;
}

.tire-rim-helper__toggle {
  display: inline-flex;
  height: 100%;
  align-items: center;
  padding-top: 0;
  padding-bottom: 0;
  line-height: 1.25;
  border: 1px solid rgba(5, 150, 105, 0.35);
  background-color: var(--tz-surface-muted);
  background-image: none;
  color: var(--tz-text-secondary);
}

.tire-rim-helper__toggle:hover,
.tire-rim-helper__toggle:focus-visible {
  border-color: rgba(5, 150, 105, 0.85);
  color: var(--tz-text-primary);
  outline: none;
}

.tire-rim-helper__toggle--active {
  border-color: var(--tz-site-accent);
  background-color: var(--tz-site-accent);
  background-image: none;
  color: #ffffff;
  box-shadow: 0 0 0 1px rgba(5, 150, 105, 0.15), 0 4px 14px rgba(5, 150, 105, 0.16);
}

.tire-rim-helper__toggle--active:hover,
.tire-rim-helper__toggle--active:focus-visible {
  border-color: var(--tz-site-accent-hover);
  background-color: var(--tz-site-accent-hover);
  background-image: none;
  color: #ffffff;
}

.tire-rim-helper__direction-switch {
  min-height: 1.25rem;
}

.tire-rim-helper__direction-link {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--tz-site-accent);
  text-decoration: underline;
  text-underline-offset: 0.18em;
}

.tire-rim-helper__direction-link:hover,
.tire-rim-helper__direction-link:focus-visible {
  color: var(--tz-site-accent-hover);
  outline: none;
}

.tire-rim-helper__reverse-match {
  border: 1px solid var(--tz-form-control-border);
  border-radius: 0.75rem;
  background: var(--tz-form-control-surface);
  padding: 0.7rem 0.8rem;
  text-align: left;
}

.tire-rim-helper__reverse-note {
  text-align: left;
  line-height: 1.5;
}

.tire-rim-helper__search {
  border: 1px solid var(--tz-action-primary);
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
}

.tire-rim-helper__search:hover,
.tire-rim-helper__search:focus-visible {
  border-color: var(--tz-action-primary-hover);
  background: var(--tz-action-primary-hover);
  box-shadow: 0 8px 22px -6px rgb(15 23 42 / 0.24);
  transform: translateY(-1px);
  outline: none;
}
</style>

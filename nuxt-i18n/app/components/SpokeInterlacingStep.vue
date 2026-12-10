<template>
  <section
    class="spoke-interlacing-step"
    :class="{ 'spoke-interlacing-step--embedded': props.embedded }"
    :aria-labelledby="props.embedded ? undefined : 'spoke-interlacing-step-title'"
  >
    <SpokeStepNavigation
      v-if="!props.embedded"
      :current-step="currentStep"
      :show-previous="true"
      @select="emit('select-step', $event)"
      @previous="emit('previous')"
      @next="emit('next')"
    />

    <div v-if="!props.embedded" class="spoke-interlacing-step__intro">
      <span class="spoke-interlacing-step__eyebrow">06</span>
      <div>
        <h2 id="spoke-interlacing-step-title" class="spoke-interlacing-step__title">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlacingStepPrompt', '输入交叉压条与辐条拉长补偿（可选）') }}
        </h2>
        <p class="spoke-interlacing-step__subtitle">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlacingStepSubtitle', '确认交叉编法是否在交叉点压条，并按辐条实际拉长量修正下料长度。') }}
        </p>
      </div>
    </div>

    <div class="spoke-interlacing-step__input-panel">
      <div class="spoke-interlacing-step__input-copy">
        <span class="spoke-interlacing-step__input-kicker">
          {{ t(
            isCompensationStage
              ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationInputKicker'
              : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingInputKicker',
            isCompensationStage ? '第 4-3 步 · 填写补偿' : '第 4-2 步 · 选择是否压条',
          ) }}
        </span>
        <div class="spoke-interlacing-step__input-label-row">
          <strong class="spoke-interlacing-step__input-label">
            {{ t(
              isCompensationStage
                ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationInputLabel'
                : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingInputLabel',
              isCompensationStage ? '压条与辐条拉长补偿' : '是否在交叉点压条',
            ) }}
          </strong>
          <QuickBuyLocalizedHelpQuestionMarkDialog
            :title="t(
              isCompensationStage
                ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationHelpDialogTitle'
                : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingHelpDialogTitle',
              isCompensationStage ? '压条补偿填写说明' : '交叉压条选择说明',
            )"
            :content="t(
              isCompensationStage
                ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationInputNote'
                : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingInputNote',
              isCompensationStage
                ? '补偿量取决于辐条截面、厚度和花鼓出条角度，请按实际结构填写。'
                : '补偿量不是固定值：不同辐条形状和花鼓结构会产生不同结果；不确定时可以选择“否”。',
            )"
            :trigger-aria-label="t(
              isCompensationStage
                ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationHelpDialogTrigger'
                : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingHelpDialogTrigger',
              isCompensationStage ? '查看压条补偿填写说明' : '查看交叉压条选择说明',
            )"
            :trigger-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.helpLabel', '说明')"
            :close-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.closeHelpDialog', '关闭')"
            show-mobile-backdrop
          />
        </div>
        <p class="spoke-interlacing-step__input-help">
          {{ t(
            isCompensationStage
              ? 'resourcesSpokeCalculator.calculator.physicalCorrections.compensationPairHelp'
              : 'resourcesSpokeCalculator.calculator.physicalCorrections.interlacingPairHelp',
            isCompensationStage
              ? '只为选择了压条的轮组填写实际补偿量；辐条拉长补偿为全局可选。'
              : '请分别选择前轮和后轮是否在交叉点压条。',
          ) }}
        </p>
      </div>

      <div class="spoke-interlacing-step__wheel-grid">
        <fieldset class="spoke-interlacing-step__wheel-card">
          <legend>{{ t('resourcesSpokeCalculator.calculator.frontWheel') }}</legend>
          <label v-if="showInterlacingSelection" for="spoke-interlacing-front" class="spoke-interlacing-step__field">
            <span :class="{ 'spoke-interlacing-step__field-accessible-label': isInterlacingSelectionStage }">
              {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlacing', '交叉处是否压条') }}
            </span>
            <SpokeCalculatorSelect
              id="spoke-interlacing-front"
              :model-value="props.frontInterlacing"
              :options="interlacingOptions"
              @update:model-value="updateInterlacing('front', $event)"
            />
          </label>
          <label
            v-if="showCompensationInputs && props.frontInterlacing === 'on' && (props.frontCrossing ?? 0) > 0"
            for="spoke-interlace-compensation-front"
            class="spoke-interlacing-step__field"
          >
            <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlaceCompensation', '实际压条长度补偿（毫米）') }}</span>
            <span class="spoke-interlacing-step__unit-field">
              <input
                id="spoke-interlace-compensation-front"
                :value="props.frontCompensation ?? ''"
                type="number"
                min="0"
                max="5"
                step="0.05"
                inputmode="decimal"
                :placeholder="t('resourcesSpokeCalculator.calculator.physicalCorrections.interlaceCompensationPlaceholder', '例如 0.45')"
                @input="updateCompensation('front', $event)"
              />
              <span>mm</span>
            </span>
          </label>
          <p
            v-else-if="isCompensationStage"
            class="spoke-interlacing-step__not-applicable"
          >
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.frontInterlacingNotApplicable', '前轮未选择压条，无需填写') }}
          </p>
        </fieldset>

        <fieldset class="spoke-interlacing-step__wheel-card">
          <legend>{{ t('resourcesSpokeCalculator.calculator.rearWheel') }}</legend>
          <label v-if="showInterlacingSelection" for="spoke-interlacing-rear" class="spoke-interlacing-step__field">
            <span :class="{ 'spoke-interlacing-step__field-accessible-label': isInterlacingSelectionStage }">
              {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlacing', '交叉处是否压条') }}
            </span>
            <SpokeCalculatorSelect
              id="spoke-interlacing-rear"
              :model-value="props.rearInterlacing"
              :options="interlacingOptions"
              @update:model-value="updateInterlacing('rear', $event)"
            />
          </label>
          <label
            v-if="showCompensationInputs && props.rearInterlacing === 'on' && (props.rearCrossing ?? 0) > 0"
            for="spoke-interlace-compensation-rear"
            class="spoke-interlacing-step__field"
          >
            <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.interlaceCompensation', '实际压条长度补偿（毫米）') }}</span>
            <span class="spoke-interlacing-step__unit-field">
              <input
                id="spoke-interlace-compensation-rear"
                :value="props.rearCompensation ?? ''"
                type="number"
                min="0"
                max="5"
                step="0.05"
                inputmode="decimal"
                :placeholder="t('resourcesSpokeCalculator.calculator.physicalCorrections.interlaceCompensationPlaceholder', '例如 0.45')"
                @input="updateCompensation('rear', $event)"
              />
              <span>mm</span>
            </span>
          </label>
          <p
            v-else-if="isCompensationStage"
            class="spoke-interlacing-step__not-applicable"
          >
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.rearInterlacingNotApplicable', '后轮未选择压条，无需填写') }}
          </p>
        </fieldset>
      </div>

      <div v-if="showCompensationInputs" class="spoke-interlacing-step__elongation-control">
        <label for="spoke-elongation-compensation" class="spoke-interlacing-step__field">
          <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.elongationCompensationLabel', '辐条拉长补偿') }}</span>
          <span class="spoke-interlacing-step__unit-field">
            <input
              id="spoke-elongation-compensation"
              :value="props.spokeElongationCompensation ?? ''"
              type="number"
              min="0"
              max="5"
              step="0.01"
              inputmode="decimal"
              :placeholder="t('resourcesSpokeCalculator.calculator.physicalCorrections.elongationCompensationPlaceholder', '例如 1.18')"
              @input="updateElongationCompensation"
            />
            <span>mm</span>
          </span>
        </label>
        <p class="spoke-interlacing-step__elongation-help">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.elongationCompensationHelp', '留空表示不使用手动拉长补偿；数值会同时应用到前轮和后轮。') }}
        </p>
        <NuxtLink
          class="spoke-interlacing-step__elongation-guide-button"
          :to="spokeElongationGuidePath"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.elongationGuideButton', '打开辐条型号拉长数据') }}
          <span aria-hidden="true">↗</span>
        </NuxtLink>
      </div>
    </div>

    <SpokePhysicsDiagrams v-if="!props.embedded" class="spoke-interlacing-step__reference" />

  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import SpokeCalculatorSelect from '~/components/SpokeCalculatorSelect.vue'
import SpokePhysicsDiagrams from '~/components/SpokePhysicsDiagrams.vue'
import SpokeStepNavigation from '~/components/SpokeStepNavigation.vue'
import QuickBuyLocalizedHelpQuestionMarkDialog from '~/components/quick-buy/QuickBuyLocalizedHelpQuestionMarkDialog.vue'
import type { SpokeInterlacing } from '~/types/spokeCalculator'

const { t } = useI18n()
const localePath = useLocalePath()
const spokeElongationGuidePath = localePath('/tools/spoke-stress-relief-mechanics')

const props = withDefaults(defineProps<{
  embedded?: boolean
  stage?: 'combined' | 'interlacing' | 'compensation'
  currentStep?: number
  frontInterlacing?: SpokeInterlacing
  rearInterlacing?: SpokeInterlacing
  frontCompensation?: number | null
  rearCompensation?: number | null
  spokeElongationCompensation?: number | null
  frontCrossing?: number
  rearCrossing?: number
}>(), {
  currentStep: 4,
  embedded: false,
  stage: 'combined',
  frontInterlacing: 'off',
  rearInterlacing: 'off',
  frontCompensation: null,
  rearCompensation: null,
  spokeElongationCompensation: null,
  frontCrossing: 3,
  rearCrossing: 3,
})

const isCompensationStage = computed(() => props.stage === 'compensation')
const isInterlacingSelectionStage = computed(() => props.stage === 'interlacing')
const showInterlacingSelection = computed(() => props.stage !== 'compensation')
const showCompensationInputs = computed(() => props.stage !== 'interlacing')

const emit = defineEmits<{
  'select-step': [step: number]
  'update:frontInterlacing': [value: SpokeInterlacing]
  'update:rearInterlacing': [value: SpokeInterlacing]
  'update:frontCompensation': [value: number | null]
  'update:rearCompensation': [value: number | null]
  'update:spokeElongationCompensation': [value: number | null]
  previous: []
  next: []
}>()

const interlacingOptions = computed(() => [
  {
    value: 'off',
    label: t('resourcesSpokeCalculator.calculator.physicalCorrections.off', '否'),
  },
  {
    value: 'on',
    label: t('resourcesSpokeCalculator.calculator.physicalCorrections.on', '是'),
  },
])

const readNumber = (event: Event): number | null => {
  const rawValue = (event.target as HTMLInputElement).value.trim()
  if (!rawValue) return null
  const value = Number(rawValue)
  return Number.isFinite(value) ? value : null
}

const updateInterlacing = (side: 'front' | 'rear', value: string | number | null) => {
  if (value !== 'off' && value !== 'on') return
  if (side === 'front') {
    emit('update:frontInterlacing', value)
  } else {
    emit('update:rearInterlacing', value)
  }
}

const updateCompensation = (side: 'front' | 'rear', event: Event) => {
  const value = readNumber(event)
  if (side === 'front') {
    emit('update:frontCompensation', value)
  } else {
    emit('update:rearCompensation', value)
  }
}

const updateElongationCompensation = (event: Event) => {
  emit('update:spokeElongationCompensation', readNumber(event))
}
</script>

<style scoped>
.spoke-interlacing-step {
  --interlacing-step-border: rgba(15, 23, 42, 0.12);
  --interlacing-step-text: #0f172a;
  --interlacing-step-muted: #475569;
  --interlacing-step-accent: #059669;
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
  color: var(--interlacing-step-text);
}

.spoke-interlacing-step--embedded {
  margin: 0;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: none;
  box-shadow: none;
}

.spoke-interlacing-step__intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 14px;
}

.spoke-interlacing-step__eyebrow {
  display: inline-flex;
  width: 1.7rem;
  height: 1.7rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  background: var(--interlacing-step-accent);
  color: #ffffff;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 900;
}

.spoke-interlacing-step__title {
  margin: 0;
  color: var(--interlacing-step-text);
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-interlacing-step__subtitle {
  max-width: 70rem;
  margin: 3px 0 0;
  color: var(--interlacing-step-muted);
  font-size: 14px;
  line-height: 1.5;
}

.spoke-interlacing-step__input-panel {
  display: grid;
  grid-template-columns: minmax(210px, 0.55fr) minmax(0, 1.45fr);
  gap: 18px;
  align-items: start;
  margin-bottom: 24px;
  padding: 18px 20px;
  border: 1px solid rgba(5, 150, 105, 0.32);
  border-left: 5px solid var(--interlacing-step-accent);
  border-radius: 18px;
  background: linear-gradient(135deg, #ecfdf5 0%, #f0fdfa 54%, #ffffff 100%);
  box-shadow: 0 10px 24px rgba(5, 150, 105, 0.1);
}

.spoke-interlacing-step--embedded .spoke-interlacing-step__input-panel {
  margin-bottom: 0;
}

.spoke-interlacing-step__input-copy {
  min-width: 0;
}

.spoke-interlacing-step__input-kicker {
  display: block;
  margin-bottom: 4px;
  color: #047857;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 900;
  letter-spacing: 0.08em;
  line-height: 1.2;
}

.spoke-interlacing-step__input-label {
  display: block;
  color: #064e3b;
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-interlacing-step__input-label-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.spoke-interlacing-step__input-label-row :deep(.quickbuy-localized-help-question-trigger--with-label) {
  min-height: 2rem;
  border: 1px solid rgba(217, 119, 6, 0.28);
  color: #b45309;
  background: rgba(245, 158, 11, 0.12);
  box-shadow: inset 0 0 0 1px rgba(217, 119, 6, 0.08);
  animation: none;
}

.spoke-interlacing-step__input-label-row :deep(.quickbuy-localized-help-question-trigger--with-label:hover) {
  color: #ffffff;
  background: #b45309;
}

.spoke-interlacing-step__input-label-row :deep(.quickbuy-localized-help-question-trigger--with-label .quickbuy-localized-help-question-trigger__icon) {
  background: rgba(217, 119, 6, 0.16);
}

.spoke-interlacing-step__input-label-row :deep(.quickbuy-localized-help-question-trigger--with-label:hover .quickbuy-localized-help-question-trigger__icon) {
  background: rgba(255, 255, 255, 0.2);
}

.spoke-interlacing-step__input-help {
  margin: 4px 0 0;
  color: var(--interlacing-step-muted);
  font-size: 14px;
  line-height: 1.45;
}

.spoke-interlacing-step__elongation-control {
  display: grid;
  grid-column: 1 / -1;
  gap: 7px;
  margin-top: 0;
  padding: 10px;
  border: 1px solid rgba(14, 165, 233, 0.24);
  border-radius: 12px;
  background: rgba(240, 249, 255, 0.88);
}

.spoke-interlacing-step__elongation-control .spoke-interlacing-step__field {
  margin-top: 0;
}

.spoke-interlacing-step__elongation-help {
  margin: 0;
  color: #0369a1;
  font-size: 14px;
  line-height: 1.45;
}

.spoke-interlacing-step__elongation-guide-button {
  display: inline-flex;
  width: fit-content;
  align-items: center;
  gap: 5px;
  border: 1px solid rgba(14, 165, 233, 0.32);
  border-radius: 9999px;
  background: #ffffff;
  color: #0369a1;
  font-size: 14px;
  font-weight: 800;
  line-height: 1.3;
  padding: 6px 10px;
  text-decoration: none;
}

.spoke-interlacing-step__elongation-guide-button:hover {
  border-color: rgba(14, 165, 233, 0.55);
  background: #e0f2fe;
  color: #075985;
}

.spoke-interlacing-step__wheel-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  min-width: 0;
}

.spoke-interlacing-step__wheel-card {
  min-width: 0;
  margin: 0;
  padding: 12px;
  border: 1px solid rgba(5, 150, 105, 0.2);
  border-radius: 15px;
  background: rgba(255, 255, 255, 0.78);
}

.spoke-interlacing-step__wheel-card legend {
  padding: 0 6px;
  color: #047857;
  font-size: 14px;
  font-weight: 900;
}

.spoke-interlacing-step__not-applicable {
  margin: 10px 0 0;
  color: var(--interlacing-step-muted);
  font-size: 13px;
  line-height: 1.4;
  text-align: center;
}

.spoke-interlacing-step__field {
  display: grid;
  gap: 5px;
  min-width: 0;
  margin-top: 10px;
  color: #047857;
  font-size: 14px;
  font-weight: 900;
  line-height: 1.25;
}

.spoke-interlacing-step__field-accessible-label {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

.spoke-interlacing-step__field:first-of-type {
  margin-top: 0;
}

.spoke-interlacing-step__field :deep(.spoke-calculator-select__button) {
  min-height: 38px;
  border: 2px solid rgba(5, 150, 105, 0.38);
  padding: 8px 11px;
  color: var(--interlacing-step-text);
  font-size: 14px;
  font-weight: 700;
}

.spoke-interlacing-step__unit-field {
  display: flex;
  align-items: center;
  min-width: 0;
  overflow: hidden;
  border: 2px solid rgba(5, 150, 105, 0.38);
  border-radius: 9999px;
  background: #ffffff;
}

.spoke-interlacing-step__unit-field input {
  min-width: 0;
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--interlacing-step-text);
  padding: 8px 5px 8px 11px;
  font-size: 14px;
  font-weight: 700;
}

.spoke-interlacing-step__unit-field input:focus-visible {
  box-shadow: inset 0 0 0 2px var(--interlacing-step-accent);
}

.spoke-interlacing-step__unit-field > span {
  flex: 0 0 auto;
  padding-right: 10px;
  color: #047857;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 800;
}

.spoke-interlacing-step__reference {
  margin: 0 0 14px;
}

/* Reuse the exact stretch and interlacing diagrams, legends, and two-column
 * arrangement from the seven-tab engineering reference inside Step 6. */
.spoke-interlacing-step__reference :deep(.schematic-nav),
.spoke-interlacing-step__reference :deep(.diagram-panel:not(#diagram-interlace):not(#diagram-stretch)) {
  display: none !important;
}

.spoke-interlacing-step__reference :deep(.diagram-panel#diagram-stretch),
.spoke-interlacing-step__reference :deep(.diagram-panel#diagram-interlace) {
  display: grid !important;
}

@media (max-width: 767px) {
  .spoke-interlacing-step {
    padding: 16px;
    border-radius: 20px;
  }

  .spoke-interlacing-step__input-panel {
    grid-template-columns: 1fr;
    gap: 12px;
    margin-bottom: 18px;
    padding: 15px;
  }

  .spoke-interlacing-step__wheel-grid {
    grid-template-columns: 1fr;
  }
}
</style>

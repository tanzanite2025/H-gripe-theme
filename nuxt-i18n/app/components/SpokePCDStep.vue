<template>
  <section class="spoke-pcd-step" aria-labelledby="spoke-pcd-step-title">
    <SpokeStepNavigation
      :current-step="currentStep"
      :show-previous="true"
      @select="emit('select-step', $event)"
      @previous="emit('previous')"
      @next="emit('next')"
    />

    <div class="spoke-pcd-step__intro">
      <span class="spoke-pcd-step__eyebrow">03</span>
      <div>
        <h2 id="spoke-pcd-step-title" class="spoke-pcd-step__title">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepThreePrompt', '输入花鼓 PCD 与 WL / WR') }}
        </h2>
      </div>
    </div>

    <div class="spoke-pcd-step__input-panel">
      <div
        class="spoke-pcd-step__wheel-switch"
        role="group"
        :aria-label="`${t('resourcesSpokeCalculator.calculator.frontWheel')} / ${t('resourcesSpokeCalculator.calculator.rearWheel')}`"
      >
        <button
          type="button"
          :aria-controls="'spoke-pcd-front-wheel-card'"
          :aria-pressed="activeWheelSide === 'front'"
          @click="activeWheelSide = 'front'"
        >
          {{ t('resourcesSpokeCalculator.calculator.frontWheel') }}
        </button>
        <button
          type="button"
          :aria-controls="'spoke-pcd-rear-wheel-card'"
          :aria-pressed="activeWheelSide === 'rear'"
          @click="activeWheelSide = 'rear'"
        >
          {{ t('resourcesSpokeCalculator.calculator.rearWheel') }}
        </button>
      </div>

      <div class="spoke-pcd-step__wheel-grid">
        <fieldset
          id="spoke-pcd-front-wheel-card"
          class="spoke-pcd-step__wheel-card"
          :class="{ 'spoke-pcd-step__wheel-card--inactive-mobile': activeWheelSide !== 'front' }"
        >
          <legend>{{ t('resourcesSpokeCalculator.calculator.frontWheel') }}</legend>
          <p class="spoke-pcd-step__wheel-side-note">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.frontFlangeSideNote', '左法兰 = 碟刹侧 · 右法兰 = 非碟刹侧') }}
          </p>
          <div class="spoke-pcd-step__fields">
            <label for="spoke-pcd-front-left" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.pcdLeftLabel', 'PCDL（左法兰）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-front-left"
                  :value="frontGeometry.leftFlangePcd ?? ''"
                  type="number"
                  min="30"
                  max="80"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateFrontGeometry('leftFlangePcd', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-front-right" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.pcdRightLabel', 'PCDR（右法兰）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-front-right"
                  :value="frontGeometry.rightFlangePcd ?? ''"
                  type="number"
                  min="30"
                  max="80"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateFrontGeometry('rightFlangePcd', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-front-wl" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.wlLabel', 'WL（左法兰至中心线）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-front-wl"
                  :value="frontGeometry.leftFlange ?? ''"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateFrontGeometry('leftFlange', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-front-wr" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.wrLabel', 'WR（右法兰至中心线）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-front-wr"
                  :value="frontGeometry.rightFlange ?? ''"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateFrontGeometry('rightFlange', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <SpokeCalculatorBuildSettings
              side="front"
              :config="props.frontConfig"
              :options="props.options"
              layout="inline"
            />

            <button
              v-if="activeWheelSide === 'front'"
              type="button"
              class="spoke-pcd-step__continue-to-rear-button"
              aria-controls="spoke-pcd-rear-wheel-card"
              @click="showRearWheelDataEntry"
            >
              <span>
                {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepNext', '下一步') }}
                ·
                {{ t('resourcesSpokeCalculator.calculator.rearWheel', '后轮') }}
              </span>
              <span aria-hidden="true">→</span>
            </button>
          </div>
        </fieldset>

        <fieldset
          id="spoke-pcd-rear-wheel-card"
          class="spoke-pcd-step__wheel-card"
          :class="{ 'spoke-pcd-step__wheel-card--inactive-mobile': activeWheelSide !== 'rear' }"
        >
          <legend>{{ t('resourcesSpokeCalculator.calculator.rearWheel') }}</legend>
          <p class="spoke-pcd-step__wheel-side-note">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.rearFlangeSideNote', '左法兰 = 非驱动侧（NDS）· 右法兰 = 驱动侧（DS，飞轮/塔基侧）') }}
          </p>
          <div class="spoke-pcd-step__fields">
            <label for="spoke-pcd-rear-left" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.pcdLeftLabel', 'PCDL（左法兰）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-rear-left"
                  :value="rearGeometry.leftFlangePcd ?? ''"
                  type="number"
                  min="30"
                  max="80"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateRearGeometry('leftFlangePcd', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-rear-right" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.pcdRightLabel', 'PCDR（右法兰）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-rear-right"
                  :value="rearGeometry.rightFlangePcd ?? ''"
                  type="number"
                  min="30"
                  max="80"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateRearGeometry('rightFlangePcd', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-rear-wl" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.wlLabel', 'WL（左法兰至中心线）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-rear-wl"
                  :value="rearGeometry.leftFlange ?? ''"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateRearGeometry('leftFlange', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <label for="spoke-pcd-rear-wr" class="spoke-pcd-step__field">
              <span>{{ t('resourcesSpokeCalculator.calculator.physicalCorrections.wrLabel', 'WR（右法兰至中心线）') }}</span>
              <span class="spoke-pcd-step__unit-field">
                <input
                  id="spoke-pcd-rear-wr"
                  :value="rearGeometry.rightFlange ?? ''"
                  type="number"
                  min="0"
                  max="100"
                  step="0.1"
                  inputmode="decimal"
                  @input="updateRearGeometry('rightFlange', $event)"
                />
                <span>mm</span>
              </span>
            </label>

            <SpokeCalculatorBuildSettings
              side="rear"
              :config="props.rearConfig"
              :options="props.options"
              layout="inline"
            />
          </div>
        </fieldset>
      </div>
    </div>

    <div class="spoke-pcd-step__reference-copy">
      <h3 class="spoke-pcd-step__reference-title">
        {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.flangeOrientationTitle', '左右法兰方向') }}
      </h3>
      <p class="spoke-pcd-step__reference-help">
        {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.pcdPairHelp', '请分别填写前轮和后轮花鼓的 PCD、WL、WR。') }}
      </p>
      <div class="spoke-pcd-step__orientation-note" role="note">
        <span class="spoke-pcd-step__orientation-icon" aria-hidden="true">↔</span>
        <p>
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.flangeOrientationNote', '左右方向按骑行者坐在车上、面向前方定义；请与花鼓厂商图纸保持一致。') }}
        </p>
      </div>
    </div>

    <SpokePhysicsDiagrams class="spoke-pcd-step__reference" />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from '#imports'
import type { HubGeometry } from '~/data/spoke-calculator/database'
import type {
  SpokeCalculatorManualOptions,
  SpokeWheelBuildConfig,
} from '~/types/spokeCalculator'
import SpokeCalculatorBuildSettings from '~/components/SpokeCalculatorBuildSettings.vue'
import SpokePhysicsDiagrams from '~/components/SpokePhysicsDiagrams.vue'
import SpokeStepNavigation from '~/components/SpokeStepNavigation.vue'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  currentStep?: number
  frontGeometry?: HubGeometry | null
  rearGeometry?: HubGeometry | null
  frontConfig: SpokeWheelBuildConfig
  rearConfig: SpokeWheelBuildConfig
  options: SpokeCalculatorManualOptions
}>(), {
  currentStep: 3,
  frontGeometry: null,
  rearGeometry: null,
})

const emit = defineEmits<{
  'select-step': [step: number]
  'update:frontGeometry': [value: HubGeometry]
  'update:rearGeometry': [value: HubGeometry]
  previous: []
  next: []
}>()

const emptyGeometry = (): HubGeometry => ({
  leftFlange: null,
  rightFlange: null,
  leftFlangePcd: null,
  rightFlangePcd: null,
})

const frontGeometry = computed(() => props.frontGeometry ?? emptyGeometry())
const rearGeometry = computed(() => props.rearGeometry ?? emptyGeometry())
const activeWheelSide = ref<'front' | 'rear'>('front')

type GeometryField = 'leftFlange' | 'rightFlange' | 'leftFlangePcd' | 'rightFlangePcd'

const readNumber = (event: Event): number | null => {
  const rawValue = (event.target as HTMLInputElement).value.trim()
  if (!rawValue) return null
  const value = Number(rawValue)
  return Number.isFinite(value) ? value : null
}

const updateFrontGeometry = (field: GeometryField, event: Event) => {
  emit('update:frontGeometry', {
    ...(props.frontGeometry ?? emptyGeometry()),
    [field]: readNumber(event),
  })
}

const updateRearGeometry = (field: GeometryField, event: Event) => {
  emit('update:rearGeometry', {
    ...(props.rearGeometry ?? emptyGeometry()),
    [field]: readNumber(event),
  })
}

const showRearWheelDataEntry = async () => {
  activeWheelSide.value = 'rear'
  await nextTick()
  document.getElementById('spoke-pcd-rear-left')?.focus({ preventScroll: true })
}
</script>

<style scoped>
.spoke-pcd-step {
  --pcd-step-border: rgba(15, 23, 42, 0.12);
  --pcd-step-text: #0f172a;
  --pcd-step-muted: #475569;
  --pcd-step-accent: #059669;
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
  color: var(--pcd-step-text);
}

.spoke-pcd-step__intro {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 10px;
}

.spoke-pcd-step__eyebrow {
  display: inline-flex;
  width: 1.7rem;
  height: 1.7rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  background: var(--pcd-step-accent);
  color: #ffffff;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 900;
}

.spoke-pcd-step__title {
  margin: 0;
  color: var(--pcd-step-text);
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-pcd-step__reference {
  margin: 12px 0 14px;
}

.spoke-pcd-step__input-panel {
  margin-bottom: 12px;
}

.spoke-pcd-step__orientation-note {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 10px;
  padding: 9px 10px;
  border: 1px solid rgba(5, 150, 105, 0.24);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.72);
  color: #065f46;
  font-size: 14px;
  line-height: 1.45;
}

.spoke-pcd-step__orientation-icon {
  display: inline-flex;
  width: 1.35rem;
  height: 1.35rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 9999px;
  background: rgba(5, 150, 105, 0.12);
  color: #047857;
  font-size: 14px;
  font-weight: 900;
}

.spoke-pcd-step__orientation-note p {
  margin: 0;
  color: var(--pcd-step-muted);
}

.spoke-pcd-step__reference-copy {
  margin-top: 8px;
}

.spoke-pcd-step__reference-title {
  margin: 0;
  color: #047857;
  font-size: 14px;
  font-weight: 900;
}

.spoke-pcd-step__reference-help {
  margin: 4px 0 0;
  color: var(--pcd-step-muted);
  font-size: 14px;
  line-height: 1.45;
}

.spoke-pcd-step__wheel-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  min-width: 0;
}

.spoke-pcd-step__wheel-switch {
  display: none;
}

.spoke-pcd-step__wheel-card {
  min-width: 0;
  margin: 0;
  padding: 12px;
  border: 1px solid rgba(5, 150, 105, 0.2);
  border-radius: 15px;
  background: rgba(255, 255, 255, 0.78);
}

.spoke-pcd-step__wheel-card legend {
  padding: 0 6px;
  color: #047857;
  font-size: 14px;
  font-weight: 900;
}

.spoke-pcd-step__wheel-side-note {
  margin: 0 0 10px;
  padding: 6px 8px;
  border-radius: 9999px;
  background: rgba(5, 150, 105, 0.08);
  color: #047857;
  font-size: 14px;
  font-weight: 800;
  line-height: 1.35;
  text-align: center;
}

.spoke-pcd-step__fields {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.08fr);
  align-items: start;
  gap: 10px;
}

.spoke-pcd-step__field {
  display: grid;
  grid-column: 1;
  gap: 5px;
  min-width: 0;
  color: #047857;
  font-size: 14px;
  font-weight: 900;
  line-height: 1.25;
}

.spoke-pcd-step__continue-to-rear-button {
  display: none;
}

.spoke-pcd-step__unit-field {
  display: flex;
  align-items: center;
  min-width: 0;
  overflow: hidden;
  border: 2px solid rgba(5, 150, 105, 0.38);
  border-radius: 9999px;
  background: #ffffff;
}

.spoke-pcd-step__unit-field input {
  min-width: 0;
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--pcd-step-text);
  padding: 8px 5px 8px 11px;
  font-size: 14px;
  font-weight: 700;
}

.spoke-pcd-step__unit-field input:focus-visible {
  box-shadow: inset 0 0 0 2px var(--pcd-step-accent);
}

.spoke-pcd-step__unit-field > span {
  flex: 0 0 auto;
  padding-right: 10px;
  color: #047857;
  font-family: var(--tz-font-ui);
  font-size: 14px;
  font-weight: 800;
}

/* Keep the embedded reference focused on its PCD / WL / WR panel. */
.spoke-pcd-step__reference :deep(.schematic-nav),
.spoke-pcd-step__reference :deep(.diagram-panel:not(#diagram-pcd)) {
  display: none !important;
}

.spoke-pcd-step__reference :deep(.diagram-panel#diagram-pcd) {
  display: grid !important;
}

.spoke-pcd-step__wheel-card :deep(.spoke-lacing-page--diagram .svg-viewport) {
  height: clamp(200px, 26vw, 320px);
  min-height: clamp(200px, 26vw, 320px);
}

.spoke-pcd-step__wheel-card :deep(.spoke-lacing-page--diagram .svg-viewport svg) {
  width: 100%;
  max-width: min(100%, 320px);
  max-height: 320px;
}

@media (max-width: 767px) {
  .spoke-pcd-step {
    padding: 16px;
    border-radius: 20px;
  }

  .spoke-pcd-step__input-panel {
    margin-bottom: 10px;
  }

  .spoke-pcd-step__wheel-grid {
    grid-template-columns: 1fr;
  }

  .spoke-pcd-step__fields {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .spoke-pcd-step__field {
    grid-column: auto;
  }

  .spoke-pcd-step__wheel-switch {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    margin-bottom: 10px;
  }

  .spoke-pcd-step__wheel-switch button {
    min-height: 42px;
    border: 1px solid rgba(5, 150, 105, 0.24);
    border-radius: 9999px;
    background: rgba(255, 255, 255, 0.8);
    color: #047857;
    font-size: 14px;
    font-weight: 800;
    cursor: pointer;
  }

  .spoke-pcd-step__wheel-switch button[aria-pressed='true'] {
    border-color: var(--pcd-step-accent);
    background: var(--pcd-step-accent);
    color: #ffffff;
  }

  .spoke-pcd-step__wheel-switch button:focus-visible {
    outline: 2px solid var(--pcd-step-accent);
    outline-offset: 2px;
  }

  .spoke-pcd-step__wheel-card {
    grid-area: 1 / 1;
  }

  .spoke-pcd-step__wheel-card--inactive-mobile {
    visibility: hidden;
    pointer-events: none;
  }

  .spoke-pcd-step__continue-to-rear-button {
    display: flex;
    grid-column: 1 / -1;
    width: 100%;
    min-height: 46px;
    align-items: center;
    justify-content: center;
    gap: 10px;
    margin-top: 4px;
    padding: 11px 16px;
    border: 1px solid var(--pcd-step-accent);
    border-radius: 9999px;
    background: var(--pcd-step-accent);
    color: #ffffff;
    font-size: 14px;
    font-weight: 800;
    line-height: 1.35;
    text-align: center;
    cursor: pointer;
    transition: background-color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
  }

  .spoke-pcd-step__continue-to-rear-button:hover {
    background: #047857;
    box-shadow: 0 6px 14px rgba(5, 150, 105, 0.16);
    transform: translateY(-1px);
  }

  .spoke-pcd-step__continue-to-rear-button:focus-visible {
    outline: 2px solid var(--pcd-step-accent);
    outline-offset: 3px;
  }
}
</style>

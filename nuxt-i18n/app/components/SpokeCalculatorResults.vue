<template>
  <section class="spoke-calculator__results-shell">
    <h2 class="text-[14px] font-semibold uppercase tracking-[0.18em] tz-text-secondary mb-2">
      {{ t('resourcesSpokeCalculator.calculator.results.title') }}
    </h2>

    <p class="spoke-calculator__results-description tz-description mb-3 tz-text-secondary">
      {{ t('resourcesSpokeCalculator.calculator.results.description') }}
    </p>

    <div class="grid gap-3 md:grid-cols-2">
      <!-- Front Wheel Results -->
      <div class="space-y-2">
        <div class="text-[14px] font-semibold tz-text-accent uppercase tracking-wide mb-1">
          {{ t('resourcesSpokeCalculator.calculator.frontWheel') }}
        </div>
        <div v-if="!frontResult || frontResult.distribution === 'symmetric_1to1'" class="grid gap-2 grid-cols-2">
          <div class="spoke-calculator__result-card px-3 py-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <span class="tz-compact-label tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.leftSide') }}
              </span>
              <span v-if="frontLeftSourceLabel" class="spoke-calculator__source-badge">{{ frontLeftSourceLabel }}</span>
            </div>
            <div class="flex items-baseline gap-1">
              <span class="text-xl font-semibold text-[var(--tz-site-accent)]">{{ frontLeftDisplay }}</span>
              <span v-if="frontLeftDisplay !== '--'" class="text-[14px] tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.unit') }}
              </span>
            </div>
          </div>
          <div class="spoke-calculator__result-card px-3 py-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <span class="tz-compact-label tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.rightSide') }}
              </span>
              <span v-if="frontRightSourceLabel" class="spoke-calculator__source-badge">{{ frontRightSourceLabel }}</span>
            </div>
            <div class="flex items-baseline gap-1">
              <span class="text-xl font-semibold text-[var(--tz-site-accent)]">{{ frontRightDisplay }}</span>
              <span v-if="frontRightDisplay !== '--'" class="text-[14px] tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.unit') }}
              </span>
            </div>
          </div>
        </div>
        <div v-if="frontTopologyLengthRows.length" class="spoke-calculator__topology-lengths">
          <div class="spoke-calculator__topology-lengths-title">
            {{ t('resourcesSpokeCalculator.calculator.results.topologyDetails') }}
          </div>
          <div v-for="row in frontTopologyLengthRows" :key="row.key" class="spoke-calculator__topology-length-row">
            <span>{{ row.label }} · {{ row.count }} {{ t('resourcesSpokeCalculator.calculator.results.spokes') }}</span>
            <strong>{{ formatResultLength(row.lengthMm) }} {{ t('resourcesSpokeCalculator.calculator.results.unit') }}</strong>
          </div>
        </div>
        <div class="spoke-calculator__tension-summary">
          <div class="spoke-calculator__tension-summary-heading flex items-baseline justify-between gap-3">
            <span class="spoke-calculator__tension-summary-title tz-compact-label tz-text-muted">
              {{ t('resourcesSpokeCalculator.calculator.results.predictedTensionRatio') }}
            </span>
            <span class="text-lg font-semibold text-[var(--tz-site-accent)]">{{ formatTensionRatio(frontResult?.tensionRatio) }}</span>
          </div>
          <div
            v-if="frontResult?.tensionRatio && frontResult.tensionRatio.lowerSide !== 'balanced'"
            class="spoke-calculator__tension-summary-direction tz-caption tz-text-muted"
          >
            {{ t('resourcesSpokeCalculator.calculator.results.directionalRatio', {
              ratio: formatDirectionalTensionRatio(frontResult?.tensionRatio),
              side: lowerTensionSideLabel(frontResult?.tensionRatio),
            }) }}
          </div>
        </div>
      </div>

      <!-- Rear Wheel Results -->
      <div class="space-y-2">
        <div class="text-[14px] font-semibold tz-text-accent uppercase tracking-wide mb-1">
          {{ t('resourcesSpokeCalculator.calculator.rearWheel') }}
        </div>
        <div v-if="!rearResult || rearResult.distribution === 'symmetric_1to1'" class="grid gap-2 grid-cols-2">
          <div class="spoke-calculator__result-card px-3 py-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <span class="tz-compact-label tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.leftSide') }}
              </span>
              <span v-if="rearLeftSourceLabel" class="spoke-calculator__source-badge">{{ rearLeftSourceLabel }}</span>
            </div>
            <div class="flex items-baseline gap-1">
              <span class="text-xl font-semibold text-[var(--tz-site-accent)]">{{ rearLeftDisplay }}</span>
              <span v-if="rearLeftDisplay !== '--'" class="text-[14px] tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.unit') }}
              </span>
            </div>
          </div>
          <div class="spoke-calculator__result-card px-3 py-2">
            <div class="mb-1 flex items-center justify-between gap-2">
              <span class="tz-compact-label tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.rightSide') }}
              </span>
              <span v-if="rearRightSourceLabel" class="spoke-calculator__source-badge">{{ rearRightSourceLabel }}</span>
            </div>
            <div class="flex items-baseline gap-1">
              <span class="text-xl font-semibold text-[var(--tz-site-accent)]">{{ rearRightDisplay }}</span>
              <span v-if="rearRightDisplay !== '--'" class="text-[14px] tz-text-muted">
                {{ t('resourcesSpokeCalculator.calculator.results.unit') }}
              </span>
            </div>
          </div>
        </div>
        <div v-if="rearTopologyLengthRows.length" class="spoke-calculator__topology-lengths">
          <div class="spoke-calculator__topology-lengths-title">
            {{ t('resourcesSpokeCalculator.calculator.results.topologyDetails') }}
          </div>
          <div v-for="row in rearTopologyLengthRows" :key="row.key" class="spoke-calculator__topology-length-row">
            <span>{{ row.label }} · {{ row.count }} {{ t('resourcesSpokeCalculator.calculator.results.spokes') }}</span>
            <strong>{{ formatResultLength(row.lengthMm) }} {{ t('resourcesSpokeCalculator.calculator.results.unit') }}</strong>
          </div>
        </div>
        <div class="spoke-calculator__tension-summary">
          <div class="spoke-calculator__tension-summary-heading flex items-baseline justify-between gap-3">
            <span class="spoke-calculator__tension-summary-title tz-compact-label tz-text-muted">
              {{ t('resourcesSpokeCalculator.calculator.results.predictedTensionRatio') }}
            </span>
            <span class="text-lg font-semibold text-[var(--tz-site-accent)]">{{ formatTensionRatio(rearResult?.tensionRatio) }}</span>
          </div>
          <div
            v-if="rearResult?.tensionRatio && rearResult.tensionRatio.lowerSide !== 'balanced'"
            class="spoke-calculator__tension-summary-direction tz-caption tz-text-muted"
          >
            {{ t('resourcesSpokeCalculator.calculator.results.directionalRatio', {
              ratio: formatDirectionalTensionRatio(rearResult?.tensionRatio),
              side: lowerTensionSideLabel(rearResult?.tensionRatio),
            }) }}
          </div>
        </div>
      </div>
    </div>

    <div class="spoke-calculator__results-note mt-2">
      {{ t('resourcesSpokeCalculator.calculator.results.fallbackNote') }}
    </div>

    <div class="spoke-calculator__result-actions">
      <button
        type="button"
        class="spoke-calculator__result-action-button"
        :disabled="!hasCalculationResults"
        :aria-expanded="isShareOptionsOpen"
        aria-controls="spoke-calculator-share-options"
        @click="isShareOptionsOpen = !isShareOptionsOpen"
      >
        <Icon name="lucide:share-2" class="h-4 w-4" aria-hidden="true" />
        {{ t('resourcesSpokeCalculator.calculator.results.shareSetup') }}
      </button>
      <button
        ref="sendResultsToCustomerServiceButton"
        type="button"
        class="spoke-calculator__result-action-button spoke-calculator__result-action-button--support"
        :disabled="!hasCalculationResults"
        @click="sendSpokeCalculationResultsToCustomerService"
      >
        <Icon name="lucide:message-circle" class="h-4 w-4" aria-hidden="true" />
        {{ t('resourcesSpokeCalculator.calculator.results.sendToCustomerService') }}
      </button>
    </div>

    <StorefrontPageShareToolbar
      v-if="isShareOptionsOpen"
      id="spoke-calculator-share-options"
      :title="shareTitle"
      :description="shareDescription"
      :platform-share-text="platformShareText"
      :url="canonicalUrl"
      :label="t('resourcesSpokeCalculator.calculator.results.shareSetup')"
      :copy-action-label="t('resourcesSpokeCalculator.calculator.results.copySetup')"
      :copy-success-label="t('resourcesSpokeCalculator.calculator.results.setupCopied')"
      :copy-failure-label="t('resourcesSpokeCalculator.calculator.results.setupCopyFailed')"
      :manual-copy-label="t('resourcesSpokeCalculator.calculator.results.manualCopySetup')"
      copy-content
    />
  </section>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue'
import { useI18n } from '#imports'
import type { SpokeTensionRatio } from '~~/types/spoke'
import { useChatWidget } from '~/composables/useChatWidget'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import type {
  SpokeCalculatorSelectOption,
  SpokeCalculatorTopologySummary,
  SpokeWheelBuildConfig,
  SpokeWheelResult,
} from '~/types/spokeCalculator'

const props = defineProps<{
  frontResult: SpokeWheelResult | null
  rearResult: SpokeWheelResult | null
  frontConfig: SpokeWheelBuildConfig
  rearConfig: SpokeWheelBuildConfig
  topologyOptions: SpokeCalculatorSelectOption[]
  topologySummaries: SpokeCalculatorTopologySummary[]
}>()

const { t } = useI18n()
const { openChat } = useChatWidget()
const { canonicalUrl } = useStorefrontSeoLinks()
const StorefrontPageShareToolbar = defineAsyncComponent(
  () => import('~/components/StorefrontPageShareToolbar.vue'),
)
const isShareOptionsOpen = ref(false)
const sendResultsToCustomerServiceButton = ref<HTMLButtonElement | null>(null)

const formatResultLength = (value: number | null | undefined) => (
  value == null ? '--' : value.toFixed(2)
)

const formatTensionRatio = (value: SpokeTensionRatio | null | undefined) => (
  value == null ? '--' : `${(value.lowerToHigher * 100).toFixed(2)}%`
)

const formatDirectionalTensionRatio = (value: SpokeTensionRatio | null | undefined) => {
  if (!value) return '--'
  if (value.leftToRight <= 1) {
    return `${(value.leftToRight * 100).toFixed(2)}% : 100.00%`
  }
  return `100.00% : ${(value.rightToLeft * 100).toFixed(2)}%`
}

const lowerTensionSideLabel = (value: SpokeTensionRatio | null | undefined) => {
  if (!value || value.lowerSide === 'balanced') {
    return t('resourcesSpokeCalculator.calculator.results.balanced')
  }
  return value.lowerSide === 'left'
    ? t('resourcesSpokeCalculator.calculator.results.leftSide')
    : t('resourcesSpokeCalculator.calculator.results.rightSide')
}

const resultSourceLabel = (source: SpokeWheelResult['leftSource'] | undefined) => {
  if (source === 'calculated') return t('resourcesSpokeCalculator.calculator.results.calculated')
  return ''
}

interface TopologyLengthRow {
  key: string
  label: string
  count: number
  lengthMm: number
}

const topologyTypeLabel = (type: 'leading' | 'trailing' | 'nondrive') => {
  if (type === 'leading') return t('resourcesSpokeCalculator.calculator.results.leading')
  if (type === 'trailing') return t('resourcesSpokeCalculator.calculator.results.trailing')
  return t('resourcesSpokeCalculator.calculator.results.nondrive')
}

const buildTopologyLengthRows = (result: SpokeWheelResult | null): TopologyLengthRow[] => {
  if (!result || result.distribution === 'symmetric_1to1' || result.spokeLengths.length === 0) return []
  const groups = new Map<string, { side: 'A' | 'B'; type: 'leading' | 'trailing' | 'nondrive'; physicalSide: 'left' | 'right'; lengths: number[] }>()
  for (const spoke of result.spokeLengths) {
    const key = `${spoke.side}-${spoke.type}-${spoke.physicalSide}`
    const group = groups.get(key) || {
      side: spoke.side,
      type: spoke.type,
      physicalSide: spoke.physicalSide,
      lengths: [],
    }
    group.lengths.push(spoke.lengthMm)
    groups.set(key, group)
  }
  return [...groups.entries()].map(([key, group]) => ({
    key,
    label: `${group.side} · ${topologyTypeLabel(group.type)} (${group.physicalSide === 'left'
      ? t('resourcesSpokeCalculator.calculator.results.leftSide')
      : t('resourcesSpokeCalculator.calculator.results.rightSide')})`,
    count: group.lengths.length,
    lengthMm: group.lengths.reduce((sum, value) => sum + value, 0) / group.lengths.length,
  }))
}

const frontLeftDisplay = computed(() => formatResultLength(props.frontResult?.leftLengthMm))
const frontRightDisplay = computed(() => formatResultLength(props.frontResult?.rightLengthMm))
const rearLeftDisplay = computed(() => formatResultLength(props.rearResult?.leftLengthMm))
const rearRightDisplay = computed(() => formatResultLength(props.rearResult?.rightLengthMm))
const frontTopologyLengthRows = computed(() => buildTopologyLengthRows(props.frontResult))
const rearTopologyLengthRows = computed(() => buildTopologyLengthRows(props.rearResult))

const frontLeftSourceLabel = computed(() => resultSourceLabel(props.frontResult?.leftSource))
const frontRightSourceLabel = computed(() => resultSourceLabel(props.frontResult?.rightSource))
const rearLeftSourceLabel = computed(() => resultSourceLabel(props.rearResult?.leftSource))
const rearRightSourceLabel = computed(() => resultSourceLabel(props.rearResult?.rightSource))
const hasCalculationResults = computed(() => Boolean(props.frontResult || props.rearResult))

const shareWheelLines = (
  wheel: 'front' | 'rear',
  config: SpokeWheelBuildConfig,
  result: SpokeWheelResult | null,
  topologyLengthRows: TopologyLengthRow[],
) => {
  if (!result) return []

  const wheelLabel = t(`resourcesSpokeCalculator.calculator.${wheel === 'front' ? 'frontWheel' : 'rearWheel'}`)
  const topology = props.topologySummaries.find(item => item.topologyId === config.topologyId)
  const topologyLabel = props.topologyOptions.find(option => option.value === config.topologyId)?.label
    || `${topology?.holeCount ?? config.spokeCount}H · ${config.crossing}X`
  const headTypeLabel = t(config.spokeHeadType === 'straight_pull'
    ? 'resourcesSpokeCalculator.calculator.physicalCorrections.straightPull'
    : 'resourcesSpokeCalculator.calculator.physicalCorrections.jBend')

  const lines = [t('resourcesSpokeCalculator.calculator.results.shareWheelSetup', {
    wheel: wheelLabel,
    topology: topologyLabel,
    headType: headTypeLabel,
  })]

  if (topologyLengthRows.length) {
    lines.push(...topologyLengthRows.map(row => t('resourcesSpokeCalculator.calculator.results.shareTopologyLength', {
      pattern: row.label,
      count: row.count,
      spokes: t('resourcesSpokeCalculator.calculator.results.spokes'),
      length: formatResultLength(row.lengthMm),
      unit: t('resourcesSpokeCalculator.calculator.results.unit'),
    })))
    return lines
  }

  lines.push(t('resourcesSpokeCalculator.calculator.results.shareSideLength', {
    side: t('resourcesSpokeCalculator.calculator.results.leftSide'),
    length: formatResultLength(result.leftLengthMm),
    unit: t('resourcesSpokeCalculator.calculator.results.unit'),
  }))
  lines.push(t('resourcesSpokeCalculator.calculator.results.shareSideLength', {
    side: t('resourcesSpokeCalculator.calculator.results.rightSide'),
    length: formatResultLength(result.rightLengthMm),
    unit: t('resourcesSpokeCalculator.calculator.results.unit'),
  }))
  return lines
}

const shareTitle = computed(() => t('resourcesSpokeCalculator.calculator.results.shareTitle'))
const shareDescription = computed(() => [
  ...shareWheelLines('front', props.frontConfig, props.frontResult, frontTopologyLengthRows.value),
  ...shareWheelLines('rear', props.rearConfig, props.rearResult, rearTopologyLengthRows.value),
].join('\n'))
const platformShareText = computed(() => [shareTitle.value, shareDescription.value].filter(Boolean).join('\n\n'))
const customerServiceMessage = computed(() => [
  shareTitle.value,
  shareDescription.value,
  canonicalUrl.value,
].filter(Boolean).join('\n\n'))

const sendSpokeCalculationResultsToCustomerService = () => {
  openChat({
    showAgentList: true,
    pendingInitialMessage: customerServiceMessage.value,
  }, { returnFocusTo: sendResultsToCustomerServiceButton.value || undefined })
}
</script>

<style scoped>
.spoke-calculator__result-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.55rem;
  margin-top: 0.75rem;
}

.spoke-calculator__result-action-button {
  display: inline-flex;
  min-height: 2.35rem;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  border: 1px solid var(--spoke-border);
  border-radius: 999px;
  background: var(--spoke-result-surface);
  padding: 0.45rem 0.8rem;
  color: var(--tz-text-primary);
  font-size: 14px;
  font-weight: 750;
  line-height: 1.2;
  cursor: pointer;
}

.spoke-calculator__result-action-button:hover,
.spoke-calculator__result-action-button:focus-visible {
  border-color: var(--spoke-step-accent);
}

.spoke-calculator__result-action-button:disabled,
.spoke-calculator__result-action-button--support:disabled {
  border-color: rgba(100, 116, 139, 0.2);
  background: rgba(148, 163, 184, 0.12);
  color: #94a3b8;
  cursor: not-allowed;
}

.spoke-calculator__result-action-button:focus-visible {
  outline: 2px solid var(--spoke-step-accent);
  outline-offset: 2px;
}

.spoke-calculator__result-action-button--support {
  border-color: rgba(5, 150, 105, 0.4);
  background: rgba(5, 150, 105, 0.08);
}

.spoke-calculator__results-shell {
  min-width: 0;
  padding: 12px 14px;
  border: 1px solid rgba(5, 150, 105, 0.32);
  border-left: 5px solid var(--spoke-step-accent);
  border-radius: 18px;
  background: linear-gradient(135deg, #ecfdf5 0%, #f0fdfa 54%, #ffffff 100%);
  box-shadow: 0 10px 24px rgba(5, 150, 105, 0.1);
}

.spoke-calculator__result-card {
  border: 1px solid var(--spoke-border);
  border-radius: 15px;
  background: var(--spoke-result-surface);
}

.spoke-calculator__tension-summary {
  border: 1px solid var(--spoke-border);
  border-radius: 15px;
  background: var(--spoke-result-surface);
  padding: 0.6rem 0.75rem;
}

.spoke-calculator__tension-summary-title {
  font-size: 12px;
  letter-spacing: 0.06em;
  line-height: 1.25;
}

.spoke-calculator__tension-summary-direction {
  margin-top: 0.2rem;
  line-height: 1.3;
}

.spoke-calculator__topology-lengths {
  display: grid;
  gap: 0.35rem;
  border: 1px solid var(--spoke-border);
  border-radius: 15px;
  background: var(--spoke-result-surface);
  padding: 0.5rem 0.6rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
}

.spoke-calculator__topology-lengths-title {
  color: var(--tz-text-muted);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.spoke-calculator__topology-length-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
}

.spoke-calculator__topology-length-row strong {
  flex: 0 0 auto;
  color: var(--tz-text-primary);
  font-weight: 800;
}

.spoke-calculator__source-badge {
  flex: 0 0 auto;
  border: 1px solid var(--spoke-border);
  border-radius: 999px;
  padding: 0.125rem 0.375rem;
  color: var(--tz-text-muted);
  font-size: 14px;
  font-weight: 700;
  line-height: 1;
}

.spoke-calculator__results-note {
  padding: 0.55rem 0.7rem;
  border: 1px solid var(--spoke-border);
  border-radius: 15px;
  background: var(--spoke-result-surface);
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.55;
}

@media (max-width: 767px) {
  .spoke-calculator__results-shell {
    padding: 12px;
    border-left-width: 4px;
    border-radius: 16px;
  }

  .spoke-calculator__tension-summary {
    padding: 0.4rem 0.6rem;
  }

  .spoke-calculator__results-description {
    display: none;
  }
}
</style>

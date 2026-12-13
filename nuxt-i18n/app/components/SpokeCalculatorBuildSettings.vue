<template>
  <div
    class="spoke-calculator__build-settings"
    :class="{ 'spoke-calculator__build-settings--inline': props.layout === 'inline' }"
  >
    <div v-if="props.layout === 'section'" class="spoke-calculator__build-settings-header">
      <p class="spoke-calculator__build-settings-title">
        {{ t('resourcesSpokeCalculator.calculator.buildSettings.title') }}
      </p>
    </div>

    <div
      class="spoke-calculator__build-settings-grid"
      :class="{ 'spoke-calculator__build-settings-grid--inline': props.layout === 'inline' }"
    >
      <div
        class="spoke-calculator__setting-field"
        :class="{ 'spoke-calculator__setting-field--inline': props.layout === 'inline' }"
      >
        <div class="spoke-calculator__topology-label-row">
          <label :for="fieldId('topology')" class="block text-[14px] font-medium tz-text-secondary">
            {{ t('resourcesSpokeCalculator.calculator.buildSettings.topology') }}
          </label>
          <button
            v-if="shouldShowMobileTopologyDiagramButton"
            ref="mobileTopologyDiagramButtonElement"
            type="button"
            class="spoke-calculator__topology-diagram-button"
            :aria-label="t('resourcesSpokeCalculator.calculator.buildSettings.viewTopologyDiagram')"
            :title="t('resourcesSpokeCalculator.calculator.buildSettings.viewTopologyDiagram')"
            aria-haspopup="dialog"
            :aria-expanded="isTopologyDiagramDialogOpen"
            @click="openSpokeCalculatorTopologyDiagramDialog"
          >
            <Icon name="lucide:eye" aria-hidden="true" />
          </button>
        </div>
        <SpokeCalculatorSelect
          :id="fieldId('topology')"
          :model-value="config.topologyId"
          :options="props.options.topologyOptions"
          :disabled="props.options.topologyOptions.length === 0"
          :aria-label="t('resourcesSpokeCalculator.calculator.buildSettings.topology')"
          @update:model-value="updateTopology"
        />
        <Suspense v-if="selectedTopologyDiagramSelection && props.layout !== 'inline'">
          <WheelsetLacingTopologySelectionAndPreview
            :key="config.topologyId"
            mode="diagram"
            :initial-topology-selection="selectedTopologyDiagramSelection"
          />
          <template #fallback>
            <div class="spoke-calculator__topology-diagram-placeholder" aria-hidden="true" />
          </template>
        </Suspense>

        <SpokeCalculatorTopologyDiagramDialog
          v-if="isTopologyDiagramDialogOpen && selectedTopologyDiagramSelection"
          :initial-topology-selection="selectedTopologyDiagramSelection"
          @close="closeSpokeCalculatorTopologyDiagramDialog"
        />
      </div>

      <div
        v-if="props.layout === 'inline' && selectedTopologyDiagramSelection && shouldRenderInlineTopologyDiagram"
        class="spoke-calculator__topology-diagram"
      >
        <Suspense>
          <WheelsetLacingTopologySelectionAndPreview
            :key="config.topologyId"
            mode="diagram"
            :initial-topology-selection="selectedTopologyDiagramSelection"
          />
          <template #fallback>
            <div class="spoke-calculator__topology-diagram-placeholder" aria-hidden="true" />
          </template>
        </Suspense>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from '#imports'
import SpokeCalculatorSelect from '~/components/SpokeCalculatorSelect.vue'
import SpokeCalculatorTopologyDiagramDialog from '~/components/SpokeCalculatorTopologyDiagramDialog.vue'
import type {
  SpokeCalculatorManualOptions,
  SpokeWheelBuildConfig,
  SpokeWheelSide,
} from '~/types/spokeCalculator'

const props = withDefaults(defineProps<{
  side: SpokeWheelSide
  config: SpokeWheelBuildConfig
  options: SpokeCalculatorManualOptions
  layout?: 'section' | 'inline'
}>(), {
  layout: 'section',
})

const { t } = useI18n()
const WheelsetLacingTopologySelectionAndPreview = defineAsyncComponent(
  () => import('~/components/WheelsetLacingTopologySelectionAndPreview.vue'),
)
const config = props.config
const fieldId = (name: string) => `${props.side}-${name}`
const isViewportReady = ref(false)
const isMobileViewport = ref(false)
const isTopologyDiagramDialogOpen = ref(false)
const mobileTopologyDiagramButtonElement = ref<HTMLButtonElement | null>(null)
let mobileViewportMediaQuery: MediaQueryList | null = null

const selectedTopology = computed(() => props.options.topologySummaries.find(
  topology => topology.topologyId === config.topologyId,
))

const selectedTopologyDiagramSelection = computed(() => {
  if (!selectedTopology.value) return null

  return {
    holeCount: selectedTopology.value.holeCount,
    distribution: selectedTopology.value.distribution,
    cross: selectedTopology.value.cross,
    spokeHeadStyle: selectedTopology.value.spokeHeadStyle,
  }
})

const shouldShowMobileTopologyDiagramButton = computed(() => (
  props.layout === 'inline'
  && isViewportReady.value
  && isMobileViewport.value
  && Boolean(selectedTopology.value)
))

const shouldRenderInlineTopologyDiagram = computed(() => (
  props.layout !== 'inline'
  || (isViewportReady.value && !isMobileViewport.value)
))

const updateMobileViewportState = (event: MediaQueryListEvent) => {
  isMobileViewport.value = event.matches
}

onMounted(() => {
  mobileViewportMediaQuery = window.matchMedia('(max-width: 767px)')
  isMobileViewport.value = mobileViewportMediaQuery.matches
  isViewportReady.value = true
  mobileViewportMediaQuery.addEventListener('change', updateMobileViewportState)
})

onBeforeUnmount(() => {
  mobileViewportMediaQuery?.removeEventListener('change', updateMobileViewportState)
})

const openSpokeCalculatorTopologyDiagramDialog = () => {
  isTopologyDiagramDialogOpen.value = true
}

const closeSpokeCalculatorTopologyDiagramDialog = async () => {
  isTopologyDiagramDialogOpen.value = false
  await nextTick()
  mobileTopologyDiagramButtonElement.value?.focus({ preventScroll: true })
}

const updateTopology = (value: string | number | null) => {
  if (typeof value !== 'string') return
  const topology = props.options.topologySummaries.find(item => item.topologyId === value)
  if (!topology) return
  config.topologyId = topology.topologyId
  config.spokeCount = topology.holeCount
  config.crossing = topology.cross
}
</script>

<style scoped>
.spoke-calculator__build-settings {
  display: grid;
  gap: 0.75rem;
  padding: 0.75rem 0 0;
  border-top: 1px solid var(--spoke-border, var(--tz-border-subtle));
}

.spoke-calculator__build-settings--inline {
  display: contents;
}

.spoke-calculator__build-settings-header {
  display: flex;
  min-width: 0;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
}

.spoke-calculator__build-settings-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.12em;
  text-transform: uppercase;
}

.spoke-calculator__build-settings-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
  min-width: 0;
}

.spoke-calculator__build-settings-grid--inline {
  display: contents;
}

.spoke-calculator__setting-field {
  display: grid;
  gap: 0.3rem;
  min-width: 0;
}

.spoke-calculator__setting-field--inline {
  grid-column: 1;
}

.spoke-calculator__topology-label-row {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.spoke-calculator__setting-field label {
  color: var(--tz-text-secondary);
}

.spoke-calculator__topology-diagram-placeholder {
  width: 100%;
  height: 164px;
}

.spoke-calculator__topology-diagram {
  grid-column: 2;
  grid-row: 1 / span 6;
  min-width: 0;
  align-self: stretch;
}

.spoke-calculator__topology-diagram-button {
  display: inline-flex;
  flex: 0 0 auto;
  width: auto;
  min-height: 1.8rem;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 999px;
  background: #000000;
  color: #ffffff;
  padding: 0.35rem 0.7rem;
  font-weight: 800;
  cursor: pointer;
}

.spoke-calculator__topology-diagram-button:focus-visible {
  outline: 2px solid var(--spoke-border-strong, #059669);
  outline-offset: 2px;
}

.spoke-calculator__topology-diagram-button :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.spoke-calculator__control {
  display: block;
  width: 100%;
  min-width: 0;
  border: 1px solid var(--spoke-border) !important;
  border-radius: 0.5rem;
  background-color: var(--spoke-control-surface) !important;
  background-image: none !important;
  color: var(--tz-text-primary) !important;
  padding: 0.75rem 0.875rem;
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease,
    background-color 0.18s ease;
}

.spoke-calculator__control:focus,
.spoke-calculator__control:focus-visible {
  outline: none;
  border-color: var(--spoke-border-strong) !important;
  box-shadow: 0 0 0 1px var(--spoke-focus-ring) !important;
}

.spoke-calculator__control--with-unit {
  flex: 1 1 auto;
  border: 0 !important;
  border-radius: 0;
  background: transparent !important;
  box-shadow: none !important;
  padding-right: 0.75rem;
}

.spoke-calculator__unit-field {
  display: flex;
  width: 100%;
  align-items: stretch;
  gap: 0;
  border: 1px solid var(--spoke-border);
  border-radius: 0.5rem;
  background-color: var(--spoke-control-surface);
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease,
    background-color 0.18s ease;
}

.spoke-calculator__unit-field:focus-within {
  border-color: var(--spoke-border-strong);
  box-shadow: 0 0 0 1px var(--spoke-focus-ring);
}

.spoke-calculator__unit-field .spoke-calculator__control:focus,
.spoke-calculator__unit-field .spoke-calculator__control:focus-visible {
  box-shadow: none !important;
}

.spoke-calculator__unit {
  display: inline-flex;
  flex: 0 0 auto;
  min-width: 2.75rem;
  align-items: center;
  justify-content: center;
  border-left: 1px solid var(--spoke-border);
  padding: 0 0.75rem;
  color: var(--tz-text-muted);
  font-size: var(--tz-type-caption);
  line-height: 1;
  white-space: nowrap;
}

@media (max-width: 767px) {
  .spoke-calculator__build-settings-grid {
    grid-template-columns: 1fr;
  }

  .spoke-calculator__setting-field--inline {
    grid-column: 1 / -1;
  }

  .spoke-calculator__build-settings-header {
    flex-direction: column;
  }
}
</style>

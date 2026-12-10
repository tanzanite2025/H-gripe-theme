<template>
  <Teleport to="body">
    <div
      :id="spokeCalculatorTopologyDiagramDialogId"
      ref="spokeCalculatorTopologyDiagramDialogElement"
      class="tz-standard-modal-mask fixed inset-0 z-[9999] flex items-center justify-center p-4 tz-mobile-safe-modal-mask"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="`${spokeCalculatorTopologyDiagramDialogId}-title`"
      tabindex="-1"
      @click.self="closeSpokeCalculatorTopologyDiagramDialog"
    >
      <section class="spoke-calculator-topology-diagram-dialog tz-standard-modal-surface">
        <header class="spoke-calculator-topology-diagram-dialog__header">
          <h2 :id="`${spokeCalculatorTopologyDiagramDialogId}-title`">
            {{ t('resourcesSpokeCalculator.calculator.buildSettings.topologyDiagramDialogTitle') }}
          </h2>
          <button
            ref="spokeCalculatorTopologyDiagramDialogCloseButtonElement"
            type="button"
            class="tz-global-close-btn"
            :aria-label="t('resourcesSpokeCalculator.calculator.buildSettings.closeTopologyDiagramDialog')"
            @click="closeSpokeCalculatorTopologyDiagramDialog"
          >
            <Icon name="lucide:x" aria-hidden="true" />
          </button>
        </header>

        <Suspense>
          <WheelsetLacingTopologySelectionAndPreview
            mode="diagram"
            :initial-topology-selection="props.initialTopologySelection"
          />
          <template #fallback>
            <p class="spoke-calculator-topology-diagram-dialog__loading" role="status" aria-live="polite">
              {{ t('resourcesSpokeCalculator.calculator.buildSettings.topologyDiagramLoading') }}
            </p>
          </template>
        </Suspense>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useI18n } from '#imports'
import { useScrollLock } from '@vueuse/core'
import { useFocusTrap } from '@vueuse/integrations/useFocusTrap'
import { createDialogStackId, useDialogStack } from '~/composables/useDialogStack'
import type { SpokeCalculatorTopologySummary } from '~/types/spokeCalculator'

const props = defineProps<{
  initialTopologySelection: Pick<
    SpokeCalculatorTopologySummary,
    'holeCount' | 'distribution' | 'cross' | 'spokeHeadStyle'
  >
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const spokeCalculatorTopologyDiagramDialogId = `spoke-calculator-topology-diagram-${useId()}`
const spokeCalculatorTopologyDiagramDialogStackId = createDialogStackId('spoke-calculator-topology-diagram')
const WheelsetLacingTopologySelectionAndPreview = defineAsyncComponent(
  () => import('~/components/WheelsetLacingTopologySelectionAndPreview.vue'),
)
const spokeCalculatorTopologyDiagramDialogElement = ref<HTMLElement | null>(null)
const spokeCalculatorTopologyDiagramDialogCloseButtonElement = ref<HTMLButtonElement | null>(null)
const spokeCalculatorTopologyDiagramDialogDocumentBodyElement = ref<HTMLElement | null>(null)
const isSpokeCalculatorTopologyDiagramDialogBodyScrollLocked = useScrollLock(
  spokeCalculatorTopologyDiagramDialogDocumentBodyElement,
)
const spokeCalculatorTopologyDiagramDialogStack = useDialogStack()
let unregisterSpokeCalculatorTopologyDiagramDialogFromStack: (() => void) | null = null

const {
  activate: activateSpokeCalculatorTopologyDiagramDialogFocusTrap,
  deactivate: deactivateSpokeCalculatorTopologyDiagramDialogFocusTrap,
} = useFocusTrap(spokeCalculatorTopologyDiagramDialogElement, {
  escapeDeactivates: false,
  allowOutsideClick: true,
  initialFocus: () => spokeCalculatorTopologyDiagramDialogCloseButtonElement.value!,
  fallbackFocus: () => spokeCalculatorTopologyDiagramDialogElement.value!,
})

function closeSpokeCalculatorTopologyDiagramDialog(): void {
  emit('close')
}

function releaseSpokeCalculatorTopologyDiagramDialogResources(): void {
  deactivateSpokeCalculatorTopologyDiagramDialogFocusTrap()
  unregisterSpokeCalculatorTopologyDiagramDialogFromStack?.()
  unregisterSpokeCalculatorTopologyDiagramDialogFromStack = null
  isSpokeCalculatorTopologyDiagramDialogBodyScrollLocked.value = false
}

onMounted(async () => {
  spokeCalculatorTopologyDiagramDialogDocumentBodyElement.value = document.body
  isSpokeCalculatorTopologyDiagramDialogBodyScrollLocked.value = true
  unregisterSpokeCalculatorTopologyDiagramDialogFromStack = spokeCalculatorTopologyDiagramDialogStack.register(
    spokeCalculatorTopologyDiagramDialogStackId,
    closeSpokeCalculatorTopologyDiagramDialog,
    { priority: 9999, closeOnBrowserBack: closeSpokeCalculatorTopologyDiagramDialog },
  )
  await nextTick()
  activateSpokeCalculatorTopologyDiagramDialogFocusTrap()
})

onBeforeUnmount(releaseSpokeCalculatorTopologyDiagramDialogResources)
</script>

<style scoped>
.spoke-calculator-topology-diagram-dialog {
  display: flex;
  width: min(100%, 34rem);
  max-height: calc(var(--tz-mobile-safe-viewport-height, 100vh) - 2rem);
  flex-direction: column;
  gap: 1rem;
  overflow: auto;
  padding: 1rem;
}

.spoke-calculator-topology-diagram-dialog__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.spoke-calculator-topology-diagram-dialog__header h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 1.125rem;
  line-height: 1.4;
}

.spoke-calculator-topology-diagram-dialog__loading {
  min-height: 12rem;
  margin: 0;
  display: grid;
  place-items: center;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
}

.spoke-calculator-topology-diagram-dialog :deep(.spoke-lacing-page--diagram .svg-viewport) {
  display: grid;
  height: min(56vh, 26rem);
  min-height: min(56vh, 26rem);
  place-items: center;
}

.spoke-calculator-topology-diagram-dialog :deep(.spoke-lacing-page--diagram .svg-viewport svg) {
  width: min(100%, 26rem);
  max-width: min(82vw, 26rem);
  max-height: min(56vh, 26rem);
}
</style>

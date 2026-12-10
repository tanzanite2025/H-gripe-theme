<template>
  <Teleport to="body">
    <div
      :id="holePatternLacingTopologyPreviewDialogId"
      ref="holePatternLacingTopologyPreviewDialogElement"
      class="tz-standard-modal-mask fixed inset-0 z-[9999] flex items-center justify-center p-4 tz-mobile-safe-modal-mask"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="`${holePatternLacingTopologyPreviewDialogId}-title`"
      :aria-describedby="`${holePatternLacingTopologyPreviewDialogId}-description`"
      tabindex="-1"
      @click.self="closeHolePatternLacingTopologyPreviewDialog"
    >
      <section class="hole-pattern-lacing-topology-preview-dialog tz-standard-modal-surface">
        <header class="hole-pattern-lacing-topology-preview-dialog__header">
          <div>
            <h2 :id="`${holePatternLacingTopologyPreviewDialogId}-title`">
              {{ t('companyAboutHolePatterns.staticDrillingIllustrations.previewDialogTitle') }}
            </h2>
            <p :id="`${holePatternLacingTopologyPreviewDialogId}-description`">
              {{ t('companyAboutHolePatterns.staticDrillingIllustrations.previewDialogDescription') }}
            </p>
          </div>
          <button
            ref="holePatternLacingTopologyPreviewDialogCloseButtonElement"
            type="button"
            class="tz-global-close-btn"
            :aria-label="t('companyAboutHolePatterns.staticDrillingIllustrations.closePreviewDialog')"
            @click="closeHolePatternLacingTopologyPreviewDialog"
          >
            <Icon name="lucide:x" aria-hidden="true" />
          </button>
        </header>

        <Suspense>
          <WheelsetLacingTopologySelectionAndPreview
            mode="preview"
            :initial-topology-selection="props.initialTopologySelection"
          />
          <template #fallback>
            <p class="hole-pattern-lacing-topology-preview-dialog__loading" role="status" aria-live="polite">
              {{ t('companyAboutHolePatterns.staticDrillingIllustrations.previewLoading') }}
            </p>
          </template>
        </Suspense>

        <p class="hole-pattern-lacing-topology-preview-dialog__limit">
          {{ t('companyAboutHolePatterns.staticDrillingIllustrations.previewDiagramLimit') }}
        </p>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, useId } from 'vue'
import { useI18n } from '#imports'
import { useScrollLock } from '@vueuse/core'
import { useFocusTrap } from '@vueuse/integrations/useFocusTrap'
import { useDialogStack } from '~/composables/useDialogStack'
import WheelsetLacingTopologySelectionAndPreview from '~/components/WheelsetLacingTopologySelectionAndPreview.vue'

interface InitialWheelsetLacingTopologySelection {
  holeCount: number
  distribution: 'symmetric_1to1' | 'uniform_2to1' | 'g3_2to1'
  cross: number
  spokeHeadStyle: 'j_bend' | 'straight_pull'
}

const props = defineProps<{
  initialTopologySelection: InitialWheelsetLacingTopologySelection
}>()
const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const holePatternLacingTopologyPreviewDialogId = `hole-pattern-lacing-topology-preview-${useId()}`
const holePatternLacingTopologyPreviewDialogElement = ref<HTMLElement | null>(null)
const holePatternLacingTopologyPreviewDialogCloseButtonElement = ref<HTMLButtonElement | null>(null)
const holePatternLacingTopologyPreviewDialogDocumentBodyElement = ref<HTMLElement | null>(null)
const isHolePatternLacingTopologyPreviewDialogBodyScrollLocked = useScrollLock(
  holePatternLacingTopologyPreviewDialogDocumentBodyElement,
)
const holePatternLacingTopologyPreviewDialogStack = useDialogStack()
let unregisterHolePatternLacingTopologyPreviewDialogFromStack: (() => void) | null = null

const {
  activate: activateHolePatternLacingTopologyPreviewDialogFocusTrap,
  deactivate: deactivateHolePatternLacingTopologyPreviewDialogFocusTrap,
} = useFocusTrap(holePatternLacingTopologyPreviewDialogElement, {
  escapeDeactivates: false,
  allowOutsideClick: true,
  initialFocus: () => holePatternLacingTopologyPreviewDialogCloseButtonElement.value!,
  fallbackFocus: () => holePatternLacingTopologyPreviewDialogElement.value!,
})

function closeHolePatternLacingTopologyPreviewDialog(): void {
  emit('close')
}

function releaseHolePatternLacingTopologyPreviewDialogResources(): void {
  deactivateHolePatternLacingTopologyPreviewDialogFocusTrap()
  unregisterHolePatternLacingTopologyPreviewDialogFromStack?.()
  unregisterHolePatternLacingTopologyPreviewDialogFromStack = null
  isHolePatternLacingTopologyPreviewDialogBodyScrollLocked.value = false
}

onMounted(async () => {
  holePatternLacingTopologyPreviewDialogDocumentBodyElement.value = document.body
  isHolePatternLacingTopologyPreviewDialogBodyScrollLocked.value = true
  unregisterHolePatternLacingTopologyPreviewDialogFromStack = holePatternLacingTopologyPreviewDialogStack.register(
    holePatternLacingTopologyPreviewDialogId,
    closeHolePatternLacingTopologyPreviewDialog,
    { priority: 9999, closeOnBrowserBack: closeHolePatternLacingTopologyPreviewDialog },
  )
  await nextTick()
  activateHolePatternLacingTopologyPreviewDialogFocusTrap()
})

onBeforeUnmount(releaseHolePatternLacingTopologyPreviewDialogResources)
</script>

<style scoped>
.hole-pattern-lacing-topology-preview-dialog {
  display: flex;
  flex-direction: column;
  width: min(100%, 76rem);
  max-height: calc(var(--tz-mobile-safe-viewport-height, 100vh) - 2rem);
  padding: clamp(1rem, 2.2vw, 1.5rem);
  overflow: auto;
}

.hole-pattern-lacing-topology-preview-dialog__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1rem;
}

.hole-pattern-lacing-topology-preview-dialog__header h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.25rem, 2vw, 1.6rem);
  line-height: 1.4;
}

.hole-pattern-lacing-topology-preview-dialog__header p {
  max-width: 54rem;
  margin: 0.4rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  line-height: 1.65;
}

.hole-pattern-lacing-topology-preview-dialog__limit {
  margin: 0.75rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.6;
}
</style>

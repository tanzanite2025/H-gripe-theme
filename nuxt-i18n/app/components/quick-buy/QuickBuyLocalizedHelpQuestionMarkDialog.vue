<template>
  <span
    v-if="hasLocalizedHelpContent"
    ref="quickBuyLocalizedHelpDialogRoot"
    class="quickbuy-localized-help-dialog-root"
  >
    <button
      class="quickbuy-localized-help-question-trigger"
      type="button"
      :aria-label="triggerAriaLabel || dialogTitle"
      :title="triggerAriaLabel || dialogTitle"
      aria-haspopup="dialog"
      :aria-expanded="isQuickBuyLocalizedHelpDialogOpen"
      :class="{ 'quickbuy-localized-help-question-trigger--with-label': hasLocalizedTriggerLabel }"
      @click.stop="toggleQuickBuyLocalizedHelpDialog"
    >
      <span v-if="hasLocalizedTriggerLabel" class="quickbuy-localized-help-question-trigger__label">
        {{ normalizedLocalizedTriggerLabel }}
      </span>
      <span class="quickbuy-localized-help-question-trigger__icon" aria-hidden="true">?</span>
    </button>

    <Teleport to="body">
      <Transition name="quickbuy-localized-help-dialog-fade">
        <div v-if="isQuickBuyLocalizedHelpDialogOpen">
          <button
            v-if="props.showMobileBackdrop"
            class="quickbuy-localized-help-dialog-backdrop"
            type="button"
            :aria-label="closeLabel"
            @click="closeQuickBuyLocalizedHelpDialog"
          />
          <section
            ref="quickBuyLocalizedHelpDialogRef"
            class="quickbuy-localized-help-dialog"
            :style="quickBuyLocalizedHelpDialogStyle"
            role="dialog"
            :aria-modal="props.showMobileBackdrop && isQuickBuyLocalizedHelpMobileViewport"
            :aria-label="dialogTitle"
            @click.stop
          >
            <header class="quickbuy-localized-help-dialog__header">
              <h3 class="quickbuy-localized-help-dialog__title">
                {{ dialogTitle }}
              </h3>
              <button
                class="quickbuy-localized-help-dialog__close tz-global-close-btn"
                type="button"
                :aria-label="closeLabel"
                :title="closeLabel"
                @click="closeQuickBuyLocalizedHelpDialog"
              >
                <Icon name="lucide:x" class="h-4 w-4" aria-hidden="true" />
              </button>
            </header>

            <div class="quickbuy-localized-help-dialog__content">
              {{ normalizedLocalizedHelpContent }}
            </div>
          </section>
        </div>
      </Transition>
    </Teleport>
  </span>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { createDialogStackId, useDialogStack } from '~/composables/useDialogStack'

const props = withDefaults(defineProps<{
  title: string
  content: string
  triggerAriaLabel?: string
  triggerLabel?: string
  closeLabel?: string
  showMobileBackdrop?: boolean
}>(), {
  triggerAriaLabel: '',
  triggerLabel: '',
  closeLabel: 'Close',
  showMobileBackdrop: false,
})

const isQuickBuyLocalizedHelpDialogOpen = ref(false)
const quickBuyLocalizedHelpDialogRoot = ref<HTMLElement | null>(null)
const quickBuyLocalizedHelpDialogRef = ref<HTMLElement | null>(null)
const quickBuyLocalizedHelpDialogStyle = ref<Record<string, string>>({})
const isQuickBuyLocalizedHelpMobileViewport = ref(false)
const dialogStack = useDialogStack()
const dialogStackId = createDialogStackId('quickbuy-localized-help-dialog')
let unregisterDialogStack: (() => void) | null = null

const normalizedLocalizedHelpContent = computed(() => String(props.content || '').trim())
const hasLocalizedHelpContent = computed(() => normalizedLocalizedHelpContent.value.length > 0)
const normalizedLocalizedTriggerLabel = computed(() => String(props.triggerLabel || '').trim())
const hasLocalizedTriggerLabel = computed(() => normalizedLocalizedTriggerLabel.value.length > 0)
const dialogTitle = computed(() => props.title || props.triggerAriaLabel || 'Help')

const toggleQuickBuyLocalizedHelpDialog = () => {
  if (!hasLocalizedHelpContent.value) return
  isQuickBuyLocalizedHelpDialogOpen.value = !isQuickBuyLocalizedHelpDialogOpen.value
}

const closeQuickBuyLocalizedHelpDialog = () => {
  isQuickBuyLocalizedHelpDialogOpen.value = false
}

const updateQuickBuyLocalizedHelpDialogPosition = async () => {
  await nextTick()
  if (typeof window === 'undefined') return

  const dialog = quickBuyLocalizedHelpDialogRef.value
  const root = quickBuyLocalizedHelpDialogRoot.value
  if (!dialog || !root) return

  const isMobile = window.matchMedia('(max-width: 767px)').matches
  isQuickBuyLocalizedHelpMobileViewport.value = isMobile

  const rootRect = root.getBoundingClientRect()
  const boundary = root.closest<HTMLElement>('[role="dialog"]')
  const boundaryRect = boundary?.getBoundingClientRect()
  const viewportInset = isMobile ? 8 : 2
  const boundaryInset = 8
  const gap = 8
  const dialogRect = dialog.getBoundingClientRect()
  const preferredTop = rootRect.bottom + gap
  const boundaryTop = Math.max(viewportInset, boundaryRect?.top ?? viewportInset)
  const boundaryRight = Math.min(window.innerWidth - viewportInset, boundaryRect?.right ?? window.innerWidth - viewportInset)
  const boundaryBottom = Math.min(window.innerHeight - viewportInset, boundaryRect?.bottom ?? window.innerHeight - viewportInset)
  const boundaryLeft = Math.max(viewportInset, boundaryRect?.left ?? viewportInset)
  const availableWidth = Math.max(0, boundaryRight - boundaryLeft)
  const width = Math.min(dialogRect.width, availableWidth - boundaryInset * 2)
  const leftBoundary = boundaryLeft + boundaryInset
  const rightBoundary = boundaryRight - boundaryInset
  const maxTop = boundaryBottom - dialogRect.height - boundaryInset
  const top = Math.max(
    boundaryTop + boundaryInset,
    Math.min(preferredTop, maxTop),
  )

  if (isMobile) {
    quickBuyLocalizedHelpDialogStyle.value = {
      top: `${top}px`,
    }
    return
  }

  const preferredLeft = rootRect.left
  const maxLeft = rightBoundary - width
  const left = Math.max(
    leftBoundary,
    Math.min(preferredLeft, maxLeft),
  )

  quickBuyLocalizedHelpDialogStyle.value = {
    top: `${top}px`,
    right: 'auto',
    left: `${left}px`,
    width: `${width}px`,
  }
}

const closeQuickBuyLocalizedHelpDialogWhenClickingOutside = (event: PointerEvent) => {
  const target = event.target
  if (
    target instanceof Node
    && !quickBuyLocalizedHelpDialogRoot.value?.contains(target)
    && !quickBuyLocalizedHelpDialogRef.value?.contains(target)
  ) {
    closeQuickBuyLocalizedHelpDialog()
  }
}

const syncDialogStack = (isOpen: boolean) => {
  if (isOpen && !unregisterDialogStack) {
    unregisterDialogStack = dialogStack.register(dialogStackId, closeQuickBuyLocalizedHelpDialog, {
      priority: 10045,
      closeOnBrowserBack: closeQuickBuyLocalizedHelpDialog,
    })
    return
  }

  if (!isOpen && unregisterDialogStack) {
    unregisterDialogStack()
    unregisterDialogStack = null
  }
}

watch(isQuickBuyLocalizedHelpDialogOpen, (isOpen) => {
  if (typeof window === 'undefined') return
  syncDialogStack(isOpen)
  if (isOpen) {
    document.addEventListener('pointerdown', closeQuickBuyLocalizedHelpDialogWhenClickingOutside, true)
    window.addEventListener('resize', updateQuickBuyLocalizedHelpDialogPosition)
    window.addEventListener('scroll', updateQuickBuyLocalizedHelpDialogPosition, true)
    void updateQuickBuyLocalizedHelpDialogPosition()
  } else {
    document.removeEventListener('pointerdown', closeQuickBuyLocalizedHelpDialogWhenClickingOutside, true)
    window.removeEventListener('resize', updateQuickBuyLocalizedHelpDialogPosition)
    window.removeEventListener('scroll', updateQuickBuyLocalizedHelpDialogPosition, true)
    quickBuyLocalizedHelpDialogStyle.value = {}
  }
})

onBeforeUnmount(() => {
  syncDialogStack(false)
  if (typeof window !== 'undefined') {
    document.removeEventListener('pointerdown', closeQuickBuyLocalizedHelpDialogWhenClickingOutside, true)
    window.removeEventListener('resize', updateQuickBuyLocalizedHelpDialogPosition)
    window.removeEventListener('scroll', updateQuickBuyLocalizedHelpDialogPosition, true)
  }
})
</script>

<style scoped>
.quickbuy-localized-help-dialog-root {
  position: relative;
  display: inline-flex;
  flex: 0 0 auto;
}

.quickbuy-localized-help-question-trigger {
  display: inline-grid;
  width: 2rem;
  height: 2rem;
  flex: 0 0 auto;
  place-items: center;
  border: 0;
  border-radius: 999px;
  color: rgba(5, 150, 105, 0.96);
  background:
    linear-gradient(180deg, rgba(5, 150, 105, 0.13), rgba(5, 150, 105, 0.06)),
    var(--quickbuy-control-surface-raised, var(--tz-surface-subtle));
  box-shadow:
    0 0 0 0 rgba(5, 150, 105, 0.18),
    inset 0 0 0 1px var(--tz-border-subtle);
  font-size: 0.9375rem;
  font-weight: 800;
  line-height: 1;
  animation: quickbuy-localized-help-question-nudge 4.8s ease-in-out infinite;
  transition: background-color 160ms ease, color 160ms ease;
}

.quickbuy-localized-help-question-trigger:hover {
  color: white;
  background:
    linear-gradient(180deg, rgba(5, 150, 105, 0.2), rgba(5, 150, 105, 0.09)),
    var(--quickbuy-control-surface-raised, var(--tz-surface-subtle));
}

.quickbuy-localized-help-question-trigger--with-label {
  display: inline-flex;
  width: auto;
  height: auto;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
  padding: 0.25rem 0.5rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 999px;
  animation: none;
}

.quickbuy-localized-help-question-trigger__label {
  font-size: 0.75rem;
  font-weight: 800;
  line-height: 1;
}

.quickbuy-localized-help-question-trigger__icon {
  display: inline-grid;
  width: 1.2rem;
  height: 1.2rem;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.08);
  font-size: 0.8125rem;
  line-height: 1;
}

.quickbuy-localized-help-dialog {
  position: fixed;
  top: calc(100% + 0.5rem);
  right: 0;
  z-index: 10060;
  display: flex;
  width: min(28rem, calc(100vw - 2rem));
  max-height: min(72vh, 34rem);
  flex-direction: column;
  overflow: hidden;
  box-sizing: border-box;
  min-width: 0;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.875rem;
  color: var(--tz-text-primary);
  background: var(--tz-card-surface);
  box-shadow:
    0 22px 60px rgba(20, 32, 43, 0.16),
    inset 0 1px 0 rgba(255, 255, 255, 0.8);
}

.quickbuy-localized-help-dialog-backdrop {
  display: none;
}

.quickbuy-localized-help-dialog__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.875rem 1rem;
  box-shadow: inset 0 -1px 0 var(--quickbuy-divider, rgba(255, 255, 255, 0.045));
}

.quickbuy-localized-help-dialog__title {
  min-width: 0;
  margin: 0;
  overflow: hidden;
  font-size: 0.9375rem;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.quickbuy-localized-help-dialog__content {
  overflow-y: auto;
  padding: 1rem;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  line-height: 1.65;
  white-space: pre-line;
}

.quickbuy-localized-help-dialog-fade-enter-active,
.quickbuy-localized-help-dialog-fade-leave-active {
  transition: opacity 180ms ease;
}

.quickbuy-localized-help-dialog-fade-enter-from,
.quickbuy-localized-help-dialog-fade-leave-to {
  opacity: 0;
}

@keyframes quickbuy-localized-help-question-nudge {
  0%,
  70%,
  100% {
    box-shadow: 0 0 0 0 rgba(5, 150, 105, 0);
    transform: translateY(0) scale(1);
  }

  76% {
    box-shadow: 0 0 0 0.35rem rgba(5, 150, 105, 0.08);
    transform: translateY(-0.125rem) scale(1.06);
  }

  82% {
    box-shadow: 0 0 0 0 rgba(5, 150, 105, 0);
    transform: translateY(0) scale(1);
  }
}

@media (prefers-reduced-motion: reduce) {
  .quickbuy-localized-help-question-trigger {
    animation: none;
  }
}

@media (max-width: 767px) {
  .quickbuy-localized-help-question-trigger {
    width: 1.875rem;
    height: 1.875rem;
  }

  .quickbuy-localized-help-question-trigger--with-label {
    width: auto;
    height: auto;
  }

  .quickbuy-localized-help-dialog {
    position: fixed;
    top: 0;
    right: var(--tz-mobile-dialog-inset, 2px);
    left: var(--tz-mobile-dialog-inset, 2px);
    width: auto;
    max-width: none;
    max-height: min(60vh, 30rem);
    border-radius: 0.75rem;
  }

  .quickbuy-localized-help-dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 10059;
    display: block;
    border: 0;
    background: rgba(15, 23, 42, 0.48);
    backdrop-filter: blur(2px);
    touch-action: none;
    overscroll-behavior: contain;
  }
}
</style>

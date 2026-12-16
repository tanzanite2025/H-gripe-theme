<template>
  <BicycleModelWheelsetFitmentSelector
    :source="props.source"
    @contact-support="handleContactSupport"
  />
</template>

<script setup lang="ts">
import BicycleModelWheelsetFitmentSelector from '~/components/wheelset-selection/BicycleModelWheelsetFitmentSelector.vue'
import type {
  WheelsetSelectionAssistantSource,
  WheelsetSelectionRequestDraft,
} from '~/types/wheelsetSelectionAssistant'

const props = withDefaults(defineProps<{
  source?: WheelsetSelectionAssistantSource
}>(), {
  source: 'quick-buy/wheelset-selection-assistant',
})

const emit = defineEmits<{
  contactSupport: [draft: WheelsetSelectionRequestDraft]
}>()

const copyMessageToClipboard = async (message: string) => {
  if (!import.meta.client) return

  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(message)
      return
    }
  } catch {
    // Continue with the selection-based clipboard fallback.
  }

  const previouslyFocusedElement = document.activeElement
  const copyTextArea = document.createElement('textarea')
  copyTextArea.value = message
  copyTextArea.readOnly = true
  copyTextArea.style.position = 'fixed'
  copyTextArea.style.opacity = '0'

  try {
    document.body.appendChild(copyTextArea)
    copyTextArea.select()
    document.execCommand('copy')
  } catch {
    // The customer support request still proceeds if clipboard access fails.
  } finally {
    copyTextArea.remove()
    if (previouslyFocusedElement instanceof HTMLElement) {
      previouslyFocusedElement.focus({ preventScroll: true })
    }
  }
}

const handleContactSupport = async (draft: WheelsetSelectionRequestDraft) => {
  await copyMessageToClipboard(draft.message)
  emit('contactSupport', draft)
}
</script>

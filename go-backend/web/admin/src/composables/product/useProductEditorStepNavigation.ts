import { computed, nextTick, ref, watch } from 'vue'
import type { Ref } from 'vue'

export interface ProductEditorWizardStep {
  id: string
  label: string
  errorKeys?: readonly string[]
  matchesError?: (errors: Readonly<Record<string, string>>) => boolean
}

export interface ProductEditorStepNavigationOptions {
  steps: readonly ProductEditorWizardStep[]
  open: Readonly<Ref<boolean>>
  errors: Readonly<Ref<Record<string, string>>>
  scrollContainer: Readonly<Ref<HTMLElement | null>>
}

export function useProductEditorStepNavigation(options: ProductEditorStepNavigationOptions) {
  const activeStepId = ref(options.steps[0]?.id || '')
  const activeStepIndex = computed(() => options.steps.findIndex((step) => step.id === activeStepId.value))

  const selectProductEditorStep = async (stepId: string): Promise<void> => {
    if (!options.steps.some((step) => step.id === stepId)) return
    activeStepId.value = stepId
    await nextTick()
    options.scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
  }

  const moveToPreviousProductEditorStep = (): void => {
    const previousStep = options.steps[activeStepIndex.value - 1]
    if (previousStep) void selectProductEditorStep(previousStep.id)
  }

  const moveToNextProductEditorStep = (): void => {
    const nextStep = options.steps[activeStepIndex.value + 1]
    if (nextStep) void selectProductEditorStep(nextStep.id)
  }

  watch(options.open, async (isOpen) => {
    if (!isOpen) return
    activeStepId.value = options.steps[0]?.id || ''
    await nextTick()
    options.scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
  })

  watch(options.errors, async (errors) => {
    if (!options.open.value || !Object.keys(errors).length) return
    const errorKeys = Object.keys(errors)
    const firstInvalidStep = options.steps.find((step) => (
      step.errorKeys?.some((errorKey) => errorKeys.includes(errorKey))
      || step.matchesError?.(errors)
    ))
    if (firstInvalidStep) await selectProductEditorStep(firstInvalidStep.id)
  }, { deep: true, flush: 'post' })

  return {
    activeStepId,
    activeStepIndex,
    selectProductEditorStep,
    moveToPreviousProductEditorStep,
    moveToNextProductEditorStep,
  }
}

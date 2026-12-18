import { computed, nextTick, ref, unref, watch } from 'vue'
import type { MaybeRef, Ref } from 'vue'

export interface ProductEditorWizardStep {
  id: string
  label: string
  errorKeys?: readonly string[]
  matchesError?: (errors: Readonly<Record<string, string>>) => boolean
}

export interface ProductEditorStepNavigationOptions {
  steps: MaybeRef<readonly ProductEditorWizardStep[]>
  open: Readonly<Ref<boolean>>
  errors: Readonly<Ref<Record<string, string>>>
  scrollContainer: Readonly<Ref<HTMLElement | null>>
}

export function useProductEditorStepNavigation(options: ProductEditorStepNavigationOptions) {
  const steps = computed(() => unref(options.steps))
  const activeStepId = ref(steps.value[0]?.id || '')
  const activeStepIndex = computed(() => steps.value.findIndex((step) => step.id === activeStepId.value))

  const selectProductEditorStep = async (stepId: string): Promise<void> => {
    if (!steps.value.some((step) => step.id === stepId)) return
    activeStepId.value = stepId
    await nextTick()
    options.scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
  }

  const moveToPreviousProductEditorStep = (): void => {
    const previousStep = steps.value[activeStepIndex.value - 1]
    if (previousStep) void selectProductEditorStep(previousStep.id)
  }

  const moveToNextProductEditorStep = (): void => {
    const nextStep = steps.value[activeStepIndex.value + 1]
    if (nextStep) void selectProductEditorStep(nextStep.id)
  }

  watch(options.open, async (isOpen) => {
    if (!isOpen) return
    activeStepId.value = steps.value[0]?.id || ''
    await nextTick()
    options.scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
  })

  watch(options.errors, async (errors) => {
    if (!options.open.value || !Object.keys(errors).length) return
    const errorKeys = Object.keys(errors)
    const firstInvalidStep = steps.value.find((step) => (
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

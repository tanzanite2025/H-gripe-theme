<script setup lang="ts">
interface ProductEditorStepNavigationItem {
  id: string
  label: string
}

defineProps<{
  steps: readonly ProductEditorStepNavigationItem[]
  activeStepId: string
  disabled?: boolean
}>()

const emit = defineEmits<{
  (event: 'select-step', stepId: string): void
}>()
</script>

<template>
  <nav aria-label="商品录入步骤" class="min-w-0 shrink-0 overflow-x-auto border-b px-5 py-3 [scrollbar-width:thin]">
    <ol class="mx-auto flex w-max min-w-full items-center justify-center gap-2">
      <li v-for="(step, index) in steps" :key="step.id" class="flex shrink-0 items-center gap-2">
        <button
          type="button"
          :aria-current="step.id === activeStepId ? 'step' : undefined"
          :disabled="disabled"
          class="flex items-center gap-2 whitespace-nowrap rounded-md px-2 py-1 text-left transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-wait disabled:opacity-60"
          @click="emit('select-step', step.id)"
        >
          <span
            :class="step.id === activeStepId
              ? 'border-primary bg-primary text-primary-foreground'
              : index < steps.findIndex((item) => item.id === activeStepId)
                ? 'border-primary/40 bg-primary/10 text-primary'
                : 'border-border bg-muted/40 text-muted-foreground'"
            class="flex size-7 shrink-0 items-center justify-center rounded-full border text-xs font-bold tabular-nums"
          >{{ index + 1 }}</span>
          <span :class="step.id === activeStepId ? 'font-semibold text-foreground' : 'text-muted-foreground'" class="text-sm">{{ step.label }}</span>
        </button>
        <span v-if="index < steps.length - 1" aria-hidden="true" class="h-px w-5 bg-border sm:w-10" />
      </li>
    </ol>
  </nav>
</template>

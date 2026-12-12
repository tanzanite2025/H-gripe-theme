<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { useAttrs } from 'vue'
import { cn } from '@/lib/utils'

defineOptions({
  inheritAttrs: false,
})

const props = defineProps<{
  defaultValue?: string | number
  modelValue?: string | number
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const attrs = useAttrs()
const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <input
    v-bind="attrs"
    v-model="modelValue"
    data-slot="input"
    :class="cn(
      'bg-background border border-input text-foreground focus-visible:border-ring focus-visible:ring-ring/50 h-10 rounded-lg px-3 py-2 text-sm font-semibold transition-colors focus-visible:ring-2 w-full min-w-0 outline-none placeholder:text-sm placeholder:font-normal placeholder:text-muted-foreground disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground disabled:opacity-100',
      props.class,
    )"
  >
</template>

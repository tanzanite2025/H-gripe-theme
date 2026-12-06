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
      'bg-muted/50 border-none focus-visible:ring-ring/50 h-9 rounded-xl px-3 py-1.5 text-[14px] font-bold transition-all focus-visible:ring-2 w-full min-w-0 outline-none placeholder:text-[14px] placeholder:font-normal placeholder:text-muted-foreground/50 disabled:opacity-50',
      props.class,
    )"
  >
</template>

<template>
  <PopoverRoot>
    <PopoverTrigger
      type="button"
      class="flex size-5 shrink-0 items-center justify-center rounded-full border-2 border-white bg-emerald-600 text-xs font-bold leading-none text-white transition-colors hover:bg-emerald-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-emerald-500 focus-visible:ring-offset-2 dark:border-white dark:bg-emerald-500 dark:hover:bg-emerald-400"
      :aria-label="`${label}说明`"
    >
      ?
    </PopoverTrigger>
    <PopoverPortal>
      <PopoverContent
        :align="align"
        :side-offset="4"
        :collision-padding="8"
        class="z-[100] w-64 max-w-[calc(100vw-1rem)] whitespace-normal rounded-md border bg-popover p-2.5 text-[14px] font-normal leading-5 text-popover-foreground shadow-lg"
      >
        {{ description }}
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>

<script setup lang="ts">
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'

withDefaults(defineProps<{
  label: string
  description: string
  align?: 'start' | 'center' | 'end'
}>(), {
  align: 'start',
})
</script>

<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <div
    data-slot="card-title"
    :class="cn('text-sm font-black tracking-tighter uppercase group-data-[size=sm]/card:text-[14px]', props.class)"
  >
    <slot />
  </div>
</template>

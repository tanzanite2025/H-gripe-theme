<template>
  <div :class="inline ? 'grid min-w-0 grid-cols-[auto_minmax(0,1fr)] items-center gap-x-2 gap-y-1' : 'block space-y-1'">
    <div v-if="descriptionOnDemand && description" class="relative flex min-w-0 items-center gap-1">
      <label v-if="forId" :for="forId" :class="inline ? 'min-w-0 whitespace-nowrap text-sm font-semibold leading-5 text-foreground' : 'text-sm font-semibold leading-5 text-foreground'">
        {{ label }}<span v-if="required" class="ml-0.5 text-destructive" aria-hidden="true">*</span>
      </label>
      <span v-else :class="inline ? 'min-w-0 whitespace-nowrap text-sm font-semibold leading-5 text-foreground' : 'text-sm font-semibold leading-5 text-foreground'">
        {{ label }}<span v-if="required" class="ml-0.5 text-destructive" aria-hidden="true">*</span>
      </span>
      <AdminHelpPopover :label="label" :description="description" align="end" />
    </div>
    <template v-else>
      <label v-if="forId" :for="forId" :class="inline ? 'min-w-0 whitespace-nowrap text-sm font-semibold leading-5 text-foreground' : 'block text-sm font-semibold leading-5 text-foreground'">
        {{ label }}<span v-if="required" class="ml-0.5 text-destructive" aria-hidden="true">*</span>
      </label>
      <span v-else :class="inline ? 'min-w-0 whitespace-nowrap text-sm font-semibold leading-5 text-foreground' : 'block text-sm font-semibold leading-5 text-foreground'">
        {{ label }}<span v-if="required" class="ml-0.5 text-destructive" aria-hidden="true">*</span>
      </span>
    </template>
    <slot />
    <span v-if="error" :class="inline ? 'col-span-2 block text-[14px] font-bold text-destructive' : 'block text-[14px] font-bold text-destructive'">{{ error }}</span>
    <span v-else-if="description && !descriptionOnDemand" :class="inline ? 'col-span-2 block text-sm font-normal leading-5 text-muted-foreground' : 'mt-1 block text-sm font-normal leading-5 text-muted-foreground'">{{ description }}</span>
  </div>
</template>

<script setup lang="ts">
import AdminHelpPopover from '@/components/admin/AdminHelpPopover.vue'

withDefaults(defineProps<{
  label: string
  forId?: string
  inline?: boolean
  required?: boolean
  error?: string
  description?: string
  descriptionOnDemand?: boolean
}>(), {
  forId: '',
  inline: false,
  required: false,
  error: '',
  description: '',
  descriptionOnDemand: false,
})
</script>

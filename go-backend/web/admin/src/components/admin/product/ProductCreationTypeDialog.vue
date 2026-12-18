<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="xl" class="grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden">
      <DialogHeader>
        <DialogTitle>{{ t('productManagement.creationType.title') }}</DialogTitle>
        <DialogDescription>{{ t('productManagement.creationType.description') }}</DialogDescription>
      </DialogHeader>

      <RadioGroup v-model="selectedType" class="grid min-h-0 grid-cols-1 gap-3 overflow-y-auto py-2 sm:grid-cols-2 lg:grid-cols-3">
        <label
          v-for="option in options"
          :key="option.value"
          class="flex cursor-pointer items-start gap-3 rounded-lg border p-4 transition-colors hover:border-primary/60"
          :class="selectedType === option.value ? 'border-primary bg-primary/5' : 'border-border'"
        >
          <RadioGroupItem class="mt-0.5" :value="option.value" />
          <span class="min-w-0">
            <span class="block text-sm font-semibold text-foreground">{{ option.title }}</span>
            <span class="mt-1 block text-[14px] leading-5 text-muted-foreground">{{ option.description }}</span>
          </span>
        </label>
      </RadioGroup>

      <DialogFooter>
        <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('productManagement.creationType.cancel') }}</Button>
        <Button type="button" :disabled="!selectedType" @click="handleContinueProductCreation">{{ t('productManagement.creationType.continue') }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { useAdminI18n } from '@/i18n'

export type ProductCreationType = 'standard' | 'spoke' | 'spoke-nipple' | 'spoke-repair-kit' | 'carbon-rim' | 'carbon-spoke' | 'bicycle-tire' | 'wheelset' | 'hub'

const props = withDefaults(defineProps<{
  open?: boolean
  defaultType?: ProductCreationType
}>(), {
  open: false,
  defaultType: 'standard'
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'continue', value: ProductCreationType): void
}>()

const { t } = useAdminI18n()
const options = computed<Array<{ value: ProductCreationType; title: string; description: string }>>(() => [
  { value: 'bicycle-tire', title: t('productManagement.creationType.bicycleTire'), description: t('productManagement.creationType.bicycleTireDescription') },
  { value: 'spoke', title: t('productManagement.creationType.spoke'), description: t('productManagement.creationType.spokeDescription') },
  { value: 'spoke-nipple', title: t('productManagement.creationType.spokeNipple'), description: t('productManagement.creationType.spokeNippleDescription') },
  { value: 'wheelset', title: t('productManagement.creationType.wheelset'), description: t('productManagement.creationType.wheelsetDescription') },
  { value: 'hub', title: t('productManagement.creationType.hub'), description: t('productManagement.creationType.hubDescription') },
  { value: 'carbon-spoke', title: t('productManagement.creationType.carbonSpoke'), description: t('productManagement.creationType.carbonSpokeDescription') },
  { value: 'carbon-rim', title: t('productManagement.creationType.carbonRim'), description: t('productManagement.creationType.carbonRimDescription') },
  { value: 'standard', title: t('productManagement.creationType.standard'), description: t('productManagement.creationType.standardDescription') },
  { value: 'spoke-repair-kit', title: t('productManagement.creationType.spokeRepairKit'), description: t('productManagement.creationType.spokeRepairKitDescription') },
])

const selectedType = ref<ProductCreationType>(props.defaultType)

watch(() => props.open, (open) => {
  if (open) selectedType.value = props.defaultType
})

const handleContinueProductCreation = (): void => {
  if (!selectedType.value) return
  emit('continue', selectedType.value)
  emit('update:open', false)
}
</script>

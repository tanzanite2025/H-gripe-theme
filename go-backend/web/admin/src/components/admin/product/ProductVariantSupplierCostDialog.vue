<template>
  <div>
    <Button
      type="button"
      variant="outline"
      class="h-9 min-h-9 w-full min-w-0 justify-center px-2 text-sm"
      :disabled="loading"
      :aria-label="t('productManagement.editor.variantTable.costDialog.editAriaLabel', { sku: variant.sku || t('productManagement.editor.variantTable.costDialog.skuNotEntered') })"
      @click="openSupplierCostDialog"
    >
      <span class="block max-w-full truncate">{{ supplierCostSummary }}</span>
    </Button>

    <Dialog :open="dialogOpen" @update:open="updateSupplierCostDialogOpenState">
      <DialogContent size="xl" mobile-height="available" class="max-h-[92dvh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{{ variant.sku ? t('productManagement.editor.variantTable.costDialog.skuTitle', { sku: variant.sku }) : t('productManagement.editor.variantTable.costDialog.skuTitleMissing') }}</DialogTitle>
          <DialogDescription>{{ t('productManagement.editor.variantTable.costDialog.description') }}</DialogDescription>
        </DialogHeader>
        <ProductProfitabilitySection
          v-if="dialogDraft"
          :variants="[variant]"
          :drafts="[dialogDraft]"
          :currency="currency"
          :can-edit="canEdit"
          :loading="loading"
          :saving="saving"
          :pending="pending"
          :error="error"
          :last-saved-at="lastSavedAt"
          :hide-variant-tabs="true"
          @retry="emit('retry')"
        />
        <DialogFooter>
          <Button type="button" variant="outline" @click="updateSupplierCostDialogOpenState(false)">{{ t('productManagement.editor.variantTable.costDialog.cancel') }}</Button>
          <Button type="button" :disabled="!canEdit || !dialogDraft" @click="applySupplierCostDialogDraft">{{ t('productManagement.editor.variantTable.costDialog.done') }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import ProductProfitabilitySection from '@/components/admin/product/ProductProfitabilitySection.vue'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { formatMinorMoney } from '@/lib/dashboardPresentation'
import type { ProductVariantForm } from '@/modules/product/productEditorTypes'
import { useAdminI18n } from '@/i18n'

const props = withDefaults(defineProps<{
  variant: ProductVariantForm
  draft: ProductSupplierCostProfitDraft
  currency?: string
  canEdit?: boolean
  loading?: boolean
  saving?: boolean
  pending?: boolean
  error?: string
  lastSavedAt?: string
}>(), {
  currency: 'USD',
  canEdit: false,
  loading: false,
  saving: false,
  pending: false,
  error: '',
  lastSavedAt: '',
})

const emit = defineEmits<{
  (event: 'retry'): void
}>()

const dialogOpen = ref(false)
const dialogDraft = ref<ProductSupplierCostProfitDraft | null>(null)
const { locale, t } = useAdminI18n()
const supplierCostSummary = computed(() => {
  if (!props.draft.unitCostKnown || props.draft.unitCostMinor == null) return t('productManagement.editor.variantTable.costDialog.notEntered')
  return formatMinorMoney(props.draft.unitCostMinor, props.draft.currency || props.currency, locale.value)
})

const openSupplierCostDialog = (): void => {
  dialogDraft.value = { ...props.draft }
  dialogOpen.value = true
}

const updateSupplierCostDialogOpenState = (open: boolean): void => {
  dialogOpen.value = open
  if (open) return
  dialogDraft.value = null
}

const applySupplierCostDialogDraft = (): void => {
  if (!dialogDraft.value) return
  Object.assign(props.draft, dialogDraft.value)
  updateSupplierCostDialogOpenState(false)
}
</script>

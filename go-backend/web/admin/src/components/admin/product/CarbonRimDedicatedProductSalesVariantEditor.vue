<template>
  <div class="carbon-rim-dedicated-product-sales-variant-editor space-y-3">
    <Alert>
      <Info class="size-4" />
      <AlertTitle>{{ supplierCostVisible ? t('productManagement.editor.variantTable.withCostTitle') : t('productManagement.editor.variantTable.withoutCostTitle') }}</AlertTitle>
      <AlertDescription>{{ t('productManagement.editor.carbonRimVariants.description') }}</AlertDescription>
    </Alert>

    <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2">
      <div class="text-[14px] leading-5 text-muted-foreground">
        {{ t('productManagement.editor.variantTable.basePriceNote') }}
      </div>
      <CarbonRimSalesVariantExcelImportDialog
        :product-currency="currency"
        :product-status="productStatus"
        :can-add-variants="canAddVariants"
        :variants="variants"
        :finish-options="finishOptions"
        :decal-options="decalOptions"
        :engineering-facts-locked="engineeringFactsLocked"
        @apply="emit('apply-excel-import', $event)"
      />
    </div>

    <Table class="mx-auto max-w-[1900px] min-w-[1296px] table-fixed carbon-rim-sales-variants-table">
      <colgroup>
        <col class="w-16">
        <col>
        <col class="w-64">
        <col class="w-24">
        <col class="w-20">
        <col class="w-16">
      </colgroup>
      <TableHeader>
        <TableRow>
          <TableHead rowspan="2" class="w-16 text-center align-middle">{{ t('productManagement.editor.variantTable.default') }}</TableHead>
          <TableHead rowspan="2" class="bg-muted/30 text-center align-middle">{{ t('productManagement.editor.carbonRimVariants.skuAndSpecifications') }}</TableHead>
          <TableHead colspan="4" class="border-l border-border/70 bg-muted/30 text-center">{{ t('productManagement.editor.carbonRimVariants.shippingAndInventory') }}</TableHead>
        </TableRow>
        <TableRow>
          <TableHead class="w-64 border-l border-border/70">{{ t('productManagement.editor.variantTable.shippingTemplate') }}</TableHead>
          <TableHead class="w-24">{{ t('productManagement.editor.variantTable.stock') }}</TableHead>
          <TableHead class="w-20 text-center">{{ t('productManagement.editor.variantTable.enabled') }}</TableHead>
          <TableHead class="w-16 text-right">{{ t('productManagement.editor.variantTable.actions') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="(variant, index) in variants" :key="variant.id || `carbon-rim-variant-${index}`" class="carbon-rim-sales-fields-row">
          <TableCell class="align-top pt-5 text-center" :data-label="t('productManagement.editor.variantTable.default')">
            <input
              type="radio"
              :name="defaultRadioName"
              :checked="index === defaultIndex"
              class="size-4 accent-primary"
              :aria-label="t('productManagement.editor.carbonRimVariants.setDefaultSku', { number: index + 1 })"
              @change="emit('set-default', index)"
            >
          </TableCell>
          <TableCell :data-label="t('productManagement.editor.carbonRimVariants.skuAndSpecifications')">
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-6">
              <AdminFormField :label="t('productManagement.editor.variantTable.sku')"><Input v-model="variant.sku" :placeholder="t('productManagement.editor.variantTable.skuPlaceholder')" /></AdminFormField>
              <AdminFormField :label="t('productManagement.editor.variantTable.skuName')"><Input v-model="variant.title" :placeholder="t('productManagement.editor.variantTable.skuNamePlaceholder')" /></AdminFormField>
              <AdminFormField :label="t('productManagement.editor.variantTable.price')"><Input v-model="variant.price" inputmode="decimal" type="text" min="0" step="0.01" /></AdminFormField>
              <AdminFormField v-if="supplierCostVisible" :label="t('productManagement.editor.variantTable.costEdit')">
                <ProductVariantSupplierCostDialog
                  v-if="supplierCostDrafts[index]"
                  :variant="variant"
                  :draft="supplierCostDrafts[index]"
                  :currency="currency"
                  :can-edit="supplierCostCanEdit"
                  :loading="supplierCostLoading"
                  :saving="supplierCostSaving"
                  :pending="supplierCostPending"
                  :error="supplierCostError"
                  :last-saved-at="supplierCostLastSavedAt"
                  @retry="emit('retry-supplier-cost')"
                />
                <span v-else class="text-sm text-muted-foreground">{{ t('common.loading') }}</span>
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.carbonRimVariants.weightGrams')"><Input v-model.number="variant.weight_grams" type="number" min="0" step="1" :placeholder="t('productManagement.editor.variantTable.weightPlaceholder')" /></AdminFormField>
              <AdminFormField v-if="variant.carbon_rim_specification" :label="t('productManagement.editor.carbonRimVariants.weightTolerance')">
                <Input
                  v-model="variant.carbon_rim_specification.weight_tolerance_grams"
                  type="number"
                  min="0"
                  step="any"
                  :placeholder="t('productManagement.editor.optional')"
                  :aria-label="t('productManagement.editor.carbonRimVariants.weightToleranceForSku', { sku: variant.sku || t('productManagement.editor.variantTable.shippingDialog.skuNumber', { number: index + 1 }) })"
                />
              </AdminFormField>
              <CarbonRimSalesVariantSpecificationFields
                v-if="variant.carbon_rim_specification"
                :specification="variant.carbon_rim_specification"
                :finish-options="finishOptions"
                :decal-options="decalOptions"
                :all-variants="variants"
                :persisted="Boolean(variant.id)"
                :locked="engineeringFactsLocked"
                :draft="draft"
              />
            </div>
          </TableCell>
          <TableCell class="align-top pt-5" :data-label="t('productManagement.editor.variantTable.shippingTemplate')">
            <ProductShippingBillingTemplateSelectionDialog
              v-model="variant.shipping_template_ids"
              :shipping-templates="shippingTemplates"
              :selection-context="variant.sku"
            />
          </TableCell>
          <TableCell class="align-top pt-5" :data-label="t('productManagement.editor.variantTable.stock')"><Input v-model.number="variant.stock" type="number" min="0" step="1" /></TableCell>
          <TableCell class="align-top pt-5 text-center" :data-label="t('productManagement.editor.variantTable.enabled')">
            <input
              type="checkbox"
              :checked="variant.is_active !== false"
              class="size-4 accent-primary"
              :aria-label="t('productManagement.editor.carbonRimVariants.activateSku', { sku: variant.sku || t('productManagement.editor.variantTable.shippingDialog.skuNumber', { number: index + 1 }) })"
              @change="emit('set-active', index, checkboxValue($event))"
            >
          </TableCell>
          <TableCell class="align-top pt-5 text-right" :data-label="t('productManagement.editor.variantTable.actions')">
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  class="text-destructive hover:text-destructive"
                  :disabled="variants.length <= 1 || Boolean(variant.id)"
                  :aria-label="t('productManagement.editor.carbonRimVariants.deleteSku', { sku: variant.sku || t('productManagement.editor.variantTable.shippingDialog.skuNumber', { number: index + 1 }) })"
                  @click="emit('remove', index)"
                ><Trash2 class="size-4" /></Button>
              </TooltipTrigger>
              <TooltipContent>{{ t('productManagement.editor.variantTable.deleteVariantAction') }}</TooltipContent>
            </Tooltip>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>

    <Button type="button" variant="outline" size="sm" :disabled="engineeringFactsLocked" @click="emit('add')">
      <Plus class="size-3.5" />
      {{ t('productManagement.editor.carbonRimVariants.addSku') }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import CarbonRimSalesVariantExcelImportDialog from './CarbonRimSalesVariantExcelImportDialog.vue'
import CarbonRimSalesVariantSpecificationFields from './CarbonRimSalesVariantSpecificationFields.vue'
import ProductShippingBillingTemplateSelectionDialog from './ProductShippingBillingTemplateSelectionDialog.vue'
import ProductVariantSupplierCostDialog from './ProductVariantSupplierCostDialog.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { Info, Plus, Trash2 } from '@lucide/vue'
import type { CarbonRimDedicatedProductVariantForm } from '@/modules/product/carbonRimDedicatedProductEditorTypes'
import type { CarbonRimSelectableOptionForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import type { ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import { useAdminI18n } from '@/i18n'

const defaultRadioName = `carbon-rim-product-variant-default-${Math.random().toString(36).slice(2)}`
const { t } = useAdminI18n()

withDefaults(defineProps<{
  draft?: boolean
  engineeringFactsLocked?: boolean
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
  finishOptions?: CarbonRimSelectableOptionForm[]
  decalOptions?: CarbonRimSelectableOptionForm[]
  productStatus?: string
  canAddVariants?: boolean
  currency?: string
  variants: CarbonRimDedicatedProductVariantForm[]
  defaultIndex?: number
  shippingTemplates?: ShippingTemplateRecord[]
}>(), {
  draft: false,
  engineeringFactsLocked: false,
  supplierCostVisible: false,
  supplierCostCanEdit: false,
  supplierCostLoading: false,
  supplierCostSaving: false,
  supplierCostPending: false,
  supplierCostError: '',
  supplierCostLastSavedAt: '',
  supplierCostDrafts: () => [],
  finishOptions: () => [],
  decalOptions: () => [],
  productStatus: 'inactive',
  canAddVariants: true,
  currency: 'USD',
  defaultIndex: 0,
  shippingTemplates: () => [],
})

const emit = defineEmits<{
  (event: 'add'): void
  (event: 'remove', index: number): void
  (event: 'set-default', index: number): void
  (event: 'set-active', index: number, active: boolean): void
  (event: 'retry-supplier-cost'): void
  (event: 'apply-excel-import', payload: {
    variants: CarbonRimDedicatedProductVariantForm[]
    finishOptions: CarbonRimSelectableOptionForm[]
    decalOptions: CarbonRimSelectableOptionForm[]
  }): void
}>()

const checkboxValue = (event: Event): boolean => Boolean((event.target as HTMLInputElement | null)?.checked)
</script>

<style scoped>
.carbon-rim-dedicated-product-sales-variant-editor :deep([data-slot='table-head']) {
  color: var(--foreground) !important;
  font-weight: 700 !important;
  letter-spacing: 0.02em !important;
  opacity: 1 !important;
  text-transform: none !important;
}

@media (max-width: 767px) {
  .carbon-rim-dedicated-product-sales-variant-editor :deep(table) { display: block; width: 100%; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(thead) { display: none; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(tbody) { display: block; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(.carbon-rim-sales-fields-row) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.5rem; padding-top: 1rem; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(.carbon-rim-sales-fields-row > td) { display: block; min-width: 0; text-align: left; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(.carbon-rim-sales-fields-row > td::before) { content: attr(data-label); display: block; font-size: 14px; margin-bottom: 0.375rem; }
  .carbon-rim-dedicated-product-sales-variant-editor :deep(.carbon-rim-sales-fields-row > td:nth-of-type(2)) { grid-column: 1 / -1; }
}
</style>

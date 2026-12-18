<template>
  <div class="wheelset-dedicated-product-sales-variant-editor space-y-3">
    <Alert>
      <Info class="size-4" />
      <AlertTitle>{{ supplierCostVisible ? t('productManagement.editor.variantTable.withCostTitle') : t('productManagement.editor.variantTable.withoutCostTitle') }}</AlertTitle>
      <AlertDescription>{{ t('productManagement.editor.wheelsetVariants.description') }}</AlertDescription>
    </Alert>

    <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2">
      <div class="text-[14px] leading-5 text-muted-foreground">
        {{ t('productManagement.editor.variantTable.basePriceNote') }}
      </div>
    </div>

    <Table class="mx-auto max-w-[1900px] min-w-[1296px] table-fixed">
      <TableHeader>
        <TableRow>
          <TableHead class="w-16 text-center">{{ t('productManagement.editor.variantTable.default') }}</TableHead>
          <TableHead class="w-48">{{ t('productManagement.editor.variantTable.sku') }}</TableHead>
          <TableHead class="w-48">{{ t('productManagement.editor.variantTable.skuName') }}</TableHead>
          <TableHead class="w-32">{{ t('productManagement.editor.variantTable.price') }}</TableHead>
          <TableHead v-if="supplierCostVisible" class="w-36">{{ t('productManagement.editor.variantTable.costEdit') }}</TableHead>
          <TableHead class="w-28">{{ t('productManagement.editor.variantTable.weightGrams') }}</TableHead>
          <TableHead class="w-64">{{ t('productManagement.editor.variantTable.shippingTemplate') }}</TableHead>
          <TableHead class="w-24">{{ t('productManagement.editor.variantTable.stock') }}</TableHead>
          <TableHead class="w-20 text-center">{{ t('productManagement.editor.variantTable.enabled') }}</TableHead>
          <TableHead class="w-16 text-right">{{ t('productManagement.editor.variantTable.actions') }}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <template v-for="(variant, index) in variants" :key="variant.id || `wheelset-variant-${index}`">
          <TableRow>
            <TableCell class="text-center" :data-label="t('productManagement.editor.variantTable.default')">
              <input
                type="radio"
                :name="defaultRadioName"
                :checked="index === defaultIndex"
                class="size-4 accent-primary"
                :aria-label="t('productManagement.editor.wheelsetVariants.setDefaultSku', { number: index + 1 })"
                @change="emit('set-default', index)"
              >
            </TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.sku')"><Input v-model="variant.sku" :placeholder="t('productManagement.editor.variantTable.skuPlaceholder')" /></TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.skuName')"><Input v-model="variant.title" :placeholder="t('productManagement.editor.wheelsetVariants.skuNamePlaceholder')" /></TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.price')"><Input v-model="variant.price" inputmode="decimal" type="text" min="0" step="0.01" /></TableCell>
            <TableCell v-if="supplierCostVisible" :data-label="t('productManagement.editor.variantTable.cost')">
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
            </TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.weightGrams')"><Input v-model.number="variant.weight_grams" type="number" min="0" step="1" :placeholder="t('productManagement.editor.variantTable.weightPlaceholder')" /></TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.shippingTemplate')">
              <ProductShippingBillingTemplateSelectionDialog
                v-model="variant.shipping_template_ids"
                :shipping-templates="shippingTemplates"
                :selection-context="variant.sku"
              />
            </TableCell>
            <TableCell :data-label="t('productManagement.editor.variantTable.stock')"><Input v-model.number="variant.stock" type="number" min="0" step="1" /></TableCell>
            <TableCell class="text-center" :data-label="t('productManagement.editor.variantTable.enabled')">
              <input
                type="checkbox"
                :checked="variant.is_active !== false"
                class="size-4 accent-primary"
                :aria-label="t('productManagement.editor.wheelsetVariants.activateSku', { sku: variant.sku || t('productManagement.editor.variantTable.shippingDialog.skuNumber', { number: index + 1 }) })"
                @change="emit('set-active', index, checkboxValue($event))"
              >
            </TableCell>
            <TableCell class="text-right" :data-label="t('productManagement.editor.variantTable.actions')">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    class="text-destructive hover:text-destructive"
                    :disabled="variants.length <= 1"
                    :aria-label="t('productManagement.editor.wheelsetVariants.deleteSku', { sku: variant.sku || t('productManagement.editor.variantTable.shippingDialog.skuNumber', { number: index + 1 }) })"
                    @click="emit('remove', index)"
                  ><Trash2 class="size-4" /></Button>
                </TooltipTrigger>
                <TooltipContent>{{ t('productManagement.editor.variantTable.deleteVariantAction') }}</TooltipContent>
              </Tooltip>
            </TableCell>
          </TableRow>
          <TableRow v-if="variant.wheelset_variant_specification">
            <TableCell :colspan="9 + (supplierCostVisible ? 1 : 0)">
              <div class="grid gap-4 md:grid-cols-2">
                <SalesVariantAxleInterfaceStandardCatalogSelection
                  v-model="variant.wheelset_variant_specification.front_wheel.axle_interface_standard_codes"
                  position="front"
                  :locked="engineeringFactsLocked"
                />
                <SalesVariantAxleInterfaceStandardCatalogSelection
                  v-model="variant.wheelset_variant_specification.rear_wheel.axle_interface_standard_codes"
                  position="rear"
                  :locked="engineeringFactsLocked"
                />
              </div>
            </TableCell>
          </TableRow>
        </template>
      </TableBody>
    </Table>

    <Button type="button" variant="outline" size="sm" @click="emit('add')">
      <Plus class="size-3.5" />
      {{ t('productManagement.editor.wheelsetVariants.addSku') }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import ProductShippingBillingTemplateSelectionDialog from './ProductShippingBillingTemplateSelectionDialog.vue'
import ProductVariantSupplierCostDialog from './ProductVariantSupplierCostDialog.vue'
import SalesVariantAxleInterfaceStandardCatalogSelection from './SalesVariantAxleInterfaceStandardCatalogSelection.vue'
import { Info, Plus, Trash2 } from '@lucide/vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type { ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import type { WheelsetDedicatedProductVariantForm } from '@/modules/product/wheelsetDedicatedProductEditorTypes'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useAdminI18n } from '@/i18n'

const defaultRadioName = `wheelset-product-variant-default-${Math.random().toString(36).slice(2)}`
const { t } = useAdminI18n()

withDefaults(defineProps<{
  engineeringFactsLocked?: boolean
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
  currency?: string
  variants: WheelsetDedicatedProductVariantForm[]
  defaultIndex?: number
  shippingTemplates?: ShippingTemplateRecord[]
}>(), {
  engineeringFactsLocked: false,
  supplierCostVisible: false,
  supplierCostCanEdit: false,
  supplierCostLoading: false,
  supplierCostSaving: false,
  supplierCostPending: false,
  supplierCostError: '',
  supplierCostLastSavedAt: '',
  supplierCostDrafts: () => [],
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
}>()

const checkboxValue = (event: Event): boolean => Boolean((event.target as HTMLInputElement | null)?.checked)
</script>

<style scoped>
.wheelset-dedicated-product-sales-variant-editor :deep([data-slot='table-head']) {
  color: var(--foreground) !important;
  font-weight: 700 !important;
  letter-spacing: 0.02em !important;
  opacity: 1 !important;
  text-transform: none !important;
}
</style>

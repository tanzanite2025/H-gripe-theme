<template>
  <div class="product-variant-editor space-y-3" :class="{ 'carbon-rim-sales-variants': dedicatedCarbonRim, 'hub-sales-variants': dedicatedHub }">
    <Alert>
      <Info class="size-4" />
      <AlertTitle>{{ supplierCostVisible ? '价格、成本与库存按 SKU 维护' : '价格与库存按 SKU 维护' }}</AlertTitle>
      <AlertDescription>
        {{ supplierCostVisible ? '每个 SKU 分别维护价格、成本、重量、线路计费模板和库存。未配置运费模板的 SKU 无法计算运费。' : '每个 SKU 分别维护价格、重量、线路计费模板和库存。未配置运费模板的 SKU 无法计算运费。' }}
      </AlertDescription>
    </Alert>

    <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-background px-3 py-2">
      <div class="text-[14px] leading-5 text-muted-foreground">
        主价格按商品基准币种录入；展示价由独立读模型刷新任务生成。
      </div>
      <CarbonRimSalesVariantExcelImportDialog
        v-if="dedicatedCarbonRim"
        :product-currency="currency"
        :product-status="carbonRimProductStatus"
        :can-add-variants="carbonRimCanAddVariants"
        :variants="variants"
        :finish-options="carbonRimFinishOptions"
        :decal-options="carbonRimDecalOptions"
        :engineering-facts-locked="engineeringFactsLocked"
        @apply="emit('apply-carbon-rim-excel-import', $event)"
      />
    </div>

    <Table class="mx-auto max-w-[1900px] table-fixed" :class="dedicatedCarbonRim ? 'min-w-[1296px] carbon-rim-sales-variants-table' : 'min-w-[1296px]'">
      <colgroup v-if="dedicatedCarbonRim">
        <col class="w-16">
        <col>
        <col class="w-64">
        <col class="w-24">
        <col class="w-20">
        <col class="w-16">
      </colgroup>
      <TableHeader>
        <TableRow v-if="dedicatedCarbonRim">
          <TableHead rowspan="2" class="w-16 text-center align-middle">默认</TableHead>
          <TableHead rowspan="2" class="bg-muted/30 text-center align-middle">SKU 销售与规格</TableHead>
          <TableHead colspan="4" class="border-l border-border/70 bg-muted/30 text-center">发货与库存管理</TableHead>
        </TableRow>
        <TableRow>
          <TableHead v-if="!dedicatedCarbonRim" class="w-16 text-center">默认</TableHead>
          <template v-if="!dedicatedCarbonRim">
            <TableHead class="w-48">SKU</TableHead>
            <TableHead class="w-48">SKU 名称</TableHead>
            <TableHead class="w-32">价格</TableHead>
            <TableHead v-if="supplierCostVisible" class="w-36">成本（点击编辑）</TableHead>
            <TableHead class="w-28">重量（克）</TableHead>
          </template>
          <TableHead class="w-64" :class="{ 'border-l border-border/70': dedicatedCarbonRim }">线路计费模板</TableHead>
          <TableHead class="w-24">库存</TableHead>
          <TableHead class="w-20 text-center">启用</TableHead>
          <TableHead class="w-16 text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <template v-for="(variant, index) in variants" :key="variant.id || `variant-${index}`">
        <TableRow :class="{ 'carbon-rim-sales-fields-row': dedicatedCarbonRim }">
          <TableCell class="text-center" data-label="默认" :class="{ 'align-top pt-5': dedicatedCarbonRim }">
            <input
              type="radio"
              :name="defaultRadioName"
              :checked="index === defaultIndex"
              class="size-4 accent-primary"
              :aria-label="`设为默认变体 ${index + 1}`"
              @change="emit('set-default', index)"
            >
          </TableCell>
          <TableCell v-if="dedicatedCarbonRim" data-label="SKU 销售与规格">
            <div class="grid gap-3 grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-6">
              <AdminFormField label="SKU">
                <Input v-model="variant.sku" placeholder="变体 SKU" />
              </AdminFormField>
              <AdminFormField label="SKU 名称">
                <Input v-model="variant.title" placeholder="例如 700C 前轮" />
              </AdminFormField>
              <AdminFormField label="价格">
                <Input v-model="variant.price" inputmode="decimal" type="text" min="0" step="0.01" />
              </AdminFormField>
              <AdminFormField v-if="supplierCostVisible" label="成本（点击编辑）">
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
                <span v-else class="text-sm text-muted-foreground">读取中</span>
              </AdminFormField>
              <AdminFormField label="车圈重量（克）">
                <Input v-model.number="variant.weight_grams" type="number" min="0" step="1" placeholder="克" />
              </AdminFormField>
              <AdminFormField v-if="variant.carbon_rim_specification" label="重量公差（g）">
                <Input
                  v-model="variant.carbon_rim_specification.weight_tolerance_grams"
                  type="number"
                  min="0"
                  step="any"
                  placeholder="可留空"
                  :aria-label="`SKU ${variant.sku || index + 1} 重量公差（克）`"
                />
              </AdminFormField>
              <CarbonRimSalesVariantSpecificationFields
                v-if="variant.carbon_rim_specification"
                :specification="variant.carbon_rim_specification"
                :finish-options="carbonRimFinishOptions"
                :decal-options="carbonRimDecalOptions"
                :all-variants="variants"
                :persisted="Boolean(variant.id)"
                :locked="engineeringFactsLocked"
                :draft="draft"
              />
            </div>
          </TableCell>
          <template v-else>
            <TableCell data-label="SKU">
              <Input v-model="variant.sku" placeholder="变体 SKU" />
            </TableCell>
            <TableCell data-label="SKU 名称"><Input v-model="variant.title" placeholder="例如 700C 前轮" /></TableCell>
            <TableCell data-label="价格">
              <Input v-model="variant.price" inputmode="decimal" type="text" min="0" step="0.01" />
            </TableCell>
            <TableCell v-if="supplierCostVisible" data-label="成本">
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
              <span v-else class="text-sm text-muted-foreground">读取中</span>
            </TableCell>
            <TableCell :data-label="dedicatedCarbonRim ? '车圈重量（克）' : '重量（克）'">
              <Input v-model.number="variant.weight_grams" type="number" min="0" step="1" placeholder="克" />
            </TableCell>
          </template>
            <TableCell data-label="线路计费模板" :class="{ 'border-l border-border/70 align-top pt-5': dedicatedCarbonRim }">
              <ProductShippingBillingTemplateSelectionDialog
                v-model="variant.shipping_template_ids"
                :shipping-templates="shippingTemplates"
                :selection-context="`SKU ${variant.sku || index + 1}`"
              />
            </TableCell>
            <TableCell data-label="库存" :class="{ 'align-top pt-5': dedicatedCarbonRim }">
              <Input v-model.number="variant.stock" type="number" min="0" step="1" />
            </TableCell>
            <TableCell class="text-center" data-label="启用" :class="{ 'align-top pt-5': dedicatedCarbonRim }">
              <input
                type="checkbox"
                :checked="variant.is_active !== false"
                class="size-4 accent-primary"
                :aria-label="`启用变体 ${variant.sku || index + 1}`"
                @change="emit('set-active', index, checkboxValue($event))"
              >
            </TableCell>
            <TableCell class="text-right" data-label="操作" :class="{ 'align-top pt-5': dedicatedCarbonRim }">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    class="text-destructive hover:text-destructive"
                    :disabled="variants.length <= 1 || ((dedicatedCarbonRim || dedicatedHub) && Boolean(variant.id))"
                    :aria-label="`删除变体 ${variant.sku || index + 1}`"
                    @click="emit('remove', index)"
                  >
                    <Trash2 class="size-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>删除变体</TooltipContent>
              </Tooltip>
            </TableCell>
        </TableRow>
        <TableRow v-if="dedicatedHub && variant.hub_variant_specification" class="hub-engineering-fields-row">
          <TableCell :colspan="9 + (supplierCostVisible ? 1 : 0) + (dedicatedCarbonRim ? 1 : 0)">
            <HubDedicatedProductVariantSpecificationFields
              :specification="variant.hub_variant_specification"
              :variant="variant"
              :persisted="Boolean(variant.id)"
              :locked="engineeringFactsLocked"
            />
          </TableCell>
        </TableRow>
        <TableRow v-if="dedicatedWheelset && variant.wheelset_variant_specification">
          <TableCell :colspan="9 + (supplierCostVisible ? 1 : 0) + (dedicatedCarbonRim ? 1 : 0)">
            <div class="grid gap-4 md:grid-cols-2">
              <SalesVariantAxleInterfaceStandardCatalogSelection v-model="variant.wheelset_variant_specification.front_wheel.axle_interface_standard_codes" position="front" :locked="engineeringFactsLocked" />
              <SalesVariantAxleInterfaceStandardCatalogSelection v-model="variant.wheelset_variant_specification.rear_wheel.axle_interface_standard_codes" position="rear" :locked="engineeringFactsLocked" />
            </div>
          </TableCell>
        </TableRow>
        </template>
      </TableBody>
    </Table>

    <Button type="button" variant="outline" size="sm" :disabled="dedicatedHub && engineeringFactsLocked" @click="emit('add')">
      <Plus class="size-3.5" />
      {{ dedicatedHub ? '添加销售 SKU' : '添加变体' }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import SalesVariantAxleInterfaceStandardCatalogSelection from './SalesVariantAxleInterfaceStandardCatalogSelection.vue'
import ProductShippingBillingTemplateSelectionDialog from './ProductShippingBillingTemplateSelectionDialog.vue'
import CarbonRimSalesVariantSpecificationFields from './CarbonRimSalesVariantSpecificationFields.vue'
import CarbonRimSalesVariantExcelImportDialog from './CarbonRimSalesVariantExcelImportDialog.vue'
import HubDedicatedProductVariantSpecificationFields from './HubDedicatedProductVariantSpecificationFields.vue'
import ProductVariantSupplierCostDialog from './ProductVariantSupplierCostDialog.vue'
import { Info, Plus, Trash2 } from '@lucide/vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type {
  ProductVariantForm,
  ShippingTemplateRecord,
} from '@/modules/product/productEditorTypes'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import type { CarbonRimSelectableOptionForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'

const defaultRadioName = `product-variant-default-${Math.random().toString(36).slice(2)}`

withDefaults(defineProps<{
  dedicatedCarbonRim?: boolean
  draft?: boolean
  dedicatedWheelset?: boolean
  dedicatedHub?: boolean
  engineeringFactsLocked?: boolean
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
  carbonRimFinishOptions?: CarbonRimSelectableOptionForm[]
  carbonRimDecalOptions?: CarbonRimSelectableOptionForm[]
  carbonRimProductStatus?: string
  carbonRimCanAddVariants?: boolean
  currency?: string
  variants: ProductVariantForm[]
  defaultIndex?: number
  shippingTemplates?: ShippingTemplateRecord[]
}>(), {
  dedicatedHub: false,
  draft: false,
  supplierCostVisible: false,
  supplierCostCanEdit: false,
  supplierCostLoading: false,
  supplierCostSaving: false,
  supplierCostPending: false,
  supplierCostError: '',
  supplierCostLastSavedAt: '',
  supplierCostDrafts: () => [],
  carbonRimFinishOptions: () => [],
  carbonRimDecalOptions: () => [],
  carbonRimProductStatus: 'inactive',
  carbonRimCanAddVariants: true,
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
  (event: 'apply-carbon-rim-excel-import', payload: {
    variants: ProductVariantForm[]
    finishOptions: CarbonRimSelectableOptionForm[]
    decalOptions: CarbonRimSelectableOptionForm[]
  }): void
}>()

const checkboxValue = (event: Event): boolean => Boolean((event.target as HTMLInputElement | null)?.checked)

</script>

<style scoped>
.product-variant-editor :deep([data-slot='table-head']) {
  color: var(--foreground) !important;
  font-weight: 700 !important;
  letter-spacing: 0.02em !important;
  opacity: 1 !important;
  text-transform: none !important;
}

@media (max-width: 767px) {
  .carbon-rim-sales-variants :deep(table) { display: block; width: 100%; }
  .carbon-rim-sales-variants :deep(thead) { display: none; }
  .carbon-rim-sales-variants :deep(tbody) { display: block; }
  .carbon-rim-sales-variants :deep(.carbon-rim-sales-fields-row) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.5rem; padding-top: 1rem; }
  .carbon-rim-sales-variants :deep(.carbon-rim-sales-fields-row > td) { display: block; min-width: 0; text-align: left; }
  .carbon-rim-sales-variants :deep(.carbon-rim-sales-fields-row > td[data-label='SKU 销售与规格']) { grid-column: 1 / -1; }
  .carbon-rim-sales-variants :deep(.carbon-rim-sales-fields-row > td::before) { display: block; font-size: 14px; margin-bottom: 0.375rem; }
  .carbon-rim-sales-variants :deep(.carbon-rim-sales-fields-row > td::before) { content: attr(data-label); }
}
</style>


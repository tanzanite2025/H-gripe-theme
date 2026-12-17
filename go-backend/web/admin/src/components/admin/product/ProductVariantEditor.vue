<template>
  <div class="product-variant-editor space-y-3">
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
    </div>

    <Table class="mx-auto max-w-[1900px] min-w-[1296px] table-fixed">
      <TableHeader>
        <TableRow>
          <TableHead class="w-16 text-center">默认</TableHead>
          <TableHead class="w-48">SKU</TableHead>
          <TableHead class="w-48">SKU 名称</TableHead>
          <TableHead class="w-32">价格</TableHead>
          <TableHead v-if="supplierCostVisible" class="w-36">成本（点击编辑）</TableHead>
          <TableHead class="w-28">重量（克）</TableHead>
          <TableHead class="w-64">线路计费模板</TableHead>
          <TableHead class="w-24">库存</TableHead>
          <TableHead class="w-20 text-center">启用</TableHead>
          <TableHead class="w-16 text-right">操作</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="(variant, index) in variants" :key="variant.id || `variant-${index}`">
          <TableCell class="text-center" data-label="默认">
            <input
              type="radio"
              :name="defaultRadioName"
              :checked="index === defaultIndex"
              class="size-4 accent-primary"
              :aria-label="`设为默认变体 ${index + 1}`"
              @change="emit('set-default', index)"
            >
          </TableCell>
          <TableCell data-label="SKU">
            <Input v-model="variant.sku" placeholder="变体 SKU" />
          </TableCell>
          <TableCell data-label="SKU 名称">
            <Input v-model="variant.title" placeholder="例如 700C 前轮" />
          </TableCell>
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
          <TableCell data-label="重量（克）">
            <Input v-model.number="variant.weight_grams" type="number" min="0" step="1" placeholder="克" />
          </TableCell>
          <TableCell data-label="线路计费模板">
            <ProductShippingBillingTemplateSelectionDialog
              v-model="variant.shipping_template_ids"
              :shipping-templates="shippingTemplates"
              :selection-context="`SKU ${variant.sku || index + 1}`"
            />
          </TableCell>
          <TableCell data-label="库存">
            <Input v-model.number="variant.stock" type="number" min="0" step="1" />
          </TableCell>
          <TableCell class="text-center" data-label="启用">
            <input
              type="checkbox"
              :checked="variant.is_active !== false"
              class="size-4 accent-primary"
              :aria-label="`启用变体 ${variant.sku || index + 1}`"
              @change="emit('set-active', index, checkboxValue($event))"
            >
          </TableCell>
          <TableCell class="text-right" data-label="操作">
            <Tooltip>
              <TooltipTrigger as-child>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  class="text-destructive hover:text-destructive"
                  :disabled="variants.length <= 1"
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
      </TableBody>
    </Table>

    <Button type="button" variant="outline" size="sm" @click="emit('add')">
      <Plus class="size-3.5" />
      添加变体
    </Button>
  </div>
</template>

<script setup lang="ts">
import ProductShippingBillingTemplateSelectionDialog from './ProductShippingBillingTemplateSelectionDialog.vue'
import ProductVariantSupplierCostDialog from './ProductVariantSupplierCostDialog.vue'
import { Info, Plus, Trash2 } from '@lucide/vue'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type { ProductVariantForm, ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'

const defaultRadioName = `product-variant-default-${Math.random().toString(36).slice(2)}`

withDefaults(defineProps<{
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
  currency?: string
  variants: ProductVariantForm[]
  defaultIndex?: number
  shippingTemplates?: ShippingTemplateRecord[]
}>(), {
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
.product-variant-editor :deep([data-slot='table-head']) {
  color: var(--foreground) !important;
  font-weight: 700 !important;
  letter-spacing: 0.02em !important;
  opacity: 1 !important;
  text-transform: none !important;
}
</style>

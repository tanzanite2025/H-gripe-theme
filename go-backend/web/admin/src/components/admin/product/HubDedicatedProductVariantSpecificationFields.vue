<template>
  <div class="space-y-5 whitespace-normal">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <AdminFormField label="本 SKU 销售配置" required description-on-demand description="选择该 SKU 实际销售的前花鼓、后花鼓或前后花鼓套装。">
        <Select :model-value="specification.sales_unit || undefined" :disabled="mechanicalFieldsLocked" @update:model-value="handleHubSalesVariantSalesUnitChange">
          <SelectTrigger class="w-full" aria-label="本 SKU 销售配置"><SelectValue placeholder="请选择销售配置" /></SelectTrigger>
          <SelectContent><SelectItem value="front_hub">单只前花鼓</SelectItem><SelectItem value="rear_hub">单只后花鼓</SelectItem><SelectItem value="hubset">前后花鼓套装</SelectItem></SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="本 SKU 制造商型号" required description-on-demand description="填写与本 SKU 销售配置对应的制造商型号。"><Input v-model="specification.model" maxlength="160" :disabled="locked" /></AdminFormField>
      <AdminFormField label="制造商识别码（MPN）" description-on-demand description="填写制造商为本 SKU 公布的产品识别码。"><Input v-model="variant.manufacturer_product_identifier" maxlength="70" :disabled="locked" /></AdminFormField>
      <AdminFormField label="EAN / GTIN（选填）" description-on-demand description="填写校验位正确且对应本 SKU 的全球贸易项目代码。"><Input v-model="variant.standard_product_identifier" maxlength="14" :disabled="locked" /></AdminFormField>
    </div>
    <AdminFormField label="本 SKU 适用骑行用途" required description-on-demand description="可多选；只按制造商公布或已审核的产品资料选择。">
      <fieldset :disabled="locked" class="grid gap-2 sm:grid-cols-2 xl:grid-cols-5">
        <label v-for="choice in productRidingUseFormChoices" :key="choice.value" class="flex items-center gap-2 rounded border px-2 py-2 text-[14px]">
          <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />{{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">（已停用）</span>
        </label>
      </fieldset>
    </AdminFormField>
    <p v-if="!specification.sales_unit" class="text-sm text-muted-foreground">先选择本 SKU 的销售配置，再填写对应的前、后花鼓规格。</p>
    <div class="grid min-w-0 gap-6" :class="specification.sales_unit === 'hubset' ? 'xl:grid-cols-2' : ''">
      <HubSalesVariantPositionMechanicalSpecificationFields
        v-if="specification.front_hub && ['front_hub', 'hubset'].includes(specification.sales_unit)"
        :configuration="specification.front_hub" position="front" :persisted="persisted" :locked="locked"
      />
      <HubSalesVariantPositionMechanicalSpecificationFields
        v-if="specification.rear_hub && ['rear_hub', 'hubset'].includes(specification.sales_unit)"
        :configuration="specification.rear_hub" position="rear" :persisted="persisted" :locked="locked"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { refreshProductRidingUseChoices, useProductRidingUseCatalog } from '@/modules/product/productRidingUseCatalog'
import { synchronizeHubVariantPositionsForSalesUnit } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
import type { HubVariantSpecificationForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
import type { HubDedicatedProductVariantForm } from '@/modules/product/hubDedicatedProductEditorTypes'
import HubSalesVariantPositionMechanicalSpecificationFields from './HubSalesVariantPositionMechanicalSpecificationFields.vue'

const props = withDefaults(defineProps<{
  specification: HubVariantSpecificationForm
  variant: HubDedicatedProductVariantForm
  persisted?: boolean
  locked?: boolean
}>(), { persisted: false, locked: false })

const mechanicalFieldsLocked = computed(() => props.locked || props.persisted)
const { choices: productRidingUseFormChoices } = useProductRidingUseCatalog()
onMounted(() => { void refreshProductRidingUseChoices().catch(() => undefined) })

const handleHubSalesVariantSalesUnitChange = (value: unknown): void => {
  if (value === 'front_hub' || value === 'rear_hub' || value === 'hubset') synchronizeHubVariantPositionsForSalesUnit(props.specification, value)
}
</script>

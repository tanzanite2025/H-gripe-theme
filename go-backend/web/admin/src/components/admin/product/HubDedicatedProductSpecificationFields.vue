<template>
  <AdminFormSection id="hub-product-specification" title="花鼓产品级规格" description="记录该商品型号共用的事实；轴、制动、辐条与驱动配置按实际销售 SKU 填写。">
    <div class="grid gap-4 md:grid-cols-3">
      <AdminFormField label="制造商型号" required>
        <Input v-model="specification.model" maxlength="160" :disabled="locked" placeholder="例如 DYNAMO H1" />
      </AdminFormField>
      <AdminFormField label="商品销售单位" required description="保存后不能更改单只前花鼓、单只后花鼓或前后套装身份。">
        <Select :model-value="specification.sales_unit" :disabled="salesUnitLocked" @update:model-value="handleSalesUnitChange">
          <SelectTrigger class="w-full"><SelectValue placeholder="选择销售单位" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="front_hub">单只前花鼓</SelectItem>
            <SelectItem value="rear_hub">单只后花鼓</SelectItem>
            <SelectItem value="hubset">前后花鼓套装</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
    </div>

    <AdminFormField label="适用骑行用途" required class="mt-5" description="按制造商资料多选；用途不代表具体车架或前叉兼容。">
      <fieldset :disabled="locked" role="group" aria-label="适用骑行用途" class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        <label v-for="choice in productRidingUseFormChoices" :key="choice.value" class="flex min-h-10 items-center gap-2 rounded-md border px-3 py-2 text-sm">
          <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" class="size-4 accent-primary" />
          <span>{{ choice.label }}</span>
        </label>
      </fieldset>
    </AdminFormField>

    <div class="mt-6 grid gap-6 xl:grid-cols-2">
      <section v-if="specification.front_hub" class="min-w-0 space-y-4">
        <h3 class="border-b pb-2 text-sm font-semibold">前花鼓共用规格</h3>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 sm:grid-cols-2">
          <AdminFormField label="材质"><Input v-model="specification.front_hub.material" maxlength="120" /></AdminFormField>
          <AdminFormField label="轴承类型"><Input v-model="specification.front_hub.bearing_type" maxlength="120" placeholder="例如 sealed cartridge" /></AdminFormField>
        </fieldset>
        <HubSpokeFlangeGeometryFields :facts="specification.front_hub" label="前花鼓法兰几何" :locked="locked" />
      </section>

      <section v-if="specification.rear_hub" class="min-w-0 space-y-4">
        <h3 class="border-b pb-2 text-sm font-semibold">后花鼓共用规格</h3>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 sm:grid-cols-2">
          <AdminFormField label="材质"><Input v-model="specification.rear_hub.material" maxlength="120" /></AdminFormField>
          <AdminFormField label="轴承类型"><Input v-model="specification.rear_hub.bearing_type" maxlength="120" placeholder="例如 sealed cartridge" /></AdminFormField>
        </fieldset>
        <HubSpokeFlangeGeometryFields :facts="specification.rear_hub" label="后花鼓法兰几何" :locked="locked" />
      </section>
    </div>
    <p v-if="locked" class="mt-4 text-sm text-muted-foreground">产品级花鼓规格由源语言商品维护。</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import HubSpokeFlangeGeometryFields from '@/components/admin/product/HubSpokeFlangeGeometryFields.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { HubSalesUnitFormValue, HubSpecificationForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
import { productRidingUseFormChoices } from '@/modules/product/productRidingUseFormChoices'

const emit = defineEmits<{
  (event: 'sales-unit-change', value: HubSalesUnitFormValue): void
}>()

const handleSalesUnitChange = (value: unknown): void => {
  if (value === 'front_hub' || value === 'rear_hub' || value === 'hubset') emit('sales-unit-change', value)
}

withDefaults(defineProps<{
  specification: HubSpecificationForm
  locked?: boolean
  salesUnitLocked?: boolean
  error?: string
}>(), {
  locked: false,
  salesUnitLocked: false,
  error: '',
})
</script>

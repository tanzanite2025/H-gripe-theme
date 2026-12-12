<template>
  <fieldset :disabled="locked" class="contents">
    <AdminFormField class="col-start-1" label="孔数" :required="!draft"><Input v-model="specification.spoke_hole_count" :disabled="persisted" type="number" min="1" max="128" step="1" /></AdminFormField>
    <AdminFormField label="辐条孔位布局" :required="!draft">
      <select v-model="specification.drilling_pattern" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
        <option value="" disabled>请选择</option><option value="uniform">均匀孔位（1:1）</option><option value="2-to-1">均孔（2:1）</option><option value="g3">G3（2:1）</option>
      </select>
    </AdminFormField>
    <AdminFormField label="涂装/表面标识" :required="!draft" description-on-demand description="点击后在弹窗中选择或添加涂装，并为选项关联图片。">
      <CarbonRimSalesVariantOptionPickerDialog
        kind="finish"
        :options="finishOptions"
        :current-value="specification.finish_code"
        :variants="allVariants"
        :draft="draft"
        :disabled="locked"
        @select="updateFinishCode"
      />
    </AdminFormField>
    <AdminFormField label="水标/LOGO" description-on-demand description="点击后在弹窗中选择或添加带图水标；不使用水标时选择无水标。每种水标仍对应独立库存 SKU。">
      <CarbonRimSalesVariantOptionPickerDialog
        kind="decal"
        :options="decalOptions"
        :current-value="specification.decal_name"
        :variants="allVariants"
        :draft="draft"
        :disabled="locked"
        @select="updateDecalName"
      />
    </AdminFormField>
    <AdminFormField label="ERD（mm，可选）"><Input v-model="specification.erd_mm" type="number" min="0.01" step="any" /></AdminFormField>
    <AdminFormField label="ERD 测量约定" description-on-demand description="填写 ERD 时必填；注明条帽、垫片和测量基准。"><Input v-model="specification.erd_measurement_notes" maxlength="1000" /></AdminFormField>
  </fieldset>
</template>

<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import CarbonRimSalesVariantOptionPickerDialog from './CarbonRimSalesVariantOptionPickerDialog.vue'
import type { CarbonRimSelectableOptionForm, CarbonRimVariantSpecificationForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'

const props = withDefaults(defineProps<{
  specification: CarbonRimVariantSpecificationForm
  finishOptions?: CarbonRimSelectableOptionForm[]
  decalOptions?: CarbonRimSelectableOptionForm[]
  allVariants?: Array<{ carbon_rim_specification?: Partial<CarbonRimVariantSpecificationForm> | null }>
  persisted?: boolean
  locked?: boolean
  draft?: boolean
}>(), {
  finishOptions: () => [],
  decalOptions: () => [],
  allVariants: () => [],
  persisted: false,
  locked: false,
  draft: false,
})

const updateFinishCode = (value: unknown): void => {
  props.specification.finish_code = String(value || '')
}

const updateDecalName = (value: unknown): void => {
  props.specification.decal_name = String(value || '')
}
</script>

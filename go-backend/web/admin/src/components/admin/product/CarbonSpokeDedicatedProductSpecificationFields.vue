<template>
  <AdminFormSection
    id="carbon-spoke-specifications"
    title="碳纤维辐条规格"
    description="同一商品下的 SKU 共用辐条长度和端部接口。规格资料缺失时，可选字段可以留空。"
  >
    <fieldset :disabled="locked" class="grid gap-4 md:grid-cols-3">
      <AdminFormField label="辐条型号" required>
        <Input v-model="specification.model" aria-label="辐条型号" maxlength="160" />
      </AdminFormField>
      <AdminFormField label="条身材质">
        <Input model-value="碳纤维" aria-label="条身材质" readonly />
      </AdminFormField>
      <AdminFormField label="辐条长度（mm）">
        <Input
          :model-value="specification.length_mm ?? ''"
          aria-label="辐条长度（mm）"
          type="number"
          step="any"
          @update:model-value="specification.length_mm = $event"
        />
      </AdminFormField>
      <AdminFormField label="条身中段截面形状">
        <Select
          :model-value="specification.midsection_profile || 'unspecified'"
          :disabled="locked"
          @update:model-value="specification.midsection_profile = carbonSpokeMidsectionProfileChoices.find(choice => choice.value === $event)?.value ?? ''"
        >
          <SelectTrigger aria-label="条身中段截面形状" class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="unspecified">未指定</SelectItem>
            <SelectItem v-for="choice in carbonSpokeMidsectionProfileChoices" :key="choice.value" :value="choice.value">
              {{ choice.label }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField v-for="field in carbonSpokeMidsectionMeasurementFields" :key="field.key" :label="field.label">
        <Input
          :model-value="specification[field.key] ?? ''"
          :aria-label="field.label"
          type="number"
          step="any"
          @update:model-value="specification[field.key] = $event"
        />
      </AdminFormField>
      <template v-for="end in carbonSpokeEndFittingFields" :key="end.label">
        <AdminFormField :label="end.label + '接口'">
          <Input
            v-model="specification[end.interfaceKey]"
            :aria-label="end.label + '接口'"
            :placeholder="end.interfacePlaceholder"
            maxlength="160"
          />
        </AdminFormField>
        <AdminFormField :label="end.label + '接头材质'">
          <Select
            :model-value="specification[end.materialKey] || 'unspecified'"
            :disabled="locked"
            @update:model-value="specification[end.materialKey] = carbonSpokeEndFittingMaterialChoices.find(choice => choice.value === $event)?.value ?? ''"
          >
            <SelectTrigger :aria-label="end.label + '接头材质'" class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="unspecified">未指定</SelectItem>
              <SelectItem v-for="choice in carbonSpokeEndFittingMaterialChoices" :key="choice.value" :value="choice.value">
                {{ choice.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField :label="end.label + '接头材质说明'" :required="specification[end.materialKey] === 'other'">
          <Input
            v-model="specification[end.materialDetailKey]"
            :aria-label="end.label + '接头材质说明'"
            placeholder="填写具体材质、牌号或构成"
            maxlength="160"
          />
        </AdminFormField>
      </template>
      <AdminFormField label="花鼓适配要求">
        <Select
          :model-value="specification.hub_compatibility || 'unspecified'"
          :disabled="locked"
          @update:model-value="specification.hub_compatibility = carbonSpokeHubCompatibilityChoices.find(choice => choice.value === $event)?.value ?? ''"
        >
          <SelectTrigger aria-label="花鼓适配要求" class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="unspecified">未指定</SelectItem>
            <SelectItem v-for="choice in carbonSpokeHubCompatibilityChoices" :key="choice.value" :value="choice.value">
              {{ choice.label }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="花鼓适配说明" class="md:col-span-2">
        <Input
          v-model="specification.hub_compatibility_notes"
          aria-label="花鼓适配说明"
          placeholder="填写适用花鼓型号、接口规格或安装限制"
          maxlength="500"
        />
      </AdminFormField>
      <AdminFormField label="单支净重（g）">
        <Input
          :model-value="specification.net_weight_grams ?? ''"
          aria-label="单支净重（g）"
          type="number"
          step="any"
          @update:model-value="specification.net_weight_grams = $event"
        />
      </AdminFormField>
      <AdminFormField label="技术说明" class="md:col-span-2">
        <Textarea v-model="specification.technical_notes" aria-label="技术说明" maxlength="1000" />
      </AdminFormField>
    </fieldset>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">规格由原语言商品维护。</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  carbonSpokeEndFittingMaterialChoices,
  carbonSpokeHubCompatibilityChoices,
  carbonSpokeMidsectionProfileChoices,
  carbonSpokeMidsectionMeasurementFields,
  type CarbonSpokeProductSpecificationForm,
} from '@/modules/product/carbonSpokeDedicatedProductSpecificationFormValuesAndValidation'

defineProps<{ specification: CarbonSpokeProductSpecificationForm; locked?: boolean; error?: string }>()

const carbonSpokeEndFittingFields = [
  {
    label: '花鼓端',
    interfaceKey: 'hub_end_interface',
    interfacePlaceholder: '例如弯头 J-bend、直拉 Straight-pull',
    materialKey: 'hub_end_material',
    materialDetailKey: 'hub_end_material_detail',
  },
  {
    label: '轮圈端',
    interfaceKey: 'rim_end_interface',
    interfacePlaceholder: '例如螺纹规格或配套辐条帽型号',
    materialKey: 'rim_end_material',
    materialDetailKey: 'rim_end_material_detail',
  },
] as const
</script>

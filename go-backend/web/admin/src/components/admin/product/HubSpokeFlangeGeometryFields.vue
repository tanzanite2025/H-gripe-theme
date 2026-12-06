<template>
  <div class="border-t pt-3">
    <label class="flex min-h-9 items-center gap-2 text-sm font-medium">
      <input type="checkbox" :checked="Boolean(facts.spoke_flange_geometry)" :disabled="locked" class="size-4 accent-primary" @change="toggleGeometry" />
      录入法兰几何
    </label>
    <fieldset v-if="facts.spoke_flange_geometry" :disabled="locked" class="mt-3 grid min-w-0 gap-4 sm:grid-cols-2">
      <AdminFormField :label="`${label}左法兰中心偏距（mm）`">
        <Input v-model="facts.spoke_flange_geometry.left_flange_distance_from_center_mm" type="number" min="0.01" max="100" step="any" />
      </AdminFormField>
      <AdminFormField :label="`${label}右法兰中心偏距（mm）`">
        <Input v-model="facts.spoke_flange_geometry.right_flange_distance_from_center_mm" type="number" min="0.01" max="100" step="any" />
      </AdminFormField>
      <AdminFormField :label="`${label}左法兰 PCD（mm）`">
        <Input v-model="facts.spoke_flange_geometry.left_flange_pcd_mm" type="number" min="0.01" max="150" step="any" />
      </AdminFormField>
      <AdminFormField :label="`${label}右法兰 PCD（mm）`">
        <Input v-model="facts.spoke_flange_geometry.right_flange_pcd_mm" type="number" min="0.01" max="150" step="any" />
      </AdminFormField>
      <p class="text-[14px] text-muted-foreground sm:col-span-2">左右按骑行者正常坐姿下的车辆左右侧定义。</p>
    </fieldset>
  </div>
</template>

<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import { createEmptyHubSpokeFlangeGeometryForm, type HubVariantPositionFactsForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'

const props = withDefaults(defineProps<{
  facts: HubVariantPositionFactsForm
  label: string
  locked?: boolean
}>(), { locked: false })

const toggleGeometry = (event: Event): void => {
  const enabled = Boolean((event.target as HTMLInputElement | null)?.checked)
  props.facts.spoke_flange_geometry = enabled ? createEmptyHubSpokeFlangeGeometryForm() : null
}
</script>

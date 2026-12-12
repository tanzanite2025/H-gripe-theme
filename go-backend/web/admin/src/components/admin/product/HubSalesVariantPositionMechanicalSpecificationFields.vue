<template>
  <section class="min-w-0 space-y-4">
    <h3 class="border-b pb-2 text-sm font-semibold">{{ positionLabel }}</h3>
    <fieldset :disabled="locked" class="grid min-w-0 gap-4 sm:grid-cols-2">
      <AdminFormField label="材质"><Input v-model="configuration.material" maxlength="120" :disabled="mechanicalFieldsLocked" /></AdminFormField>
      <AdminFormField label="轴承类型"><Input v-model="configuration.bearing_type" maxlength="120" :disabled="mechanicalFieldsLocked" /></AdminFormField>
      <HubSpokeFlangeGeometryFields class="sm:col-span-2" :facts="configuration" :label="`${positionLabel}法兰几何`" :locked="mechanicalFieldsLocked" />
      <SalesVariantAxleInterfaceStandardCatalogSelection
        v-model="configuration.axle_interface_standard_codes"
        :position="position"
        :heading-label="`${positionLabel}开档规格`"
        :locked="locked"
      />
      <AdminFormField label="刹车接口" required>
        <Select v-model="configuration.brake_interface" :disabled="mechanicalFieldsLocked">
          <SelectTrigger class="w-full"><SelectValue placeholder="选择刹车接口" /></SelectTrigger>
          <SelectContent><SelectItem v-for="choice in hubBrakeInterfaceFormChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="辐条孔数" required>
        <Input v-model="configuration.spoke_hole_count" type="number" min="1" max="128" step="1" :disabled="mechanicalFieldsLocked" />
      </AdminFormField>
      <AdminFormField label="辐条孔位分布" description-on-demand description="已知非均匀孔位时选择对应类型；资料不明可留空。">
        <Select :model-value="configuration.spoke_hole_distribution || '__none__'" :disabled="mechanicalFieldsLocked" @update:model-value="updateHubPositionSpokeHoleDistribution">
          <SelectTrigger class="w-full"><SelectValue placeholder="选填" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">未提供</SelectItem>
            <SelectItem v-for="choice in hubSpokeHoleDistributionFormChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="辐条头型" required>
        <Select v-model="configuration.spoke_head_style" :disabled="mechanicalFieldsLocked">
          <SelectTrigger class="w-full"><SelectValue placeholder="选择辐条头型" /></SelectTrigger>
          <SelectContent><SelectItem v-for="choice in hubSpokeHeadStyleFormChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="辐条孔径（mm）" description-on-demand description="有制造商资料时填写。">
        <Input v-model="configuration.spoke_hole_diameter_mm" type="number" min="0.01" max="10" step="any" :disabled="mechanicalFieldsLocked" />
      </AdminFormField>
      <template v-if="position === 'rear'">
        <AdminFormField label="驱动接口" required>
          <Select :model-value="configuration.drive_interface || undefined" :disabled="mechanicalFieldsLocked" @update:model-value="updateHubRearDriveInterfaceAndClearInapplicableFreehubBody">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择驱动接口" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in hubRearDriveInterfaceFormChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField v-if="configuration.drive_interface === 'freehub'" label="塔基" required description-on-demand description="按制造商使用的塔基名称填写。">
          <Input v-model="configuration.freehub_body" maxlength="120" placeholder="Shimano HG road" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
      </template>
      <AdminFormField :label="`${positionLabel}净重（g）`" description-on-demand description="不含包装；允许更正制造商重量资料。">
        <Input v-model="configuration.weight_g" type="number" min="0.01" step="any" :disabled="locked" />
      </AdminFormField>
    </fieldset>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { HubVariantPositionConfigurationForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
import { hubBrakeInterfaceFormChoices, hubRearDriveInterfaceFormChoices, hubSpokeHeadStyleFormChoices, hubSpokeHoleDistributionFormChoices } from '@/modules/product/hubSalesVariantMechanicalInterfaceFormChoices'
import HubSpokeFlangeGeometryFields from './HubSpokeFlangeGeometryFields.vue'
import SalesVariantAxleInterfaceStandardCatalogSelection from './SalesVariantAxleInterfaceStandardCatalogSelection.vue'

const props = withDefaults(defineProps<{
  configuration: HubVariantPositionConfigurationForm
  position: 'front' | 'rear'
  persisted?: boolean
  locked?: boolean
}>(), { persisted: false, locked: false })

const positionLabel = computed(() => props.position === 'front' ? '前花鼓' : '后花鼓')
const mechanicalFieldsLocked = computed(() => props.locked || props.persisted)

const updateHubPositionSpokeHoleDistribution = (value: unknown): void => {
  props.configuration.spoke_hole_distribution = value === '__none__' ? '' : String(value)
}

const updateHubRearDriveInterfaceAndClearInapplicableFreehubBody = (value: unknown): void => {
  props.configuration.drive_interface = String(value)
  if (value !== 'freehub') props.configuration.freehub_body = ''
}
</script>

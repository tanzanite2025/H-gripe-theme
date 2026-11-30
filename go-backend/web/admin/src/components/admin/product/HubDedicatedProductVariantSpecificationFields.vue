<template>
  <div class="grid min-w-0 gap-6 xl:grid-cols-2">
    <section v-if="specification.front_hub" class="min-w-0 space-y-4">
      <h3 class="border-b pb-2 text-sm font-semibold">前花鼓 SKU 接口</h3>
      <fieldset :disabled="locked" class="grid min-w-0 gap-4 sm:grid-cols-2">
        <AdminFormField label="轴类型" required>
          <Select v-model="specification.front_hub.axle_type" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择轴类型" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in axleTypeChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="轴标准" required description="按制造商规格填写，不填轴杆长度。">
          <Input v-model="specification.front_hub.axle_standard" maxlength="120" placeholder="12x100 mm" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="开档 / OLD（mm）" required>
          <Input v-model="specification.front_hub.axle_spacing_mm" type="number" min="1" max="250" step="1" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="刹车接口" required>
          <Select v-model="specification.front_hub.brake_interface" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择刹车接口" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in brakeInterfaceChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条孔数" required>
          <Input v-model="specification.front_hub.spoke_hole_count" type="number" min="1" max="128" step="1" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="辐条孔位分布" description="已知非均匀孔位时选择对应类型；资料不明可留空。">
          <Select :model-value="specification.front_hub.spoke_hole_distribution || '__none__'" :disabled="mechanicalFieldsLocked" @update:model-value="specification.front_hub.spoke_hole_distribution = $event === '__none__' ? '' : String($event)">
            <SelectTrigger class="w-full"><SelectValue placeholder="选填" /></SelectTrigger>
            <SelectContent>
              <SelectItem value="__none__">未提供</SelectItem>
              <SelectItem v-for="choice in spokeHoleDistributionChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条头型" required>
          <Select v-model="specification.front_hub.spoke_head_style" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择辐条头型" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in spokeHeadStyleChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条孔径（mm）" description="有制造商资料时填写。">
          <Input v-model="specification.front_hub.spoke_hole_diameter_mm" type="number" min="0.01" max="10" step="any" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="前花鼓净重（g）" description="不含包装；允许更正制造商重量资料。">
          <Input v-model="specification.front_hub.weight_g" type="number" min="0.01" step="any" :disabled="locked" />
        </AdminFormField>
      </fieldset>
    </section>

    <section v-if="specification.rear_hub" class="min-w-0 space-y-4">
      <h3 class="border-b pb-2 text-sm font-semibold">后花鼓 SKU 接口</h3>
      <fieldset :disabled="locked" class="grid min-w-0 gap-4 sm:grid-cols-2">
        <AdminFormField label="轴类型" required>
          <Select v-model="specification.rear_hub.axle_type" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择轴类型" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in axleTypeChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="轴标准" required>
          <Input v-model="specification.rear_hub.axle_standard" maxlength="120" placeholder="12x142 mm" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="开档 / OLD（mm）" required>
          <Input v-model="specification.rear_hub.axle_spacing_mm" type="number" min="1" max="250" step="1" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="刹车接口" required>
          <Select v-model="specification.rear_hub.brake_interface" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择刹车接口" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in brakeInterfaceChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条孔数" required>
          <Input v-model="specification.rear_hub.spoke_hole_count" type="number" min="1" max="128" step="1" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="辐条孔位分布" description="已知非均匀孔位时选择对应类型；资料不明可留空。">
          <Select :model-value="specification.rear_hub.spoke_hole_distribution || '__none__'" :disabled="mechanicalFieldsLocked" @update:model-value="specification.rear_hub.spoke_hole_distribution = $event === '__none__' ? '' : String($event)">
            <SelectTrigger class="w-full"><SelectValue placeholder="选填" /></SelectTrigger>
            <SelectContent>
              <SelectItem value="__none__">未提供</SelectItem>
              <SelectItem v-for="choice in spokeHoleDistributionChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条头型" required>
          <Select v-model="specification.rear_hub.spoke_head_style" :disabled="mechanicalFieldsLocked">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择辐条头型" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in spokeHeadStyleChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField label="辐条孔径（mm）"><Input v-model="specification.rear_hub.spoke_hole_diameter_mm" type="number" min="0.01" max="10" step="any" :disabled="mechanicalFieldsLocked" /></AdminFormField>
        <AdminFormField label="驱动接口" required>
          <Select :model-value="specification.rear_hub.drive_interface || '__none__'" :disabled="mechanicalFieldsLocked" @update:model-value="setRearDriveInterface(String($event))">
            <SelectTrigger class="w-full"><SelectValue placeholder="选择驱动接口" /></SelectTrigger>
            <SelectContent><SelectItem v-for="choice in driveInterfaceChoices" :key="choice.value" :value="choice.value">{{ choice.label }}</SelectItem></SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField v-if="specification.rear_hub.drive_interface === 'freehub'" label="塔基" required description="按制造商使用的塔基名称填写。">
          <Input v-model="specification.rear_hub.freehub_body" maxlength="120" placeholder="Shimano HG road" :disabled="mechanicalFieldsLocked" />
        </AdminFormField>
        <AdminFormField label="后花鼓净重（g）" description="不含包装；允许更正制造商重量资料。">
          <Input v-model="specification.rear_hub.weight_g" type="number" min="0.01" step="any" :disabled="locked" />
        </AdminFormField>
      </fieldset>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { HubSalesUnitFormValue, HubVariantSpecificationForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'

const props = withDefaults(defineProps<{
  specification: HubVariantSpecificationForm
  salesUnit: HubSalesUnitFormValue
  persisted?: boolean
  locked?: boolean
}>(), { persisted: false, locked: false })

const axleTypeChoices = [
  { value: 'quick_release', label: '快拆' },
  { value: 'thru_axle', label: '桶轴' },
  { value: 'bolt_on', label: '螺栓固定' },
  { value: 'other', label: '其他' },
]
const brakeInterfaceChoices = [
  { value: '6_bolt', label: '6 螺栓碟刹' },
  { value: 'center_lock', label: 'Center Lock' },
  { value: 'rim_brake', label: '圈刹' },
  { value: 'no_disc_mount', label: '无碟刹安装座' },
  { value: 'other', label: '其他' },
]
const spokeHeadStyleChoices = [
  { value: 'j_bend', label: '弯头 J-bend' },
  { value: 'straight_pull', label: '直拉 Straight-pull' },
  { value: 'other', label: '其他' },
]
const spokeHoleDistributionChoices = [
  { value: 'uniform', label: '均匀分布' },
  { value: 'paired', label: '成对分布' },
  { value: '2-to-1', label: '2:1 分布' },
  { value: 'g3', label: 'G3 分布' },
  { value: 'other', label: '其他非均匀分布' },
]
const driveInterfaceChoices = [
  { value: 'freehub', label: '飞轮塔基' },
  { value: 'freewheel', label: '旋飞' },
  { value: 'fixed', label: '死飞' },
  { value: 'single_speed', label: '单速' },
  { value: 'internal_gear', label: '内变速' },
  { value: 'other', label: '其他' },
]

const mechanicalFieldsLocked = computed(() => props.locked || props.persisted)
const setRearDriveInterface = (value: string): void => {
  if (!props.specification.rear_hub) return
  props.specification.rear_hub.drive_interface = value === '__none__' ? '' : value
  if (value !== 'freehub') props.specification.rear_hub.freehub_body = ''
}
</script>

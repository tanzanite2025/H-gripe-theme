<template>
  <AdminFormSection id="spoke-nipple-product-specification" title="辐条帽产品规格" description="记录制造商可核实的产品事实；未确认的技术字段留空。">
    <div class="grid gap-4 md:grid-cols-3">
      <AdminFormField label="制造商 MPN" description-on-demand description="仅填写制造商明确公布的零件编号。">
        <Input v-model="specification.manufacturer_part_number" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="制造商系列">
        <Input v-model="specification.manufacturer_family" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="材质">
        <Input v-model="specification.material" :disabled="locked" placeholder="例如 brass 或 aluminum" />
      </AdminFormField>
      <AdminFormField label="辐条螺纹规格" description-on-demand description="照制造商标注填写，例如 M2.0。">
        <Input v-model="specification.thread_standard" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="适配辐条线规" description-on-demand description="多个值用逗号分隔。">
        <Input v-model="specification.compatible_spoke_gauges" :disabled="locked" placeholder="例如 14G, 15G" />
      </AdminFormField>
      <AdminFormField label="可选长度（mm）" description-on-demand description="制造商该型号的长度选项，多个值用逗号分隔。">
        <Input v-model="specification.length_options_mm" :disabled="locked" placeholder="例如 12, 14, 16" />
      </AdminFormField>
      <AdminFormField label="轮圈适配方式" description-on-demand description="按制造商规格选择辐条帽位于轮圈内侧或外侧。">
        <Select :model-value="specification.rim_nipple_position || '__unspecified__'" :disabled="locked" @update:model-value="updateRimNipplePosition">
          <SelectTrigger class="w-full"><SelectValue placeholder="未指定" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__unspecified__">未指定</SelectItem>
            <SelectItem value="internal">内置式（辐条帽位于轮圈内侧）</SelectItem>
            <SelectItem value="external">外置式（辐条帽位于轮圈外侧）</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="防松方式" description-on-demand description="按制造商资料选择；没有可靠资料时留空。专有系统的原文可记在制造商宣称中。">
        <Select :model-value="specification.anti_loosening_method || '__unspecified__'" :disabled="locked" @update:model-value="updateAntiLooseningMethod">
          <SelectTrigger class="w-full"><SelectValue placeholder="未指定" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__unspecified__">未指定</SelectItem>
            <SelectItem value="none">厂商明确说明无防松功能</SelectItem>
            <SelectItem value="mechanical_self_locking">机械式自锁结构</SelectItem>
            <SelectItem value="thread_locking_treatment">螺纹锁固处理（如预涂锁固剂）</SelectItem>
            <SelectItem value="manufacturer_specific">厂商专有防松系统</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="帽头类型">
        <Input v-model="specification.head_type" :disabled="locked" placeholder="照制造商标注填写" />
      </AdminFormField>
      <AdminFormField label="驱动接口类型" description-on-demand description="说明辐条帽外侧的形状；配套工具尺寸填写在下一项。">
        <Select :model-value="specification.rim_side_drive_interface || '__unspecified__'" :disabled="locked" @update:model-value="updateRimSideDriveInterface">
          <SelectTrigger class="w-full"><SelectValue placeholder="未指定" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__unspecified__">未指定</SelectItem>
            <SelectItem value="external_hex">外六角</SelectItem>
            <SelectItem value="double_square">双方形</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField label="配套工具尺寸（mm）" description-on-demand description="填写与驱动接口匹配的工具口径，例如 Hexa Nipple Wrench 5.5 mm。">
        <Input v-model="specification.rim_side_tool_size_mm" :disabled="locked" type="number" min="0" step="any" inputmode="decimal" placeholder="例如 5.5" />
      </AdminFormField>
      <AdminFormField label="帽头直径（mm）">
        <Input v-model="specification.head_diameter_mm" :disabled="locked" type="number" min="0" step="any" inputmode="decimal" />
      </AdminFormField>
      <AdminFormField label="表面处理">
        <Input v-model="specification.coating" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="颜色选项" description-on-demand description="多个值用逗号分隔。">
        <Input v-model="specification.color_options" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="制造商选项" class="md:col-span-3">
        <Input v-model="specification.manufacturer_options" :disabled="locked" />
      </AdminFormField>
      <AdminFormField label="制造商说明" class="md:col-span-3">
        <Textarea v-model="specification.manufacturer_description" :disabled="locked" class="min-h-20" />
      </AdminFormField>
      <AdminFormField label="制造商宣称" class="md:col-span-3" description-on-demand description="保留原始厂商表述，不改写为验证结论。">
        <Textarea v-model="specification.manufacturer_claims" :disabled="locked" class="min-h-20" />
      </AdminFormField>
      <AdminFormField label="官方来源 URL" class="md:col-span-3" description-on-demand description="每行或逗号分隔；只填写公开可核验的来源。">
        <Textarea v-model="specification.source_urls" :disabled="locked" class="min-h-20" />
      </AdminFormField>
    </div>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { SpokeNippleProductSpecificationForm } from '@/modules/product/spokeNippleDedicatedProductSpecificationFormValuesAndValidation'

const props = withDefaults(defineProps<{
  specification: SpokeNippleProductSpecificationForm
  locked?: boolean
  error?: string
}>(), {
  locked: false,
  error: '',
})

const specification = toRef(props, 'specification')
const locked = computed(() => props.locked)
const error = computed(() => props.error)

const updateRimNipplePosition = (value: string): void => {
  specification.value.rim_nipple_position = value === 'internal' || value === 'external' ? value : ''
}

const updateAntiLooseningMethod = (value: string): void => {
  specification.value.anti_loosening_method = [
    'none',
    'mechanical_self_locking',
    'thread_locking_treatment',
    'manufacturer_specific',
  ].includes(value) ? value as SpokeNippleProductSpecificationForm['anti_loosening_method'] : ''
}

const updateRimSideDriveInterface = (value: string): void => {
  specification.value.rim_side_drive_interface = ['external_hex', 'double_square'].includes(value)
    ? value as SpokeNippleProductSpecificationForm['rim_side_drive_interface']
    : ''
}
</script>

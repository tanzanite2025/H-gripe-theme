<template>
  <AdminFormSection id="wheelset-product-specification" title="WHEELSET 产品级规格" description="分别记录前轮和后轮的制造商产品事实；没有可靠资料的可选字段留空。">
    <AdminFormField label="适用骑行场景" required description-on-demand class="mb-6 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" description="可多选，按制造商资料或已审核的产品资料选择。">
      <fieldset :disabled="locked" role="group" aria-label="适用骑行场景" class="grid gap-3 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5">
        <label v-for="choice in productRidingUseFormChoices" :key="choice.value" class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors" :class="specification.riding_uses.includes(choice.value) ? 'border-primary/40 bg-primary/10' : 'border-border bg-background hover:bg-muted/60'">
          <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />{{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">（已停用）</span>
        </label>
      </fieldset>
    </AdminFormField>
    <div class="grid gap-x-8 gap-y-6 lg:grid-cols-2">
      <section class="min-w-0 space-y-4 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" aria-labelledby="wheelset-front-wheel-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-front-wheel-heading" class="text-sm font-semibold">前轮</h3>
        </div>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 md:grid-cols-3">
          <AdminFormField label="轮径" required description-on-demand description="填写制造商标注的市场轮径，例如 700C 或 29 in。">
            <Input v-model="specification.front_wheel.wheel_size" maxlength="32" placeholder="700C" />
          </AdminFormField>
          <AdminFormField label="前轮辐条孔数" required description-on-demand description="填写成品前轮的实际辐条孔数，例如 24。">
            <Input v-model="specification.front_wheel.spoke_hole_count" type="number" min="1" max="128" step="1" placeholder="例如 24" />
          </AdminFormField>
          <AdminFormField label="左侧辐条编法" required description-on-demand description="以骑行方向区分左右侧，填写成品前轮各侧的实际辐条编法。">
            <Input v-model="specification.front_wheel.left_side_lacing_pattern" placeholder="例如 2x" />
          </AdminFormField>
          <AdminFormField label="右侧辐条编法" required description-on-demand description="以骑行方向区分左右侧，填写成品前轮各侧的实际辐条编法。">
            <Input v-model="specification.front_wheel.right_side_lacing_pattern" placeholder="例如 radial" />
          </AdminFormField>
          <AdminFormField label="BSD（mm）"><Input v-model="specification.front_wheel.bead_seat_diameter_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="车圈材质"><Input v-model="specification.front_wheel.rim_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="花鼓材质"><Input v-model="specification.front_wheel.hub_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="辐条材质"><Input v-model="specification.front_wheel.spoke_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="制动接口"><Input v-model="specification.front_wheel.brake_interface" maxlength="80" placeholder="Center Lock / 6-bolt / rim brake" /></AdminFormField>
          <AdminFormField label="胎圈结构"><Input v-model="specification.front_wheel.rim_profile" maxlength="80" placeholder="Hooked / Hookless" /></AdminFormField>
          <AdminFormField label="轮胎系统"><Input v-model="specification.front_wheel.tire_system" maxlength="80" placeholder="Clincher / Tubeless / Tubular" /></AdminFormField>
          <AdminFormField label="框高（mm）"><Input v-model="specification.front_wheel.rim_depth_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="内宽（mm）"><Input v-model="specification.front_wheel.rim_internal_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="外宽（mm）"><Input v-model="specification.front_wheel.rim_external_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="辐条类型"><Input v-model="specification.front_wheel.spoke_type" maxlength="120" /></AdminFormField>
          <AdminFormField label="前轮重量（g）"><Input v-model="specification.front_wheel.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="最大胎压（bar）"><Input v-model="specification.front_wheel.max_tire_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
        </fieldset>
      </section>

      <section class="min-w-0 space-y-4 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" aria-labelledby="wheelset-rear-wheel-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-rear-wheel-heading" class="text-sm font-semibold">后轮</h3>
        </div>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 md:grid-cols-3">
          <AdminFormField label="轮径" required description-on-demand description="后轮独立填写；前后轮轮径可以不同。">
            <Input v-model="specification.rear_wheel.wheel_size" maxlength="32" placeholder="700C / 650B / 29 in" />
          </AdminFormField>
          <AdminFormField label="后轮辐条孔数" required description-on-demand description="填写成品后轮的实际辐条孔数，例如 28。">
            <Input v-model="specification.rear_wheel.spoke_hole_count" type="number" min="1" max="128" step="1" placeholder="例如 28" />
          </AdminFormField>
          <AdminFormField label="左侧辐条编法" required description-on-demand description="以骑行方向区分左右侧，填写成品后轮各侧的实际辐条编法。">
            <Input v-model="specification.rear_wheel.left_side_lacing_pattern" placeholder="例如 2x" />
          </AdminFormField>
          <AdminFormField label="右侧辐条编法" required description-on-demand description="以骑行方向区分左右侧，填写成品后轮各侧的实际辐条编法。">
            <Input v-model="specification.rear_wheel.right_side_lacing_pattern" placeholder="例如 2x" />
          </AdminFormField>
          <AdminFormField label="BSD（mm）"><Input v-model="specification.rear_wheel.bead_seat_diameter_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="车圈材质"><Input v-model="specification.rear_wheel.rim_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="花鼓材质"><Input v-model="specification.rear_wheel.hub_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="后花鼓驱动啮合结构" description-on-demand description="按后花鼓内部实际的驱动啮合零件选择。棘轮齿数和塔基接口不是该结构分类。没有制造商资料时可留空。">
            <Select :model-value="specification.rear_hub_drive_mechanism || '__unspecified__'" :disabled="locked" @update:model-value="updateRearHubDriveMechanism">
              <SelectTrigger class="w-full"><SelectValue placeholder="未提供" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__unspecified__">未提供</SelectItem>
                <SelectItem v-for="option in rearHubDriveMechanismOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
          <AdminFormField label="辐条材质"><Input v-model="specification.rear_wheel.spoke_material" maxlength="120" /></AdminFormField>
          <AdminFormField label="制动接口"><Input v-model="specification.rear_wheel.brake_interface" maxlength="80" placeholder="Center Lock / 6-bolt / rim brake" /></AdminFormField>
          <AdminFormField label="胎圈结构"><Input v-model="specification.rear_wheel.rim_profile" maxlength="80" placeholder="Hooked / Hookless" /></AdminFormField>
          <AdminFormField label="轮胎系统"><Input v-model="specification.rear_wheel.tire_system" maxlength="80" placeholder="Clincher / Tubeless / Tubular" /></AdminFormField>
          <AdminFormField label="框高（mm）"><Input v-model="specification.rear_wheel.rim_depth_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="内宽（mm）"><Input v-model="specification.rear_wheel.rim_internal_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="外宽（mm）"><Input v-model="specification.rear_wheel.rim_external_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="塔基"><Input v-model="specification.rear_wheel.freehub_body" maxlength="120" /></AdminFormField>
          <AdminFormField label="辐条类型"><Input v-model="specification.rear_wheel.spoke_type" maxlength="120" /></AdminFormField>
          <AdminFormField label="后轮重量（g）"><Input v-model="specification.rear_wheel.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="最大胎压（bar）"><Input v-model="specification.rear_wheel.max_tire_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
        </fieldset>
      </section>

      <section class="space-y-4 border-t pt-4 lg:col-span-2" aria-labelledby="wheelset-complete-set-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-complete-set-heading" class="text-sm font-semibold">整组资料</h3>
        </div>
        <fieldset :disabled="locked" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <AdminFormField label="整组净重（g）"><Input v-model="specification.net_weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="最大系统重量（kg）"><Input v-model="specification.max_system_weight_kg" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField label="认证" description-on-demand description="多个名称用逗号分隔；只填写已核实的正式认证。">
            <Input v-model="specification.certifications" placeholder="例如 UCI approval" />
          </AdminFormField>
        </fieldset>
      </section>
    </div>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">产品级规格由源语言商品维护。</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import { onMounted, toRef } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES,
  type WheelsetSpecificationForm,
} from '@/modules/product/wheelsetDedicatedProductSpecificationFormValuesAndValidation'
import { refreshProductRidingUseChoices, useProductRidingUseCatalog } from '@/modules/product/productRidingUseCatalog'

const { choices: productRidingUseFormChoices } = useProductRidingUseCatalog()
onMounted(() => { void refreshProductRidingUseChoices().catch(() => undefined) })

const props = withDefaults(defineProps<{
  specification: WheelsetSpecificationForm
  locked?: boolean
  error?: string
}>(), {
  locked: false,
  error: '',
})
const specification = toRef(props, 'specification')

const rearHubDriveMechanismOptions = [
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[0], label: '棘爪式' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[1], label: '齿环棘轮式' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[2], label: 'Sprag 楔块离合式' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[3], label: '其他结构' },
]

const updateRearHubDriveMechanism = (value: string) => {
  specification.value.rear_hub_drive_mechanism = value === '__unspecified__'
    ? ''
    : value as WheelsetSpecificationForm['rear_hub_drive_mechanism']
}
</script>

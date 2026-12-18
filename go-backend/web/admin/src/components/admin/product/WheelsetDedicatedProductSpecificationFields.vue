<template>
  <AdminFormSection id="wheelset-product-specification" :title="t('productManagement.editor.wheelsetSpecification.title')" :description="t('productManagement.editor.wheelsetSpecification.description')">
    <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.ridingUses')" required description-on-demand class="mb-6 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" :description="t('productManagement.editor.wheelsetSpecification.ridingUsesDescription')">
      <fieldset :disabled="locked" role="group" :aria-label="t('productManagement.editor.wheelsetSpecification.ridingUses')" class="grid gap-3 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5">
        <label v-for="choice in productRidingUseFormChoices" :key="choice.value" class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors" :class="specification.riding_uses.includes(choice.value) ? 'border-primary/40 bg-primary/10' : 'border-border bg-background hover:bg-muted/60'">
          <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />{{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">{{ t('productManagement.editor.wheelsetSpecification.disabled') }}</span>
        </label>
      </fieldset>
    </AdminFormField>
    <div class="grid gap-x-8 gap-y-6 lg:grid-cols-2">
      <section class="min-w-0 space-y-4 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" aria-labelledby="wheelset-front-wheel-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-front-wheel-heading" class="text-sm font-semibold">{{ t('productManagement.editor.wheelsetSpecification.frontWheel') }}</h3>
        </div>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 md:grid-cols-3">
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.wheelSize')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.frontWheelSizeDescription')">
            <Input v-model="specification.front_wheel.wheel_size" maxlength="32" :placeholder="t('productManagement.editor.wheelsetSpecification.frontWheelSizePlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.frontSpokeHoleCount')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.frontSpokeHoleCountDescription')">
            <Input v-model="specification.front_wheel.spoke_hole_count" type="number" min="1" max="128" step="1" :placeholder="t('productManagement.editor.wheelsetSpecification.frontSpokeHoleCountPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.leftLacingPattern')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.frontLacingPatternDescription')">
            <Input v-model="specification.front_wheel.left_side_lacing_pattern" :placeholder="t('productManagement.editor.wheelsetSpecification.lacingPatternPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rightLacingPattern')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.frontLacingPatternDescription')">
            <Input v-model="specification.front_wheel.right_side_lacing_pattern" :placeholder="t('productManagement.editor.wheelsetSpecification.radialLacingPatternPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.bsd')"><Input v-model="specification.front_wheel.bead_seat_diameter_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rimMaterial')"><Input v-model="specification.front_wheel.rim_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.hubMaterial')"><Input v-model="specification.front_wheel.hub_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.spokeMaterial')"><Input v-model="specification.front_wheel.spoke_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.brakeInterface')"><Input v-model="specification.front_wheel.brake_interface" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.brakeInterfacePlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.beadStructure')"><Input v-model="specification.front_wheel.rim_profile" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.beadStructurePlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.tireSystem')"><Input v-model="specification.front_wheel.tire_system" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.tireSystemPlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rimDepth')"><Input v-model="specification.front_wheel.rim_depth_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.internalWidth')"><Input v-model="specification.front_wheel.rim_internal_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.externalWidth')"><Input v-model="specification.front_wheel.rim_external_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.spokeType')"><Input v-model="specification.front_wheel.spoke_type" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.frontWheelWeight')"><Input v-model="specification.front_wheel.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.maxTirePressure')"><Input v-model="specification.front_wheel.max_tire_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
        </fieldset>
      </section>

      <section class="min-w-0 space-y-4 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" aria-labelledby="wheelset-rear-wheel-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-rear-wheel-heading" class="text-sm font-semibold">{{ t('productManagement.editor.wheelsetSpecification.rearWheel') }}</h3>
        </div>
        <fieldset :disabled="locked" class="grid min-w-0 gap-4 md:grid-cols-3">
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.wheelSize')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.rearWheelSizeDescription')">
            <Input v-model="specification.rear_wheel.wheel_size" maxlength="32" :placeholder="t('productManagement.editor.wheelsetSpecification.rearWheelSizePlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rearSpokeHoleCount')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.rearSpokeHoleCountDescription')">
            <Input v-model="specification.rear_wheel.spoke_hole_count" type="number" min="1" max="128" step="1" :placeholder="t('productManagement.editor.wheelsetSpecification.rearSpokeHoleCountPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.leftLacingPattern')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.rearLacingPatternDescription')">
            <Input v-model="specification.rear_wheel.left_side_lacing_pattern" :placeholder="t('productManagement.editor.wheelsetSpecification.lacingPatternPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rightLacingPattern')" required description-on-demand :description="t('productManagement.editor.wheelsetSpecification.rearLacingPatternDescription')">
            <Input v-model="specification.rear_wheel.right_side_lacing_pattern" :placeholder="t('productManagement.editor.wheelsetSpecification.lacingPatternPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.bsd')"><Input v-model="specification.rear_wheel.bead_seat_diameter_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rimMaterial')"><Input v-model="specification.rear_wheel.rim_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.hubMaterial')"><Input v-model="specification.rear_wheel.hub_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rearHubDriveMechanism')" description-on-demand :description="t('productManagement.editor.wheelsetSpecification.rearHubDriveMechanismDescription')">
            <Select :model-value="specification.rear_hub_drive_mechanism || '__unspecified__'" :disabled="locked" @update:model-value="updateRearHubDriveMechanism">
              <SelectTrigger class="w-full"><SelectValue :placeholder="t('productManagement.editor.wheelsetSpecification.unspecified')" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__unspecified__">{{ t('productManagement.editor.wheelsetSpecification.unspecified') }}</SelectItem>
                <SelectItem v-for="option in rearHubDriveMechanismOptions" :key="option.value" :value="option.value">
                  {{ t(`productManagement.editor.wheelsetSpecification.driveMechanisms.${option.labelKey}`) }}
                </SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.spokeMaterial')"><Input v-model="specification.rear_wheel.spoke_material" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.brakeInterface')"><Input v-model="specification.rear_wheel.brake_interface" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.brakeInterfacePlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.beadStructure')"><Input v-model="specification.rear_wheel.rim_profile" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.beadStructurePlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.tireSystem')"><Input v-model="specification.rear_wheel.tire_system" maxlength="80" :placeholder="t('productManagement.editor.wheelsetSpecification.tireSystemPlaceholder')" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rimDepth')"><Input v-model="specification.rear_wheel.rim_depth_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.internalWidth')"><Input v-model="specification.rear_wheel.rim_internal_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.externalWidth')"><Input v-model="specification.rear_wheel.rim_external_width_mm" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.freehubBody')"><Input v-model="specification.rear_wheel.freehub_body" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.spokeType')"><Input v-model="specification.rear_wheel.spoke_type" maxlength="120" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.rearWheelWeight')"><Input v-model="specification.rear_wheel.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.maxTirePressure')"><Input v-model="specification.rear_wheel.max_tire_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
        </fieldset>
      </section>

      <section class="space-y-4 border-t pt-4 lg:col-span-2" aria-labelledby="wheelset-complete-set-heading">
        <div class="border-b pb-2">
          <h3 id="wheelset-complete-set-heading" class="text-sm font-semibold">{{ t('productManagement.editor.wheelsetSpecification.completeSet') }}</h3>
        </div>
        <fieldset :disabled="locked" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.completeSetWeight')"><Input v-model="specification.net_weight_g" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.maxSystemWeight')"><Input v-model="specification.max_system_weight_kg" type="number" min="0.01" step="any" /></AdminFormField>
          <AdminFormField :label="t('productManagement.editor.wheelsetSpecification.certifications')" description-on-demand :description="t('productManagement.editor.wheelsetSpecification.certificationsDescription')">
            <Input v-model="specification.certifications" :placeholder="t('productManagement.editor.wheelsetSpecification.certificationsPlaceholder')" />
          </AdminFormField>
        </fieldset>
      </section>
    </div>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">{{ t('productManagement.editor.wheelsetSpecification.locked') }}</p>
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
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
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
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[0], labelKey: 'pawl' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[1], labelKey: 'ratchetRing' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[2], labelKey: 'spragClutch' },
  { value: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[3], labelKey: 'other' },
]

const updateRearHubDriveMechanism = (value: string) => {
  specification.value.rear_hub_drive_mechanism = value === '__unspecified__'
    ? ''
    : value as WheelsetSpecificationForm['rear_hub_drive_mechanism']
}
</script>

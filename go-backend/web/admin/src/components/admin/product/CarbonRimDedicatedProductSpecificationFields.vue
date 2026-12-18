<template>
  <AdminFormSection id="carbon-rim-specifications" :title="t('productManagement.editor.carbonRimSpecification.title')" :description="t('productManagement.editor.carbonRimSpecification.description')">
    <fieldset :disabled="locked" class="grid gap-4 md:grid-cols-3 xl:grid-cols-5">
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.wheelSize')" :required="!draft" description-on-demand :description="t('productManagement.editor.carbonRimSpecification.wheelSizeDescription')">
        <select v-model="specification.wheel_size" :aria-label="t('productManagement.editor.carbonRimSpecification.wheelSize')" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
          <option value="" disabled>{{ t('productManagement.editor.carbonRimSpecification.chooseWheelSize') }}</option>
          <option v-for="choice in carbonRimWheelSizeChoices" :key="choice.value" :value="choice.value">{{ t(`productManagement.editor.carbonRimSpecification.wheelSizes.${choice.value}`) }} · BSD {{ choice.beadSeatDiameterMM }} mm</option>
        </select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.material')" :required="!draft" description-on-demand :description="t('productManagement.editor.carbonRimSpecification.materialDescription')">
        <select v-model="specification.material" :aria-label="t('productManagement.editor.carbonRimSpecification.material')" class="h-10 w-full rounded-lg border bg-background px-3 text-sm"><option value="carbon_fiber">{{ t('productManagement.editor.carbonRimSpecification.carbonFiber') }}</option></select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.materialDetails')" description-on-demand class="xl:col-span-3" :description="t('productManagement.editor.carbonRimSpecification.materialDetailsDescription')"><Input v-model="specification.material_details" :aria-label="t('productManagement.editor.carbonRimSpecification.materialDetails')" maxlength="500" :placeholder="t('productManagement.editor.carbonRimSpecification.materialDetailsPlaceholder')" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.ridingUses')" :required="!draft" description-on-demand class="md:col-span-3 xl:col-span-5 rounded-xl border border-primary/20 bg-primary/[0.035] p-4" :description="t('productManagement.editor.carbonRimSpecification.ridingUsesDescription')">
        <div role="group" :aria-label="t('productManagement.editor.carbonRimSpecification.ridingUses')" class="grid gap-3 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5">
          <label v-for="choice in productRidingUseFormChoices" :key="choice.value" class="flex cursor-pointer items-center gap-2 rounded-md border px-3 py-2 text-sm transition-colors" :class="specification.riding_uses.includes(choice.value) ? 'border-primary/40 bg-primary/10' : 'border-border bg-background hover:bg-muted/60'">
            <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />{{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">{{ t('productManagement.editor.carbonRimSpecification.disabled') }}</span>
          </label>
        </div>
      </AdminFormField>
      <AdminFormField v-for="field in geometryFields" :key="field.key" :label="t(`productManagement.editor.carbonRimSpecification.geometry.${field.label}`)" :required="!draft">
        <Input v-model="specification[field.key]" type="number" min="0.01" step="any" />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.beadStructure')" :required="!draft">
        <select v-model="specification.bead_structure" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
          <option value="" disabled>{{ t('productManagement.editor.carbonRimSpecification.choose') }}</option><option value="hooked">{{ t('productManagement.editor.carbonRimSpecification.hooked') }}</option><option value="hookless">{{ t('productManagement.editor.carbonRimSpecification.hookless') }}</option>
        </select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.tubelessReady')" :required="!draft">
        <select v-model="specification.tubeless_ready" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
          <option :value="null" disabled>{{ t('productManagement.editor.carbonRimSpecification.chooseExplicitly') }}</option><option :value="true">{{ t('productManagement.editor.carbonRimSpecification.yes') }}</option><option :value="false">{{ t('productManagement.editor.carbonRimSpecification.no') }}</option>
        </select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.maxTirePressure')" description-on-demand :description="t('productManagement.editor.carbonRimSpecification.manufacturerValueOptional')"><Input v-model="specification.max_tire_pressure_psi" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.rimTapeRequired')">
        <select v-model="specification.rim_tape_required" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
          <option :value="null">{{ t('productManagement.editor.carbonRimSpecification.unconfirmed') }}</option><option :value="true">{{ t('productManagement.editor.carbonRimSpecification.yes') }}</option><option :value="false">{{ t('productManagement.editor.carbonRimSpecification.no') }}</option>
        </select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.valveHoleDiameter')"><Input v-model="specification.valve_hole_diameter_mm" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.asymmetricOffset')" description-on-demand :description="t('productManagement.editor.carbonRimSpecification.asymmetricOffsetDescription')"><Input v-model="specification.asymmetric_offset_mm" type="number" min="0" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonRimSpecification.technicalNotes')" description-on-demand class="md:col-span-3 xl:col-span-5" :description="t('productManagement.editor.carbonRimSpecification.technicalNotesDescription')">
        <Textarea v-model="specification.technical_notes" maxlength="4000" />
      </AdminFormField>
    </fieldset>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">{{ t('productManagement.editor.carbonRimSpecification.locked') }}</p>
    <p v-else-if="draft" class="mt-3 text-sm text-muted-foreground">{{ t('productManagement.editor.carbonRimSpecification.draftNote') }}</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { onMounted, toRefs } from 'vue'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { CarbonRimSpecificationForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'
import { carbonRimWheelSizeChoices } from '@/modules/product/carbonRimWheelSizeFormChoices'
import { refreshProductRidingUseChoices, useProductRidingUseCatalog } from '@/modules/product/productRidingUseCatalog'
import { useAdminI18n } from '@/i18n'
const { choices: productRidingUseFormChoices } = useProductRidingUseCatalog()
const { t } = useAdminI18n()
onMounted(() => { void refreshProductRidingUseChoices().catch(() => undefined) })
const props = defineProps<{ specification: CarbonRimSpecificationForm; locked?: boolean; draft?: boolean; error?: string }>()
const { draft } = toRefs(props)
const geometryFields = [
  { key: 'bead_seat_diameter_mm', label: 'beadSeatDiameter' },
  { key: 'depth_mm', label: 'depth' },
  { key: 'internal_width_mm', label: 'internalWidth' },
  { key: 'external_width_mm', label: 'externalWidth' },
] as const
</script>

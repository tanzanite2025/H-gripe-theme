<template>
  <fieldset :disabled="locked" class="contents">
    <AdminFormField class="col-start-1" :label="t('productManagement.editor.carbonRimVariantSpecification.spokeHoleCount')" :required="!draft"><Input v-model="specification.spoke_hole_count" :disabled="persisted" type="number" min="1" max="128" step="1" /></AdminFormField>
    <AdminFormField :label="t('productManagement.editor.carbonRimVariantSpecification.drillingPattern')" :required="!draft">
      <select v-model="specification.drilling_pattern" class="h-10 w-full rounded-lg border bg-background px-3 text-sm">
        <option value="" disabled>{{ t('productManagement.editor.carbonRimVariantSpecification.choose') }}</option><option value="uniform">{{ t('productManagement.editor.carbonRimVariantSpecification.uniform') }}</option><option value="2-to-1">{{ t('productManagement.editor.carbonRimVariantSpecification.twoToOne') }}</option><option value="g3">{{ t('productManagement.editor.carbonRimVariantSpecification.g3') }}</option>
      </select>
    </AdminFormField>
    <AdminFormField :label="t('productManagement.editor.carbonRimVariantSpecification.finish')" :required="!draft" description-on-demand :description="t('productManagement.editor.carbonRimVariantSpecification.finishDescription')">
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
    <AdminFormField :label="t('productManagement.editor.carbonRimVariantSpecification.decal')" description-on-demand :description="t('productManagement.editor.carbonRimVariantSpecification.decalDescription')">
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
    <AdminFormField :label="t('productManagement.editor.carbonRimVariantSpecification.erd')"><Input v-model="specification.erd_mm" type="number" min="0.01" step="any" /></AdminFormField>
    <AdminFormField :label="t('productManagement.editor.carbonRimVariantSpecification.erdMeasurementNotes')" description-on-demand :description="t('productManagement.editor.carbonRimVariantSpecification.erdDescription')"><Input v-model="specification.erd_measurement_notes" maxlength="1000" /></AdminFormField>
  </fieldset>
</template>

<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Input } from '@/components/ui/input'
import CarbonRimSalesVariantOptionPickerDialog from './CarbonRimSalesVariantOptionPickerDialog.vue'
import type { CarbonRimSelectableOptionForm, CarbonRimVariantSpecificationForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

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

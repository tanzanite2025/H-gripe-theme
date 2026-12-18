<template>
  <AdminFormSection
    id="carbon-spoke-specifications"
    :title="t('productManagement.editor.carbonSpokeSpecification.title')"
    :description="t('productManagement.editor.carbonSpokeSpecification.description')"
  >
    <fieldset :disabled="locked" class="grid gap-4 md:grid-cols-3">
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.bodyMaterial')">
        <Input :model-value="t('productManagement.editor.carbonSpokeSpecification.carbonFiber')" :aria-label="t('productManagement.editor.carbonSpokeSpecification.bodyMaterial')" readonly />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.length')" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.lengthDescription')">
        <Input
          :model-value="specification.length_mm ?? ''"
          :aria-label="t('productManagement.editor.carbonSpokeSpecification.length')"
          type="number"
          step="any"
          @update:model-value="specification.length_mm = $event"
        />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.midsectionProfile')" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.midsectionProfileDescription')">
        <Select
          :model-value="specification.midsection_profile || 'unspecified'"
          :disabled="locked"
          @update:model-value="specification.midsection_profile = carbonSpokeMidsectionProfileChoices.find(choice => choice.value === $event)?.value ?? ''"
        >
          <SelectTrigger :aria-label="t('productManagement.editor.carbonSpokeSpecification.midsectionProfile')" class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="unspecified">{{ t('productManagement.editor.carbonSpokeSpecification.unspecified') }}</SelectItem>
            <SelectItem v-for="choice in carbonSpokeMidsectionProfileChoices" :key="choice.value" :value="choice.value">
              {{ t(`productManagement.editor.carbonSpokeSpecification.midsectionProfiles.${choice.value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField v-for="field in carbonSpokeMidsectionMeasurementFields" :key="field.key" :label="t(`productManagement.editor.carbonSpokeSpecification.measurements.${field.key}`)" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.midsectionMeasurementDescription')">
        <Input
          :model-value="specification[field.key] ?? ''"
          :aria-label="t(`productManagement.editor.carbonSpokeSpecification.measurements.${field.key}`)"
          type="number"
          step="any"
          @update:model-value="specification[field.key] = $event"
        />
      </AdminFormField>
      <template v-for="end in carbonSpokeEndFittingFields" :key="end.key">
        <AdminFormField :label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.interface`)" description-on-demand :description="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.interfaceDescription`)">
          <Input
            v-model="specification[end.interfaceKey]"
            :aria-label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.interface`)"
            :placeholder="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.interfacePlaceholder`)"
            maxlength="160"
          />
        </AdminFormField>
        <AdminFormField :label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.material`)" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.endMaterialDescription')">
          <Select
            :model-value="specification[end.materialKey] || 'unspecified'"
            :disabled="locked"
            @update:model-value="specification[end.materialKey] = carbonSpokeEndFittingMaterialChoices.find(choice => choice.value === $event)?.value ?? ''"
          >
            <SelectTrigger :aria-label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.material`)" class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="unspecified">{{ t('productManagement.editor.carbonSpokeSpecification.unspecified') }}</SelectItem>
              <SelectItem v-for="choice in carbonSpokeEndFittingMaterialChoices" :key="choice.value" :value="choice.value">
                {{ t(`productManagement.editor.carbonSpokeSpecification.materials.${choice.value}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField :label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.materialDetails`)" :required="specification[end.materialKey] === 'other'" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.otherMaterialDescription')">
          <Input
            v-model="specification[end.materialDetailKey]"
            :aria-label="t(`productManagement.editor.carbonSpokeSpecification.ends.${end.key}.materialDetails`)"
            :placeholder="t('productManagement.editor.carbonSpokeSpecification.materialDetailsPlaceholder')"
            maxlength="160"
          />
        </AdminFormField>
      </template>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.hubCompatibility')" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.hubCompatibilityDescription')">
        <Select
          :model-value="specification.hub_compatibility || 'unspecified'"
          :disabled="locked"
          @update:model-value="specification.hub_compatibility = carbonSpokeHubCompatibilityChoices.find(choice => choice.value === $event)?.value ?? ''"
        >
          <SelectTrigger :aria-label="t('productManagement.editor.carbonSpokeSpecification.hubCompatibility')" class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="unspecified">{{ t('productManagement.editor.carbonSpokeSpecification.unspecified') }}</SelectItem>
            <SelectItem v-for="choice in carbonSpokeHubCompatibilityChoices" :key="choice.value" :value="choice.value">
              {{ t(`productManagement.editor.carbonSpokeSpecification.hubCompatibilityOptions.${choice.value}`) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.hubCompatibilityNotes')" class="md:col-span-2" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.hubCompatibilityNotesDescription')">
        <Input
          v-model="specification.hub_compatibility_notes"
          :aria-label="t('productManagement.editor.carbonSpokeSpecification.hubCompatibilityNotes')"
          :placeholder="t('productManagement.editor.carbonSpokeSpecification.hubCompatibilityNotesPlaceholder')"
          maxlength="500"
        />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.netWeight')" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.netWeightDescription')">
        <Input
          :model-value="specification.net_weight_grams ?? ''"
          :aria-label="t('productManagement.editor.carbonSpokeSpecification.netWeight')"
          type="number"
          step="any"
          @update:model-value="specification.net_weight_grams = $event"
        />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.carbonSpokeSpecification.technicalNotes')" class="md:col-span-2" description-on-demand :description="t('productManagement.editor.carbonSpokeSpecification.technicalNotesDescription')">
        <Textarea v-model="specification.technical_notes" :aria-label="t('productManagement.editor.carbonSpokeSpecification.technicalNotes')" maxlength="1000" />
      </AdminFormField>
    </fieldset>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">{{ t('productManagement.editor.carbonSpokeSpecification.locked') }}</p>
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
import { useAdminI18n } from '@/i18n'

defineProps<{ specification: CarbonSpokeProductSpecificationForm; locked?: boolean; error?: string }>()
const { t } = useAdminI18n()

const carbonSpokeEndFittingFields = [
  {
    key: 'hub',
    interfaceKey: 'hub_end_interface',
    materialKey: 'hub_end_material',
    materialDetailKey: 'hub_end_material_detail',
  },
  {
    key: 'rim',
    interfaceKey: 'rim_end_interface',
    materialKey: 'rim_end_material',
    materialDetailKey: 'rim_end_material_detail',
  },
] as const
</script>

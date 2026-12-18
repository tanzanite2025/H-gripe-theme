<template>
  <AdminFormSection id="bicycle-tire-specifications" :title="t('productManagement.editor.bicycleTireSpecification.title')" :description="t('productManagement.editor.bicycleTireSpecification.description')">
    <div class="mb-4 rounded-lg border border-primary/20 bg-primary/5 p-3">
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.catalogModel')">
        <Select
          :model-value="selectedArticleNo || '__none__'"
          :disabled="locked || catalogLoading || catalogItems.length === 0"
          @update:model-value="emit('catalog-model-select', String($event))"
        >
          <SelectTrigger class="w-full"><SelectValue :placeholder="catalogLoading ? t('productManagement.editor.bicycleTireSpecification.catalogLoading') : t('productManagement.editor.bicycleTireSpecification.catalogPlaceholder')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">{{ t('productManagement.editor.bicycleTireSpecification.noCatalog') }}</SelectItem>
            <SelectItem v-for="item in catalogItems" :key="item.article_no" :value="item.article_no">
              {{ item.model_name }} · {{ item.etrto }} · {{ item.article_no }}{{ item.product_exists ? t('productManagement.editor.bicycleTireSpecification.productExists') : '' }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <p v-if="catalogLoading" class="mt-2 text-[14px] text-muted-foreground">{{ t('productManagement.editor.bicycleTireSpecification.catalogLoadingHelp') }}</p>
      <p v-else-if="catalogError" class="mt-2 flex items-center gap-2 text-[14px] text-destructive">
        {{ catalogError }}
        <Button type="button" variant="link" size="sm" class="h-auto p-0" @click="emit('retry-catalog')">{{ t('common.retry') }}</Button>
      </p>
      <p v-else-if="catalogItems.length === 0" class="mt-2 text-[14px] text-muted-foreground">{{ t('productManagement.editor.bicycleTireSpecification.catalogUnavailableHelp') }}</p>
      <p v-else class="mt-2 text-[14px] text-muted-foreground">{{ t('productManagement.editor.bicycleTireSpecification.catalogSelectionHelp') }}</p>
    </div>
    <fieldset :disabled="locked" class="grid gap-4 md:grid-cols-3">
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.articleNumber')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.articleNumberDescription')"><Input v-model="specification.article_no" maxlength="70" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.etrto')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.etrtoDescription')"><Input v-model="specification.etrto" maxlength="32" :placeholder="t('productManagement.editor.bicycleTireSpecification.etrtoPlaceholder')" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.inchDesignation')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.inchDesignationDescription')"><Input v-model="specification.inch_designation" maxlength="32" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.ridingUses')" description-on-demand class="md:col-span-3" :description="t('productManagement.editor.bicycleTireSpecification.ridingUsesDescription')">
        <div role="group" :aria-label="t('productManagement.editor.bicycleTireSpecification.ridingUses')" class="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
          <label v-for="choice in ridingUseChoices" :key="choice.value" class="flex items-center gap-2 rounded-md border px-3 py-2 text-sm">
            <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />
            {{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">{{ t('productManagement.editor.bicycleTireSpecification.disabled') }}</span>
          </label>
        </div>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.weight')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.weightDescription')"><Input v-model="specification.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.versionLabel')"><Input v-model="specification.version_label" maxlength="120" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.compound')"><Input v-model="specification.compound" maxlength="120" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.color')"><Input v-model="specification.color" maxlength="120" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.bead')"><Input v-model="specification.bead" maxlength="64" :placeholder="t('productManagement.editor.bicycleTireSpecification.beadPlaceholder')" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.ebikeRating')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.ebikeRatingDescription')"><Input v-model="specification.e_bike_rating" maxlength="64" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.epi')"><Input v-model="specification.epi" type="number" min="1" step="1" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.load')" description-on-demand :description="t('productManagement.editor.bicycleTireSpecification.loadDescription')"><Input v-model="specification.load_kg" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.seal')"><Input v-model="specification.seal" maxlength="120" :placeholder="t('productManagement.editor.bicycleTireSpecification.sealPlaceholder')" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.tread')"><Input v-model="specification.tread" maxlength="120" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.minPressureBar')"><Input v-model="specification.min_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.maxPressureBar')"><Input v-model="specification.max_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.minPressurePsi')"><Input v-model="specification.min_pressure_psi" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField :label="t('productManagement.editor.bicycleTireSpecification.maxPressurePsi')"><Input v-model="specification.max_pressure_psi" type="number" min="0.01" step="any" /></AdminFormField>
    </fieldset>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">{{ t('productManagement.editor.bicycleTireSpecification.locked') }}</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { SchwalbeTireCatalogItem } from '@/api/schwalbeTireCatalog'
import type { BicycleTireSpecificationForm } from '@/modules/product/bicycleTireDedicatedSpecificationFormValuesAndValidation'
import { useProductRidingUseCatalog } from '@/modules/product/productRidingUseCatalog'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const { choices: ridingUseChoices } = useProductRidingUseCatalog()

withDefaults(defineProps<{
  specification: BicycleTireSpecificationForm
  locked?: boolean
  error?: string
  catalogItems?: SchwalbeTireCatalogItem[]
  catalogLoading?: boolean
  catalogError?: string
  selectedArticleNo?: string
}>(), {
  locked: false,
  catalogItems: () => [],
  catalogLoading: false,
  catalogError: '',
  selectedArticleNo: '',
})
const emit = defineEmits<{ 'catalog-model-select': [articleNo: string]; 'retry-catalog': [] }>()
</script>

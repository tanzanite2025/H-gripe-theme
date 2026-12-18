<template>
  <Dialog :open="open" @update:open="requestCarbonSpokeProductEditorOpenChange">
    <DialogContent
      size="full"
      mobile-height="available"
      data-carbon-spoke-product-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleCarbonSpokeEditorOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="emit('submit')">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? t('productManagement.editor.carbonSpoke.createTitle') : t('productManagement.editor.carbonSpoke.editTitle') }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField :label="t('productManagement.editor.productCategory')" inline required :error="errors.product_category_id">
            <Input :model-value="carbonSpokeSystemCategoryDisplayPath" class="truncate" disabled />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.locale')" inline required :error="errors.locale">
            <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" :locked-title="t('productManagement.editor.localeLocked')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.baseCurrency')" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <ProductEditorStepNavigation :steps="carbonSpokeEditorSteps" :active-step-id="activeStepId" :disabled="submitting" @select-step="selectProductEditorStep" />

        <div ref="scrollContainer" class="min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]" @wheel.stop @touchmove.stop>
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ localizedFormError(key, message) }}</p>
          </div>

          <AdminFormSection v-if="activeStepId === 'product-details'" id="carbon-spoke-basic-information" tabindex="-1" :title="t('productManagement.editor.basicInformation')">
            <div class="grid gap-4 lg:grid-cols-4">
              <AdminFormField :label="t('productManagement.editor.productName')" required :error="errors.name">
                <Input v-model="form.name" :placeholder="t('productManagement.editor.productNamePlaceholder')" @input="emit('clear-error', 'name')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.brand')">
                <Select :model-value="brandSelectValue" @update:model-value="emit('product-brand-select', $event)">
                  <SelectTrigger class="w-full"><SelectValue :placeholder="t('productManagement.editor.brandNone')" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">{{ t('productManagement.editor.brandNone') }}</SelectItem>
                    <SelectItem v-for="brand in brands" :key="brand.id" :value="String(brand.id)" :disabled="brand.is_enabled === false && String(form.brand_id) !== String(brand.id)">
                      {{ brand.name }}{{ brand.is_enabled === false ? t('productManagement.editor.disabledOption') : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.model')" required :error="carbonSpokeModelValidationError">
                <Input v-model="productModel" maxlength="160" :disabled="Boolean(form.parent_id)" :placeholder="t('productManagement.editor.carbonSpoke.modelPlaceholder')" @input="emit('clear-error', 'carbon_spoke_specification')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.slug')" required :error="errors.slug">
                <Input v-model="form.slug" :placeholder="t('productManagement.editor.carbonSpoke.slugPlaceholder')" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.shortDescription')" class="lg:col-span-4">
                <Textarea v-model="form.short_description" class="min-h-20" :placeholder="t('productManagement.editor.shortDescriptionPlaceholder')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.detailedDescription')" class="lg:col-span-4" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="emit('clear-error', 'description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <CarbonSpokeDedicatedProductSpecificationFields
            v-if="activeStepId === 'product-specification' && form.carbon_spoke_specification"
            tabindex="-1"
            :specification="form.carbon_spoke_specification"
            :locked="Boolean(form.parent_id)"
            :error="localizedCarbonSpokeSpecificationError"
          />

          <ProductCustomsSection
            v-if="activeStepId === 'customs-information'"
            id="carbon-spoke-customs-information"
            tabindex="-1"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit', $event)"
            @clear-error="emit('clear-error', $event)"
          />

          <AdminFormSection v-if="activeStepId === 'sales-variants'" id="carbon-spoke-sales-variants" tabindex="-1" :title="t('productManagement.editor.carbonSpoke.salesVariantsTitle')" :description="t('productManagement.editor.carbonSpoke.salesVariantsDescription')">
            <div class="min-w-0 rounded-md border">
              <ProductVariantEditor
                :supplier-cost-visible="supplierCostVisible"
                :supplier-cost-can-edit="supplierCostCanEdit"
                :supplier-cost-loading="supplierCostLoading"
                :supplier-cost-saving="supplierCostSaving"
                :supplier-cost-pending="supplierCostPending"
                :supplier-cost-error="supplierCostError"
                :supplier-cost-last-saved-at="supplierCostLastSavedAt"
                :supplier-cost-drafts="supplierCostDrafts"
                :currency="form.currency"
                :variants="form.variants"
                :default-index="defaultVariantIndex"
                :shipping-templates="shippingTemplates"
                class="min-w-0 p-3"
                @add="emit('add-variant')"
                @remove="emit('remove-variant', $event)"
                @set-default="emit('set-default-variant', $event)"
                @set-active="(...args) => emit('set-variant-active', ...args)"
                @retry-supplier-cost="emit('retry-supplier-cost')"
              />
            </div>
            <p v-if="errors.variants" class="mt-2 text-sm font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeStepId === 'media'"
            id="carbon-spoke-media-section"
            tabindex="-1"
            :media-items="form.media"
            :variants="form.variants"
            :uploading="uploadingMedia"
            :error="errors.media"
            @upload="(...args) => emit('upload-media', ...args)"
            @add-url="emit('add-media-url', $event)"
            @clear-error="emit('clear-error', 'media')"
            @set-primary="emit('set-primary-media', $event)"
            @move="(...args) => emit('move-media', ...args)"
            @remove="emit('remove-media', $event)"
          />

          <ProductPublishingSection
            v-if="activeStepId === 'publishing'"
            id-prefix="carbon-spoke"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            :description="t('productManagement.editor.carbonSpoke.publishingDescription')"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />
        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 border-t px-5 py-4">
          <Button type="button" variant="outline" @click="requestCarbonSpokeProductEditorOpenChange(false)">{{ t('productManagement.editor.cancel') }}</Button>
          <Button v-if="activeStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">{{ t('productManagement.editor.previousStep') }}</Button>
          <Button v-if="activeStepIndex < carbonSpokeEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">{{ t('productManagement.editor.nextStep') }}</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? t('productManagement.editor.handleCostBeforeSaving') : submitting ? t('productManagement.editor.saving') : mode === 'create' ? t('productManagement.editor.carbonSpoke.createButton') : t('productManagement.editor.carbonSpoke.saveButton') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef, watch } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import ProductEditorStepNavigation from '@/components/admin/product/ProductEditorStepNavigation.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductVariantEditor from '@/components/admin/product/ProductVariantEditor.vue'
import CarbonSpokeDedicatedProductSpecificationFields from '@/components/admin/product/CarbonSpokeDedicatedProductSpecificationFields.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { ProductMediaType, ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import type { CarbonSpokeDedicatedProductEditorForm } from '@/modules/product/carbonSpokeDedicatedProductEditorTypes'
import { useAdminI18n } from '@/i18n'

interface ProductBrandRecord {
  id: number | string
  name: string
  is_enabled?: boolean
}

interface ProductInformationTemplateRecord {
  id: number | string
  name: string
  locale?: string
  is_enabled?: boolean
}

interface CustomsClassificationRecord {
  id: number
  name: string
  hs_code: string
  cn_code?: string
  country_of_origin?: string
  customs_description?: string
  verified_at?: string | null
  review_due_at?: string | null
  status?: string
}

interface LanguageOption {
  value: string
  label: string
}

const { t } = useAdminI18n()
const carbonSpokeEditorSteps = computed(() => [
  { id: 'product-details', label: t('productManagement.editor.steps.productDetails'), errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'], matchesError: (currentErrors: Record<string, string>) => Boolean(currentErrors.carbon_spoke_specification && /碳纤维辐条型号/.test(currentErrors.carbon_spoke_specification)) },
  { id: 'product-specification', label: t('productManagement.editor.carbonSpoke.specificationStep'), errorKeys: ['carbon_spoke_specification'] },
  { id: 'customs-information', label: t('productManagement.editor.steps.customsInformation'), errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: t('productManagement.editor.steps.salesVariants'), errorKeys: ['variants'] },
  { id: 'media', label: t('productManagement.editor.steps.media'), errorKeys: ['media'] },
  { id: 'publishing', label: t('productManagement.editor.steps.publishing'), errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
])

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  saveRevision?: number
  submitting?: boolean
  form: CarbonSpokeDedicatedProductEditorForm
  errors?: Record<string, string>
  carbonSpokeSystemCategoryDisplayPath: string
  brandSelectValue: string
  brands?: ProductBrandRecord[]
  shippingTemplates?: ShippingTemplateRecord[]
  afterSalesTemplates?: ProductInformationTemplateRecord[]
  packagingTemplates?: ProductInformationTemplateRecord[]
  customsClassifications?: CustomsClassificationRecord[]
  languageOptions?: LanguageOption[]
  defaultVariantIndex?: number
  uploadingMedia?: boolean
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
  supplierCostLoading?: boolean
  supplierCostSaving?: boolean
  supplierCostPending?: boolean
  supplierCostError?: string
  supplierCostLastSavedAt?: string
  supplierCostDrafts?: ProductSupplierCostProfitDraft[]
}>(), {
  open: false,
  mode: 'create',
  submitting: false,
  errors: () => ({}),
  brands: () => [],
  shippingTemplates: () => [],
  afterSalesTemplates: () => [],
  packagingTemplates: () => [],
  customsClassifications: () => [],
  languageOptions: () => [],
  defaultVariantIndex: 0,
  uploadingMedia: false,
  supplierCostVisible: false,
  supplierCostCanEdit: false,
  supplierCostLoading: false,
  supplierCostSaving: false,
  supplierCostPending: false,
  supplierCostError: '',
  supplierCostLastSavedAt: '',
  supplierCostDrafts: () => [],
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'submit'): void
  (event: 'clear-error', field: string): void
  (event: 'product-brand-select', value: unknown): void
  (event: 'product-information-template-select', field: 'after_sales_template_id' | 'packaging_template_id', value: unknown): void
  (event: 'customs-classification-select', value: unknown): void
  (event: 'customs-classification-manual-edit', field: string): void
  (event: 'add-variant'): void
  (event: 'remove-variant', index: number): void
  (event: 'set-default-variant', index: number): void
  (event: 'set-variant-active', index: number, active: boolean): void
  (event: 'upload-media', value: Event, mediaType: ProductMediaType): void
  (event: 'add-media-url', mediaType: ProductMediaType): void
  (event: 'set-primary-media', index: number): void
  (event: 'move-media', index: number, direction: -1 | 1): void
  (event: 'remove-media', index: number): void
  (event: 'retry-supplier-cost'): void
}>()

const productModel = computed({
  get: () => props.form.carbon_spoke_specification?.model || '',
  set: (value: string) => {
    if (props.form.carbon_spoke_specification) props.form.carbon_spoke_specification.model = value
  },
})
const carbonSpokeModelValidationError = computed(() => {
  const specificationError = props.errors.carbon_spoke_specification || ''
  return /请填写碳纤维辐条型号/.test(specificationError) ? t('productManagement.editor.carbonSpokeSpecification.errors.modelRequired') : ''
})
const localizedCarbonSpokeSpecificationError = computed(() => localizeCarbonSpokeSpecificationError(props.errors.carbon_spoke_specification || ''))

function localizeCarbonSpokeSpecificationError(message: string): string {
  if (message === '请填写碳纤维辐条型号') return t('productManagement.editor.carbonSpokeSpecification.errors.modelRequired')
  if (message === '请填写花鼓端接头的具体材质') return t('productManagement.editor.carbonSpokeSpecification.errors.hubEndMaterialRequired')
  if (message === '请填写轮圈端接头的具体材质') return t('productManagement.editor.carbonSpokeSpecification.errors.rimEndMaterialRequired')

  const positiveMeasurementError = message.match(/^(.+)必须大于 0$/)
  if (positiveMeasurementError) {
    const fieldKeys: Record<string, string> = {
      '辐条长度（mm）': 'length_mm',
      '中段截面宽度（mm）': 'body_width_mm',
      '中段截面厚度（mm）': 'body_thickness_mm',
      '单支净重（g）': 'net_weight_grams',
    }
    const fieldKey = fieldKeys[positiveMeasurementError[1]]
    if (fieldKey) {
      const field = t(`productManagement.editor.carbonSpokeSpecification.measurements.${fieldKey}`)
      return t('productManagement.editor.carbonSpokeSpecification.errors.measurementMustBePositive', { field })
    }
  }

  return message
}

const localizedFormError = (key: string, message: string): string => (
  key === 'carbon_spoke_specification' ? localizeCarbonSpokeSpecificationError(message) : message
)
const scrollContainer = ref<HTMLElement | null>(null)
const initialFormSnapshot = ref('')
const {
  activeStepId,
  activeStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: carbonSpokeEditorSteps,
  open: toRef(props, 'open'),
  errors: toRef(props, 'errors'),
  scrollContainer,
})

watch(() => props.open, async (open) => {
  if (!open) return
  await nextTick()
  initialFormSnapshot.value = JSON.stringify(props.form)
})
watch(() => props.saveRevision, async (saveRevision) => {
  if (!props.open || !saveRevision) return
  await nextTick()
  initialFormSnapshot.value = JSON.stringify(props.form)
}, { flush: 'post' })

const handleCarbonSpokeEditorOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })))
}

const requestCarbonSpokeProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  if (!open && initialFormSnapshot.value !== JSON.stringify(props.form) && !window.confirm(t('productManagement.editor.carbonSpoke.unsavedChangesConfirm'))) return
  emit('update:open', open)
}
</script>

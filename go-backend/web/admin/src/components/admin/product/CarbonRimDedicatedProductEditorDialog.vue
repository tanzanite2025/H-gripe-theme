<template>
  <Dialog :open="open" @update:open="requestCarbonRimProductEditorOpenChange">
    <DialogContent
      size="full"
      mobile-height="available"
      data-carbon-rim-product-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleCarbonRimEditorOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="emit('submit')">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? t('productManagement.editor.carbonRim.createTitle') : t('productManagement.editor.carbonRim.editTitle') }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField :label="t('productManagement.editor.productCategory')" inline required :error="errors.product_category_id">
            <Input :model-value="carbonRimSystemCategoryDisplayPath" class="truncate" disabled />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.locale')" inline required :error="errors.locale">
            <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" :locked-title="t('productManagement.editor.localeLocked')" />
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.baseCurrency')" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <ProductEditorStepNavigation :steps="carbonRimEditorSteps" :active-step-id="activeStepId" :disabled="submitting" @select-step="selectProductEditorStep" />

        <div ref="scrollContainer" class="min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]" @wheel.stop @touchmove.stop>
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ message }}</p>
          </div>

          <AdminFormSection v-if="activeStepId === 'product-details'" id="carbon-rim-basic-information" tabindex="-1" :title="t('productManagement.editor.basicInformation')">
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
              <AdminFormField :label="t('productManagement.editor.model')" required :error="carbonRimModelValidationError">
                <Input v-model="productModel" maxlength="120" :disabled="Boolean(form.parent_id)" :placeholder="t('productManagement.editor.carbonRim.manufacturerModelPlaceholder')" @input="emit('clear-error', 'carbon_rim_specification')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.slug')" required :error="errors.slug">
                <Input v-model="form.slug" :placeholder="t('productManagement.editor.carbonRim.slugPlaceholder')" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.shortDescription')" class="lg:col-span-4">
                <Textarea v-model="form.short_description" class="min-h-20" :placeholder="t('productManagement.editor.shortDescriptionPlaceholder')" />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.detailedDescription')" class="lg:col-span-4" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="emit('clear-error', 'description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <CarbonRimDedicatedProductSpecificationFields
            v-if="activeStepId === 'rim-specification' && form.carbon_rim_specification"
            tabindex="-1"
            :specification="form.carbon_rim_specification"
            :locked="Boolean(form.parent_id)"
            :draft="form.status === 'inactive'"
            :error="errors.carbon_rim_specification"
          />

          <ProductCustomsSection
            v-if="activeStepId === 'customs-information'"
            id="carbon-rim-customs-information"
            tabindex="-1"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit', $event)"
            @clear-error="emit('clear-error', $event)"
          />

          <AdminFormSection v-if="activeStepId === 'sales-variants'" id="carbon-rim-sales-variants" :title="t('productManagement.editor.carbonRim.salesVariantsTitle')" :description="t('productManagement.editor.carbonRim.salesVariantsDescription')">
            <CarbonRimDedicatedProductSalesVariantEditor
              :draft="form.status === 'inactive'"
              :engineering-facts-locked="Boolean(form.parent_id)"
              :supplier-cost-visible="supplierCostVisible"
              :supplier-cost-can-edit="supplierCostCanEdit"
              :supplier-cost-loading="supplierCostLoading"
              :supplier-cost-saving="supplierCostSaving"
              :supplier-cost-pending="supplierCostPending"
              :supplier-cost-error="supplierCostError"
              :supplier-cost-last-saved-at="supplierCostLastSavedAt"
              :supplier-cost-drafts="supplierCostDrafts"
              :finish-options="form.carbon_rim_specification?.finish_options || []"
              :decal-options="form.carbon_rim_specification?.decal_options || []"
              :product-status="form.status"
              :can-add-variants="!form.parent_id"
              :currency="form.currency"
              :variants="form.variants"
              :default-index="defaultVariantIndex"
              :shipping-templates="shippingTemplates"
              class="min-w-0 rounded-lg border p-3"
              @add="emit('add-variant')"
              @remove="emit('remove-variant', $event)"
              @set-default="emit('set-default-variant', $event)"
              @set-active="(...args) => emit('set-variant-active', ...args)"
              @retry-supplier-cost="emit('retry-supplier-cost')"
              @apply-excel-import="applyCarbonRimExcelImport"
            />
            <p v-if="errors.variants" class="mt-2 text-sm font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeStepId === 'media'"
            id="carbon-rim-media-section"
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
            id-prefix="carbon-rim"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            :description="t('productManagement.editor.carbonRim.publishingDescription')"
            :notice="t('productManagement.editor.publishingNotice')"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />

          <div v-if="activeStepId === 'publishing'" class="border-t py-2 text-sm text-muted-foreground">
            {{ t('productManagement.editor.carbonRim.summary', { model: form.carbon_rim_specification?.model || t('productManagement.editor.carbonRim.modelNotEntered'), variants: form.variants.length, media: form.media.length }) }}
          </div>
        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 border-t px-5 py-4">
          <Button type="button" variant="outline" @click="requestCarbonRimProductEditorOpenChange(false)">{{ t('productManagement.editor.cancel') }}</Button>
          <Button v-if="activeStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">{{ t('productManagement.editor.previousStep') }}</Button>
          <Button v-if="activeStepIndex < carbonRimEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">{{ t('productManagement.editor.nextStep') }}</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? t('productManagement.editor.handleCostBeforeSaving') : submitting ? t('productManagement.editor.saving') : mode === 'create' ? t('productManagement.editor.carbonRim.createButton') : t('productManagement.editor.carbonRim.saveButton') }}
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
import CarbonRimDedicatedProductSpecificationFields from '@/components/admin/product/CarbonRimDedicatedProductSpecificationFields.vue'
import CarbonRimDedicatedProductSalesVariantEditor from '@/components/admin/product/CarbonRimDedicatedProductSalesVariantEditor.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import type { CarbonRimSelectableOptionForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'
import type { CarbonRimDedicatedProductEditorForm, CarbonRimDedicatedProductVariantForm } from '@/modules/product/carbonRimDedicatedProductEditorTypes'
import type { ProductMediaType, ShippingTemplateRecord, CarbonRimProductEditorStepId } from '@/modules/product/productEditorTypes'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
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

const carbonRimEditorSteps = [
  { id: 'product-details', label: '商品资料', errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'], matchesError: (currentErrors: Record<string, string>) => Boolean(currentErrors.carbon_rim_specification && /型号|model/i.test(currentErrors.carbon_rim_specification)) },
  { id: 'rim-specification', label: '车圈规格', errorKeys: ['carbon_rim_specification'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: 'SKU 与成本', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布与核对', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
] as const
const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  saveRevision?: number
  submitting?: boolean
  form: CarbonRimDedicatedProductEditorForm
  errors?: Record<string, string>
  carbonRimSystemCategoryDisplayPath: string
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
  get: () => props.form.carbon_rim_specification?.model || '',
  set: (value: string) => {
    if (props.form.carbon_rim_specification) props.form.carbon_rim_specification.model = value
  },
})
const carbonRimModelValidationError = computed(() => {
  const specificationError = props.errors.carbon_rim_specification || ''
  return /型号|model/i.test(specificationError) ? specificationError : ''
})
const scrollContainer = ref<HTMLElement | null>(null)
const initialFormSnapshot = ref('')
const {
  activeStepId,
  activeStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: carbonRimEditorSteps,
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

const applyCarbonRimExcelImport = (payload: {
  variants: CarbonRimDedicatedProductVariantForm[]
  finishOptions: CarbonRimSelectableOptionForm[]
  decalOptions: CarbonRimSelectableOptionForm[]
}): void => {
  props.form.variants.splice(0, props.form.variants.length, ...payload.variants)
  if (!props.form.carbon_rim_specification) return
  props.form.carbon_rim_specification.finish_options.splice(0, props.form.carbon_rim_specification.finish_options.length, ...payload.finishOptions)
  props.form.carbon_rim_specification.decal_options.splice(0, props.form.carbon_rim_specification.decal_options.length, ...payload.decalOptions)
  emit('clear-error', 'variants')
  emit('clear-error', 'carbon_rim_specification')
}

const handleCarbonRimEditorOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })))
}

const requestCarbonRimProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  if (!open && initialFormSnapshot.value !== JSON.stringify(props.form) && !window.confirm(t('productManagement.editor.carbonRim.unsavedChangesConfirm'))) return
  emit('update:open', open)
}
</script>

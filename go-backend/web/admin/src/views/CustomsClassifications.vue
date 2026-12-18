<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('customsCenter.pageTitle')" :description="t('customsCenter.pageDescription')">
      <template #actions>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/products">{{ t('customsCenter.productsLink') }}</RouterLink>
        </Button>
        <Button variant="outline" @click="lookupDialogOpen = true">
          <FileSearch class="size-4" />
          {{ t('customsCenter.lookup') }}
        </Button>
        <Button v-if="hasPermission('product:create')" @click="openTemplateCreate">
          <Plus class="size-4" />
          {{ t('customsCenter.createTemplate') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStatsGrid :items="statItems" />

    <CustomsProductCoveragePanel
      :product-rows="productRows"
      :product-loading="productLoading"
      :product-page="productPage"
      :product-page-size="productPageSize"
      :product-total="productTotal"
      :filters="productFilters"
      @refresh="refreshWorkbench"
      @apply="applyProductFilters"
      @update:page="updateProductPage"
      @update:page-size="updateProductPageSize"
      @edit-product="openProductEditor"
    />

    <CustomsTemplatePanel
      :templates="templates"
      :loading="templateLoading"
      :can-create="hasPermission('product:create')"
      :can-edit="hasPermission('product:edit')"
      :can-delete="hasPermission('product:delete')"
      @create="openTemplateCreate"
      @edit="openTemplateEdit"
      @delete="removeTemplate"
    />

    <CustomsLookupDialog
      :open="lookupDialogOpen"
      :provider="lookupProvider"
      :query="lookupQuery"
      :loading="lookupLoading"
      :completed="lookupCompleted"
      :candidates="lookupCandidates"
      :can-create="hasPermission('product:create')"
      @update:open="lookupDialogOpen = $event"
      @update:provider="lookupProvider = $event"
      @update:query="lookupQuery = $event"
      @run="runLookup"
      @create-template="handleCreateTemplateFromCandidate"
    />

    <CustomsClassificationEditorDialog
      :open="templateDialogOpen"
      :form="templateForm"
      :saving="templateSaving"
      @update:open="templateDialogOpen = $event"
      @save="saveTemplate"
    />

    <ProductEditorDialog
      v-if="productForm.product_type !== 'carbon_rim' && productForm.product_type !== 'carbon_spoke'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="customsProductEditorForm"
      :errors="formErrors"
      :brands="brands"
      :brand-select-value="brandSelectValue"
      :default-variant-index="defaultVariantIndex"
      :shipping-templates="shippingTemplates"
      :after-sales-template-select-value="afterSalesTemplateSelectValue"
      :packaging-template-select-value="packagingTemplateSelectValue"
      :after-sales-templates="editorAfterSalesTemplates"
      :packaging-templates="editorPackagingTemplates"
      :customs-classifications="activeCustomsClassifications"
      :customs-classification-select-value="customsClassificationSelectValue"
      :uploading-media="uploadingMedia"
      :language-options="languageOptions"
      @submit="submitForm"
      @clear-error="clearFieldError"
      @product-brand-select="setProductBrand"
      @product-information-template-select="setProductInformationTemplate"
      @customs-classification-select="handleCustomsClassificationSelect"
      @customs-classification-manual-edit="clearCustomsClassification"
      @add-variant="addVariant"
      @remove-variant="removeVariant"
      @set-default-variant="setDefaultVariant"
      @set-variant-active="setVariantActive"
      @upload-media="handleMediaUpload"
      @add-media-url="addMediaUrl"
      @set-primary-media="setPrimaryMedia"
      @move-media="moveMedia"
      @remove-media="removeMedia"
    />

    <CarbonRimDedicatedProductEditorDialog
      v-if="productForm.product_type === 'carbon_rim'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="carbonRimProductEditorForm"
      :errors="formErrors"
      :carbon-rim-system-category-display-path="carbonRimSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="editorAfterSalesTemplates"
      :packaging-templates="editorPackagingTemplates"
      :customs-classifications="activeCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      @submit="submitForm"
      @clear-error="clearFieldError"
      @product-brand-select="setProductBrand"
      @product-information-template-select="setProductInformationTemplate"
      @customs-classification-select="handleCustomsClassificationSelect"
      @customs-classification-manual-edit="clearCustomsClassification"
      @add-variant="addVariant"
      @remove-variant="removeVariant"
      @set-default-variant="setDefaultVariant"
      @set-variant-active="setVariantActive"
      @upload-media="handleMediaUpload"
      @add-media-url="addMediaUrl"
      @set-primary-media="setPrimaryMedia"
      @move-media="moveMedia"
      @remove-media="removeMedia"
    />

    <CarbonSpokeDedicatedProductEditorDialog
      v-if="productForm.product_type === 'carbon_spoke'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="carbonSpokeProductEditorForm"
      :errors="formErrors"
      :carbon-spoke-system-category-display-path="carbonSpokeSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="editorAfterSalesTemplates"
      :packaging-templates="editorPackagingTemplates"
      :customs-classifications="activeCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      @submit="submitForm"
      @clear-error="clearFieldError"
      @product-brand-select="setProductBrand"
      @product-information-template-select="setProductInformationTemplate"
      @customs-classification-select="handleCustomsClassificationSelect"
      @customs-classification-manual-edit="clearCustomsClassification"
      @add-variant="addVariant"
      @remove-variant="removeVariant"
      @set-default-variant="setDefaultVariant"
      @set-variant-active="setVariantActive"
      @upload-media="handleMediaUpload"
      @add-media-url="addMediaUrl"
      @set-primary-media="setPrimaryMedia"
      @move-media="moveMedia"
      @remove-media="removeMedia"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  CalendarClock,
  CheckCircle2,
  CircleAlert,
  FileSearch,
  Plus,
} from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import CustomsClassificationEditorDialog from '@/components/admin/customs/CustomsClassificationEditorDialog.vue'
import CustomsLookupDialog from '@/components/admin/customs/CustomsLookupDialog.vue'
import CustomsProductCoveragePanel from '@/components/admin/customs/CustomsProductCoveragePanel.vue'
import CustomsTemplatePanel from '@/components/admin/customs/CustomsTemplatePanel.vue'
import ProductEditorDialog from '@/components/admin/product/ProductEditorDialog.vue'
import CarbonRimDedicatedProductEditorDialog from '@/components/admin/product/CarbonRimDedicatedProductEditorDialog.vue'
import CarbonSpokeDedicatedProductEditorDialog from '@/components/admin/product/CarbonSpokeDedicatedProductEditorDialog.vue'
import type { ProductFormRecord } from '@/modules/product/productEditorTypes'
import type { CarbonRimDedicatedProductEditorForm } from '@/modules/product/carbonRimDedicatedProductEditorTypes'
import type { CarbonSpokeDedicatedProductEditorForm } from '@/modules/product/carbonSpokeDedicatedProductEditorTypes'
import { Button } from '@/components/ui/button'
import { useCustomsClassificationCenter } from '@/composables/customs/useCustomsClassificationCenter'
import { useProductEditor } from '@/composables/product/useProductEditor'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import {
  getCustomsReviewLifecycleStatus,
  customsReviewLifecycleStatusRequiresAttention,
} from '@/modules/customs/customsReviewLifecycle'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const authStore = useAuthStore()
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const hasPermission = (permission: string) => authStore.hasPermission(permission)
const lookupDialogOpen = ref(false)

const {
  productRows,
  productLoading,
  productPage,
  productPageSize,
  productTotal,
  productFilters,
  templates,
  templateLoading,
  templateDialogOpen,
  templateSaving,
  templateForm,
  lookupProvider,
  lookupQuery,
  lookupLoading,
  lookupCompleted,
  lookupCandidates,
  catalogTotal,
  incompleteTotal,
  completeTotal,
  missingHSTotal,
  brands,
  shippingTemplates,
  informationTemplates,
  activeTemplates: activeCustomsTemplates,
  refreshWorkbench,
  fetchProductRows,
  fetchStats,
  fetchTemplates,
  fetchEditorResources,
  applyProductFilters,
  updateProductPage,
  updateProductPageSize,
  openTemplateCreate,
  openTemplateEdit,
  saveTemplate,
  removeTemplate,
  runLookup,
  openTemplateFromCandidate,
} = useCustomsClassificationCenter({
  locale: supportedLanguages.defaultLocale,
})

const customsTemplatesRequiringReviewCount = computed(() => templates.value.filter((template) => (
  customsReviewLifecycleStatusRequiresAttention(
    getCustomsReviewLifecycleStatus(template.verified_at, template.review_due_at),
  )
)).length)

const statItems = computed(() => [
  { key: 'total', label: t('customsCenter.stats.total'), value: catalogTotal.value, icon: FileSearch, tone: 'gray' },
  { key: 'incomplete', label: t('customsCenter.stats.incomplete'), value: incompleteTotal.value, icon: CircleAlert, tone: 'amber' },
  { key: 'complete', label: t('customsCenter.stats.complete'), value: completeTotal.value, icon: CheckCircle2, tone: 'green' },
  {
    key: 'customs-review-lifecycle',
    label: t('customsCenter.stats.reviewRequired'),
    value: customsTemplatesRequiringReviewCount.value,
    icon: CalendarClock,
    tone: customsTemplatesRequiringReviewCount.value > 0 ? 'amber' : 'green',
  },
  { key: 'missing-hs', label: t('customsCenter.stats.missingHs'), value: missingHSTotal.value, icon: CircleAlert, tone: 'coral' },
])

const {
  dialogVisible,
  dialogMode,
  submitting,
  formErrors,
  productForm,
  uploadingMedia,
  defaultVariantIndex,
  brandSelectValue,
  afterSalesTemplateSelectValue,
  packagingTemplateSelectValue,
  setProductBrand,
  setProductInformationTemplate,
  applyCustomsClassification,
  clearCustomsClassification,
  clearFieldError,
  addMediaUrl,
  handleMediaUpload,
  setPrimaryMedia,
  moveMedia,
  removeMedia,
  addVariant,
  removeVariant,
  setDefaultVariant,
  setVariantActive,
  showEditDialog,
  carbonRimSystemCategoryDisplayPath,
  carbonSpokeSystemCategoryDisplayPath,
  productEditorSuccessfulSaveRevision,
  submitForm,
} = useProductEditor({
  refreshProducts: refreshWorkbench,
  defaultLocale: supportedLanguages.defaultLocale,
})

const customsProductEditorForm = computed(() => productForm as ProductFormRecord)
const carbonRimProductEditorForm = computed(() => productForm as unknown as CarbonRimDedicatedProductEditorForm)
const carbonSpokeProductEditorForm = computed(() => productForm as unknown as CarbonSpokeDedicatedProductEditorForm)

const activeCustomsClassifications = computed(() => activeCustomsTemplates.value)

const customsClassificationSelectValue = computed(() => (
  productForm.customs_classification_profile_id
    ? String(productForm.customs_classification_profile_id)
    : '__none__'
))

const handleCustomsClassificationSelect = (value: string) => {
  if (value === '__none__') {
    clearCustomsClassification()
    return
  }
  const profile = activeCustomsClassifications.value.find((item) => String(item.id) === value)
  if (!profile) return
  applyCustomsClassification(profile)
  toast.success(t('customsCenter.templateApplied'))
}

const editorAfterSalesTemplates = computed(() => informationTemplates.value.filter((item: any) => (
  item.kind === 'after_sales' && (item.is_enabled !== false || item.id === productForm.after_sales_template_id)
)))
const editorPackagingTemplates = computed(() => informationTemplates.value.filter((item: any) => (
  item.kind === 'packaging' && (item.is_enabled !== false || item.id === productForm.packaging_template_id)
)))

const openProductEditor = (product: Record<string, any>) => {
  void showEditDialog(product)
}

const handleCreateTemplateFromCandidate = (candidate: Parameters<typeof openTemplateFromCandidate>[0]) => {
  lookupDialogOpen.value = false
  openTemplateFromCandidate(candidate)
}

onMounted(async () => {
  await supportedLanguages.fetchLanguages()
  await Promise.all([
    fetchEditorResources(),
    fetchTemplates(),
    fetchProductRows(),
    fetchStats(),
  ])
})
</script>

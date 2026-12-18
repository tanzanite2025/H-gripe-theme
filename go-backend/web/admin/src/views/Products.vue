<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('productManagement.title')" :description="t('productManagement.description')">
      <template #actions>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/brands">
            <Tag class="size-4" />
            {{ t('productManagement.brands') }}
          </RouterLink>
        </Button>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/customs-classifications">
            <Tags class="size-4" />
            {{ t('productManagement.customsCenter') }}
          </RouterLink>
        </Button>
        <Button v-if="hasPermission('product:create')" @click="openProductCreationTypeDialog">
          <Plus class="size-4" />
          {{ t('productManagement.addProduct') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStatsGrid :items="statItems" />

    <ProductFilterPanel
      :filters="filters"
      :status-filter-options="statusFilterOptions"
      :locale-filter-options="localeFilterOptions"
      :featured-filter-options="featuredFilterOptions"
      @apply="applyFilters"
      @reset="resetFilters"
    />

    <ProductTablePanel
      :loading="loading"
      :products="products"
      :selected-products="selectedProducts"
      :pagination="pagination"
      :selection-state="selectionState"
      :can-edit="hasPermission('product:edit')"
      :can-delete="hasPermission('product:delete')"
      :can-manage-translations="hasPermission('product:edit') || hasPermission('product:create')"
      :can-sync-google="hasPermission('merchant:edit')"
      :locale-name="supportedLanguages.localeName"
      @batch-status="requestBatchStatus"
      @batch-delete="requestBatchDelete"
      @toggle-all-products="toggleAllProducts"
      @toggle-product="toggleProduct"
      @edit="openProductEditDialog"
      @translations="showTranslationsDialog"
      @sync-google="openGoogleSync"
      @toggle-status="requestToggleStatus"
      @delete="requestDelete"
      @update-page="updatePage"
      @update-page-size="updatePageSize"
    />

    <ProductTranslationGroupDialog
      v-model:open="translationDialogVisible"
      :current-product="translationProduct"
      :translation-group="translationGroup"
      :translations-loading="translationLoading"
      :copying-locale="copyingLocale"
      :can-edit="hasPermission('product:edit')"
      :can-create-translation="hasPermission('product:create')"
      :locale-name="supportedLanguages.localeName"
      :total-languages="supportedLanguages.enabledLanguages.value.length"
      @copy="copyTranslation"
      @edit="editTranslation"
    />

    <ProductCreationTypeDialog
      v-model:open="creationTypeDialogVisible"
      @continue="handleCreationTypeContinue"
    />

    <ProductEditorDialog
      v-if="activeProductEditorKind === 'generic'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productEditorDialogForm"
      :errors="formErrors"
      :brands="brands"
      :product-categories="standardProductCategories"
      :brand-select-value="brandSelectValue"
      :default-variant-index="defaultVariantIndex"
      :product-category-select-value="productCategorySelectValue"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
      :language-options="languageOptions"
      @submit="submitForm"
      @clear-error="clearFieldError"
      @product-category-select="setProductCategory"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <CarbonRimDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'carbon-rim'"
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
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <CarbonSpokeDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'carbon-spoke'"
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
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <BicycleTireDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'bicycle-tire'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productForm"
      :errors="formErrors"
      :bicycle-tire-system-category-display-path="bicycleTireSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <WheelsetDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'wheelset'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productForm"
      :errors="formErrors"
      :wheelset-system-category-display-path="wheelsetSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <HubDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'hub'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productForm"
      :errors="formErrors"
      :hub-system-category-display-path="hubSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <SpokesDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'spoke'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productForm"
      :errors="formErrors"
      :spokes-system-category-display-path="spokesSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <SpokeNippleDedicatedProductEditorDialog
      v-if="activeProductEditorKind === 'spoke-nipple'"
      v-model:open="dialogVisible"
      :mode="dialogMode"
      :save-revision="productEditorSuccessfulSaveRevision"
      :submitting="submitting"
      :form="productForm"
      :errors="formErrors"
      :spoke-nipples-system-category-display-path="spokeNipplesSystemCategoryDisplayPath"
      :brand-select-value="brandSelectValue"
      :brands="brands"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="availableCustomsClassifications"
      :language-options="languageOptions"
      :default-variant-index="defaultVariantIndex"
      :uploading-media="uploadingMedia"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      :supplier-cost-loading="supplierCostLoading"
      :supplier-cost-saving="supplierCostSaving"
      :supplier-cost-pending="supplierCostPending"
      :supplier-cost-error="supplierCostError"
      :supplier-cost-last-saved-at="supplierCostLastSavedAt"
      :supplier-cost-drafts="supplierCostDraftRows"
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
      @retry-supplier-cost="retrySupplierCost"
    />

    <SpokeRepairKitProductEditorDialog
      v-model:open="spokeRepairKitDialogVisible"
      :mode="spokeRepairKitDialogMode"
      :product="spokeRepairKitEditingProduct"
      :category-id="spokeRepairKitCategory?.id"
      :category-display-path="spokeRepairKitCategoryDisplayPath"
      :brands="brands"
      :default-locale="supportedLanguages.defaultLocale.value"
      :currency="productForm.currency || 'USD'"
      :language-options="languageOptions"
      :shipping-templates="shippingTemplates"
      :after-sales-templates="afterSalesTemplates"
      :packaging-templates="packagingTemplates"
      :customs-classifications="customsClassifications"
      :supplier-cost-visible="canViewSupplierCost"
      :supplier-cost-can-edit="canEditSupplierCost"
      @saved="handleSpokeRepairKitSaved"
    />

    <AdminConfirmDialog
      v-model:open="confirmation.open"
      :title="confirmation.title"
      :description="confirmation.description"
      :confirm-label="confirmation.confirmLabel"
      :destructive="confirmation.destructive"
      @confirm="executeConfirmedAction"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  Boxes,
  CircleCheck,
  PackageOpen,
  Plus,
  Tag,
  Tags,
  TriangleAlert,
} from '@lucide/vue'
import AdminConfirmDialog from '@/components/admin/AdminConfirmDialog.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import ProductCreationTypeDialog, { type ProductCreationType } from '@/components/admin/product/ProductCreationTypeDialog.vue'
import ProductEditorDialog from '@/components/admin/product/ProductEditorDialog.vue'
import CarbonRimDedicatedProductEditorDialog from '@/components/admin/product/CarbonRimDedicatedProductEditorDialog.vue'
import CarbonSpokeDedicatedProductEditorDialog from '@/components/admin/product/CarbonSpokeDedicatedProductEditorDialog.vue'
import type { GenericProductEditorForm } from '@/modules/product/genericProductEditorTypes'
import type { CarbonRimDedicatedProductEditorForm } from '@/modules/product/carbonRimDedicatedProductEditorTypes'
import type { CarbonSpokeDedicatedProductEditorForm } from '@/modules/product/carbonSpokeDedicatedProductEditorTypes'
import BicycleTireDedicatedProductEditorDialog from '@/components/admin/product/BicycleTireDedicatedProductEditorDialog.vue'
import WheelsetDedicatedProductEditorDialog from '@/components/admin/product/WheelsetDedicatedProductEditorDialog.vue'
import HubDedicatedProductEditorDialog from '@/components/admin/product/HubDedicatedProductEditorDialog.vue'
import SpokesDedicatedProductEditorDialog from '@/components/admin/product/SpokesDedicatedProductEditorDialog.vue'
import SpokeNippleDedicatedProductEditorDialog from '@/components/admin/product/SpokeNippleDedicatedProductEditorDialog.vue'
import ProductFilterPanel from '@/components/admin/product/ProductFilterPanel.vue'
import ProductTablePanel from '@/components/admin/product/ProductTablePanel.vue'
import ProductTranslationGroupDialog from '@/components/admin/product/ProductTranslationGroupDialog.vue'
import SpokeRepairKitProductEditorDialog from '@/components/admin/product/SpokeRepairKitProductEditorDialog.vue'
import productApi, { productBrandApi, productInformationTemplateApi } from '@/api/products'
import { customsClassificationApi } from '@/api/customsClassifications'
import productCategoryApi, { type ProductCategoryRecord } from '@/api/productCategories'
import shippingApi from '@/api/shipping'
import { useProductCatalog } from '@/composables/product/useProductCatalog'
import { useProductEditor } from '@/composables/product/useProductEditor'
import { useProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { Button } from '@/components/ui/button'
import {
  LEGACY_PRODUCT_SUPPLIER_COST_EDIT_PERMISSION_CODE,
  LEGACY_PRODUCT_SUPPLIER_COST_VIEW_PERMISSION_CODE,
} from '@/lib/productSupplierCostLegacyPermissionCodes'
import { useAuthStore } from '@/stores/auth'
import type { ProductTranslation, ProductTranslationGroup } from '@/modules/product/productEditorTypes'
import { resolveEnabledSystemProductCategoryPath } from '@/modules/product/requiredSystemProductCategorySelection'
import { isProtectedSystemProductCategory } from '@/modules/product/productSystemCategoryIdentityProtection'
import { buildLanguageOptions } from '@/lib/languages'
import { useAdminI18n } from '@/i18n'

const authStore = useAuthStore()
const router = useRouter()
const { t } = useAdminI18n()
const canViewSupplierCost = computed(() => authStore.hasPermission(LEGACY_PRODUCT_SUPPLIER_COST_VIEW_PERMISSION_CODE))
const canEditSupplierCost = computed(() => authStore.hasPermission(LEGACY_PRODUCT_SUPPLIER_COST_EDIT_PERMISSION_CODE))
const {
  loading: supplierCostLoading,
  saving: supplierCostSaving,
  pending: supplierCostPending,
  loadError: supplierCostLoadError,
  saveError: supplierCostSaveError,
  lastSavedAt: supplierCostLastSavedAt,
  rowsForVariants: supplierCostRowsForVariants,
  loadForProduct: loadSupplierCostForProduct,
  saveForProduct: saveSupplierCostForProduct,
  retryPending: retrySupplierCostPending,
} = useProductSupplierCostProfitDraft()
const supplierCostError = computed(() => supplierCostLoadError.value || supplierCostSaveError.value)
interface ProductInformationTemplateRecord {
  id: number
  kind: 'after_sales' | 'packaging'
  name: string
  slug?: string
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

type AdminProductRecord = Record<string, any>

interface ConfirmationState {
  open: boolean
  type: '' | 'status' | 'delete' | 'batch-status' | 'batch-delete'
  target: AdminProductRecord | AdminProductRecord[] | null
  status: string
  title: string
  description: string
  confirmLabel: string
  destructive: boolean
}

const shippingTemplates = ref<any[]>([])
const brands = ref<any[]>([])
const productCategories = ref<ProductCategoryRecord[]>([])
const informationTemplates = ref<ProductInformationTemplateRecord[]>([])
const customsClassifications = ref<CustomsClassificationRecord[]>([])
const translationDialogVisible = ref(false)
const translationLoading = ref(false)
const copyingLocale = ref('')
const translationProduct = ref<AdminProductRecord | null>(null)
const translationGroup = ref<ProductTranslationGroup | null>(null)
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const {
  loading,
  products,
  selectedProducts,
  stats,
  filters,
  pagination,
  selectionState,
  fetchStats,
  fetchProducts,
  refreshProducts,
  applyFilters,
  resetFilters,
  updatePage,
  updatePageSize,
  toggleAllProducts,
  toggleProduct
} = useProductCatalog()

const {
  dialogVisible,
  dialogMode,
  submitting,
  formErrors,
  productForm,
  uploadingMedia,
  defaultVariantIndex,
  productCategorySelectValue,
  carbonRimSystemCategoryDisplayPath,
  carbonSpokeSystemCategoryDisplayPath,
  bicycleTireSystemCategoryDisplayPath,
  wheelsetSystemCategoryDisplayPath,
  spokesSystemCategoryDisplayPath,
  spokeNipplesSystemCategoryDisplayPath,
  hubSystemCategoryDisplayPath,
  brandSelectValue,
  setProductCategory,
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
  showCreateDialog: showGenericCreateDialog,
  showEditDialog: showGenericEditDialog,
  submitForm,
  productEditorSuccessfulSaveRevision
} = useProductEditor({
  refreshProducts,
  defaultLocale: supportedLanguages.defaultLocale,
  afterProductLoaded: async (product) => {
    if (!canViewSupplierCost.value) return
    await loadSupplierCostForProduct(product)
  },
  afterProductSaved: async (savedProduct: AdminProductRecord) => {
    if (!canEditSupplierCost.value) return {}
    if (supplierCostLoadError.value) {
      toast.warning(t('productManagement.notifications.savedCostLoadFailed'))
      return { keepDialogOpen: true }
    }
    const result = await saveSupplierCostForProduct(savedProduct)
    if (!result.success) {
      toast.warning(t('productManagement.notifications.savedCostRetryPending'))
      return { keepDialogOpen: true }
    }
    if (result.result?.skipped?.length) {
      toast.warning(t('productManagement.notifications.savedSkuProfitPending'))
    } else {
      toast.success(t('productManagement.notifications.costProfitSaved'))
    }
    return {}
  },
})

const productEditorDialogForm = computed(() => productForm as unknown as GenericProductEditorForm)
const carbonRimProductEditorForm = computed(() => productForm as unknown as CarbonRimDedicatedProductEditorForm)
const carbonSpokeProductEditorForm = computed(() => productForm as unknown as CarbonSpokeDedicatedProductEditorForm)

const creationTypeDialogVisible = ref(false)
const activeProductEditorKind = ref<'generic' | 'carbon-rim' | 'carbon-spoke' | 'bicycle-tire' | 'wheelset' | 'hub' | 'spoke' | 'spoke-nipple'>('generic')
const spokeRepairKitDialogVisible = ref(false)
const spokeRepairKitDialogMode = ref<'create' | 'edit'>('create')
const spokeRepairKitEditingProduct = ref<AdminProductRecord | null>(null)

const spokeRepairKitCategorySlug = 'spoke-repair-kits'
const spokeRepairKitCategory = ref<ProductCategoryRecord | null>(null)
const spokeRepairKitCategoryDisplayPath = ref('')
const standardProductCategories = computed(() => productCategories.value.filter((item) => {
  return !isProtectedSystemProductCategory(item.slug)
    || String(item.id) === String(productForm.product_category_id)
}))

const isSpokeRepairKitProduct = (product: AdminProductRecord): boolean => {
  const categorySlug = String(product.product_category?.slug || product.product_category_slug || '').trim().toLowerCase()
  if (categorySlug === spokeRepairKitCategorySlug) return true

  // Keep the admin route aligned with backend compatibility fallback for
  // older rows whose relation exists but category assignment is missing.
  return Array.isArray(product.spoke_repair_kit_models) && product.spoke_repair_kit_models.length > 0
}

const loadRequiredSpokeRepairKitSystemCategory = async (): Promise<boolean> => {
  try {
    const { flat } = await productCategoryApi.list({ include_disabled: true })
    const { category, path } = resolveEnabledSystemProductCategoryPath(flat, spokeRepairKitCategorySlug, t('productManagement.spokeRepairKitCategoryName'))
    spokeRepairKitCategory.value = category
    spokeRepairKitCategoryDisplayPath.value = path.map(item => item.name).join(' → ')
    return true
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('productManagement.notifications.repairKitCategoryLoadFailed'))
    return false
  }
}

const openSpokeRepairKitCreateDialog = async (): Promise<void> => {
  if (!await loadRequiredSpokeRepairKitSystemCategory()) return
  spokeRepairKitDialogMode.value = 'create'
  spokeRepairKitEditingProduct.value = null
  spokeRepairKitDialogVisible.value = true
}

const openSpokeRepairKitEditDialog = async (product: AdminProductRecord): Promise<void> => {
  if (!await loadRequiredSpokeRepairKitSystemCategory()) return
  try {
    const detail = await productApi.get(product.id)
    spokeRepairKitDialogMode.value = 'edit'
    spokeRepairKitEditingProduct.value = detail
    spokeRepairKitDialogVisible.value = true
  } catch (error) {
    console.error('Failed to fetch spoke repair-kit product:', error)
    toast.error(t('productManagement.notifications.repairKitProductLoadFailed'))
  }
}

const openProductCreationTypeDialog = (): void => {
  creationTypeDialogVisible.value = true
}

const handleCreationTypeContinue = async (type: ProductCreationType): Promise<void> => {
  if (type === 'spoke-repair-kit') {
    await openSpokeRepairKitCreateDialog()
    return
  }
  if (type === 'bicycle-tire') {
    activeProductEditorKind.value = 'bicycle-tire'
    await showGenericCreateDialog('bicycle_tire')
    return
  }
  if (type === 'carbon-rim') {
    activeProductEditorKind.value = 'carbon-rim'
    await showGenericCreateDialog('carbon_rim')
    return
  }
  if (type === 'wheelset') {
    activeProductEditorKind.value = 'wheelset'
    await showGenericCreateDialog('wheelset')
    return
  }
  if (type === 'hub') {
    activeProductEditorKind.value = 'hub'
    await showGenericCreateDialog('hub')
    return
  }
  if (type === 'spoke') {
    activeProductEditorKind.value = 'spoke'
    await showGenericCreateDialog('spoke')
    return
  }
  if (type === 'spoke-nipple') {
    activeProductEditorKind.value = 'spoke-nipple'
    await showGenericCreateDialog('spoke_nipple')
    return
  }
  activeProductEditorKind.value = 'generic'
  if (type === 'carbon-spoke') {
    activeProductEditorKind.value = 'carbon-spoke'
    await showGenericCreateDialog('carbon_spoke')
    return
  }
  await showGenericCreateDialog('')
}

const openProductEditDialog = async (product: AdminProductRecord): Promise<void> => {
  if (isSpokeRepairKitProduct(product)) {
    await openSpokeRepairKitEditDialog(product)
    return
  }
  activeProductEditorKind.value = product.product_type === 'carbon_rim'
    ? 'carbon-rim'
    : product.product_type === 'carbon_spoke'
      ? 'carbon-spoke'
      : product.product_type === 'bicycle_tire'
    ? 'bicycle-tire'
    : product.product_type === 'wheelset'
      ? 'wheelset'
      : product.product_type === 'hub'
        ? 'hub'
        : product.product_type === 'spoke'
          ? 'spoke'
          : product.product_type === 'spoke_nipple'
            ? 'spoke-nipple'
            : 'generic'
  await showGenericEditDialog(product)
}

const handleSpokeRepairKitSaved = async (): Promise<void> => {
  await refreshProducts()
}

const supplierCostDraftRows = computed(() => supplierCostRowsForVariants(
  productForm.variants,
  productForm.name,
  productForm.currency,
))

const retrySupplierCost = async () => {
  if (!canEditSupplierCost.value) return
  const result = await retrySupplierCostPending()
  if (result.success) toast.success(t('productManagement.notifications.costProfitRetrySaved'))
  else toast.error(t('productManagement.notifications.costProfitRetryFailed'))
}

const fetchShippingTemplates = async () => {
  try {
    shippingTemplates.value = await shippingApi.listTemplates()
  } catch (error) {
    console.error('Failed to fetch shipping templates:', error)
  }
}

const fetchBrands = async () => {
  try {
    brands.value = await productBrandApi.list({ include_disabled: true })
  } catch (error) {
    console.error('Failed to fetch product brands:', error)
  }
}

const fetchProductCategories = async () => {
  try {
    const payload = await productCategoryApi.list({ include_disabled: true })
    const flatten = (items: ProductCategoryRecord[], result: ProductCategoryRecord[] = []) => {
      items.forEach((item) => {
        result.push(item)
        if (item.children?.length) flatten(item.children, result)
      })
      return result
    }
    productCategories.value = flatten(payload.tree)
  } catch (error) {
    console.error('Failed to fetch product categories:', error)
  }
}

const afterSalesTemplates = computed(() => informationTemplates.value.filter((item) =>
  item.kind === 'after_sales' && (item.is_enabled !== false || item.id === productForm.after_sales_template_id)
))
const packagingTemplates = computed(() => informationTemplates.value.filter((item) =>
  item.kind === 'packaging' && (item.is_enabled !== false || item.id === productForm.packaging_template_id)
))

const availableCustomsClassifications = computed(() => customsClassifications.value.filter((profile) => (
  String(profile.id) === String(productForm.customs_classification_profile_id || '')
  || profile.status === 'active'
)))

const fetchInformationTemplates = async () => {
  try {
    informationTemplates.value = await productInformationTemplateApi.list({ include_disabled: true })
  } catch (error) {
    console.error('Failed to fetch product information templates:', error)
  }
}

const fetchCustomsClassifications = async () => {
  try {
    customsClassifications.value = await customsClassificationApi.list({
      include_paused: true,
    })
  } catch (error) {
    console.error('Failed to fetch customs classifications:', error)
  }
}

const handleCustomsClassificationSelect = (value: string) => {
  if (value === '__none__') {
    clearCustomsClassification()
    return
  }
  const profile = customsClassifications.value.find((item) => String(item.id) === value)
  if (!profile) return
  applyCustomsClassification(profile)
  toast.success(t('productManagement.notifications.customsTemplateApplied'))
}

const confirmation = reactive<ConfirmationState>({
  open: false,
  type: '',
  target: null,
  status: '',
  title: '',
  description: '',
  confirmLabel: t('common.confirm'),
  destructive: false
})

const statusFilterOptions = computed(() => [
  { label: t('productManagement.filters.statusAll'), value: 'all' },
  { label: t('productManagement.filters.statusListed'), value: 'active' },
  { label: t('productManagement.filters.statusUnlisted'), value: 'inactive' },
  { label: t('productManagement.filters.statusOutOfStock'), value: 'out_of_stock' },
])
const localeFilterOptions = computed(() => [
  { label: t('productManagement.filters.localeAll'), value: 'all' },
  ...buildLanguageOptions(supportedLanguages.enabledLanguages.value),
])
const featuredFilterOptions = computed(() => [
  { label: t('productManagement.filters.featuredAll'), value: 'all' },
  { label: t('productManagement.filters.featuredOnly'), value: 'true' },
  { label: t('productManagement.filters.featuredExclude'), value: 'false' },
])

const statItems = computed(() => [
  { key: 'total', label: t('productManagement.stats.total'), value: stats.value.total || 0, icon: Boxes, tone: 'gray' },
  { key: 'active', label: t('productManagement.stats.listed'), value: stats.value.active || 0, icon: CircleCheck, tone: 'green' },
  { key: 'low-stock', label: t('productManagement.stats.lowStock'), value: stats.value.low_stock || 0, icon: TriangleAlert, tone: 'amber' },
  { key: 'out-of-stock', label: t('productManagement.stats.outOfStock'), value: stats.value.out_of_stock || 0, icon: PackageOpen, tone: 'coral' }
])

const hasPermission = (permission: string) => authStore.hasPermission(permission)
const openGoogleSync = (product: AdminProductRecord) => {
  if (!hasPermission('merchant:edit')) return
  router.push({ name: 'GoogleMerchant', query: { product_id: product.id } })
}

const showTranslationsDialog = async (product: AdminProductRecord) => {
  translationProduct.value = product
  translationGroup.value = null
  translationDialogVisible.value = true
  translationLoading.value = true
  try {
    translationGroup.value = await productApi.translations(product.id)
  } catch (error) {
    console.error('Failed to fetch product translations:', error)
    toast.error(t('productManagement.notifications.translationGroupLoadFailed'))
    translationDialogVisible.value = false
  } finally {
    translationLoading.value = false
  }
}

const copyTranslation = async (locale: string) => {
  if (!translationProduct.value || copyingLocale.value) return
  copyingLocale.value = locale
  try {
    const payload = await productApi.copyTranslation(translationProduct.value.id, locale)
    translationGroup.value = payload.translation_group || await productApi.translations(translationProduct.value.id)
    toast.success(t('productManagement.notifications.translationCopied'))
    await refreshProducts()
  } catch (error) {
    console.error('Failed to copy product translation:', error)
    toast.error(t('productManagement.notifications.translationCopyFailed'))
  } finally {
    copyingLocale.value = ''
  }
}

const editTranslation = (translation: ProductTranslation) => {
  translationDialogVisible.value = false
  void openProductEditDialog(translation)
}

const setConfirmation = (values: Partial<ConfirmationState>) => Object.assign(confirmation, {
  open: true,
  type: '',
  target: null,
  status: '',
  confirmLabel: t('common.confirm'),
  destructive: false,
  ...values
})
const requestToggleStatus = (product: AdminProductRecord) => {
  const status = product.status === 'active' ? 'inactive' : 'active'
  const statusLabel = status === 'active'
    ? t('productManagement.confirmations.published')
    : t('productManagement.confirmations.unpublished')
  setConfirmation({
    type: 'status', target: product, status,
    title: t('productManagement.confirmations.changeStatusTitle'),
    description: t('productManagement.confirmations.changeStatusDescription', { name: product.name, status: statusLabel }),
    confirmLabel: status === 'active' ? t('productManagement.confirmations.publish') : t('productManagement.confirmations.unpublish'),
  })
}
const requestDelete = (product: AdminProductRecord) => setConfirmation({
  type: 'delete', target: product,
  title: t('productManagement.confirmations.deleteTitle'),
  description: t('productManagement.confirmations.deleteDescription', { name: product.name }),
  confirmLabel: t('productManagement.confirmations.delete'), destructive: true,
})
const requestBatchStatus = (status: string) => {
  const statusLabel = status === 'active'
    ? t('productManagement.confirmations.published')
    : t('productManagement.confirmations.unpublished')
  setConfirmation({
    type: 'batch-status', target: [...selectedProducts.value], status,
    title: t('productManagement.confirmations.batchStatusTitle'),
    description: t('productManagement.confirmations.batchStatusDescription', { count: selectedProducts.value.length, status: statusLabel }),
    confirmLabel: status === 'active' ? t('productManagement.confirmations.batchPublish') : t('productManagement.confirmations.batchUnpublish'),
  })
}
const requestBatchDelete = () => setConfirmation({
  type: 'batch-delete', target: [...selectedProducts.value],
  title: t('productManagement.confirmations.batchDeleteTitle'),
  description: t('productManagement.confirmations.batchDeleteDescription', { count: selectedProducts.value.length }),
  confirmLabel: t('productManagement.confirmations.batchDelete'), destructive: true,
})
const executeConfirmedAction = async () => {
  const { type, target, status } = confirmation
  confirmation.open = false
  try {
    if (type === 'status') {
      if (!target || Array.isArray(target)) return
      await productApi.updateStatus(target.id, status)
      toast.success(t(status === 'active' ? 'productManagement.notifications.published' : 'productManagement.notifications.unpublished'))
    } else if (type === 'delete') {
      if (!target || Array.isArray(target)) return
      await productApi.deleteProduct(target.id)
      toast.success(t('productManagement.notifications.deleted'))
    } else if (type === 'batch-status') {
      if (!Array.isArray(target)) return
      await productApi.batchUpdateStatus(target.map((product) => product.id), status)
      toast.success(t(status === 'active' ? 'productManagement.notifications.batchPublished' : 'productManagement.notifications.batchUnpublished'))
    } else if (type === 'batch-delete') {
      if (!Array.isArray(target)) return
      await productApi.batchDelete(target.map((product) => product.id))
      toast.success(t('productManagement.notifications.batchDeleted'))
    }
    await refreshProducts()
  } catch (error) {
    console.error('Failed to update products:', error)
  }
}

onMounted(() => Promise.all([
  supportedLanguages.fetchLanguages(),
  fetchBrands(),
  fetchProductCategories(),
  fetchShippingTemplates(),
  fetchInformationTemplates(),
  fetchCustomsClassifications(),
  fetchStats(),
  fetchProducts()
]))
</script>

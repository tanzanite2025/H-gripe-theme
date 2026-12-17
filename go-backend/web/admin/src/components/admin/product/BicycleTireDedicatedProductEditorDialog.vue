<template>
  <Dialog :open="open" @update:open="requestBicycleTireProductEditorOpenChange">
    <DialogContent
      size="full"
      mobile-height="available"
      data-bicycle-tire-product-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleBicycleTireEditorOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="handleBicycleTireProductEditorFormSubmit">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? '新建自行车外胎' : '编辑自行车外胎' }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField label="商品分类" inline required :error="errors.product_category_id">
            <Input :model-value="bicycleTireSystemCategoryDisplayPath" class="truncate" disabled />
          </AdminFormField>
          <AdminFormField label="语言" inline required :error="errors.locale">
            <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" locked-title="商品语言已锁定" />
          </AdminFormField>
          <AdminFormField label="主基准币种" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <ProductEditorStepNavigation
          :steps="bicycleTireEditorSteps"
          :active-step-id="activeStepId"
          :disabled="submitting"
          @select-step="selectProductEditorStep"
        />

        <div
          ref="scrollContainer"
          class="min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]"
          @wheel.stop
          @touchmove.stop
        >
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ message }}</p>
          </div>

          <AdminFormSection v-if="activeStepId === 'product-details'" id="bicycle-tire-basic-information" tabindex="-1" title="商品资料">
            <div class="grid gap-4 lg:grid-cols-4">
              <AdminFormField label="商品名称" required :error="errors.name">
                <Input v-model="form.name" placeholder="请输入商品名称" @input="emit('clear-error', 'name')" />
              </AdminFormField>
              <AdminFormField label="商品品牌">
                <Select :model-value="brandSelectValue" @update:model-value="emit('product-brand-select', $event)">
                  <SelectTrigger class="w-full"><SelectValue placeholder="未设置品牌" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">未设置品牌</SelectItem>
                    <SelectItem
                      v-for="brand in brands"
                      :key="brand.id"
                      :value="String(brand.id)"
                      :disabled="brand.is_enabled === false && String(form.brand_id) !== String(brand.id)"
                    >
                      {{ brand.name }}{{ brand.is_enabled === false ? '（停用）' : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField label="型号" :error="bicycleTireModelValidationError">
                <Input v-model="productModel" maxlength="180" :disabled="Boolean(form.parent_id)" @input="emit('clear-error', 'bicycle_tire_specification')" />
              </AdminFormField>
              <AdminFormField label="Slug" required :error="errors.slug">
                <Input v-model="form.slug" placeholder="例如 schwalbe-marathon-40-622" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField label="简短描述" class="lg:col-span-4">
                <Textarea v-model="form.short_description" class="min-h-20" placeholder="用于列表和摘要展示" />
              </AdminFormField>
              <AdminFormField label="详细描述" class="lg:col-span-4" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="emit('clear-error', 'description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <ProductCustomsSection
            v-if="activeStepId === 'customs-information'"
            id="bicycle-tire-customs-information"
            tabindex="-1"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            customs-description-placeholder="例如 Bicycle tire"
            standard-identifier-label="EAN / GTIN（选填）"
            standard-identifier-description="有经过核验的 EAN / GTIN 时填写；没有可以留空。"
            description="清关资料沿用商品公共字段；EAN / GTIN 使用现有标准商品编号字段。"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit', $event)"
            @clear-error="emit('clear-error', $event)"
          />

          <BicycleTireDedicatedProductSpecificationFields
            v-if="activeStepId === 'product-specification'"
            tabindex="-1"
            :specification="form.bicycle_tire_specification"
            :locked="Boolean(form.parent_id)"
            :error="errors.bicycle_tire_specification"
            :catalog-items="schwalbeTireCatalogItems"
            :catalog-loading="schwalbeTireCatalogLoading"
            :catalog-error="schwalbeTireCatalogError"
            :selected-article-no="selectedSchwalbeTireArticleNo"
            @catalog-model-select="applySelectedSchwalbeTireModel"
            @retry-catalog="fetchSchwalbeTireCatalog"
          />

          <AdminFormSection v-if="activeStepId === 'sales-variants'" id="bicycle-tire-sales-skus" tabindex="-1" title="销售 SKU 与库存" description="外胎技术规格属于商品；SKU 只维护实际销售编码、价格、履约重量、物流模板和库存。">
            <div class="min-w-0 rounded-lg border">
              <ProductVariantEditor
                :variants="form.variants"
                :default-index="defaultVariantIndex"
                :shipping-templates="shippingTemplates"
                :supplier-cost-visible="supplierCostVisible"
                :supplier-cost-can-edit="supplierCostCanEdit"
                :supplier-cost-loading="supplierCostLoading"
                :supplier-cost-saving="supplierCostSaving"
                :supplier-cost-pending="supplierCostPending"
                :supplier-cost-error="supplierCostError"
                :supplier-cost-last-saved-at="supplierCostLastSavedAt"
                :supplier-cost-drafts="supplierCostDrafts"
                :currency="form.currency"
                class="min-w-0 p-3"
                @add="emit('add-variant')"
                @remove="emit('remove-variant', $event)"
                @set-default="emit('set-default-variant', $event)"
                @set-active="(...args) => emit('set-variant-active', ...args)"
                @retry-supplier-cost="emit('retry-supplier-cost')"
              />
            </div>
            <p v-if="errors.variants" class="mt-2 text-[14px] font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeStepId === 'media'"
            id="bicycle-tire-media-section"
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
            id-prefix="bicycle-tire"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            description="控制外胎商品的公开状态、售后资料和前台精选展示。"
            notice="销售 SKU 的重量和线路计费模板在上方维护。"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />
        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 rounded-b-[32px] border-t bg-background/95 px-5 py-4 backdrop-blur">
          <Button type="button" variant="outline" @click="requestBicycleTireProductEditorOpenChange(false)">取消</Button>
          <Button v-if="activeStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">上一步</Button>
          <Button v-if="activeStepIndex < bicycleTireEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">下一步</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? '请先处理成本资料' : submitting ? '保存中' : mode === 'create' ? '创建外胎商品' : '保存外胎商品' }}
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
import BicycleTireDedicatedProductSpecificationFields from '@/components/admin/product/BicycleTireDedicatedProductSpecificationFields.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductVariantEditor from '@/components/admin/product/ProductVariantEditor.vue'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'
import schwalbeTireCatalogApi, { type SchwalbeTireCatalogItem } from '@/api/schwalbeTireCatalog'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { ProductMediaType, ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import type { BicycleTireDedicatedProductEditorForm } from '@/modules/product/bicycleTireDedicatedProductEditorTypes'
import { createBicycleTireProductFormValuesFromSchwalbeCatalogItem } from '@/modules/product/bicycleTireDedicatedSpecificationFormValuesAndValidation'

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

const bicycleTireEditorSteps = [
  {
    id: 'product-details',
    label: '商品资料',
    errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'],
    matchesError: (currentErrors) => Boolean(currentErrors.bicycle_tire_specification && /model_name/.test(currentErrors.bicycle_tire_specification)),
  },
  { id: 'customs-information', label: '清关与编号', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'product-specification', label: '外胎规格', errorKeys: ['bicycle_tire_specification'] },
  { id: 'sales-variants', label: '销售 SKU', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布设置', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
]

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  saveRevision?: number
  submitting?: boolean
  form: BicycleTireDedicatedProductEditorForm
  errors?: Record<string, string>
  bicycleTireSystemCategoryDisplayPath: string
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

const schwalbeTireCatalogItems = ref<SchwalbeTireCatalogItem[]>([])
const schwalbeTireCatalogLoading = ref(false)
const schwalbeTireCatalogError = ref('')
const selectedSchwalbeTireArticleNo = computed(() => String(props.form.bicycle_tire_specification?.article_no || ''))

const fetchSchwalbeTireCatalog = async (): Promise<void> => {
  schwalbeTireCatalogLoading.value = true
  schwalbeTireCatalogError.value = ''
  try {
    schwalbeTireCatalogItems.value = await schwalbeTireCatalogApi.list()
  } catch (error) {
    console.error('Failed to load Schwalbe tire catalog:', error)
    schwalbeTireCatalogError.value = '读取 Schwalbe 型号目录失败，请重试。'
  } finally {
    schwalbeTireCatalogLoading.value = false
  }
}

const applySelectedSchwalbeTireModel = (articleNo: string): void => {
  if (!articleNo || articleNo === '__none__') return
  const item = schwalbeTireCatalogItems.value.find(candidate => candidate.article_no === articleNo)
  if (!item) return
  const values = createBicycleTireProductFormValuesFromSchwalbeCatalogItem(item)
  props.form.bicycle_tire_specification = values.bicycle_tire_specification
  props.form.standard_product_identifier = values.standard_product_identifier
  emit('clear-error', 'bicycle_tire_specification')
  emit('clear-error', 'standard_product_identifier')
}

watch(() => props.open, (open) => {
  if (open) void fetchSchwalbeTireCatalog()
}, { immediate: true })

const productModel = computed({
  get: () => props.form.bicycle_tire_specification?.model_name || '',
  set: (value: string) => {
    if (props.form.bicycle_tire_specification) props.form.bicycle_tire_specification.model_name = value
  },
})
const bicycleTireModelValidationError = computed(() => {
  const specificationError = props.errors.bicycle_tire_specification || ''
  return /model_name/.test(specificationError) ? specificationError : ''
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
  steps: bicycleTireEditorSteps,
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

const handleBicycleTireEditorOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => {
    requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' }))
  })
}

const handleBicycleTireProductEditorFormSubmit = (): void => {
  emit('submit')
}

const requestBicycleTireProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  if (!open && initialFormSnapshot.value !== JSON.stringify(props.form) && !window.confirm('有未保存的修改，确定关闭外胎编辑窗口？')) return
  emit('update:open', open)
}
</script>

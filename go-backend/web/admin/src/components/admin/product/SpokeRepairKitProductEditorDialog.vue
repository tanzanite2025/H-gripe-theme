<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      size="full"
      mobile-height="available"
      data-spoke-repair-kit-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleSpokeRepairKitDialogOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="submitSpokeRepairKitProductForm">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? '新建辐条修补件' : '编辑辐条修补件' }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField label="商品分类" inline required :error="errors.category">
            <Input :model-value="categoryDisplayPath" class="truncate" aria-label="商品分类" disabled />
          </AdminFormField>
          <AdminFormField label="语言" inline required :error="errors.locale">
            <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" locked-title="商品语言已锁定" />
          </AdminFormField>
          <AdminFormField label="主基准币种" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <ProductEditorStepNavigation
          :steps="spokeRepairKitEditorSteps"
          :active-step-id="activeStepId"
          :disabled="submitting"
          @select-step="selectProductEditorStep"
        />

        <div ref="scrollContainer" class="min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]" @wheel.stop @touchmove.stop>
          <AdminFormSection v-if="activeStepId === 'product-details'" id="spoke-repair-kit-basic-information" tabindex="-1" title="基础信息">
            <div class="grid gap-4 md:grid-cols-3">
              <AdminFormField label="商品名称" required :error="errors.name">
                <Input v-model="form.name" placeholder="请输入商品名称" @input="clearSpokeRepairKitFormError('name')" />
              </AdminFormField>
              <AdminFormField label="商品品牌">
                <Select :model-value="form.brand_id || '__none__'" @update:model-value="setSpokeRepairKitProductBrand($event)">
                  <SelectTrigger class="w-full"><SelectValue placeholder="未设置品牌" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">未设置品牌</SelectItem>
                    <SelectItem v-for="brand in brands" :key="brand.id" :value="String(brand.id)" :disabled="brand.is_enabled === false && String(form.brand_id) !== String(brand.id)">
                      {{ brand.name }}{{ brand.is_enabled === false ? '（停用）' : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField label="Slug" required :error="errors.slug">
                <Input v-model="form.slug" class="font-mono" placeholder="例如 dt-swiss-spoke-repair-kit" @input="clearSpokeRepairKitFormError('slug')" />
              </AdminFormField>
              <AdminFormField label="简短描述" class="md:col-span-2">
                <Textarea v-model="form.short_description" class="min-h-20" placeholder="用于列表和摘要展示" />
              </AdminFormField>
              <AdminFormField label="详细描述" class="md:col-span-3" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="clearSpokeRepairKitFormError('description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <ProductCustomsSection
            v-if="activeStepId === 'customs-information'"
            id="spoke-repair-kit-customs-information"
            tabindex="-1"
            :form="form"
            :errors="errors"
            :customs-classifications="availableSpokeRepairKitCustomsClassifications"
            customs-description-placeholder="例如 Bicycle spoke repair kit"
            description="清关字段和资料模板沿用现有商品字段，申报价值按订单处理。"
            @customs-classification-select="handleSpokeRepairKitCustomsClassificationSelect"
            @customs-classification-manual-edit="handleSpokeRepairKitCustomsManualEdit"
            @clear-error="clearSpokeRepairKitFormError"
          />

          <AdminFormSection v-if="activeStepId === 'fitment'" id="spoke-repair-kit-compatible-wheelsets" tabindex="-1" title="适配轮组型号" description="只能从已核验的轮组型号目录中多选；这些型号会直接成为前台买家的单选项。">
            <SpokeRepairKitModelPicker
              :models="models"
              :selected-keys="form.model_keys"
              :loading="modelsLoading"
              :error="modelsError"
              @update:selected-keys="form.model_keys = $event; clearSpokeRepairKitFormError('model_keys')"
              @retry="loadSpokeRepairKitWheelsetModels"
            />
            <p v-if="errors.model_keys" class="mt-2 text-[14px] font-medium text-destructive">{{ errors.model_keys }}</p>
          </AdminFormSection>

          <AdminFormSection v-if="activeStepId === 'sales-variants'" id="spoke-repair-kit-sales-variants" tabindex="-1" title="销售 SKU" description="修补包使用一个销售 SKU；价格、成本、重量和库存按 SKU 维护。">
            <div class="grid gap-4 md:grid-cols-3 lg:grid-cols-6">
              <AdminFormField label="SKU" required :error="errors.variants">
                <Input v-model="defaultSpokeRepairKitSalesVariant.sku" class="font-mono" placeholder="例如 DT-SPOKE-KIT" @input="clearSpokeRepairKitFormError('variants')" />
              </AdminFormField>
              <AdminFormField label="价格" required :error="errors.variants">
                <Input v-model="defaultSpokeRepairKitSalesVariant.price" inputmode="decimal" type="text" placeholder="例如 29.90" @input="clearSpokeRepairKitFormError('variants')" />
              </AdminFormField>
              <AdminFormField v-if="supplierCostVisible && supplierCostDrafts[0]" label="成本">
                <ProductVariantSupplierCostDialog
                  :variant="defaultSpokeRepairKitSalesVariant"
                  :draft="supplierCostDrafts[0]"
                  :currency="form.currency"
                  :can-edit="supplierCostCanEdit"
                  :loading="supplierCostLoading"
                  :saving="supplierCostSaving"
                  :pending="supplierCostPending"
                  :error="supplierCostError"
                  :last-saved-at="supplierCostLastSavedAt"
                  @retry="retrySpokeRepairKitSupplierCostSave"
                />
              </AdminFormField>
              <AdminFormField label="重量（克）">
                <Input v-model.number="defaultSpokeRepairKitSalesVariant.weight_grams" type="number" min="0" step="1" />
              </AdminFormField>
              <AdminFormField label="线路计费模板" description-on-demand description="仅用于这个 SKU，可选择一个或多个模板。">
                <ProductShippingBillingTemplateSelectionDialog
                  v-model="defaultSpokeRepairKitSalesVariant.shipping_template_ids"
                  :shipping-templates="shippingTemplates"
                  :selection-context="`SKU ${defaultSpokeRepairKitSalesVariant.sku || '修补包'}`"
                />
              </AdminFormField>
              <AdminFormField label="库存" required :error="errors.variants">
                <Input v-model.number="defaultSpokeRepairKitSalesVariant.stock" type="number" min="0" step="1" @input="clearSpokeRepairKitFormError('variants')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeStepId === 'media'"
            id="spoke-repair-kit-media-section"
            tabindex="-1"
            :media-items="form.media"
            :variants="form.variants"
            :uploading="uploadingMedia"
            :error="errors.media"
            @upload="(...args) => handleMediaUpload(...args)"
            @add-url="addMediaUrl"
            @clear-error="clearSpokeRepairKitFormError('media')"
            @set-primary="setPrimaryMedia"
            @move="moveMedia"
            @remove="removeMedia"
          />

          <ProductPublishingSection
            v-if="activeStepId === 'publishing'"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            id-prefix="spoke-repair-kit"
            description="控制商品的公开状态、物流资料、售后资料和前台精选展示。"
            @product-information-template-select="(...args) => setSpokeRepairKitInformationTemplate(...args)"
          />
        </div>

        <DialogFooter class="mx-0 mb-0 w-full min-w-0 shrink-0 flex-wrap border-t px-5 py-3 overflow-visible">
          <Button type="button" variant="outline" @click="emit('update:open', false)">取消</Button>
          <Button v-if="activeStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">上一步</Button>
          <Button v-if="activeStepIndex < spokeRepairKitEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">下一步</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? '请先处理成本资料' : submitting ? '保存中' : (mode === 'create' ? '创建修补件商品' : '保存修补件商品') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { validateProductDeclarationIdentifiers } from '@/modules/product/productRequiredMerchantManufacturerAndOptionalStandardIdentifierValidation'
import { computed, nextTick, reactive, ref, toRef, watch } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import { toast } from 'vue-sonner'
import productApi from '@/api/products'
import spokeRepairKitCatalogApi, { type SpokeRepairKitCatalogModel } from '@/api/spokeRepairKitCatalog'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import ProductEditorStepNavigation from '@/components/admin/product/ProductEditorStepNavigation.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductVariantSupplierCostDialog from '@/components/admin/product/ProductVariantSupplierCostDialog.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductShippingBillingTemplateSelectionDialog from '@/components/admin/product/ProductShippingBillingTemplateSelectionDialog.vue'
import SpokeRepairKitModelPicker from '@/components/admin/product/SpokeRepairKitModelPicker.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { buildProductMediaFormValues } from '@/lib/productMedia'
import { useProductMediaManager } from '@/composables/product/useProductMediaManager'
import { useProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'

interface BrandRecord { id: number | string; name: string; is_enabled?: boolean }
interface LanguageOption { value: string; label: string }
interface TemplateRecord { id: number | string; name: string; locale?: string; is_enabled?: boolean; enabled?: boolean }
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

const spokeRepairKitEditorSteps = [
  { id: 'product-details', label: '基础信息', errorKeys: ['category', 'name', 'slug', 'locale', 'currency', 'description'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'fitment', label: '适配型号', errorKeys: ['model_keys'] },
  { id: 'sales-variants', label: 'SKU 与成本', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布设置', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
]

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  product?: Record<string, any> | null
  categoryId?: number | string | null
  categoryDisplayPath?: string
  brands?: BrandRecord[]
  defaultLocale?: string
  currency?: string
  languageOptions?: LanguageOption[]
  shippingTemplates?: TemplateRecord[]
  afterSalesTemplates?: TemplateRecord[]
  packagingTemplates?: TemplateRecord[]
  customsClassifications?: CustomsClassificationRecord[]
  supplierCostVisible?: boolean
  supplierCostCanEdit?: boolean
}>(), {
  open: false,
  mode: 'create',
  product: null,
  categoryId: null,
  categoryDisplayPath: '',
  brands: () => [],
  defaultLocale: 'en',
  currency: 'USD',
  languageOptions: () => [],
  shippingTemplates: () => [],
  afterSalesTemplates: () => [],
  packagingTemplates: () => [],
  customsClassifications: () => [],
  supplierCostVisible: false,
  supplierCostCanEdit: false,
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'saved', value: any): void
}>()

const scrollContainer = ref<HTMLElement | null>(null)
const models = ref<SpokeRepairKitCatalogModel[]>([])
const modelsLoading = ref(false)
const modelsError = ref('')
const submitting = ref(false)
const errors = reactive<Record<string, string>>({})
const spokeRepairKitStepErrors = computed(() => errors)
const {
  activeStepId,
  activeStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: spokeRepairKitEditorSteps,
  open: toRef(props, 'open'),
  errors: spokeRepairKitStepErrors,
  scrollContainer,
})

const createEmptySpokeRepairKitSalesVariant = (overrides: Record<string, any> = {}): Record<string, any> => ({
  id: null,
  shipping_template_ids: [],
  sku: '',
  title: '',
  currency: props.currency,
  price: '',
  price_minor: 0,
  stock: 0,
  weight_grams: 0,
  is_default: true,
  is_active: true,
  sort_order: 0,
  ...overrides,
})

const form = reactive<any>({
  id: null,
  product_category_id: null,
  brand_id: null,
  after_sales_template_id: null,
  packaging_template_id: null,
  customs_classification_profile_id: null,
  hs_code: '',
  cn_code: '',
  country_of_origin: '',
  customs_description: '',
  merchant_product_identifier: '',
  manufacturer_product_identifier: '',
  standard_product_identifier: '',
  name: '',
  slug: '',
  description: '',
  short_description: '',
  currency: props.currency,
  status: 'active',
  locale: props.defaultLocale,
  featured: false,
  media: [],
  model_keys: [],
  variants: [createEmptySpokeRepairKitSalesVariant()],
})

const clearSpokeRepairKitFormErrors = (): void => Object.keys(errors).forEach((key) => delete errors[key])
const clearSpokeRepairKitFormError = (key: string): void => { delete errors[key] }
const defaultSpokeRepairKitSalesVariant = computed(() => form.variants[0] || (form.variants[0] = createEmptySpokeRepairKitSalesVariant()))

const getSpokeRepairKitCurrencyMinorUnitCount = (value: unknown): number => {
  const code = String(value || '').trim().toUpperCase()
  if (['BHD', 'IQD', 'JOD', 'KWD', 'LYD', 'OMR', 'TND'].includes(code)) return 3
  if (['BIF', 'CLP', 'DJF', 'GNF', 'JPY', 'KMF', 'KRW', 'MGA', 'PYG', 'RWF', 'UGX', 'VND', 'VUV', 'XAF', 'XOF', 'XPF'].includes(code)) return 0
  return 2
}
const convertSpokeRepairKitMinorAmountToMajorDisplayValue = (value: unknown, currency: unknown): string => {
  const minor = Number(value)
  if (!Number.isFinite(minor)) return ''
  const units = getSpokeRepairKitCurrencyMinorUnitCount(currency)
  return (minor / (10 ** units)).toFixed(units)
}
const convertSpokeRepairKitMajorAmountToMinorUnits = (value: unknown, currency: unknown): number => {
  const major = Number(value)
  return Number.isFinite(major) ? Math.round(major * (10 ** getSpokeRepairKitCurrencyMinorUnitCount(currency))) : 0
}
const readSpokeRepairKitVariantPriceForForm = (variant: any, product: any): string => {
  const explicit = variant?.price_decimal || variant?.price
  if (explicit !== undefined && explicit !== null && String(explicit).trim() !== '') return String(explicit)
  return variant?.price_minor == null
    ? String(product?.price_decimal || '')
    : convertSpokeRepairKitMinorAmountToMajorDisplayValue(variant.price_minor, variant?.currency || product?.currency || props.currency)
}
const buildSpokeRepairKitWheelsetModelKeyFromRecord = (item: any): string => `${item?.brand_slug || item?.brandSlug || ''}:${item?.wheelset_model_slug || item?.slug || ''}`.toLowerCase()

const populateSpokeRepairKitProductForm = (product: Record<string, any> | null): void => {
  clearSpokeRepairKitFormErrors()
  const rawVariant = Array.isArray(product?.variants) ? product.variants.find((item: any) => item?.is_default) || product.variants[0] : null
  const currency = String(product?.currency || props.currency || 'USD').toUpperCase()
  const variant = rawVariant || createEmptySpokeRepairKitSalesVariant({ currency })
  Object.assign(form, {
    id: product?.id || null,
    product_category_id: props.categoryId || null,
    brand_id: product?.brand_id ?? product?.brand?.id ?? null,
    after_sales_template_id: product?.after_sales_template_id ?? product?.after_sales_template?.id ?? null,
    packaging_template_id: product?.packaging_template_id ?? product?.packaging_template?.id ?? null,
    customs_classification_profile_id: product?.customs_classification_profile_id ?? product?.customs_classification_profile?.id ?? null,
    hs_code: String(product?.hs_code || ''),
    cn_code: String(product?.cn_code || ''),
    country_of_origin: String(product?.country_of_origin || ''),
    customs_description: String(product?.customs_description || ''),
    merchant_product_identifier: String(product?.merchant_product_identifier || ''),
    manufacturer_product_identifier: String(product?.manufacturer_product_identifier || ''),
    standard_product_identifier: String(product?.standard_product_identifier || ''),
    name: String(product?.name || ''),
    slug: String(product?.slug || ''),
    description: String(product?.description || ''),
    short_description: String(product?.short_description || product?.short_desc || ''),
    currency,
    status: String(product?.status || 'active'),
    locale: String(product?.locale || props.defaultLocale || 'en'),
    featured: Boolean(product?.featured),
    model_keys: Array.isArray(product?.spoke_repair_kit_models)
      ? product.spoke_repair_kit_models.map(buildSpokeRepairKitWheelsetModelKeyFromRecord).filter((key: string) => key !== ':')
      : [],
    media: buildProductMediaFormValues(product || {}),
    variants: [createEmptySpokeRepairKitSalesVariant({
      id: variant?.id || null,
      shipping_template_ids: Array.isArray(variant.shipping_template_ids) ? [...variant.shipping_template_ids] : [],
      sku: String(variant?.sku || product?.sku || ''),
      title: String(variant?.title || ''),
      currency: String(variant?.currency || currency).toUpperCase(),
      price: readSpokeRepairKitVariantPriceForForm(variant, product),
      price_minor: Number(variant?.price_minor || 0),
      stock: Number(variant?.stock ?? product?.stock ?? 0),
      weight_grams: Number(variant?.weight_grams ?? variant?.weight ?? 0),
      is_default: true,
      is_active: variant?.is_active !== false,
    })],
  })
}

const loadSpokeRepairKitWheelsetModels = async (): Promise<void> => {
  modelsLoading.value = true
  modelsError.value = ''
  try {
    models.value = await spokeRepairKitCatalogApi.listSpokeRepairKitWheelsetModels()
  } catch (error) {
    console.error('Failed to load spoke repair-kit wheelset models:', error)
    modelsError.value = '读取轮组型号目录失败，请重试。'
  } finally {
    modelsLoading.value = false
  }
}

const mediaManager = useProductMediaManager(form, { clearFieldError: clearSpokeRepairKitFormError })
const { uploadingMedia, addMediaUrl, handleMediaUpload, setPrimaryMedia, moveMedia, removeMedia, normalizeFormMedia } = mediaManager

const costManager = useProductSupplierCostProfitDraft()
const {
  loading: supplierCostLoading,
  saving: supplierCostSaving,
  pending: supplierCostPending,
  loadError: supplierCostLoadError,
  saveError: supplierCostSaveError,
  lastSavedAt: supplierCostLastSavedAt,
  rowsForVariants,
  loadForProduct: loadSupplierCostForProduct,
  saveForProduct: saveSupplierCostForProduct,
  retryPending: retrySupplierCostPending,
} = costManager
const supplierCostError = computed(() => supplierCostLoadError.value || supplierCostSaveError.value)
const supplierCostDrafts = computed(() => rowsForVariants(form.variants, form.name, form.currency))

const loadSpokeRepairKitSupplierCostData = async (): Promise<void> => {
  if (!props.supplierCostVisible) {
    costManager.reset()
    return
  }
  if (props.mode === 'edit' && props.product) await loadSupplierCostForProduct(form)
  else costManager.reset()
}

const availableSpokeRepairKitCustomsClassifications = computed(() => props.customsClassifications.filter((profile) => (
  String(profile.id) === String(form.customs_classification_profile_id || '')
  || profile.status === 'active'
)))

const setSpokeRepairKitProductBrand = (value: unknown): void => { form.brand_id = value === '__none__' ? null : Number(value) }
const setSpokeRepairKitInformationTemplate = (field: 'after_sales_template_id' | 'packaging_template_id', value: unknown): void => { form[field] = value === '__none__' ? null : Number(value) }
const handleSpokeRepairKitCustomsClassificationSelect = (value: unknown): void => {
  if (value === '__none__') {
    form.customs_classification_profile_id = null
    return
  }
  const profile = props.customsClassifications.find((item) => String(item.id) === String(value))
  if (!profile) return
  form.customs_classification_profile_id = profile.id
  form.hs_code = String(profile.hs_code || '')
  form.cn_code = String(profile.cn_code || '')
  form.country_of_origin = String(profile.country_of_origin || '').toUpperCase()
  form.customs_description = String(profile.customs_description || '')
}
const handleSpokeRepairKitCustomsManualEdit = (field: string): void => {
  form.customs_classification_profile_id = null
  clearSpokeRepairKitFormError(field)
}

const buildSpokeRepairKitSalesVariantPayload = (): Record<string, any> => {
  const variant = defaultSpokeRepairKitSalesVariant.value
  return {
    ...(variant.id ? { id: variant.id } : {}),
    shipping_template_ids: [...variant.shipping_template_ids],
    sku: String(variant.sku || '').trim(),
    title: String(variant.title || '').trim(),
    currency: form.currency,
    price_minor: convertSpokeRepairKitMajorAmountToMinorUnits(variant.price, form.currency),
    stock: Number(variant.stock || 0),
    weight_grams: Number(variant.weight_grams || 0),
    is_default: true,
    is_active: variant.is_active !== false,
    sort_order: 0,
  }
}

const validateSpokeRepairKitProductForm = (): boolean => {
  clearSpokeRepairKitFormErrors()
  Object.assign(errors, validateProductDeclarationIdentifiers(form))
  const variant = defaultSpokeRepairKitSalesVariant.value
  if (!form.name.trim()) errors.name = '请输入商品名称'
  if (!/^[a-z0-9]+(?:[_-][a-z0-9]+)*$/.test(form.slug.trim())) errors.slug = '请输入小写字母、数字、下划线或短横线组成的 slug'
  if (!form.locale) errors.locale = '请选择语言'
  if (!/^[A-Z]{3}$/.test(form.currency)) errors.currency = '商品币种无效'
  if (!form.model_keys.length) errors.model_keys = '至少选择一个适配轮组型号'
  if (!variant.sku.trim()) errors.variants = '请输入 SKU'
  if (convertSpokeRepairKitMajorAmountToMinorUnits(variant.price, form.currency) <= 0) errors.variants = '价格必须大于 0'
  if (!Number.isFinite(Number(variant.stock)) || Number(variant.stock) < 0) errors.variants = '库存不能为负数'
  if (form.hs_code && !/^\d{6}$/.test(form.hs_code)) errors.hs_code = 'HS Code 必须是 6 位数字'
  if (form.cn_code && !/^\d{8}$/.test(form.cn_code)) errors.cn_code = 'CN Code 必须是 8 位数字'
  if (form.country_of_origin && !/^[A-Z]{2}$/.test(String(form.country_of_origin).toUpperCase())) errors.country_of_origin = '请输入 2 位国家代码，例如 CN'
  if (String(form.customs_description || '').length > 255) errors.customs_description = '英文报关品名不能超过 255 个字符'
  const media = normalizeFormMedia()
  if (form.media.some((item: any) => !String(item.url || '').trim())) errors.media = '媒体条目必须填写 URL，空条目请删除'
  else if (media.filter((item: any) => item.media_type === 'image' && item.is_primary).length > 1) errors.media = '商品主图只能设置一张'
  if (!props.categoryId) errors.category = '辐条修补件分类尚未加载'
  if (Object.keys(errors).length) {
    toast.error('请检查修补件商品表单中的必填项')
    return false
  }
  return true
}

const submitSpokeRepairKitProductForm = async (): Promise<void> => {
  if (!validateSpokeRepairKitProductForm() || submitting.value || supplierCostPending.value) return
  submitting.value = true
  const payload = {
    product_category_id: Number(props.categoryId),
    brand_id: form.brand_id ? Number(form.brand_id) : null,
    after_sales_template_id: form.after_sales_template_id,
    packaging_template_id: form.packaging_template_id,
    customs_classification_profile_id: form.customs_classification_profile_id || null,
    hs_code: String(form.hs_code || '').trim(),
    cn_code: String(form.cn_code || '').trim(),
    country_of_origin: String(form.country_of_origin || '').trim().toUpperCase(),
    customs_description: String(form.customs_description || '').trim(),
    merchant_product_identifier: String(form.merchant_product_identifier || '').trim(),
    manufacturer_product_identifier: String(form.manufacturer_product_identifier || '').trim(),
    standard_product_identifier: String(form.standard_product_identifier || '').trim(),
    name: form.name.trim(),
    slug: form.slug.trim().toLowerCase(),
    description: form.description,
    short_description: form.short_description,
    currency: form.currency,
    fulfillment_mode: 'stock',
    status: form.status,
    locale: form.locale,
    featured: Boolean(form.featured),
    variants: [buildSpokeRepairKitSalesVariantPayload()],
    media: normalizeFormMedia(),
    spoke_repair_kit_model_keys: [...form.model_keys],
  }

  try {
    if (props.supplierCostVisible && supplierCostLoadError.value) {
      toast.warning('成本资料尚未加载完成，请处理后再保存')
      return
    }
    const saved = props.mode === 'edit' && form.id
      ? await productApi.update(form.id, payload)
      : await productApi.create(payload)
    emit('saved', saved)

    if (props.supplierCostVisible && props.supplierCostCanEdit) {
      const costResult = await saveSupplierCostForProduct(saved)
      if (!costResult.success) {
        toast.warning('商品已保存，成本与利润资料待重试')
        return
      }
    }

    toast.success(props.mode === 'edit' ? '辐条修补件已保存' : '辐条修补件已创建')
    emit('update:open', false)
  } catch (error: any) {
    console.error('Failed to save spoke repair-kit product:', error)
    toast.error(error?.response?.data?.error || '辐条修补件保存失败')
  } finally {
    submitting.value = false
  }
}

const retrySpokeRepairKitSupplierCostSave = async (): Promise<void> => {
  if (!props.supplierCostCanEdit) return
  const result = await retrySupplierCostPending()
  if (result.success) toast.success('成本与利润资料已重试保存')
  else toast.error('成本与利润资料重试失败')
}

const handleSpokeRepairKitDialogOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })))
}

watch(() => props.open, (open) => {
  if (!open) return
  populateSpokeRepairKitProductForm(props.product)
  void loadSpokeRepairKitWheelsetModels()
  void loadSpokeRepairKitSupplierCostData()
}, { immediate: true })
watch(() => props.product, (product) => {
  if (!props.open) return
  populateSpokeRepairKitProductForm(product)
  void loadSpokeRepairKitSupplierCostData()
})
</script>

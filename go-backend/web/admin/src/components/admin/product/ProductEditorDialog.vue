<template>
  <Dialog :open="open" @update:open="requestProductEditorOpenChange">
    <DialogContent
      size="full"
      mobile-height="available"
      data-product-editor-dialog
      class="admin-product-editor-dialog flex h-[94dvh] max-h-[calc(100dvh-1rem)] flex-col gap-0 overflow-hidden p-0 data-[size=full]:w-[95dvw]"
      @open-auto-focus="handleOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="handleProductEditorFormSubmit">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? '添加' : '编辑' }}{{ productEditorTitle }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField label="商品分类" inline :required="hasDedicatedSystemCategory" :error="errors.product_category_id">
            <Input v-if="hasDedicatedSystemCategory" :model-value="dedicatedSystemCategoryDisplayPath" disabled />
            <Select v-else :model-value="productCategorySelectValue" @update:model-value="emit('product-category-select', $event)">
              <SelectTrigger class="w-full"><SelectValue placeholder="未设置分类" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">未设置分类</SelectItem>
                <SelectItem
                  v-for="category in productCategories.filter(item => item.slug !== carbonRimSystemCategorySlug)"
                  :key="category.id"
                  :value="String(category.id)"
                  :disabled="category.is_enabled === false && String(form.product_category_id) !== String(category.id)"
                  :style="{ paddingLeft: `${0.75 + Math.max(0, Number(category.depth || 1) - 1) * 1}rem` }"
                >
                  {{ category.name }}{{ category.is_enabled === false ? '（停用）' : '' }}
                </SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
          <AdminFormField label="语言" inline required :error="errors.locale">
            <StorefrontLocaleSelect
              v-model="form.locale"
              :language-options="languageOptions"
              :disabled="mode === 'edit'"
              :locked="mode === 'edit'"
              locked-title="商品语言已锁定"
            />
          </AdminFormField>
          <AdminFormField label="主基准币种" inline required :error="errors.currency">
            <Input v-model="form.currency" class="font-mono uppercase" disabled />
          </AdminFormField>
        </div>

        <nav v-if="isDedicatedCarbonRim" aria-label="碳纤维车圈商品录入步骤" class="min-w-0 shrink-0 overflow-x-auto border-b px-5 py-3 [scrollbar-width:thin]">
          <ol class="mx-auto flex w-max min-w-full items-center justify-center gap-2">
            <li v-for="(step, index) in carbonRimEditorSteps" :key="step.id" class="flex shrink-0 items-center gap-2">
              <button
                type="button"
                :aria-current="index === currentCarbonRimEditorStepIndex ? 'step' : undefined"
                :disabled="submitting"
                class="flex items-center gap-2 whitespace-nowrap rounded-md px-2 py-1 text-left transition-colors hover:bg-muted/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-wait"
                @click="moveToCarbonRimEditorStep(step.id)"
              >
                <span
                  :class="index === currentCarbonRimEditorStepIndex
                    ? 'border-primary bg-primary text-primary-foreground'
                    : index < currentCarbonRimEditorStepIndex
                      ? 'border-primary/40 bg-primary/10 text-primary'
                      : 'border-border bg-muted/40 text-muted-foreground'"
                  class="flex size-7 shrink-0 items-center justify-center rounded-full border text-xs font-bold tabular-nums"
                >{{ index + 1 }}</span>
                <span :class="index === currentCarbonRimEditorStepIndex ? 'font-semibold text-foreground' : 'text-muted-foreground'" class="text-sm">{{ step.label }}</span>
              </button>
              <span v-if="index < carbonRimEditorSteps.length - 1" aria-hidden="true" class="h-px w-5 bg-border sm:w-10" />
            </li>
          </ol>
        </nav>

        <ProductEditorStepNavigation
          v-if="!isDedicatedCarbonRim"
          :steps="productEditorSteps"
          :active-step-id="activeProductEditorStepId"
          :disabled="submitting"
          @select-step="selectProductEditorStep"
        />

        <div
          ref="scrollContainer"
          class="product-editor-dialog__scroll min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]"
          @wheel.stop
          @touchmove.stop
        >
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ message }}</p>
          </div>
          <AdminFormSection v-if="isDedicatedCarbonRim ? activeCarbonRimEditorStep === 'product-details' : activeProductEditorStepId === 'product-details'" id="product-basic-information" tabindex="-1" title="基础信息">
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
              <AdminFormField v-if="isDedicatedCarbonRim" label="型号" required :error="carbonRimModelValidationError">
                <Input v-model="carbonRimModel" maxlength="120" @input="emit('clear-error', 'carbon_rim_specification')" />
              </AdminFormField>
              <AdminFormField v-else-if="isDedicatedCarbonSpoke" label="型号" required :error="carbonSpokeModelValidationError">
                <Input v-model="carbonSpokeModel" maxlength="160" :disabled="Boolean(form.parent_id)" @input="emit('clear-error', 'carbon_spoke_specification')" />
              </AdminFormField>
              <AdminFormField v-else-if="!form.product_type" label="型号">
                <Input v-model="form.generic_product_schema.model" placeholder="例如 ABC-100" />
              </AdminFormField>
              <AdminFormField label="Slug" required :error="errors.slug">
                <Input v-model="form.slug" placeholder="例如 crystal-bracelet" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField label="简短描述" class="lg:col-span-4">
                <Textarea v-model="form.short_description" class="min-h-20" placeholder="用于列表和摘要展示" />
              </AdminFormField>
              <AdminFormField label="详细描述" class="lg:col-span-4" :error="errors.description">
                <ProductDescriptionEditor
                  v-model="form.description"
                  @update:model-value="emit('clear-error', 'description')"
                />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <ProductCustomsSection
            v-if="isDedicatedCarbonRim ? activeCarbonRimEditorStep === 'customs-information' : activeProductEditorStepId === 'customs-information'"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit')"
            @clear-error="emit('clear-error', $event)"
          />

          <AdminFormSection
            v-if="!isDedicatedCarbonRim && !form.product_type && activeProductEditorStepId === 'product-specification'"
            id="product-schema-facts"
            title="产品结构化信息"
            description="普通商品可选填写；用于前台 Product Schema。未知字段可以留空，不影响商品创建。"
          >
            <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              <AdminFormField label="材料" description-on-demand description="对应 Schema.org material">
                <Input v-model="form.generic_product_schema.material" placeholder="例如 Aluminum" />
              </AdminFormField>
              <AdminFormField label="颜色" description-on-demand description="对应 Schema.org color">
                <Input v-model="form.generic_product_schema.color" placeholder="例如 Black" />
              </AdminFormField>
              <AdminFormField label="尺寸" description-on-demand description="对应 Schema.org size">
                <Input v-model="form.generic_product_schema.size" placeholder="例如 700C" />
              </AdminFormField>
              <AdminFormField label="产品重量（克）" description-on-demand description="产品级净重；SKU 重量仍用于履约和运费">
                <Input v-model.number="form.generic_product_schema.weight_g" type="number" min="0" step="0.01" placeholder="可留空" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <CarbonSpokeDedicatedProductSpecificationFields
            v-if="isDedicatedCarbonSpoke && form.carbon_spoke_specification && activeProductEditorStepId === 'product-specification'"
            tabindex="-1"
            :specification="form.carbon_spoke_specification"
            :locked="Boolean(form.parent_id)"
            :error="errors.carbon_spoke_specification"
          />
          <CarbonRimDedicatedProductSpecificationFields v-if="isDedicatedCarbonRim && activeCarbonRimEditorStep === 'rim-specification'" tabindex="-1" :specification="form.carbon_rim_specification" :locked="Boolean(form.parent_id)" :draft="form.status === 'inactive'" :error="errors.carbon_rim_specification" />
          <AdminFormSection v-if="isDedicatedCarbonRim ? activeCarbonRimEditorStep === 'sales-variants' : activeProductEditorStepId === 'sales-variants'" id="product-sales-variants" tabindex="-1" :title="isDedicatedCarbonRim ? '销售规格与库存' : 'SKU 与库存'" :description="isDedicatedCarbonRim ? '每个 SKU 对应真实销售组合；孔数、涂装和水标在 SKU 中选择或通过弹窗编辑选项图片。' : supplierCostVisible ? '按实际销售方式添加 SKU；名称、编码、价格、成本、重量、线路计费和库存由每个 SKU 独立维护。' : '按实际销售方式添加 SKU；名称、编码、价格、成本、重量、线路计费和库存由每个 SKU 独立维护。'">
            <div class="min-w-0 rounded-lg border">
              <ProductVariantEditor
                :dedicated-carbon-rim="isDedicatedCarbonRim"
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
                :carbon-rim-finish-options="form.carbon_rim_specification?.finish_options || []"
                :carbon-rim-decal-options="form.carbon_rim_specification?.decal_options || []"
                :carbon-rim-product-status="form.status"
                :carbon-rim-can-add-variants="!form.parent_id"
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
                @apply-carbon-rim-excel-import="applyCarbonRimExcelImport"
              />
            </div>
            <p v-if="errors.variants" class="mt-2 text-[14px] font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="isDedicatedCarbonRim ? activeCarbonRimEditorStep === 'media' : activeProductEditorStepId === 'media'"
            id="product-media-section"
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
            v-if="isDedicatedCarbonRim ? activeCarbonRimEditorStep === 'publishing' : activeProductEditorStepId === 'publishing'"
            id="product-publishing-section"
            tabindex="-1"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            description="控制商品的公开状态和前台可见性。"
            notice="重量和线路计费模板按 SKU 独立维护，请在销售规格中设置。"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />

          <div v-if="isDedicatedCarbonRim && activeCarbonRimEditorStep === 'publishing'" id="carbon-rim-save-review" class="border-t py-2 text-[14px] text-muted-foreground">
            单只碳纤维碟刹车圈 · {{ form.carbon_rim_specification?.model || '型号待填写' }} · {{ form.variants.length }} 个销售 SKU · {{ form.media.length }} 项媒体
          </div>
        </div>
        <DialogFooter class="mx-0 mb-0 shrink-0 rounded-b-[32px] border-t bg-background/95 px-5 py-4 backdrop-blur">
          <Button type="button" variant="outline" @click="requestProductEditorOpenChange(false)">取消</Button>
          <Button v-if="activeEditorStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousEditorStep">上一步</Button>
          <Button v-if="activeEditorStepIndex < activeEditorStepCount - 1" type="button" :disabled="submitting" @click="moveToNextEditorStep">下一步</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? '请先处理成本资料' : submitting ? '保存中' : '保存商品' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, toRef, watch } from 'vue'
import CarbonSpokeDedicatedProductSpecificationFields from './CarbonSpokeDedicatedProductSpecificationFields.vue'
import CarbonRimDedicatedProductSpecificationFields from './CarbonRimDedicatedProductSpecificationFields.vue'
import type { PropType } from 'vue'
import { carbonRimSystemCategorySlug } from '@/modules/product/carbonRimRequiredSystemCategorySelection'
import { LoaderCircle } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import ProductEditorStepNavigation from '@/components/admin/product/ProductEditorStepNavigation.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductVariantEditor from '@/components/admin/product/ProductVariantEditor.vue'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { useProductEditorStepNavigation } from '@/composables/product/useProductEditorStepNavigation'
import type { CarbonRimProductEditorStepId, ProductFormRecord } from '@/modules/product/productEditorTypes'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'

interface ProductBrandRecord {
  id: number
  name: string
  slug: string
  is_enabled?: boolean
}

interface ProductCategoryRecord {
  id: number
  slug: string
  name: string
  depth: number
  is_enabled?: boolean
}

interface ShippingTemplateRecord {
  id: number
  name: string
  enabled?: boolean
}

interface InformationTemplateRecord {
  id: number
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

const scrollContainer = ref<HTMLElement | null>(null)

const handleOpenAutoFocus = (event: Event) => {
  event.preventDefault()
  void nextTick(() => {
    requestAnimationFrame(() => {
      scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
    })
  })
}

const props = defineProps({
  open: { type: Boolean, default: false },
  mode: { type: String, default: 'create' },
  saveRevision: { type: Number, default: 0 },
  submitting: { type: Boolean, default: false },
  form: { type: Object as PropType<ProductFormRecord>, required: true },
  errors: { type: Object as PropType<Record<string, string>>, default: () => ({}) },
  brands: { type: Array as PropType<ProductBrandRecord[]>, default: () => [] },
  productCategories: { type: Array as PropType<ProductCategoryRecord[]>, default: () => [] },
  defaultVariantIndex: { type: Number, default: 0 },
  productCategorySelectValue: { type: String, default: '__none__' },
  carbonRimSystemCategoryDisplayPath: { type: String, required: true },
  carbonSpokeSystemCategoryDisplayPath: { type: String, default: '' },
  brandSelectValue: { type: String, default: '__none__' },
  shippingTemplates: { type: Array as PropType<ShippingTemplateRecord[]>, default: () => [] },
  afterSalesTemplates: { type: Array as PropType<InformationTemplateRecord[]>, default: () => [] },
  packagingTemplates: { type: Array as PropType<InformationTemplateRecord[]>, default: () => [] },
  customsClassifications: { type: Array as PropType<CustomsClassificationRecord[]>, default: () => [] },
  uploadingMedia: { type: Boolean, default: false },
  supplierCostVisible: { type: Boolean, default: false },
  supplierCostCanEdit: { type: Boolean, default: false },
  supplierCostLoading: { type: Boolean, default: false },
  supplierCostSaving: { type: Boolean, default: false },
  supplierCostPending: { type: Boolean, default: false },
  supplierCostError: { type: String, default: '' },
  supplierCostLastSavedAt: { type: String, default: '' },
  supplierCostDrafts: { type: Array as PropType<ProductSupplierCostProfitDraft[]>, default: () => [] },
  languageOptions: { type: Array as PropType<LanguageOption[]>, default: () => [] },
})

const isDedicatedCarbonRim = computed(() => props.form.product_type === 'carbon_rim')
const isDedicatedCarbonSpoke = computed(() => props.form.product_type === 'carbon_spoke')
const carbonRimModel = computed({
  get: () => props.form.carbon_rim_specification?.model || '',
  set: (value: string) => {
    if (props.form.carbon_rim_specification) props.form.carbon_rim_specification.model = value
  },
})
const carbonSpokeModel = computed({
  get: () => props.form.carbon_spoke_specification?.model || '',
  set: (value: string) => {
    if (props.form.carbon_spoke_specification) props.form.carbon_spoke_specification.model = value
  },
})
const carbonRimModelValidationError = computed(() => {
  const specificationError = props.errors.carbon_rim_specification || ''
  return /型号|model/i.test(specificationError) ? specificationError : ''
})
const carbonSpokeModelValidationError = computed(() => {
  const specificationError = props.errors.carbon_spoke_specification || ''
  return /碳纤维辐条型号/.test(specificationError) ? specificationError : ''
})
const hasDedicatedSystemCategory = computed(() => isDedicatedCarbonRim.value || isDedicatedCarbonSpoke.value)
const dedicatedSystemCategoryDisplayPath = computed(() => (
  isDedicatedCarbonSpoke.value ? props.carbonSpokeSystemCategoryDisplayPath : props.carbonRimSystemCategoryDisplayPath
))
const productEditorTitle = computed(() => {
  if (isDedicatedCarbonSpoke.value) return '碳纤维辐条'
  if (isDedicatedCarbonRim.value) return '碳纤维车圈'
  return '商品'
})
const productEditorSteps = [
  {
    id: 'product-details',
    label: '商品资料',
    errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'],
    matchesError: (currentErrors) => Boolean(currentErrors.carbon_spoke_specification && /碳纤维辐条型号/.test(currentErrors.carbon_spoke_specification)),
  },
  { id: 'product-specification', label: '产品规格', errorKeys: ['generic_product_schema', 'carbon_spoke_specification'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: 'SKU 与成本', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布设置', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
]
const productEditorSections = [
  { id: 'product-basic-information', label: '商品资料' },
  { id: 'product-sales-variants', label: '销售 SKU' },
  { id: 'product-media-section', label: '图片视频' },
  { id: 'product-publishing-section', label: '物流与售后' },
]
const carbonRimEditorSteps = [
  { id: 'product-details', label: '商品资料', errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'] },
  { id: 'rim-specification', label: '车圈规格', errorKeys: ['carbon_rim_specification'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: 'SKU 与成本', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布与核对', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
] as const
const carbonSpokeEditorSections = [
  productEditorSections[0],
  { id: 'carbon-spoke-specifications', label: '辐条规格' },
  ...productEditorSections.slice(1),
]
const visibleProductEditorSections = computed(() => {
  if (isDedicatedCarbonSpoke.value) return carbonSpokeEditorSections
  return productEditorSections
})
const productEditorStepErrors = computed(() => isDedicatedCarbonRim.value ? {} : props.errors)
const {
  activeStepId: activeProductEditorStepId,
  activeStepIndex: activeProductEditorStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: productEditorSteps,
  open: toRef(props, 'open'),
  errors: productEditorStepErrors,
  scrollContainer,
})
const activeCarbonRimEditorStep = ref<CarbonRimProductEditorStepId>('product-details')
const currentCarbonRimEditorStepIndex = computed(() => carbonRimEditorSteps.findIndex((step) => step.id === activeCarbonRimEditorStep.value))
const activeEditorStepIndex = computed(() => (
  isDedicatedCarbonRim.value ? currentCarbonRimEditorStepIndex.value : activeProductEditorStepIndex.value
))
const activeEditorStepCount = computed(() => (
  isDedicatedCarbonRim.value ? carbonRimEditorSteps.length : productEditorSteps.length
))
const moveToCarbonRimEditorStep = async (stepId: CarbonRimProductEditorStepId): Promise<void> => {
  activeCarbonRimEditorStep.value = stepId
  await nextTick()
  scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })
}
const moveToPreviousCarbonRimEditorStep = (): void => {
  const previousStep = carbonRimEditorSteps[currentCarbonRimEditorStepIndex.value - 1]
  if (previousStep) void moveToCarbonRimEditorStep(previousStep.id)
}
const moveToNextCarbonRimEditorStep = (): void => {
  const nextStep = carbonRimEditorSteps[currentCarbonRimEditorStepIndex.value + 1]
  if (nextStep) void moveToCarbonRimEditorStep(nextStep.id)
}
const moveToPreviousEditorStep = (): void => {
  if (isDedicatedCarbonRim.value) moveToPreviousCarbonRimEditorStep()
  else moveToPreviousProductEditorStep()
}
const moveToNextEditorStep = (): void => {
  if (isDedicatedCarbonRim.value) moveToNextCarbonRimEditorStep()
  else moveToNextProductEditorStep()
}
const initialProductEditorValues = ref('')
const applyCarbonRimExcelImport = (payload: {
  variants: ProductFormRecord['variants']
  finishOptions: NonNullable<ProductFormRecord['carbon_rim_specification']>['finish_options']
  decalOptions: NonNullable<ProductFormRecord['carbon_rim_specification']>['decal_options']
}): void => {
  props.form.variants.splice(0, props.form.variants.length, ...payload.variants)
  if (props.form.carbon_rim_specification) {
    props.form.carbon_rim_specification.finish_options.splice(
      0,
      props.form.carbon_rim_specification.finish_options.length,
      ...payload.finishOptions,
    )
    props.form.carbon_rim_specification.decal_options.splice(
      0,
      props.form.carbon_rim_specification.decal_options.length,
      ...payload.decalOptions,
    )
  }
  emit('clear-error', 'variants')
  emit('clear-error', 'carbon_rim_specification')
}
const handleProductEditorFormSubmit = (): void => emit('submit')
watch(() => props.open, async (open) => {
  if (!open) return
  activeCarbonRimEditorStep.value = 'product-details'
  await nextTick()
  initialProductEditorValues.value = JSON.stringify(props.form)
})
watch(() => props.saveRevision, async (saveRevision) => {
  if (!props.open || saveRevision === 0) return
  await nextTick()
  initialProductEditorValues.value = JSON.stringify(props.form)
}, { flush: 'post' })
watch(() => JSON.stringify(props.errors), async (errorState) => {
  if (!props.open || !isDedicatedCarbonRim.value || !errorState || errorState === '{}') return
  const currentErrors = JSON.parse(errorState) as Record<string, string>
  const errorKeys = Object.keys(currentErrors)
  const carbonRimSpecificationError = currentErrors.carbon_rim_specification || ''
  const carbonRimModelError = errorKeys.includes('carbon_rim_specification') && /型号|model/i.test(carbonRimSpecificationError)
  const firstInvalidStep = carbonRimModelError
    ? carbonRimEditorSteps[0]
    : carbonRimEditorSteps.find((step) => step.errorKeys.some((errorKey) => errorKeys.includes(errorKey)))
  if (firstInvalidStep) await moveToCarbonRimEditorStep(firstInvalidStep.id)
}, { flush: 'post' })
const requestProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  if (!open && hasDedicatedSystemCategory.value && initialProductEditorValues.value !== JSON.stringify(props.form)) {
    if (!window.confirm(`有未保存的修改，确定关闭${productEditorTitle.value}编辑窗口？`)) return
  }
  emit('update:open', open)
}

const emit = defineEmits([
  'update:open',
  'submit',
  'clear-error',
  'product-category-select',
  'product-brand-select',
  'product-information-template-select',
  'customs-classification-select',
  'customs-classification-manual-edit',
  'add-variant',
  'remove-variant',
  'set-default-variant',
  'set-variant-active',
  'upload-media',
  'add-media-url',
  'set-primary-media',
  'move-media',
  'remove-media',
  'retry-supplier-cost',
])
</script>

<style scoped>
.product-editor-dialog__scroll {
  max-height: 100%;
}
</style>


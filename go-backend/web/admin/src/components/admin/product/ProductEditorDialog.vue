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
        <DialogTitle>{{ mode === 'create' ? '添加商品' : '编辑商品' }}</DialogTitle>
        </DialogHeader>

        <div class="grid shrink-0 grid-cols-1 gap-3 border-b px-5 py-3 md:grid-cols-3">
          <AdminFormField label="商品分类" inline :error="errors.product_category_id">
            <Select :model-value="productCategorySelectValue" @update:model-value="emit('product-category-select', $event)">
              <SelectTrigger class="w-full"><SelectValue placeholder="未设置分类" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">未设置分类</SelectItem>
                <SelectItem
                  v-for="category in productCategories"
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

        <ProductEditorStepNavigation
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
          <AdminFormSection v-if="activeProductEditorStepId === 'product-details'" id="product-basic-information" tabindex="-1" title="基础信息">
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
              <AdminFormField label="型号">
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
            v-if="activeProductEditorStepId === 'customs-information'"
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit')"
            @clear-error="emit('clear-error', $event)"
          />

          <AdminFormSection
            v-if="activeProductEditorStepId === 'product-specification'"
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
              <AdminFormField label="产品重量（克）" description-on-demand description="产品级净重，用于商品结构化信息展示。">
                <Input v-model.number="form.generic_product_schema.weight_g" type="number" min="0" step="0.01" placeholder="可留空" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <AdminFormSection v-if="activeProductEditorStepId === 'sales-variants'" id="product-sales-variants" tabindex="-1" title="SKU 与库存" description="按实际销售方式添加 SKU；名称、编码、价格、成本、重量、线路计费和库存由每个 SKU 独立维护。">
            <div class="min-w-0 rounded-lg border">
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
            <p v-if="errors.variants" class="mt-2 text-[14px] font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductMediaSection
            v-if="activeProductEditorStepId === 'media'"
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
            v-if="activeProductEditorStepId === 'publishing'"
            id="product-publishing-section"
            tabindex="-1"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            description="控制商品的公开状态和前台可见性。"
            notice="重量和线路计费模板按 SKU 独立维护，请在销售规格中设置。"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />

        </div>
        <DialogFooter class="mx-0 mb-0 shrink-0 rounded-b-[32px] border-t bg-background/95 px-5 py-4 backdrop-blur">
          <Button type="button" variant="outline" @click="requestProductEditorOpenChange(false)">取消</Button>
          <Button v-if="activeProductEditorStepIndex > 0" type="button" variant="outline" :disabled="submitting" @click="moveToPreviousProductEditorStep">上一步</Button>
          <Button v-if="activeProductEditorStepIndex < productEditorSteps.length - 1" type="button" :disabled="submitting" @click="moveToNextProductEditorStep">下一步</Button>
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
import { nextTick, ref, toRef } from 'vue'
import type { PropType } from 'vue'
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
import type { ProductFormRecord } from '@/modules/product/productEditorTypes'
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

const productEditorSteps = [
  { id: 'product-details', label: '商品资料', errorKeys: ['name', 'slug', 'product_category_id', 'locale', 'currency', 'description'] },
  { id: 'product-specification', label: '产品规格', errorKeys: ['generic_product_schema'] },
  { id: 'customs-information', label: '清关资料', errorKeys: ['hs_code', 'cn_code', 'country_of_origin', 'customs_description', 'customs_classification_profile_id', 'merchant_product_identifier', 'manufacturer_product_identifier', 'standard_product_identifier'] },
  { id: 'sales-variants', label: 'SKU 与成本', errorKeys: ['variants'] },
  { id: 'media', label: '商品媒体', errorKeys: ['media'] },
  { id: 'publishing', label: '发布设置', errorKeys: ['status', 'after_sales_template_id', 'packaging_template_id', 'featured'] },
]
const {
  activeStepId: activeProductEditorStepId,
  activeStepIndex: activeProductEditorStepIndex,
  selectProductEditorStep,
  moveToPreviousProductEditorStep,
  moveToNextProductEditorStep,
} = useProductEditorStepNavigation({
  steps: productEditorSteps,
  open: toRef(props, 'open'),
  errors: toRef(props, 'errors'),
  scrollContainer,
})
const handleProductEditorFormSubmit = (): void => emit('submit')
const requestProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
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


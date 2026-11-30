<template>
  <Dialog :open="open" @update:open="requestHubProductEditorOpenChange">
    <DialogContent
      size="full"
      data-hub-product-editor-dialog
      class="!flex h-[94dvh] max-h-[calc(100dvh-1rem)] !w-[95dvw] !max-w-[95dvw] flex-col gap-0 overflow-hidden p-0"
      style="overflow: hidden;"
      @open-auto-focus="handleHubEditorOpenAutoFocus"
    >
      <form class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="emit('submit')">
        <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
          <DialogTitle>{{ mode === 'create' ? '新建花鼓商品' : '编辑花鼓商品' }}</DialogTitle>
          <DialogDescription>产品级填写型号、用途和共用规格；每个 SKU 填写实际销售的接口配置。</DialogDescription>
        </DialogHeader>

        <div
          ref="scrollContainer"
          class="min-h-0 min-w-0 flex-1 space-y-4 overflow-x-hidden overflow-y-auto overscroll-contain px-5 pb-8 pt-4 [scrollbar-gutter:stable]"
          @wheel.stop
          @touchmove.stop
        >
          <div v-if="Object.keys(errors).length" role="alert" class="rounded-md border border-destructive/40 p-3 text-sm text-destructive">
            <p v-for="(message, key) in errors" :key="key">{{ message }}</p>
          </div>

          <AdminFormSection id="hub-basic-information" title="商品资料" description="填写花鼓商品信息和销售分类。">
            <div class="grid gap-4 md:grid-cols-3">
              <AdminFormField label="商品名称" required :error="errors.name">
                <Input v-model="form.name" placeholder="请输入商品名称" @input="emit('clear-error', 'name')" />
              </AdminFormField>
              <AdminFormField label="商品品牌">
                <Select :model-value="brandSelectValue" @update:model-value="emit('product-brand-select', String($event))">
                  <SelectTrigger class="w-full"><SelectValue placeholder="未设置品牌" /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__none__">未设置品牌</SelectItem>
                    <SelectItem v-for="brand in brands" :key="brand.id" :value="String(brand.id)" :disabled="brand.is_enabled === false && String(form.brand_id) !== String(brand.id)">
                      {{ brand.name }}{{ brand.is_enabled === false ? '（停用）' : '' }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField label="商品分类" required description="花鼓商品固定归入此系统分类。">
                <Input :model-value="hubSystemCategoryDisplayPath" disabled />
              </AdminFormField>
              <AdminFormField label="Slug" required :error="errors.slug">
                <Input v-model="form.slug" placeholder="例如 dt-swiss-240-front-hub" @input="emit('clear-error', 'slug')" />
              </AdminFormField>
              <AdminFormField label="语言" required :error="errors.locale" :description="mode === 'edit' ? '商品语言已锁定；其他语言请从翻译管理创建。' : ''">
                <StorefrontLocaleSelect v-model="form.locale" :language-options="languageOptions" :disabled="mode === 'edit'" :locked="mode === 'edit'" locked-title="商品语言已锁定" />
              </AdminFormField>
              <AdminFormField label="主基准币种" required>
                <Input v-model="form.currency" class="font-mono uppercase" disabled />
              </AdminFormField>
              <AdminFormField label="简短描述" class="md:col-span-3">
                <Textarea v-model="form.short_description" class="min-h-20" placeholder="用于列表和摘要展示" />
              </AdminFormField>
              <AdminFormField label="详细描述" class="md:col-span-3" :error="errors.description">
                <ProductDescriptionEditor v-model="form.description" @update:model-value="emit('clear-error', 'description')" />
              </AdminFormField>
            </div>
          </AdminFormSection>

          <ProductCustomsSection
            :form="form"
            :errors="errors"
            :customs-classifications="customsClassifications"
            customs-description-placeholder="例如 Bicycle hub"
            manufacturer-identifier-label="制造商产品识别码（MPN）"
            manufacturer-identifier-description="填写制造商真实产品编号，最多 70 个字符。"
            standard-identifier-label="EAN / GTIN（选填）"
            standard-identifier-description="填写校验位正确的 GTIN；没有编码时留空。"
            description="清关资料沿用商品公共字段。"
            @customs-classification-select="emit('customs-classification-select', $event)"
            @customs-classification-manual-edit="emit('customs-classification-manual-edit', $event)"
            @clear-error="emit('clear-error', $event)"
          />

          <HubDedicatedProductSpecificationFields
            :specification="form.hub_specification!"
            :locked="Boolean(form.parent_id)"
            :sales-unit-locked="mode === 'edit' || Boolean(form.parent_id)"
            :error="errors.hub_specification"
            @sales-unit-change="handleHubSalesUnitChange"
          />

          <AdminFormSection id="hub-sales-variants" title="销售 SKU" description="每行对应真实库存、价格和机械接口一致的可售配置。">
            <div class="min-w-0 overflow-x-auto rounded-md border">
              <ProductVariantEditor
                :variants="form.variants"
                :default-index="defaultVariantIndex"
                :shipping-templates="shippingTemplates"
                :dedicated-hub="true"
                :hub-sales-unit="form.hub_specification?.sales_unit || 'front_hub'"
                :engineering-facts-locked="Boolean(form.parent_id)"
                class="min-w-0 p-3"
                @add="emit('add-variant')"
                @remove="emit('remove-variant', $event)"
                @set-default="emit('set-default-variant', $event)"
                @set-active="(...args) => emit('set-variant-active', ...args)"
              />
            </div>
            <p v-if="errors.variants" class="mt-2 text-xs font-medium text-destructive">{{ errors.variants }}</p>
          </AdminFormSection>

          <ProductProfitabilitySection
            v-if="supplierCostVisible"
            :variants="form.variants"
            :drafts="supplierCostDrafts"
            :currency="form.currency"
            :can-edit="supplierCostCanEdit"
            :loading="supplierCostLoading"
            :saving="supplierCostSaving"
            :pending="supplierCostPending"
            :error="supplierCostError"
            :last-saved-at="supplierCostLastSavedAt"
            @retry="emit('retry-supplier-cost')"
          />

          <ProductMediaSection
            id="hub-media-section"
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
            id-prefix="hub"
            :form="form"
            :after-sales-templates="afterSalesTemplates"
            :packaging-templates="packagingTemplates"
            description="控制花鼓商品公开状态、售后资料和前台精选展示。"
            @product-information-template-select="(...args) => emit('product-information-template-select', ...args)"
          />
        </div>

        <DialogFooter class="mx-0 mb-0 shrink-0 border-t px-5 py-4">
          <Button type="button" variant="outline" @click="requestHubProductEditorOpenChange(false)">取消</Button>
          <Button type="submit" :disabled="submitting || supplierCostPending || uploadingMedia">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ supplierCostPending ? '请先处理成本资料' : submitting ? '保存中' : mode === 'create' ? '创建花鼓商品' : '保存花鼓商品' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import { LoaderCircle } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import HubDedicatedProductSpecificationFields from '@/components/admin/product/HubDedicatedProductSpecificationFields.vue'
import ProductCustomsSection from '@/components/admin/product/ProductCustomsSection.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import ProductMediaSection from '@/components/admin/product/ProductMediaSection.vue'
import ProductProfitabilitySection from '@/components/admin/product/ProductProfitabilitySection.vue'
import ProductPublishingSection from '@/components/admin/product/ProductPublishingSection.vue'
import ProductVariantEditor from '@/components/admin/product/ProductVariantEditor.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { ProductMediaType, ProductFormRecord, ShippingTemplateRecord } from '@/modules/product/productEditorTypes'
import {
  createEmptyHubProductPositionFactsForm,
  synchronizeHubVariantPositionsForSalesUnit,
  type HubSalesUnitFormValue,
} from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'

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

const props = withDefaults(defineProps<{
  open?: boolean
  mode?: 'create' | 'edit'
  submitting?: boolean
  form: ProductFormRecord
  errors?: Record<string, string>
  hubSystemCategoryDisplayPath: string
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
  (event: 'product-brand-select', value: string): void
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

const scrollContainer = ref<HTMLElement | null>(null)
const initialFormSnapshot = ref('')

watch(() => props.open, async (open) => {
  if (!open) return
  await nextTick()
  initialFormSnapshot.value = JSON.stringify(props.form)
})

const handleHubEditorOpenAutoFocus = (event: Event): void => {
  event.preventDefault()
  void nextTick(() => requestAnimationFrame(() => scrollContainer.value?.scrollTo({ top: 0, behavior: 'auto' })))
}

const requestHubProductEditorOpenChange = (open: boolean): void => {
  if (!open && (props.submitting || props.uploadingMedia)) return
  if (!open && initialFormSnapshot.value !== JSON.stringify(props.form) && !window.confirm('有未保存的修改，确定关闭花鼓编辑窗口？')) return
  emit('update:open', open)
}

const handleHubSalesUnitChange = (value: HubSalesUnitFormValue): void => {
  if (!props.form.hub_specification) return
  const hubSpecification = props.form.hub_specification
  hubSpecification.sales_unit = value
  hubSpecification.front_hub = value === 'rear_hub'
    ? null
    : hubSpecification.front_hub || createEmptyHubProductPositionFactsForm()
  hubSpecification.rear_hub = value === 'front_hub'
    ? null
    : hubSpecification.rear_hub || createEmptyHubProductPositionFactsForm()
  synchronizeHubVariantPositionsForSalesUnit(props.form.variants, value)
  emit('clear-error', 'hub_specification')
  emit('clear-error', 'variants')
}
</script>

<style scoped>
:global([data-hub-product-editor-dialog]) {
  display: flex !important;
  overflow: hidden !important;
}

:global([data-hub-product-editor-dialog] > form) {
  min-height: 0;
}
</style>

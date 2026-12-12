<template>
  <AdminFormSection title="税务与清关资料" :description="description" description-on-demand>
    <div class="mb-4 grid gap-3 rounded-lg border bg-muted/20 p-3 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
      <AdminFormField label="清关资料模板" description-on-demand description="与商品规格模板独立；选择后会填入 HS Code、CN Code、原产国代码和英文报关品名，仍可继续手动覆盖。">
        <Select :model-value="customsClassificationSelectValue" @update:model-value="emit('customs-classification-select', $event)">
          <SelectTrigger class="w-full"><SelectValue placeholder="请选择清关资料模板" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">不套用模板</SelectItem>
            <SelectItem v-for="profile in customsClassifications" :key="profile.id" :value="String(profile.id)">
              {{ profile.name }} · {{ profile.hs_code }}{{ profile.cn_code ? ` / ${profile.cn_code}` : '' }}
              <span v-if="profile.trade_remedy_risk_level && profile.trade_remedy_risk_level !== 'none'" class="font-medium text-red-700 dark:text-red-300">
                · {{ riskLevelLabel(profile.trade_remedy_risk_level) }}
              </span>
              <span v-if="profile.verified_at"> · 核验至 {{ formatCustomsVerificationDate(profile.verified_at) }}</span>
              <span
                class="ml-1 rounded-full border px-1.5 py-0.5 text-[14px] font-medium"
                :class="getCustomsReviewLifecycleStatusBadgeClass(getCustomsReviewLifecycleStatus(profile.verified_at, profile.review_due_at))"
              >
                {{ getCustomsReviewLifecycleStatusLabel(getCustomsReviewLifecycleStatus(profile.verified_at, profile.review_due_at)) }}
              </span>
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <Button type="button" variant="outline" size="sm" as-child>
        <RouterLink to="/catalog/customs-classifications">
          <Tags class="size-3.5" />
          清关资料中心
        </RouterLink>
      </Button>
      <div class="flex flex-wrap gap-2 text-[14px] lg:col-span-2">
        <span :class="form.hs_code ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">HS</span>
        <span :class="form.cn_code ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">CN</span>
        <span :class="form.country_of_origin ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">原产国</span>
        <span :class="form.customs_description ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">英文品名</span>
      </div>
      <div
        v-if="selectedCustomsTemplate && hasTradeRemedyRisk(selectedCustomsTemplate)"
        class="rounded-md border px-3 py-2 text-[14px] lg:col-span-2"
        :class="tradeRemedyRiskClass(selectedCustomsTemplate)"
      >
        <p class="font-semibold">贸易救济提示 {{ tradeRemedyRiskHeadline(selectedCustomsTemplate) }}</p>
        <p v-if="selectedCustomsTemplate.trade_remedy_declaration_advice" class="mt-1 whitespace-pre-line leading-5">
          {{ selectedCustomsTemplate.trade_remedy_declaration_advice }}
        </p>
      </div>
    </div>
    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
      <AdminFormField label="HS Code" description-on-demand description="6 位数字" :error="errors.hs_code">
        <Input v-model="form.hs_code" inputmode="numeric" maxlength="6" placeholder="例如 871499" @input="handleProductCustomsFieldManualEdit('hs_code')" />
      </AdminFormField>
      <AdminFormField label="CN Code" description-on-demand description="欧盟 8 位编码，可选" :error="errors.cn_code">
        <Input v-model="form.cn_code" inputmode="numeric" maxlength="8" placeholder="例如 87149990" @input="handleProductCustomsFieldManualEdit('cn_code')" />
      </AdminFormField>
      <AdminFormField label="原产国代码" description-on-demand description="2 位国家代码" :error="errors.country_of_origin">
        <Input v-model="form.country_of_origin" class="font-mono uppercase" maxlength="2" placeholder="例如 CN" @input="handleProductCustomsFieldManualEdit('country_of_origin')" />
      </AdminFormField>
      <AdminFormField label="英文报关品名" :error="errors.customs_description">
        <Input v-model="form.customs_description" maxlength="255" :placeholder="customsDescriptionPlaceholder" @input="handleProductCustomsFieldManualEdit('customs_description')" />
      </AdminFormField>
    </div>
    <div class="space-y-3 rounded-xl border border-border p-4">
      <div>
        <div class="flex items-center gap-1">
          <h4 class="text-sm font-bold">商品申报识别码</h4>
          <AdminHelpPopover
            label="商品申报识别码"
            :description="`用于各物流渠道申报。${identifiersBelongToSalesVariants ? '商家识别码在本区维护，制造商型号与 GTIN 在各销售 SKU 中填写。' : identifiersRequired ? '请按真实产品资料填写商家和制造商识别码。' : '无 SKU 的辐条草稿可暂不填写；录入销售 SKU 后再补齐真实识别码。'}`"
          />
        </div>
      </div>
      <div class="grid gap-4 md:grid-cols-3">
        <AdminFormField label="商家产品识别码（MPID）" for-id="product-merchant-identifier" :required="identifiersRequired" description-on-demand description="填写商家实际使用的产品识别码，最多 70 个字符" :error="errors.merchant_product_identifier">
          <Input id="product-merchant-identifier" v-model="form.merchant_product_identifier" :aria-required="identifiersRequired" :aria-invalid="Boolean(errors.merchant_product_identifier)" placeholder="填写商家产品识别码" @input="emit('clear-error', 'merchant_product_identifier')" />
        </AdminFormField>
        <AdminFormField v-if="!identifiersBelongToSalesVariants" :label="manufacturerIdentifierLabel" for-id="product-manufacturer-identifier" :required="identifiersRequired" description-on-demand :description="manufacturerIdentifierDescription" :error="errors.manufacturer_product_identifier">
          <Input id="product-manufacturer-identifier" v-model="form.manufacturer_product_identifier" :aria-required="identifiersRequired" :aria-invalid="Boolean(errors.manufacturer_product_identifier)" placeholder="填写制造商产品识别码" @input="emit('clear-error', 'manufacturer_product_identifier')" />
        </AdminFormField>
        <AdminFormField v-if="!identifiersBelongToSalesVariants" :label="standardIdentifierLabel" for-id="product-standard-identifier" description-on-demand :description="standardIdentifierDescription" :error="errors.standard_product_identifier">
          <Input id="product-standard-identifier" v-model="form.standard_product_identifier" :aria-invalid="Boolean(errors.standard_product_identifier)" :placeholder="standardIdentifierPlaceholder" @input="emit('clear-error', 'standard_product_identifier')" />
        </AdminFormField>
      </div>
    </div>
  </AdminFormSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { Tags } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminHelpPopover from '@/components/admin/AdminHelpPopover.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  customsTradeRemedyRiskLevelLabels,
  customsTradeRemedyRiskTagLabels,
  type CustomsTradeRemedyRiskLevel,
  type CustomsTradeRemedyRiskTag,
} from '@/modules/customs/customsClassificationTypes'
import {
  getCustomsReviewLifecycleStatus,
  getCustomsReviewLifecycleStatusBadgeClass,
  getCustomsReviewLifecycleStatusLabel,
} from '@/modules/customs/customsReviewLifecycle'

interface CustomsClassificationRecord {
  id: number | string
  name: string
  hs_code: string
  cn_code?: string
  verified_at?: string | null
  review_due_at?: string | null
  trade_remedy_risk_level?: CustomsTradeRemedyRiskLevel
  trade_remedy_risk_tags?: CustomsTradeRemedyRiskTag[]
  trade_remedy_declaration_advice?: string
}

const props = withDefaults(defineProps<{
  form: Record<string, any>
  errors?: Record<string, string>
  customsClassifications?: CustomsClassificationRecord[]
  description?: string
  customsDescriptionPlaceholder?: string
  manufacturerIdentifierLabel?: string
  manufacturerIdentifierDescription?: string
  standardIdentifierLabel?: string
  standardIdentifierDescription?: string
  standardIdentifierPlaceholder?: string
  identifiersBelongToSalesVariants?: boolean
  identifiersRequired?: boolean
}>(), {
  errors: () => ({}),
  customsClassifications: () => [],
  description: '维护商品的基础清关属性；申报价值不在产品上固定，后续按订单确认。',
  customsDescriptionPlaceholder: '例如 Bicycle frame',
  manufacturerIdentifierLabel: '制造商产品识别码（NSPID）',
  manufacturerIdentifierDescription: '填写制造商提供的真实产品编码，最多 70 个字符',
  standardIdentifierLabel: '国际标准商品编码（SPID）',
  standardIdentifierDescription: '有则填写，没有可留空，最多 70 个字符',
  standardIdentifierPlaceholder: '选填：国际标准商品编码',
  identifiersRequired: true,
  identifiersBelongToSalesVariants: false,
})

const emit = defineEmits<{
  (event: 'customs-classification-select', value: unknown): void
  (event: 'customs-classification-manual-edit', field: string): void
  (event: 'clear-error', field: string): void
}>()

const customsClassificationSelectValue = computed(() => (
  props.form.customs_classification_profile_id ? String(props.form.customs_classification_profile_id) : '__none__'
))

const selectedCustomsTemplate = computed(() => props.customsClassifications.find((profile) => (
  String(profile.id) === String(props.form.customs_classification_profile_id || '')
)) || null)

const handleProductCustomsFieldManualEdit = (field: string): void => {
  emit('customs-classification-manual-edit', field)
  emit('clear-error', field)
}

const formatCustomsVerificationDate = (value: string | null | undefined) => (
  value ? value.slice(0, 10) : '未记录'
)

const riskLevelLabel = (level: CustomsTradeRemedyRiskLevel | undefined): string => (
  customsTradeRemedyRiskLevelLabels[level || 'none'] || '无特别标记'
)

const riskTagLabel = (tag: string): string => (
  customsTradeRemedyRiskTagLabels[tag as CustomsTradeRemedyRiskTag] || tag
)

const tradeRemedyRiskHeadline = (template: CustomsClassificationRecord): string => {
  const tags = (template.trade_remedy_risk_tags || []).map(riskTagLabel)
  return `[${riskLevelLabel(template.trade_remedy_risk_level)}${tags.length ? `·${tags.join(' / ')}` : ''}]`
}

const hasTradeRemedyRisk = (template: CustomsClassificationRecord): boolean => (
  (template.trade_remedy_risk_level || 'none') !== 'none'
  || Boolean(template.trade_remedy_risk_tags?.length)
  || Boolean(template.trade_remedy_declaration_advice?.trim())
)

const tradeRemedyRiskClass = (template: CustomsClassificationRecord): string => {
  const level = template.trade_remedy_risk_level || 'none'
  return level === 'high' || level === 'critical'
    ? 'border-red-500/40 bg-red-500/10 text-red-800 dark:text-red-200'
    : 'border-amber-500/30 bg-amber-500/10 text-amber-800 dark:text-amber-200'
}
</script>

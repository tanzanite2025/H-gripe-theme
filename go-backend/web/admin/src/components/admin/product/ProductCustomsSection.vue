<template>
  <AdminFormSection :title="t('productManagement.editor.customs.title')" :description="description || t('productManagement.editor.customs.description')" description-on-demand>
    <div class="mb-4 grid gap-3 rounded-lg border bg-muted/20 p-3 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
      <AdminFormField :label="t('productManagement.editor.customs.template')" description-on-demand :description="t('productManagement.editor.customs.templateDescription')">
        <Select :model-value="customsClassificationSelectValue" @update:model-value="emit('customs-classification-select', $event)">
          <SelectTrigger class="w-full"><SelectValue :placeholder="t('productManagement.editor.customs.templatePlaceholder')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">{{ t('productManagement.editor.customs.doNotApplyTemplate') }}</SelectItem>
            <SelectItem v-for="profile in customsClassifications" :key="profile.id" :value="String(profile.id)">
              {{ profile.name }} · {{ profile.hs_code }}{{ profile.cn_code ? ` / ${profile.cn_code}` : '' }}
              <span v-if="profile.trade_remedy_risk_level && profile.trade_remedy_risk_level !== 'none'" class="font-medium text-red-700 dark:text-red-300">
                · {{ riskLevelLabel(profile.trade_remedy_risk_level) }}
              </span>
              <span v-if="profile.verified_at"> · {{ t('productManagement.editor.customs.verifiedThrough', { date: formatCustomsVerificationDate(profile.verified_at) }) }}</span>
              <span
                class="ml-1 rounded-full border px-1.5 py-0.5 text-[14px] font-medium"
                :class="getCustomsReviewLifecycleStatusBadgeClass(getCustomsReviewLifecycleStatus(profile.verified_at, profile.review_due_at))"
              >
                {{ reviewLifecycleStatusLabel(getCustomsReviewLifecycleStatus(profile.verified_at, profile.review_due_at)) }}
              </span>
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <Button type="button" variant="outline" size="sm" as-child>
        <RouterLink to="/catalog/customs-classifications">
          <Tags class="size-3.5" />
          {{ t('productManagement.editor.customs.customsCenter') }}
        </RouterLink>
      </Button>
      <div class="flex flex-wrap gap-2 text-[14px] lg:col-span-2">
        <span :class="form.hs_code ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">HS</span>
        <span :class="form.cn_code ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">CN</span>
        <span :class="form.country_of_origin ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">{{ t('productManagement.editor.customs.originCountry') }}</span>
        <span :class="form.customs_description ? 'bg-emerald-500/10 text-emerald-700' : 'bg-amber-500/10 text-amber-700'" class="rounded-full px-2 py-0.5 font-medium">{{ t('productManagement.editor.customs.englishProductName') }}</span>
      </div>
      <div
        v-if="selectedCustomsTemplate && hasTradeRemedyRisk(selectedCustomsTemplate)"
        class="rounded-md border px-3 py-2 text-[14px] lg:col-span-2"
        :class="tradeRemedyRiskClass(selectedCustomsTemplate)"
      >
        <p class="font-semibold">{{ t('productManagement.editor.customs.tradeRemedyNotice') }} {{ tradeRemedyRiskHeadline(selectedCustomsTemplate) }}</p>
        <p v-if="selectedCustomsTemplate.trade_remedy_declaration_advice" class="mt-1 whitespace-pre-line leading-5">
          {{ selectedCustomsTemplate.trade_remedy_declaration_advice }}
        </p>
      </div>
    </div>
    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
      <AdminFormField label="HS Code" description-on-demand :description="t('productManagement.editor.customs.hsCodeDescription')" :error="errors.hs_code">
        <Input v-model="form.hs_code" inputmode="numeric" maxlength="6" :placeholder="t('productManagement.editor.customs.hsCodePlaceholder')" @input="handleProductCustomsFieldManualEdit('hs_code')" />
      </AdminFormField>
      <AdminFormField label="CN Code" description-on-demand :description="t('productManagement.editor.customs.cnCodeDescription')" :error="errors.cn_code">
        <Input v-model="form.cn_code" inputmode="numeric" maxlength="8" :placeholder="t('productManagement.editor.customs.cnCodePlaceholder')" @input="handleProductCustomsFieldManualEdit('cn_code')" />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.customs.originCountry')" description-on-demand :description="t('productManagement.editor.customs.originCountryDescription')" :error="errors.country_of_origin">
        <Input v-model="form.country_of_origin" class="font-mono uppercase" maxlength="2" :placeholder="t('productManagement.editor.customs.originCountryPlaceholder')" @input="handleProductCustomsFieldManualEdit('country_of_origin')" />
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.customs.englishCustomsName')" :error="errors.customs_description">
        <Input v-model="form.customs_description" maxlength="255" :placeholder="customsDescriptionPlaceholder || t('productManagement.editor.customs.productFramePlaceholder')" @input="handleProductCustomsFieldManualEdit('customs_description')" />
      </AdminFormField>
    </div>
    <div class="space-y-3 rounded-xl border border-border p-4">
      <div>
        <div class="flex items-center gap-1">
          <h4 class="text-sm font-bold">{{ t('productManagement.editor.customs.identifierTitle') }}</h4>
          <AdminHelpPopover
            :label="t('productManagement.editor.customs.identifierHelpLabel')"
            :description="identifiersBelongToSalesVariants
              ? t('productManagement.editor.customs.merchantIdentifiersInSection')
              : identifiersRequired
                ? t('productManagement.editor.customs.enterVerifiedIdentifiers')
                : t('productManagement.editor.customs.spokeDraftIdentifiersOptional')"
          />
        </div>
      </div>
      <div class="grid gap-4 md:grid-cols-3">
        <AdminFormField :label="t('productManagement.editor.customs.merchantProductId')" for-id="product-merchant-identifier" :required="identifiersRequired" description-on-demand :description="t('productManagement.editor.customs.merchantProductIdDescription')" :error="errors.merchant_product_identifier">
          <Input id="product-merchant-identifier" v-model="form.merchant_product_identifier" :aria-required="identifiersRequired" :aria-invalid="Boolean(errors.merchant_product_identifier)" :placeholder="t('productManagement.editor.customs.merchantProductIdPlaceholder')" @input="emit('clear-error', 'merchant_product_identifier')" />
        </AdminFormField>
        <AdminFormField v-if="!identifiersBelongToSalesVariants" :label="manufacturerIdentifierLabel || t('productManagement.editor.customs.manufacturerProductId')" for-id="product-manufacturer-identifier" :required="identifiersRequired" description-on-demand :description="manufacturerIdentifierDescription || t('productManagement.editor.customs.manufacturerProductIdDescription')" :error="errors.manufacturer_product_identifier">
          <Input id="product-manufacturer-identifier" v-model="form.manufacturer_product_identifier" :aria-required="identifiersRequired" :aria-invalid="Boolean(errors.manufacturer_product_identifier)" :placeholder="t('productManagement.editor.customs.manufacturerProductIdPlaceholder')" @input="emit('clear-error', 'manufacturer_product_identifier')" />
        </AdminFormField>
        <AdminFormField v-if="!identifiersBelongToSalesVariants" :label="standardIdentifierLabel || t('productManagement.editor.customs.standardProductId')" for-id="product-standard-identifier" description-on-demand :description="standardIdentifierDescription || t('productManagement.editor.customs.standardProductIdDescription')" :error="errors.standard_product_identifier">
          <Input id="product-standard-identifier" v-model="form.standard_product_identifier" :aria-invalid="Boolean(errors.standard_product_identifier)" :placeholder="standardIdentifierPlaceholder || t('productManagement.editor.customs.standardProductIdPlaceholder')" @input="emit('clear-error', 'standard_product_identifier')" />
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
  type CustomsTradeRemedyRiskLevel,
  type CustomsTradeRemedyRiskTag,
} from '@/modules/customs/customsClassificationTypes'
import {
  getCustomsReviewLifecycleStatus,
  getCustomsReviewLifecycleStatusBadgeClass,
  type CustomsReviewLifecycleStatus,
} from '@/modules/customs/customsReviewLifecycle'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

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
  description: '',
  customsDescriptionPlaceholder: '',
  manufacturerIdentifierLabel: '',
  manufacturerIdentifierDescription: '',
  standardIdentifierLabel: '',
  standardIdentifierDescription: '',
  standardIdentifierPlaceholder: '',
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
  value ? value.slice(0, 10) : t('productManagement.editor.customs.unrecorded')
)

const riskLevelKeys: Record<CustomsTradeRemedyRiskLevel, string> = {
  none: 'none',
  low: 'low',
  medium: 'medium',
  high: 'high',
  critical: 'critical',
}
const riskTagKeys: Record<CustomsTradeRemedyRiskTag, string> = {
  eu_anti_dumping_attention: 'euAntiDumping',
  eu_complete_wheelset_anti_circumvention: 'euWheelsetAntiCircumvention',
  us_section_301_list_3_review: 'usSection301Review',
}
const reviewLifecycleKeys: Record<CustomsReviewLifecycleStatus, string> = {
  healthy: 'healthy',
  expiring_soon: 'expiringSoon',
  expired: 'expired',
  pending: 'pending',
}

const riskLevelLabel = (level: CustomsTradeRemedyRiskLevel | undefined): string => t(
  `productManagement.editor.customs.riskLevels.${riskLevelKeys[level || 'none']}`,
)

const riskTagLabel = (tag: string): string => {
  const translationKey = riskTagKeys[tag as CustomsTradeRemedyRiskTag]
  return translationKey ? t(`productManagement.editor.customs.riskTags.${translationKey}`) : tag
}

const reviewLifecycleStatusLabel = (status: CustomsReviewLifecycleStatus): string => {
  const translationKey = reviewLifecycleKeys[status]
  return t(`productManagement.editor.customs.reviewLifecycle.${translationKey}`)
}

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

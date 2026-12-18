<template>
  <section class="space-y-3 rounded-xl border border-emerald-500/20 bg-emerald-500/[0.035] p-3">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-sm font-bold text-foreground">{{ t('productManagement.editor.profitability.title') }}</h2>
          <span v-if="!canEdit" class="rounded-full bg-muted px-2 py-0.5 text-[14px] font-semibold text-muted-foreground">
            {{ t('productManagement.editor.profitability.readOnly') }}
          </span>
        </div>
        <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
          {{ t('productManagement.editor.profitability.description') }}
        </p>
      </div>
      <div class="text-right text-[14px] text-muted-foreground">
        <span v-if="loading">{{ t('productManagement.editor.profitability.loading') }}</span>
        <span v-else-if="saving">{{ t('productManagement.editor.profitability.saving') }}</span>
        <span v-else-if="lastSavedAt">{{ t('productManagement.editor.profitability.lastSaved', { time: formatSavedAt(lastSavedAt) }) }}</span>
      </div>
    </div>

    <div v-if="pending || error" class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2.5">
      <div class="flex min-w-0 items-start gap-2 text-[14px] leading-5 text-amber-800 dark:text-amber-200">
        <TriangleAlert class="mt-0.5 size-4 shrink-0" />
        <span>{{ error || t('productManagement.editor.profitability.savedWithPendingCost') }}</span>
      </div>
      <Button
        v-if="canEdit && pending"
        type="button"
        variant="outline"
        size="sm"
        :disabled="saving"
        @click="emit('retry')"
      >
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': saving }" />
        {{ t('productManagement.editor.profitability.retrySave') }}
      </Button>
    </div>

    <div v-if="!variants.length" class="rounded-lg border border-dashed px-3 py-5 text-center text-[14px] text-muted-foreground">
      {{ t('productManagement.editor.profitability.noVariants') }}
    </div>

    <template v-else>
      <div v-if="!hideVariantTabs" role="tablist" :aria-label="t('productManagement.editor.profitability.tabList')" class="flex gap-2 overflow-x-auto pb-1">
        <button
          v-for="(variant, index) in variants"
          :key="variantTabKey(variant, index)"
          :id="`product-profitability-tab-${index}`"
          type="button"
          role="tab"
          :aria-selected="activeVariantIndex === index"
          :aria-controls="`product-profitability-panel-${index}`"
          :tabindex="activeVariantIndex === index ? 0 : -1"
          class="flex min-w-36 shrink-0 flex-col items-start gap-1 rounded-lg border px-3 py-2 text-left transition-colors"
          :class="activeVariantIndex === index ? 'border-emerald-600 bg-emerald-500/10 text-foreground shadow-sm' : 'bg-background text-muted-foreground hover:bg-muted/60'"
          @click="selectVariantTab(index)"
          @keydown="handleVariantTabKeydown($event, index)"
        >
          <span class="max-w-56 truncate text-[14px] font-semibold">{{ variant.sku || t('productManagement.editor.profitability.skuNotEntered', { number: index + 1 }) }}</span>
          <span class="flex w-full items-center justify-between gap-2 text-[14px]">
            <span class="max-w-32 truncate">{{ variant.title || t('productManagement.editor.profitability.productSpecification') }}</span>
            <span :class="variantTabStatusClass(index)" class="shrink-0 font-semibold">{{ variantTabStatusLabel(index) }}</span>
          </span>
        </button>
      </div>

      <div
        v-for="(variant, index) in variants"
        v-show="activeVariantIndex === index"
        :id="`product-profitability-panel-${index}`"
        :key="`profit-variant-panel-${variantTabKey(variant, index)}`"
        role="tabpanel"
        :aria-labelledby="hideVariantTabs ? undefined : `product-profitability-tab-${index}`"
        :aria-label="t('productManagement.editor.profitability.detailsForVariant', { variant: variant.sku || t('productManagement.editor.profitability.variantNumber', { number: index + 1 }) })"
        class="space-y-3 rounded-xl border bg-background/80 p-3"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 border-b pb-2">
          <div class="flex min-w-0 items-center gap-2">
            <span class="rounded-md bg-muted px-2 py-1 font-mono text-[14px] font-bold">
              {{ variant.sku || t('productManagement.editor.profitability.skuNotEntered', { number: index + 1 }) }}
            </span>
            <span v-if="variant.title" class="min-w-0 truncate text-[14px] text-muted-foreground">{{ variant.title }}</span>
          </div>
          <div class="flex flex-wrap items-center gap-2 text-[14px] text-muted-foreground">
            <span>{{ t('productManagement.editor.profitability.sellingPrice') }} {{ formatMoney(effectiveSellingPriceMinor(variant, currency), currency) }}</span>
            <span v-if="calculationFor(index).status === 'ready' || calculationFor(index).status === 'warning'" class="font-semibold text-emerald-700 dark:text-emerald-300">
              {{ t('productManagement.editor.profitability.expectedGrossProfit') }} {{ formatMoney(calculationFor(index).grossProfitMinor, currency) }}
            </span>
          </div>
        </div>

        <div class="grid gap-3 xl:grid-cols-[minmax(0,1.05fr)_minmax(0,1.35fr)]">
          <div class="space-y-3">
            <div class="grid gap-3 sm:grid-cols-2">
              <AdminFormField :label="t('productManagement.editor.profitability.unitCost')" :required="true">
                <Input
                  :model-value="drafts[index].unitCostMinor == null ? undefined : minorToMajor(drafts[index].unitCostMinor, drafts[index].currency)"
                  type="number"
                  min="0"
                  step="0.01"
                  :placeholder="t('productManagement.editor.profitability.costNotEntered')"
                  :disabled="!canEdit"
                  @update:model-value="setUnitCost(drafts[index], $event)"
                />
              </AdminFormField>
              <AdminFormField :label="t('productManagement.editor.profitability.costCurrency')" :description="t('productManagement.editor.profitability.currencyMustMatch')">
                <Select
                  :model-value="drafts[index].currency"
                  :disabled="!canEdit || currencyCatalogLoading"
                  @update:model-value="setDraftCurrency(drafts[index], $event)"
                >
                  <SelectTrigger class="w-full">
                    <SelectValue :placeholder="currencyCatalogLoading ? t('productManagement.editor.profitability.currencyLoading') : t('productManagement.editor.profitability.chooseCurrency')" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="option in currencyOptions" :key="option.code" :value="option.code">
                      {{ option.code }} · {{ option.name }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
            </div>

            <div class="rounded-lg border border-dashed bg-muted/20 px-3 py-2 text-[14px] leading-5 text-muted-foreground">
              {{ t('productManagement.editor.profitability.costNote') }}
            </div>

            <div class="rounded-lg border bg-background">
              <button
                type="button"
                class="flex w-full items-center justify-between gap-3 px-3 py-2.5 text-left text-[14px] font-semibold text-foreground"
                :aria-expanded="isSupplierDetailsExpanded(variant, index)"
                @click="toggleSupplierDetails(variant, index)"
              >
                <span>{{ t('productManagement.editor.profitability.supplierDetails') }} <span class="ml-1 font-normal text-muted-foreground">{{ t('productManagement.editor.profitability.optional') }}</span></span>
                <span class="text-[14px] font-medium text-muted-foreground">
                  {{ isSupplierDetailsExpanded(variant, index) ? t('productManagement.editor.profitability.collapse') : t('productManagement.editor.profitability.expand') }}
                </span>
              </button>
              <div v-if="isSupplierDetailsExpanded(variant, index)" class="grid gap-3 border-t p-3 sm:grid-cols-2">
                <AdminFormField :label="t('productManagement.editor.profitability.supplier')">
                  <Input v-model="drafts[index].supplierName" :placeholder="t('productManagement.editor.profitability.supplierPlaceholder')" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.profitability.supplierContact')">
                  <Input v-model="drafts[index].supplierContactName" :placeholder="t('productManagement.editor.profitability.contactNamePlaceholder')" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.profitability.phone')">
                  <Input v-model="drafts[index].supplierPhone" :placeholder="t('productManagement.editor.profitability.phonePlaceholder')" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.profitability.email')">
                  <Input v-model="drafts[index].supplierEmail" type="email" :placeholder="t('productManagement.editor.profitability.emailPlaceholder')" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.profitability.leadTime')">
                  <Input v-model.number="drafts[index].leadTimeDays" type="number" min="0" step="1" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.profitability.minimumOrderQuantity')">
                  <Input v-model.number="drafts[index].minimumOrderQuantity" type="number" min="1" step="1" :disabled="!canEdit" />
                </AdminFormField>
              </div>
            </div>
          </div>

        <div class="space-y-3 rounded-xl border border-dashed bg-muted/20 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-sm font-semibold text-foreground">{{ t('productManagement.editor.profitability.estimateTitle') }}</h3>
              <p class="mt-1 text-[14px] text-muted-foreground">{{ t('productManagement.editor.profitability.recalculatedOnSave') }}</p>
            </div>
            <span :class="statusClass(calculationFor(index).status)" class="rounded-full px-2.5 py-1 text-[14px] font-semibold">
              {{ statusLabel(calculationFor(index).status) }}
            </span>
          </div>

          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
            <Metric :label="t('productManagement.editor.profitability.sellingPrice')" :value="formatMoney(listPriceMinor(variant, currency), currency)" />
            <Metric :label="t('productManagement.editor.profitability.unitCost')" :value="calculationFor(index).unitCostMinor == null ? t('productManagement.editor.profitability.costNotEntered') : formatMoney(calculationFor(index).unitCostMinor, currency)" />
            <Metric :label="t('productManagement.editor.profitability.margin')" :value="calculationFor(index).grossMargin == null ? t('productManagement.editor.profitability.costNotEntered') : `${calculationFor(index).grossMargin.toFixed(2)}%`" />
          </div>

          <div class="rounded-lg border bg-background px-3 py-3">
            <div class="flex flex-wrap items-end justify-between gap-3">
              <div>
                <p class="text-[14px] text-muted-foreground">{{ t('productManagement.editor.profitability.expectedUnitProfit') }}</p>
                <p
                  :class="calculationFor(index).grossProfitMinor != null && calculationFor(index).grossProfitMinor < 0 ? 'text-destructive' : 'text-emerald-700 dark:text-emerald-300'"
                  class="mt-1 text-2xl font-black tabular-nums"
                >
                  {{ calculationFor(index).grossProfitMinor == null ? t('productManagement.editor.profitability.costNotEntered') : formatMoney(calculationFor(index).grossProfitMinor, currency) }}
                </p>
              </div>
              <div v-if="calculationFor(index).currencyMismatch" class="max-w-xs text-right text-[14px] leading-5 text-amber-700 dark:text-amber-300">
                {{ t('productManagement.editor.profitability.currencyMismatch', { costCurrency: drafts[index].currency || t('productManagement.editor.publishing.unset'), productCurrency: currency }) }}
              </div>
            </div>
          </div>

          <ul v-if="calculationFor(index).warnings.length" class="space-y-1.5 text-[14px] leading-5 text-amber-700 dark:text-amber-300">
            <li v-for="warning in calculationFor(index).warnings" :key="warning" class="flex items-start gap-1.5">
              <TriangleAlert class="mt-0.5 size-3.5 shrink-0" />
              <span>{{ warningLabel(warning) }}</span>
            </li>
          </ul>
        </div>
        </div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, ref, watch } from 'vue'
import { RefreshCw, TriangleAlert } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { ProductSupplierCostProfitDraft } from '@/composables/product/useProductSupplierCostProfitDraft'
import { formatMinorMoney, minorUnitsForCurrency } from '@/lib/dashboardPresentation'
import type { ProductVariantForm } from '@/modules/product/productEditorTypes'
import axios from '@/utils/axios'
import { useAdminI18n } from '@/i18n'

const { locale, t } = useAdminI18n()

interface CurrencyCatalogOption {
  code: string
  name: string
  minor_units?: number
}

const props = withDefaults(defineProps<{
  variants: ProductVariantForm[]
  drafts: ProductSupplierCostProfitDraft[]
  currency?: string
  canEdit?: boolean
  loading?: boolean
  saving?: boolean
  pending?: boolean
  error?: string
  lastSavedAt?: string
  hideVariantTabs?: boolean
}>(), {
  currency: 'USD',
  canEdit: false,
  loading: false,
  saving: false,
  pending: false,
  error: '',
  lastSavedAt: '',
  hideVariantTabs: false,
})

const emit = defineEmits<{
  (event: 'retry'): void
}>()

const currencyCatalog = ref<CurrencyCatalogOption[]>([])
const currencyCatalogLoading = ref(false)
const activeVariantIndex = ref(0)
const expandedSupplierDetailsByVariant = ref<Record<string, boolean>>({})

watch(() => props.variants.length, (variantCount) => {
  if (variantCount === 0) {
    activeVariantIndex.value = 0
    return
  }
  if (activeVariantIndex.value >= variantCount) activeVariantIndex.value = variantCount - 1
})

const variantTabKey = (variant: ProductVariantForm, index: number): string =>
  String(variant.id || variant.sku || `variant-${index}`)

const isSupplierDetailsExpanded = (variant: ProductVariantForm, index: number): boolean =>
  expandedSupplierDetailsByVariant.value[variantTabKey(variant, index)] === true

const toggleSupplierDetails = (variant: ProductVariantForm, index: number): void => {
  const key = variantTabKey(variant, index)
  expandedSupplierDetailsByVariant.value[key] = !expandedSupplierDetailsByVariant.value[key]
}

const normalizeCurrencyCode = (value: unknown): string => String(value || '').trim().toUpperCase()

const normalizeCurrencyCatalog = (value: unknown): CurrencyCatalogOption[] => {
  if (!Array.isArray(value)) return []
  const seen = new Set<string>()
  return value
    .map((option) => {
      const record = option && typeof option === 'object' ? option as Record<string, unknown> : {}
      return {
        code: normalizeCurrencyCode(record.code),
        name: String(record.name || record.code || ''),
        minor_units: Number.isFinite(Number(record.minor_units)) ? Number(record.minor_units) : 2,
      }
    })
    .filter((option) => /^[A-Z]{3}$/.test(option.code))
    .filter((option) => {
      if (seen.has(option.code)) return false
      seen.add(option.code)
      return true
    })
}

const currencyOptions = computed<CurrencyCatalogOption[]>(() => {
  const options = [...currencyCatalog.value]
  const fallbackCodes = new Set<string>([
    normalizeCurrencyCode(props.currency),
    ...props.drafts.map((draft) => normalizeCurrencyCode(draft.currency)),
  ])
  fallbackCodes.forEach((code) => {
    if (!/^[A-Z]{3}$/.test(code) || options.some((option) => option.code === code)) return
    options.push({ code, name: code })
  })
  return options
})

const loadCurrencyCatalog = async (): Promise<void> => {
  currencyCatalogLoading.value = true
  try {
    const response = await axios.get('/api/admin/settings/currency-policy')
    currencyCatalog.value = normalizeCurrencyCatalog(response.data?.policy?.available_currencies)
  } catch (error) {
    console.error('Failed to load currency catalog for product profitability:', error)
  } finally {
    currencyCatalogLoading.value = false
  }
}

onMounted(() => {
  void loadCurrencyCatalog()
})

type CalculationStatus = 'ready' | 'warning' | 'missing_unit_cost' | 'currency_mismatch' | 'invalid'

interface LocalCalculation {
  status: CalculationStatus
  unitCostMinor: number | null
  grossProfitMinor: number | null
  grossMargin: number | null
  currencyMismatch: boolean
  warnings: string[]
}

const normalizeCurrency = (value: unknown): string => {
  const code = String(value || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(code) ? code : 'USD'
}

const enteredCurrency = (value: unknown): string => String(value || '').trim().toUpperCase()

const finiteNumber = (value: unknown): number | null => {
  const number = Number(value)
  return Number.isFinite(number) ? number : null
}

const draftAt = (index: number): ProductSupplierCostProfitDraft => props.drafts[index] || {
  productCode: '',
  productName: '',
  unitCostMinor: null,
  unitCostKnown: false,
  currency: props.currency,
  supplierName: '',
  supplierContactName: '',
  supplierPhone: '',
  supplierEmail: '',
  leadTimeDays: 0,
  minimumOrderQuantity: 1,
}

const majorToMinor = (value: unknown, currency: string): number => {
  const major = finiteNumber(value)
  return major == null ? 0 : Math.round(major * (10 ** minorUnitsForCurrency(currency)))
}

const minorToMajor = (value: unknown, currency: string): number => {
  const minor = finiteNumber(value)
  return minor == null ? 0 : minor / (10 ** minorUnitsForCurrency(currency))
}

const listPriceMinor = (variant: ProductVariantForm, currency: string): number => {
  if (variant.price != null) return majorToMinor(variant.price, currency)
  const explicitMinor = finiteNumber(variant.price_minor)
  return explicitMinor == null ? 0 : Math.trunc(explicitMinor)
}
const effectiveSellingPriceMinor = listPriceMinor

const calculationFor = (index: number): LocalCalculation => {
  const draft = draftAt(index)
  const currency = normalizeCurrency(props.currency)
  const rawCostCurrency = enteredCurrency(draft.currency)
  const costCurrency = rawCostCurrency || currency
  const warnings: string[] = []
  const variant = props.variants[index] as ProductVariantForm | undefined
  const sellingPrice = variant ? effectiveSellingPriceMinor(variant, currency) : 0

  if (!/^[A-Z]{3}$/.test(costCurrency)) {
    return { status: 'invalid', unitCostMinor: null, grossProfitMinor: null, grossMargin: null, currencyMismatch: false, warnings: [...warnings, 'invalid_currency'] }
  }
  if (currency !== costCurrency) {
    warnings.push('currency_mismatch')
    return { status: 'currency_mismatch', unitCostMinor: null, grossProfitMinor: null, grossMargin: null, currencyMismatch: true, warnings }
  }
  if (sellingPrice <= 0) return { status: 'invalid', unitCostMinor: null, grossProfitMinor: null, grossMargin: null, currencyMismatch: false, warnings: ['invalid_selling_price'] }
  if (!draft.unitCostKnown || draft.unitCostMinor == null) {
    return { status: 'missing_unit_cost', unitCostMinor: null, grossProfitMinor: null, grossMargin: null, currencyMismatch: false, warnings: [...warnings, 'missing_unit_cost'] }
  }

  const unitCostMinor = finiteNumber(draft.unitCostMinor)
  if (unitCostMinor == null || unitCostMinor < 0) {
    return { status: 'invalid', unitCostMinor: null, grossProfitMinor: null, grossMargin: null, currencyMismatch: false, warnings: [...warnings, 'invalid_cost'] }
  }
  const grossProfitMinor = sellingPrice - unitCostMinor
  const grossMargin = grossProfitMinor / sellingPrice * 100
  if (grossProfitMinor < 0) warnings.push('negative_gross_profit')
  return {
    status: warnings.length ? 'warning' : 'ready',
    unitCostMinor,
    grossProfitMinor,
    grossMargin,
    currencyMismatch: false,
    warnings,
  }
}

const calculations = computed(() => props.variants.map((_, index) => calculationFor(index)))

const calculationStatusKeys: Record<CalculationStatus, string> = {
  ready: 'ready',
  warning: 'warning',
  missing_unit_cost: 'missingUnitCost',
  currency_mismatch: 'currencyMismatch',
  invalid: 'invalid',
}
const calculationWarningKeys: Record<string, string> = {
  negative_gross_profit: 'negativeGrossProfit',
  missing_unit_cost: 'missingUnitCost',
  currency_mismatch: 'currencyMismatch',
  invalid_selling_price: 'invalidSellingPrice',
  invalid_cost: 'invalidCost',
  invalid_currency: 'invalidCurrency',
}
const variantTabStatusLabel = (index: number): string => t(
  `productManagement.editor.profitability.status.${calculationStatusKeys[calculationFor(index).status]}`,
)

const variantTabStatusClass = (index: number): string => ({
  ready: 'text-emerald-700 dark:text-emerald-300',
  warning: 'text-amber-700 dark:text-amber-300',
  missing_unit_cost: 'text-muted-foreground',
  currency_mismatch: 'text-amber-700 dark:text-amber-300',
  invalid: 'text-destructive',
}[calculationFor(index).status])

const selectVariantTab = (index: number): void => {
  if (index < 0 || index >= props.variants.length) return
  activeVariantIndex.value = index
  requestAnimationFrame(() => {
    document.getElementById(`product-profitability-tab-${index}`)?.focus()
  })
}

const handleVariantTabKeydown = (event: KeyboardEvent, currentIndex: number): void => {
  let nextIndex: number | null = null
  if (event.key === 'ArrowRight') nextIndex = (currentIndex + 1) % props.variants.length
  if (event.key === 'ArrowLeft') nextIndex = (currentIndex - 1 + props.variants.length) % props.variants.length
  if (event.key === 'Home') nextIndex = 0
  if (event.key === 'End') nextIndex = props.variants.length - 1
  if (nextIndex == null) return
  event.preventDefault()
  selectVariantTab(nextIndex)
}

const statusLabel = (status: CalculationStatus): string => {
  const translationKey = status === 'missing_unit_cost' ? 'missingUnitCostDetail' : calculationStatusKeys[status]
  return t(`productManagement.editor.profitability.status.${translationKey}`)
}

const statusClass = (status: CalculationStatus): string => ({
  ready: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
  warning: 'bg-amber-500/10 text-amber-700 dark:text-amber-300',
  missing_unit_cost: 'bg-muted text-muted-foreground',
  currency_mismatch: 'bg-amber-500/10 text-amber-700 dark:text-amber-300',
  invalid: 'bg-red-500/10 text-red-700 dark:text-red-300',
}[status])

const warningLabel = (warning: string): string => {
  const translationKey = calculationWarningKeys[warning]
  return translationKey ? t(`productManagement.editor.profitability.warnings.${translationKey}`) : warning
}

const formatMoney = (amountMinor?: number | string | bigint | null, currency?: string | null): string =>
  formatMinorMoney(amountMinor, currency, locale.value)

const formatSavedAt = (value: string): string => {
  const timestamp = new Date(value)
  if (Number.isNaN(timestamp.getTime())) return value
  return timestamp.toLocaleString(locale.value, { hour12: false })
}

const setUnitCost = (draft: ProductSupplierCostProfitDraft, value: string | number): void => {
  const rawValue = String(value ?? '').trim()
  const parsedValue = rawValue === '' ? null : Number(rawValue)
  draft.unitCostMinor = parsedValue != null && Number.isFinite(parsedValue)
    ? majorToMinor(parsedValue, draft.currency)
    : null
  draft.unitCostKnown = draft.unitCostMinor != null
}

const setDraftCurrency = (draft: ProductSupplierCostProfitDraft, value: unknown): void => {
  draft.currency = normalizeCurrencyCode(value)
}

const Metric = defineComponent({
  props: {
    label: { type: String, required: true },
    value: { type: String, required: true },
  },
  setup(metricProps) {
    return () => h('div', { class: 'rounded-lg border bg-background px-2.5 py-2' }, [
      h('p', { class: 'text-[14px] text-muted-foreground' }, metricProps.label),
      h('p', { class: 'mt-1 truncate text-sm font-bold tabular-nums text-foreground' }, metricProps.value),
    ])
  },
})
</script>


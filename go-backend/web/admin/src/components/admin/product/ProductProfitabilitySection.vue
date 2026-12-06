<template>
  <section class="space-y-3 rounded-xl border border-emerald-500/20 bg-emerald-500/[0.035] p-3">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-sm font-bold text-foreground">商品成本与利润预估</h2>
          <span class="rounded-full bg-emerald-500/10 px-2 py-0.5 text-[14px] font-semibold text-emerald-700 dark:text-emerald-300">
            独立附加域
          </span>
          <span v-if="!canEdit" class="rounded-full bg-muted px-2 py-0.5 text-[14px] font-semibold text-muted-foreground">
            只读
          </span>
        </div>
        <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
          资料按 SKU 保存；预计毛利 = 商品售价 - SKU 单位成本。包装和其他费用请自行计入单位成本，运费不单独计入；优惠券优惠在订单结算时计算。
        </p>
      </div>
      <div class="text-right text-[14px] text-muted-foreground">
        <span v-if="loading">正在读取成本资料...</span>
        <span v-else-if="saving">正在保存成本与利润...</span>
        <span v-else-if="lastSavedAt">最近保存 {{ formatSavedAt(lastSavedAt) }}</span>
      </div>
    </div>

    <div v-if="pending || error" class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-500/30 bg-amber-500/10 px-3 py-2.5">
      <div class="flex min-w-0 items-start gap-2 text-[14px] leading-5 text-amber-800 dark:text-amber-200">
        <TriangleAlert class="mt-0.5 size-4 shrink-0" />
        <span>{{ error || '商品已保存，但成本与利润资料尚未保存。' }}</span>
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
        独立重试
      </Button>
    </div>

    <div v-if="!variants.length" class="rounded-lg border border-dashed px-3 py-5 text-center text-[14px] text-muted-foreground">
      保存商品 SKU 后，这里会显示对应的成本和利润资料。
    </div>

    <template v-else>
      <div role="tablist" aria-label="SKU 成本与利润资料" class="flex gap-2 overflow-x-auto pb-1">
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
          <span class="max-w-56 truncate text-[14px] font-semibold">{{ variant.sku || `待填写 SKU ${index + 1}` }}</span>
          <span class="flex w-full items-center justify-between gap-2 text-[14px]">
            <span class="max-w-32 truncate">{{ variant.title || '商品规格' }}</span>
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
        :aria-labelledby="`product-profitability-tab-${index}`"
        :aria-label="`${variant.sku || `SKU ${index + 1}`} 成本与利润资料`"
        class="space-y-3 rounded-xl border bg-background/80 p-3"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 border-b pb-2">
          <div class="flex min-w-0 items-center gap-2">
            <span class="rounded-md bg-muted px-2 py-1 font-mono text-[14px] font-bold">
              {{ variant.sku || `待填写 SKU ${index + 1}` }}
            </span>
            <span v-if="variant.title" class="min-w-0 truncate text-[14px] text-muted-foreground">{{ variant.title }}</span>
          </div>
          <div class="flex flex-wrap items-center gap-2 text-[14px] text-muted-foreground">
            <span>商品售价 {{ formatMinorMoney(effectiveSellingPriceMinor(variant, currency), currency) }}</span>
            <span v-if="calculationFor(index).status === 'ready' || calculationFor(index).status === 'warning'" class="font-semibold text-emerald-700 dark:text-emerald-300">
              预计毛利 {{ formatMinorMoney(calculationFor(index).grossProfitMinor, currency) }}
            </span>
          </div>
        </div>

        <div class="grid gap-3 xl:grid-cols-[minmax(0,1.05fr)_minmax(0,1.35fr)]">
          <div class="space-y-3">
            <div class="grid gap-3 sm:grid-cols-2">
              <AdminFormField label="SKU 单位成本" :required="true">
                <Input
                  :model-value="drafts[index].unitCostMinor == null ? undefined : minorToMajor(drafts[index].unitCostMinor, drafts[index].currency)"
                  type="number"
                  min="0"
                  step="0.01"
                  placeholder="未填写"
                  :disabled="!canEdit"
                  @update:model-value="setUnitCost(drafts[index], $event)"
                />
              </AdminFormField>
              <AdminFormField label="成本币种" description="需与商品主币种一致">
                <Select
                  :model-value="drafts[index].currency"
                  :disabled="!canEdit || currencyCatalogLoading"
                  @update:model-value="setDraftCurrency(drafts[index], $event)"
                >
                  <SelectTrigger class="w-full">
                    <SelectValue :placeholder="currencyCatalogLoading ? '正在读取币种' : '选择币种'" />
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
              包装和其他费用请自行计入 SKU 单位成本；运费不单独计入本项毛利计算。
            </div>

            <div class="rounded-lg border bg-background">
              <button
                type="button"
                class="flex w-full items-center justify-between gap-3 px-3 py-2.5 text-left text-[14px] font-semibold text-foreground"
                :aria-expanded="isSupplierDetailsExpanded(variant, index)"
                @click="toggleSupplierDetails(variant, index)"
              >
                <span>供应商资料 <span class="ml-1 font-normal text-muted-foreground">选填</span></span>
                <span class="text-[14px] font-medium text-muted-foreground">
                  {{ isSupplierDetailsExpanded(variant, index) ? '收起' : '展开' }}
                </span>
              </button>
              <div v-if="isSupplierDetailsExpanded(variant, index)" class="grid gap-3 border-t p-3 sm:grid-cols-2">
                <AdminFormField label="供应商">
                  <Input v-model="drafts[index].supplierName" placeholder="供应商名称" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField label="供应商联系人">
                  <Input v-model="drafts[index].supplierContactName" placeholder="联系人姓名" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField label="联系电话">
                  <Input v-model="drafts[index].supplierPhone" placeholder="电话" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField label="供应商邮箱">
                  <Input v-model="drafts[index].supplierEmail" type="email" placeholder="邮箱" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField label="到货周期（天）">
                  <Input v-model.number="drafts[index].leadTimeDays" type="number" min="0" step="1" :disabled="!canEdit" />
                </AdminFormField>
                <AdminFormField label="最小起订量">
                  <Input v-model.number="drafts[index].minimumOrderQuantity" type="number" min="1" step="1" :disabled="!canEdit" />
                </AdminFormField>
              </div>
            </div>
          </div>

        <div class="space-y-3 rounded-xl border border-dashed bg-muted/20 p-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 class="text-sm font-semibold text-foreground">利润预估</h3>
              <p class="mt-1 text-[14px] text-muted-foreground">后端保存时会重新计算并作为最终结果。</p>
            </div>
            <span :class="statusClass(calculationFor(index).status)" class="rounded-full px-2.5 py-1 text-[14px] font-semibold">
              {{ statusLabel(calculationFor(index).status) }}
            </span>
          </div>

          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
            <Metric label="商品售价" :value="formatMinorMoney(listPriceMinor(variant, currency), currency)" />
            <Metric label="SKU 单位成本" :value="calculationFor(index).unitCostMinor == null ? '待填写' : formatMinorMoney(calculationFor(index).unitCostMinor, currency)" />
            <Metric label="预计毛利率" :value="calculationFor(index).grossMargin == null ? '待填写' : `${calculationFor(index).grossMargin.toFixed(2)}%`" />
          </div>

          <div class="rounded-lg border bg-background px-3 py-3">
            <div class="flex flex-wrap items-end justify-between gap-3">
              <div>
                <p class="text-[14px] text-muted-foreground">预计单位毛利</p>
                <p
                  :class="calculationFor(index).grossProfitMinor != null && calculationFor(index).grossProfitMinor < 0 ? 'text-destructive' : 'text-emerald-700 dark:text-emerald-300'"
                  class="mt-1 text-2xl font-black tabular-nums"
                >
                  {{ calculationFor(index).grossProfitMinor == null ? '待填写' : formatMinorMoney(calculationFor(index).grossProfitMinor, currency) }}
                </p>
              </div>
              <div v-if="calculationFor(index).currencyMismatch" class="max-w-xs text-right text-[14px] leading-5 text-amber-700 dark:text-amber-300">
                成本币种 {{ drafts[index].currency || '未设置' }} 与商品币种 {{ currency }} 不一致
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
}>(), {
  currency: 'USD',
  canEdit: false,
  loading: false,
  saving: false,
  pending: false,
  error: '',
  lastSavedAt: '',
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
 const explicitMinor = finiteNumber(variant.price_minor)
 if (variant.price_minor != null && explicitMinor != null) return Math.trunc(explicitMinor)
 return majorToMinor(variant.price, currency)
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

const variantTabStatusLabel = (index: number): string => ({
  ready: '可计算',
  warning: '需关注',
  missing_unit_cost: '待填成本',
  currency_mismatch: '币种不符',
  invalid: '需检查',
}[calculationFor(index).status])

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

const statusLabel = (status: CalculationStatus): string => ({
  ready: '可计算',
  warning: '需要关注',
  missing_unit_cost: '待填写单位成本价',
  currency_mismatch: '币种不一致',
  invalid: '输入有误',
}[status])

const statusClass = (status: CalculationStatus): string => ({
  ready: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
  warning: 'bg-amber-500/10 text-amber-700 dark:text-amber-300',
  missing_unit_cost: 'bg-muted text-muted-foreground',
  currency_mismatch: 'bg-amber-500/10 text-amber-700 dark:text-amber-300',
  invalid: 'bg-red-500/10 text-red-700 dark:text-red-300',
}[status])

const warningLabel = (warning: string): string => ({
  negative_gross_profit: '预计单位毛利为负，请确认售价或单位成本。',
  missing_unit_cost: '单位成本价未确认，暂不生成利润数值。',
  currency_mismatch: '成本币种与商品币种不一致，后端不会自动换算。',
  invalid_selling_price: '商品售价必须大于 0。',
  invalid_cost: 'SKU 单位成本必须是有效的非负金额。',
  invalid_currency: '成本币种必须填写有效的三位字母币种代码。',
}[warning] || warning)

const formatSavedAt = (value: string): string => {
  const timestamp = new Date(value)
  if (Number.isNaN(timestamp.getTime())) return value
  return timestamp.toLocaleString('zh-CN', { hour12: false })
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


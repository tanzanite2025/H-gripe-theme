<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="full" mobile-height="available" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
      <form class="space-y-6" @submit.prevent="emit('submit')">
        <DialogHeader>
          <DialogTitle>{{ mode === 'create' ? '新增线路计费模板' : '编辑线路计费模板' }}</DialogTitle>
          <DialogDescription>
            <template v-if="isSystemFreeShippingTemplate">系统免邮模板独立维护国家范围，不绑定 4PX、燕文或其他承运商线路。</template>
            <template v-else>选择聚合线路后，独立配置向客户收取的运费。产品和 SKU 只绑定本页的计费模板。</template>
          </DialogDescription>
        </DialogHeader>

        <section class="grid gap-4 lg:grid-cols-4">
          <AdminFormField label="模板名称" required :error="errors.name" class="lg:col-span-2">
            <Input v-model.trim="form.name" placeholder="例如 全球空运标准模板" @input="emit('clear-error', 'name')" />
          </AdminFormField>

          <AdminFormField v-if="!isSystemFreeShippingTemplate" label="计费类型" required :error="errors.type">
            <Select v-model="form.type" @update:model-value="emit('clear-error', 'type')">
              <SelectTrigger class="w-full"><SelectValue placeholder="请选择计费类型" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="weight">按重量</SelectItem>
                <SelectItem value="quantity">按数量</SelectItem>
                <SelectItem value="price">按订单金额</SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>

          <AdminFormField v-if="!isSystemFreeShippingTemplate" label="运费录入币种" required :error="errors.currency">
            <Input
              v-model.trim="form.currency"
              class="font-mono uppercase"
              maxlength="3"
              placeholder="CNY / USD"
              @input="handleTemplateCurrencyInput"
            />
          </AdminFormField>

          <div class="flex items-center justify-between gap-3 rounded-lg border px-3 py-2.5">
            <div>
              <span class="text-[14px] font-bold uppercase tracking-wider">启用模板 / ENABLED</span>
              <p class="mt-0.5 text-[14px] text-muted-foreground">停用后不会参与运费规则计算。</p>
            </div>
            <Switch v-model="form.enabled" aria-label="启用运费模板" />
          </div>

          <AdminFormField v-if="!isSystemFreeShippingTemplate" label="默认运费（minor）" required :error="errors.default_fee_minor">
            <Input v-model.number="form.default_fee_minor" type="number" min="0" step="1" @input="handleDefaultFeeInput" />
          </AdminFormField>

          <AdminFormField v-if="!isSystemFreeShippingTemplate" label="免运门槛（minor）">
            <Input v-model.number="form.free_threshold_minor" type="number" min="0" step="1" @input="clearTemplateDisplayPrice('free_threshold')" />
          </AdminFormField>

          <div v-if="!isSystemFreeShippingTemplate" class="flex items-end justify-between gap-3 rounded-lg border px-3 py-2.5">
            <div>
              <span class="text-[14px] font-bold uppercase tracking-wider">开启免运 / FREE SHIPPING</span>
              <p class="mt-0.5 text-[14px] text-muted-foreground">订单金额达到门槛时返回 0 运费。</p>
            </div>
            <Switch v-model="form.free_shipping" aria-label="开启免运" />
          </div>

          <div v-if="isSystemFreeShippingTemplate" class="flex items-center gap-3 rounded-lg border border-emerald-500/30 bg-emerald-500/5 px-3 py-2.5 lg:col-span-3">
            <Globe2 class="size-4 text-emerald-600" />
            <div>
              <span class="text-[14px] font-bold uppercase tracking-wider">系统免邮 / SYSTEM FREE SHIPPING</span>
              <p class="mt-0.5 text-[14px] text-muted-foreground">仅下面选中的国家返回 0 运费；未选国家会被后端报价和下单校验拒绝。</p>
            </div>
          </div>

          <AdminFormField label="说明" class="lg:col-span-4">
            <Textarea v-model="form.description" class="min-h-20" placeholder="内部说明、适用渠道或注意事项" />
          </AdminFormField>
        </section>

        <section v-if="isSystemFreeShippingTemplate" class="space-y-3 rounded-lg border border-emerald-500/25 bg-emerald-500/5 p-4">
          <ShippingFreeShippingCountrySelector v-model="form.free_shipping_countries" />
          <p v-if="errors.free_shipping_countries" class="text-[14px] font-medium text-destructive">{{ errors.free_shipping_countries }}</p>
        </section>

        <section v-if="!isSystemFreeShippingTemplate" class="space-y-3 rounded-lg border p-4">
          <AdminFormField label="聚合线路" required :error="errors.route_group_id" description="只引用线路身份和覆盖国家；客户价格由本模板独立定义。">
            <Select :model-value="String(form.route_group_id || '')" @update:model-value="form.route_group_id = Number($event); emit('clear-error', 'route_group_id')">
              <SelectTrigger class="w-full"><SelectValue placeholder="选择已启用的聚合线路" /></SelectTrigger>
              <SelectContent><SelectItem v-for="aggregate in routeAggregates.filter(item => item.enabled)" :key="aggregate.id" :value="String(aggregate.id)">{{ aggregate.name }}</SelectItem></SelectContent>
            </Select>
          </AdminFormField>
          <p class="font-mono text-[14px] text-muted-foreground">配送国家：{{ selectedRouteAggregate?.countries || '请先选择聚合线路' }}</p>
        </section>

        <section v-if="!isSystemFreeShippingTemplate" class="space-y-3 rounded-lg border border-blue-500/25 bg-blue-500/5 p-4">
          <div>
            <h3 class="text-sm font-black tracking-tight">客户线路计费</h3>
            <p class="mt-1 text-[14px] leading-5 text-muted-foreground">这里定义向客户收取多少；4PX、燕文线路上的供应商成本字段不会参与 Checkout 报价。</p>
          </div>
          <div class="grid gap-3 md:grid-cols-3">
            <AdminFormField label="计费口径">
              <Select v-model="form.customer_billing_mode">
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="actual_weight">实际重量</SelectItem>
                  <SelectItem value="volumetric_weight">体积重量</SelectItem>
                  <SelectItem value="greater_of_actual_and_volumetric">取实际/体积较大值</SelectItem>
                </SelectContent>
              </Select>
            </AdminFormField>
            <AdminFormField label="首重（克）"><Input v-model.number="form.customer_first_weight_grams" type="number" min="0" /></AdminFormField>
            <AdminFormField label="续重（克）"><Input v-model.number="form.customer_additional_weight_grams" type="number" min="0" /></AdminFormField>
            <AdminFormField label="最低计费重量（克）"><Input v-model.number="form.customer_min_charge_weight_grams" type="number" min="0" /></AdminFormField>
            <AdminFormField label="体积重除数"><Input v-model.number="form.customer_volumetric_divisor" type="number" min="1" /></AdminFormField>
            <AdminFormField label="燃油附加费（百分比）"><Input v-model.trim="form.customer_fuel_surcharge_percent_decimal" inputmode="decimal" /></AdminFormField>
            <AdminFormField label="偏远附加费（minor）"><Input v-model.number="form.customer_remote_surcharge_minor" type="number" min="0" /></AdminFormField>
            <AdminFormField label="偏远邮编规则"><Input v-model.trim="form.customer_remote_postal_codes" placeholder="JSON 数组" /></AdminFormField>
            <div class="grid grid-cols-2 gap-2">
              <AdminFormField label="时效最短天数"><Input v-model.number="form.customer_eta_min_days" type="number" min="0" /></AdminFormField>
              <AdminFormField label="时效最长天数"><Input v-model.number="form.customer_eta_max_days" type="number" min="0" /></AdminFormField>
            </div>
          </div>
        </section>

        <section v-if="!isSystemFreeShippingTemplate" class="rounded-lg border bg-background px-3 py-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="text-[14px] leading-5 text-muted-foreground">
              运费金额按本模板源币种 {{ sourceBaseCurrency }} 录入；按钮只刷新展示快照，不会修改默认运费、免运门槛或规则金额。
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              :disabled="displayPriceLoading || !hasFillableShippingAmounts()"
              @click="fillShippingDisplayPrices"
            >
              <RefreshCw class="size-3.5" :class="{ 'animate-spin': displayPriceLoading }" />
              {{ displayPriceLoading ? '填充中' : '按汇率填充次币种' }}
            </Button>
            <p v-if="displayPriceError" class="basis-full text-[14px] font-medium text-destructive">{{ displayPriceError }}</p>
          </div>

          <div v-if="displayPriceRows.length" class="mt-3 grid gap-2 md:grid-cols-2 xl:grid-cols-3">
            <div v-for="row in displayPriceRows" :key="row.key" class="rounded-md border bg-muted/20 px-2.5 py-2">
              <div class="flex items-center justify-between gap-2">
                <span class="truncate text-[14px] font-semibold text-foreground">{{ row.label }}</span>
                <span class="font-mono text-[14px] text-muted-foreground">{{ row.baseCurrency }} {{ Number(row.amount || 0).toFixed(2) }}</span>
              </div>
              <div class="mt-1.5 flex flex-wrap gap-1.5">
                <span
                  v-for="price in row.prices"
                  :key="price.quote_currency || price.currency"
                  class="rounded-md border px-1.5 py-0.5 font-mono text-[14px]"
 :class="price.fallback_reason ? 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-200': 'bg-background text-foreground'"
                >
                  {{ formatDisplayPriceResult(price) }}
                </span>
              </div>
            </div>
          </div>
        </section>

        <section v-if="!isSystemFreeShippingTemplate" class="space-y-3 border-t border-dashed pt-5">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h3 class="text-sm font-black tracking-tighter uppercase text-foreground">规则矩阵</h3>
              <p class="mt-1 text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">选择聚合线路覆盖的国家；最大值为 0 表示不设上限。</p>
            </div>
            <Button type="button" variant="outline" size="sm" @click="addRule">
              <Plus class="size-3.5" />
              新增规则
            </Button>
          </div>

          <div v-if="!form.rules?.length" class="rounded-lg border border-dashed p-6 text-center text-sm text-muted-foreground">
            暂无规则；没有匹配规则时会使用模板默认运费。
          </div>

          <div v-for="(rule, index) in form.rules" :key="index" class="grid gap-3 rounded-lg border p-3 lg:grid-cols-12">
            <AdminFormField label="Region" class="lg:col-span-2">
              <Select v-model="rule.region"><SelectTrigger class="w-full"><SelectValue placeholder="选择国家" /></SelectTrigger><SelectContent><SelectItem v-for="country in routeAggregateCountries" :key="country" :value="country">{{ country }}</SelectItem></SelectContent></Select>
            </AdminFormField>
            <AdminFormField label="最小值" class="lg:col-span-2">
              <Input
                v-if="form.type === 'price'"
                v-model.number="rule.min_value_minor"
                type="number"
                min="0"
                step="1"
                @input="clearRuleDisplayPrice(rule, 'min_value')"
              />
              <Input v-else v-model.number="rule.min_value" type="number" min="0" step="0.001" />
            </AdminFormField>
            <AdminFormField label="最大值" class="lg:col-span-2">
              <Input
                v-if="form.type === 'price'"
                v-model.number="rule.max_value_minor"
                type="number"
                min="0"
                step="1"
                @input="clearRuleDisplayPrice(rule, 'max_value')"
              />
              <Input v-else v-model.number="rule.max_value" type="number" min="0" step="0.001" />
            </AdminFormField>
            <AdminFormField label="运费（minor）" class="lg:col-span-2">
              <Input v-model.number="rule.fee_minor" type="number" min="0" step="1" @input="clearRuleDisplayPrice(rule, 'fee')" />
            </AdminFormField>
            <AdminFormField label="续费（minor）" class="lg:col-span-2">
              <Input v-model.number="rule.additional_minor" type="number" min="0" step="1" @input="clearRuleDisplayPrice(rule, 'additional')" />
            </AdminFormField>
            <div class="flex items-end justify-end lg:col-span-2">
              <Button type="button" variant="ghost" size="icon-sm" class="text-destructive hover:text-destructive" @click="removeRule(index)">
                <Trash2 class="size-4" />
                <span class="sr-only">删除规则</span>
              </Button>
            </div>
          </div>
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">取消</Button>
          <Button type="submit" :disabled="submitting">
            <LoaderCircle v-if="submitting" class="size-4 animate-spin" />
            {{ submitting ? '保存中' : '保存模板' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, type PropType } from 'vue'
import { toast } from 'vue-sonner'
import { Globe2, LoaderCircle, Plus, RefreshCw, Trash2 } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import ShippingFreeShippingCountrySelector from '@/components/admin/shipping/ShippingFreeShippingCountrySelector.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { minorUnitsForCurrency } from '@/lib/dashboardPresentation'
import type { ShippingRouteAggregate } from '@/modules/shipping/shippingTypes'
import axios from '@/utils/axios'

const props = defineProps({
  open: { type: Boolean, default: false },
  mode: { type: String, default: 'create' },
  form: { type: Object, required: true },
  errors: { type: Object, required: true },
  submitting: { type: Boolean, default: false },
  routeAggregates: { type: Array as PropType<ShippingRouteAggregate[]>, default: () => [] },
})

const emit = defineEmits(['update:open', 'submit', 'clear-error'])
const displayPriceLoading = ref(false)
const displayPriceError = ref('')
const primaryPricingCurrency = ref('')
const isSystemFreeShippingTemplate = computed(() => (
  String(props.form.template_kind || '').trim() === 'system_free_shipping'
  || String(props.form.type || '').trim() === 'free_shipping'
))
const sourceBaseCurrency = computed(() => normalizeCurrencyCode(props.form.currency) || primaryPricingCurrency.value)
const selectedRouteAggregate = computed(() => props.routeAggregates.find(item => String(item.id) === String(props.form.route_group_id)))
const routeAggregateCountries = computed<string[]>(() => { try { return JSON.parse(String(selectedRouteAggregate.value?.countries || '[]')) } catch { return [] } })
const displayPriceRows = computed(() => shippingAmountEntries()
  .map(entry => ({
    ...entry,
    baseCurrency: sourceBaseCurrency.value,
    prices: displayPricesForEntry(entry),
  }))
  .filter(row => row.prices.length))

const ensureRules = () => {
  if (!Array.isArray(props.form.rules)) {
    props.form.rules = []
  }
}

const addRule = () => {
  ensureRules()
  props.form.rules.push({
    region: '',
    min_value: 0,
    max_value: 0,
    min_value_minor: 0,
    max_value_minor: 0,
    fee_minor: 0,
    additional_minor: 0,
    currency: sourceBaseCurrency.value,
    display_price_snapshots: {},
  })
}

const removeRule = (index) => {
  ensureRules()
  props.form.rules.splice(index, 1)
}

const normalizeCurrencyCode = (value) => {
  const code = String(value || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(code) ? code : ''
}

const loadPrimaryPricingCurrencyForShippingDisplayPriceFill = async () => {
  try {
    const response = await axios.get('/api/admin/settings/currency-policy')
    const policy = response.data?.policy || response.data?.data?.policy || {}
    primaryPricingCurrency.value = normalizeCurrencyCode(policy.primary_currency)
    if (!normalizeCurrencyCode(props.form.currency)) {
      props.form.currency = primaryPricingCurrency.value
    }
  } catch (error) {
    primaryPricingCurrency.value = ''
  }
}

const numericAmount = (value) => {
  const amount = Number(value || 0)
  return Number.isFinite(amount) && amount > 0 ? amount : 0
}

const normalizeDisplayPrices = (values) => {
  const list = Array.isArray(values) ? values : []
  const seen = new Set()
  return list
    .map((price) => {
      const quoteCurrency = normalizeCurrencyCode(price?.quote_currency || price?.currency)
      if (!quoteCurrency || price?.fallback_reason) return null
      return {
        amount_decimal: String(price?.amount_decimal ?? price?.amount ?? '0'),
        currency: quoteCurrency,
        quote_currency: quoteCurrency,
        rate: Number(price?.rate || 0),
        source: String(price?.source || '').trim(),
        converted: price?.converted !== false,
      }
    })
    .filter(Boolean)
    .filter(price => Number(price.amount_decimal) > 0 && price.converted !== false)
    .filter((price) => {
      if (seen.has(price.currency)) return false
      seen.add(price.currency)
      return true
    })
}

const ensureTemplateDisplaySnapshots = () => {
  if (!props.form.display_price_snapshots || typeof props.form.display_price_snapshots !== 'object' || Array.isArray(props.form.display_price_snapshots)) {
    props.form.display_price_snapshots = {}
  }
  return props.form.display_price_snapshots
}

const ensureRuleDisplaySnapshots = (rule) => {
  if (!rule.display_price_snapshots || typeof rule.display_price_snapshots !== 'object' || Array.isArray(rule.display_price_snapshots)) {
    rule.display_price_snapshots = {}
  }
  return rule.display_price_snapshots
}

const clearTemplateDisplayPrice = (field) => {
  const snapshots = ensureTemplateDisplaySnapshots()
  delete snapshots[field]
}

const clearRuleDisplayPrice = (rule, field) => {
  if (!rule) return
  const snapshots = ensureRuleDisplaySnapshots(rule)
  delete snapshots[field]
}

const handleDefaultFeeInput = () => {
  clearTemplateDisplayPrice('default_fee')
  emit('clear-error', 'default_fee_minor')
}

// Exchange-rate conversion is a display-only boundary and accepts major units.
const displayMajorFromMinor = (value) => {
  const amountMinor = Number(value || 0)
  return Number.isFinite(amountMinor) ? amountMinor / (10 ** minorUnitsForCurrency(sourceBaseCurrency.value)) : 0
}

const clearAllDisplayPrices = () => {
  props.form.display_price_snapshots = {}
  if (Array.isArray(props.form.rules)) {
    props.form.rules.forEach((rule) => {
      rule.display_price_snapshots = {}
      rule.currency = normalizeCurrencyCode(props.form.currency)
    })
  }
}

const handleTemplateCurrencyInput = () => {
  const nextCurrency = String(props.form.currency || '').trim().toUpperCase().slice(0, 3)
  if (props.form.currency !== nextCurrency) {
    props.form.currency = nextCurrency
  }
  clearAllDisplayPrices()
  emit('clear-error', 'currency')
}

const shippingAmountEntries = () => {
  const entries = []
  const defaultFee = numericAmount(displayMajorFromMinor(props.form.default_fee_minor))
  if (defaultFee > 0) entries.push({ key: 'default_fee', target: 'template', field: 'default_fee', label: '默认运费', amount: defaultFee })
  const freeThreshold = numericAmount(displayMajorFromMinor(props.form.free_threshold_minor))
  if (freeThreshold > 0) entries.push({ key: 'free_threshold', target: 'template', field: 'free_threshold', label: '免运门槛', amount: freeThreshold })

  if (Array.isArray(props.form.rules)) {
    props.form.rules.forEach((rule, index) => {
      const region = String(rule.region || `规则 ${index + 1}`).toUpperCase()
      if (props.form.type === 'price') {
        const minValue = numericAmount(displayMajorFromMinor(rule.min_value_minor))
        const maxValue = numericAmount(displayMajorFromMinor(rule.max_value_minor))
        if (minValue > 0) entries.push({ key: `rule_${index}_min_value`, target: 'rule', ruleIndex: index, field: 'min_value', label: `${region} 最小订单金额`, amount: minValue })
        if (maxValue > 0) entries.push({ key: `rule_${index}_max_value`, target: 'rule', ruleIndex: index, field: 'max_value', label: `${region} 最大订单金额`, amount: maxValue })
      }
      const fee = numericAmount(displayMajorFromMinor(rule.fee_minor))
      if (fee > 0) entries.push({ key: `rule_${index}_fee`, target: 'rule', ruleIndex: index, field: 'fee', label: `${region} 运费`, amount: fee })
      const additional = numericAmount(displayMajorFromMinor(rule.additional_minor))
      if (additional > 0) entries.push({ key: `rule_${index}_additional`, target: 'rule', ruleIndex: index, field: 'additional', label: `${region} 续费`, amount: additional })
    })
  }
  return entries
}

const hasFillableShippingAmounts = () => shippingAmountEntries().length > 0

const displayPricesForEntry = (entry) => {
  if (entry.target === 'template') {
    return normalizeDisplayPrices(props.form.display_price_snapshots?.[entry.field])
  }
  const rule = props.form.rules?.[entry.ruleIndex]
  return normalizeDisplayPrices(rule?.display_price_snapshots?.[entry.field])
}

const setDisplayPricesForEntry = (entry, prices) => {
  const snapshots = normalizeDisplayPrices(prices)
  if (entry.target === 'template') {
    const target = ensureTemplateDisplaySnapshots()
    if (snapshots.length) target[entry.field] = snapshots
    else delete target[entry.field]
    return snapshots.length
  }

  const rule = props.form.rules?.[entry.ruleIndex]
  if (!rule) return 0
  const target = ensureRuleDisplaySnapshots(rule)
  if (snapshots.length) target[entry.field] = snapshots
  else delete target[entry.field]
  return snapshots.length
}

const fillShippingDisplayPrices = async () => {
  displayPriceError.value = ''
  const entries = shippingAmountEntries()
  if (!entries.length) {
    displayPriceError.value = '请先录入至少一个运费金额'
    return
  }

  displayPriceLoading.value = true
  try {
    const rows = await Promise.all(entries.map(async (entry) => {
      const response = await axios.post('/api/admin/pricing/exchange-rates/convert', {
        amount_decimal: String(entry.amount),
        base_currency: sourceBaseCurrency.value
      })
      const data = response.data?.data || response.data || {}
      return {
        entry,
        prices: Array.isArray(data.prices) ? data.prices : []
      }
    }))
    const filledCount = rows.reduce((count, row) => count + setDisplayPricesForEntry(row.entry, row.prices), 0)
    if (filledCount > 0) {
      toast.success('运费次展示价已按缓存汇率填充')
    } else {
      toast.warning('没有可保存的运费次展示价，请检查缓存汇率')
    }
  } catch (error) {
    const message = error?.response?.data?.message || error?.response?.data?.error || error?.message || '运费次展示价填充失败'
    displayPriceError.value = message
    toast.error(message)
  } finally {
    displayPriceLoading.value = false
  }
}

const formatDisplayPriceResult = (price) => {
  const quoteCurrency = normalizeCurrencyCode(price?.quote_currency)
  if (price?.fallback_reason) {
    return `${quoteCurrency || normalizeCurrencyCode(price?.currency) || '---'} 缺汇率`
  }
  const currency = normalizeCurrencyCode(price?.currency) || quoteCurrency || 'USD'
  const amount = Number(price?.amount_decimal ?? price?.amount ?? 0)
  try {
    return new Intl.NumberFormat('zh-CN', { style: 'currency', currency }).format(amount)
  } catch {
    return `${currency} ${amount.toFixed(2)}`
  }
}

onMounted(loadPrimaryPricingCurrencyForShippingDisplayPriceFill)

watch(() => props.open, (open) => {
  if (open) loadPrimaryPricingCurrencyForShippingDisplayPriceFill()
})
</script>

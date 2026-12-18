import { useAsyncData, useState } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { unwrapApiEnvelope, type ApiEnvelope } from '~/utils/apiEnvelope'

export interface MembershipTierConfiguration {
  key: string
  name: string
  min: number
  max: number | null
  discount: number
}

type RawMembershipConfiguration = Record<string, unknown>
type RawMembershipTiers = RawMembershipConfiguration[] | { tiers?: RawMembershipConfiguration[] }
const publicMembershipConfigTimeoutMs = 10_000
const membershipDiscountNumberFormatter = new Intl.NumberFormat('en-US', {
  useGrouping: false,
  maximumFractionDigits: 15,
})

const parseMembershipNumber = (value: unknown): number | null => {
  if (typeof value !== 'number' && (typeof value !== 'string' || !value.trim())) return null
  const number = Number(value)
  return Number.isFinite(number) ? number : null
}

const parsePublicMembershipTier = (tier: RawMembershipConfiguration) => {
  const name = String(tier?.name ?? tier?.label ?? tier?.key ?? '')
  const keySource = String(tier?.key ?? (name || tier?.id || '')).trim()
  const min = parseMembershipNumber(tier?.min_points ?? tier?.min)
  const rawMax = tier?.max_points ?? tier?.max
  const max = parseMembershipNumber(rawMax)
  const rawDiscount = tier?.discount_rate_decimal
  const discount = parseMembershipNumber(rawDiscount)

  if (
    !keySource || min === null || !Number.isSafeInteger(min) || min < 0
    || (rawMax != null && (max === null || !Number.isSafeInteger(max) || (max !== -1 && max < min)))
    || discount === null || discount < 0 || discount > 100
  ) {
    throw new Error('Invalid public membership tier configuration')
  }

  const discountDecimal = String(rawDiscount).trim()
  const discountPercentageText = /^\d+(?:\.\d+)?$/.test(discountDecimal)
    ? discountDecimal.replace(/(\.\d*?)0+$/, '$1').replace(/\.$/, '')
    : membershipDiscountNumberFormatter.format(discount)

  return {
    key: keySource.toLowerCase().replace(/\s+/g, '-'),
    name: name || keySource.toUpperCase(),
    min,
    max: max === -1 ? null : max,
    discount,
    discountPercentageText,
  }
}

const parseRequiredLoyaltyRuleInteger = (value: unknown, field: string): number => {
  const number = parseMembershipNumber(value)
  if (number === null || !Number.isSafeInteger(number) || number < 0) {
    throw new Error(`Invalid public loyalty rule: ${field}`)
  }
  return number
}

const parsePublicLoyaltyRules = (rules: RawMembershipConfiguration | null) => {
  if (!rules || typeof rules !== 'object' || Array.isArray(rules)) {
    throw new Error('Invalid public loyalty rules')
  }

  const purchaseEarnPoints = parseRequiredLoyaltyRuleInteger(rules.purchase_earn_points_per_currency_unit, 'purchase_earn_points_per_currency_unit')
  const checkInBasePoints = parseRequiredLoyaltyRuleInteger(rules.checkin_base_points, 'checkin_base_points')
  const checkInIntervalDays = parseRequiredLoyaltyRuleInteger(rules.checkin_streak_interval_days, 'checkin_streak_interval_days')
  const checkInMaxPoints = parseRequiredLoyaltyRuleInteger(rules.checkin_max_points, 'checkin_max_points')
  const purchaseEarnEnabled = rules.purchase_earn_enabled
  if (checkInIntervalDays === 0 || checkInMaxPoints < checkInBasePoints || (purchaseEarnEnabled !== undefined && typeof purchaseEarnEnabled !== 'boolean')) {
    throw new Error('Invalid public loyalty rules')
  }

  return {
    points_base_currency: String(rules.points_base_currency || rules.base_currency || 'USD').trim().toUpperCase() || 'USD',
    purchase_earn_enabled: purchaseEarnEnabled ?? (purchaseEarnPoints > 0),
    purchase_earn_points_per_currency_unit: purchaseEarnPoints,
    checkin_base_points: checkInBasePoints,
    checkin_streak_interval_days: checkInIntervalDays,
    checkin_streak_bonus_points: parseRequiredLoyaltyRuleInteger(rules.checkin_streak_bonus_points, 'checkin_streak_bonus_points'),
    checkin_max_points: checkInMaxPoints,
  }
}

export function usePublicMembershipConfiguration({ immediate = true } = {}) {
  const { requestPublicGet } = useApiRequest()
  const options = { immediate, lazy: true, dedupe: 'defer', timeout: publicMembershipConfigTimeoutMs } as const
  const lastSuccessfulMembershipTiers = useState<ReturnType<typeof parsePublicMembershipTier>[]>('storefront-last-successful-membership-tiers')
  const lastSuccessfulLoyaltyRules = useState<ReturnType<typeof parsePublicLoyaltyRules>>('storefront-last-successful-loyalty-rules')

  const tiers = useAsyncData('storefront-public-membership-tiers', async (_nuxtApp, { signal }) => {
    const response = await requestPublicGet<ApiEnvelope<RawMembershipTiers>>('/marketing/loyalty/levels', { signal })
    const tiers = unwrapApiEnvelope(response)
    const tierList = Array.isArray(tiers) ? tiers : tiers?.tiers
    if (!Array.isArray(tierList) || !tierList.length) {
      throw new Error('Public membership tier configuration is unavailable')
    }
    const tierConfigs = tierList.map(parsePublicMembershipTier)
    lastSuccessfulMembershipTiers.value = tierConfigs
    return tierConfigs
  }, { ...options, default: () => lastSuccessfulMembershipTiers.value })

  const rules = useAsyncData('storefront-public-loyalty-rules', async (_nuxtApp, { signal }) => {
    const response = await requestPublicGet<ApiEnvelope<RawMembershipConfiguration>>('/marketing/loyalty/rules', { signal })
    const loyaltyRules = parsePublicLoyaltyRules(unwrapApiEnvelope(response))
    lastSuccessfulLoyaltyRules.value = loyaltyRules
    return loyaltyRules
  }, { ...options, default: () => lastSuccessfulLoyaltyRules.value })

  return {
    tierConfigs: tiers.data,
    tierConfigsStatus: tiers.status,
    refreshMembershipTiers: tiers.refresh,
    loyaltyRules: rules.data,
    loyaltyRulesStatus: rules.status,
    refreshLoyaltyRules: rules.refresh,
  }
}

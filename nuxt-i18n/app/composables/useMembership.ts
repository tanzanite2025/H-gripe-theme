import { ref, computed, watch } from 'vue'
import { useAuth } from '~/composables/useAuth'
import { usePublicMembershipConfiguration, type MembershipTierConfiguration } from '~/composables/usePublicMembershipConfiguration'
import { isExpectedOptionalConfigMiss, logUnexpectedApiError } from '~/utils/storefrontApiFailures'

type LoyaltyRecord = Record<string, unknown>
type LoyaltyTierRecord = LoyaltyRecord & {
  min?: number | string | null
  max?: number | string | null
}

const toFiniteNumber = (value: unknown, fallback = 0) => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : fallback
}

const emptyTierInfo = (): { current: LoyaltyTierRecord | null; next: LoyaltyTierRecord | null; pct: number } => ({ current: null, next: null, pct: 0 })

const DEFAULT_TIER_CONFIGS: MembershipTierConfiguration[] = [
  { key: 'ordinary', name: 'Ordinary', min: 0, max: 499, discount: 0 },
  { key: 'bronze', name: 'Bronze', min: 500, max: 1999, discount: 0 },
  { key: 'silver', name: 'Silver', min: 2000, max: 4999, discount: 0 },
  { key: 'gold', name: 'Gold', min: 5000, max: 9999, discount: 0 },
  { key: 'platinum', name: 'Platinum', min: 10000, max: 19999, discount: 0 },
  { key: 'diamond', name: 'Diamond', min: 20000, max: null, discount: 0 },
]

export function useMembership() {
  const auth = useAuth()
  const {
    tierConfigs: publicTierConfigs,
    tierConfigsStatus,
    refreshMembershipTiers,
    loyaltyRules,
    refreshLoyaltyRules,
  } = usePublicMembershipConfiguration({ immediate: false })
  const tierConfigs = computed(() => publicTierConfigs.value ?? DEFAULT_TIER_CONFIGS)
  const tierConfigsLoading = computed(() => tierConfigsStatus.value === 'pending')

  // ========== 用户数据 ==========
  const userData = computed(() => auth.user.value)
  const loyaltySummary = ref<LoyaltyRecord | null>(null)
  let loyaltyInfoRequestVersion = 0

  watch(auth.user, () => {
    loyaltyInfoRequestVersion += 1
    loyaltySummary.value = null
  }, { flush: 'sync' })

  const loyalty = computed<LoyaltyRecord | null>(() => {
    const value = userData.value?.loyalty
    const profileLoyalty = value && typeof value === 'object' ? value as LoyaltyRecord : null
    return loyaltySummary.value ? { ...profileLoyalty, ...loyaltySummary.value } : profileLoyalty
  })
  const isLogged = computed(() => !!userData.value)
  const tierPoints = computed<number>(() => toFiniteNumber(
    loyalty.value?.total_points ?? loyalty.value?.points ?? loyalty.value?.available_points,
  ))
  const currentTierConfig = computed(() => {
    if (!isLogged.value) return undefined

    const legacyLevelKey = String(loyalty.value?.level || '').trim().toLowerCase().replace(/\s+/g, '-')
    if (loyalty.value?.total_points == null && legacyLevelKey) {
      const legacyTierConfig = tierConfigs.value.find(tier => tier.key === legacyLevelKey)
      if (legacyTierConfig) return legacyTierConfig
    }

    return tierConfigs.value.find(tier =>
      tierPoints.value >= tier.min && (tier.max === null || tierPoints.value <= tier.max),
    )
  })
  const levelName = computed<string>(() => String(currentTierConfig.value?.name || loyalty.value?.level || '—'))
  const topTierImage = computed<string>(() => String(loyalty.value?.top_tier_image || ''))
  const points = computed<number>(() => toFiniteNumber(
    loyalty.value?.available_points ?? loyalty.value?.current_points ?? loyalty.value?.points ?? loyalty.value?.total_points,
  ))
  const profileInfo = computed(() => userData.value?.profile || null)
  const tiers = computed<LoyaltyTierRecord[]>(() => {
    const tierList = loyalty.value?.tiers
    if (Array.isArray(tierList) && tierList.length > 0) return tierList as LoyaltyTierRecord[]

    return tierConfigs.value.map(tier => ({
      key: tier.key,
      name: tier.name,
      min: tier.min,
      max: tier.max ?? -1,
      discount_rate_decimal: tier.discount,
    }))
  })

  // ========== 等级进度 ==========
  const tierInfo = computed(() => {
    const pts = tierPoints.value
    const tierList = tiers.value
    if (!tierList.length) return emptyTierInfo()

    let current: LoyaltyTierRecord | null = null
    let next: LoyaltyTierRecord | null = null

    for (let i = 0; i < tierList.length; i++) {
      const t = tierList[i]
      if (!t) continue
      const min = toFiniteNumber(t.min)
      const max = t.max === null || typeof t.max === 'undefined' ? -1 : toFiniteNumber(t.max, -1)
      const inRange = (max === -1) ? (pts >= min) : (pts >= min && pts <= max)
      if (inRange) {
        current = t
        next = tierList[i + 1] || null
        break
      }
    }

    const firstTier = tierList[0]
    if (!current && firstTier) {
      current = firstTier
      next = tierList[1] || null
    }

    let pct = 100
    if (current) {
      if (next && Number(next.min) > 0) {
        const start = Number(current.min)
        const end = Number(next.min)
        pct = Math.max(0, Math.min(100, Math.floor(((pts - start) / (end - start)) * 100)))
      } else if (current.max != null && Number(current.max) !== -1) {
        const start = Number(current.min)
        const end = Number(current.max)
        pct = Math.max(0, Math.min(100, Math.floor(((pts - start) / Math.max(1, end - start)) * 100)))
      } else {
        pct = 100
      }
    }

    return { current, next, pct }
  })

  const loadCurrentUserLoyaltySummary = async () => {
    if (!auth.isAuthenticated.value) return

    const requestVersion = ++loyaltyInfoRequestVersion
    try {
      const response = await auth.request<any>('/marketing/loyalty/info')
      const rawLoyalty = response?.data || response
      if (
        requestVersion === loyaltyInfoRequestVersion && rawLoyalty &&
        typeof rawLoyalty === 'object' && !Array.isArray(rawLoyalty)
      ) {
        loyaltySummary.value = rawLoyalty as LoyaltyRecord
      }
    } catch (error) {
      logUnexpectedApiError('Failed to load loyalty info:', error, isExpectedOptionalConfigMiss)
    }
  }

  // ========== 等级权益 ==========
  const levelDiscounts = computed(() => ({
    discountRate: currentTierConfig.value?.discount ?? 0,
  }))

  // ========== 登出 ==========
  const doLogout = async () => {
    try {
      await auth.logout()
    } catch (error) {
      console.error('Membership logout failed:', error)
    }
  }

  const refreshMembershipAccount = async () => {
    try {
      await auth.ensureSession()
    } catch (error) {
      console.error('Failed to refresh membership session:', error)
    }

    if (!auth.isAuthenticated.value) return

    await Promise.allSettled([
      loadCurrentUserLoyaltySummary(),
      refreshMembershipTiers(),
      refreshLoyaltyRules(),
    ])
  }

  return {
    // 用户数据
    userData,
    isLogged,
    levelName,
    topTierImage,
    points,
    profileInfo,
    tiers,
    tierInfo,

    // 等级配置
    tierConfigsLoading,
    levelDiscounts,
    loyaltyRules,

    // 操作
    doLogout,
    initMembership: refreshMembershipAccount,
    refreshData: refreshMembershipAccount,

    // auth 透传
    auth
  }
}

<template>
  <section class="account-sidebar" :aria-label="t('accountSidebar.ariaLabel', 'Account sidebar')">
    <header class="account-sidebar__hero">
      <div class="account-sidebar__hero-main">
        <p class="account-sidebar__kicker">
          {{ t('accountSidebar.kicker', 'Account Hub') }}
        </p>
        <h2>
          {{ isAuthenticated ? displayName : t('accountSidebar.guestTitle', 'Sign in to continue') }}
        </h2>
        <p :class="{ 'account-sidebar__member-subtitle': isAuthenticated }">
          {{ isAuthenticated
            ? t('accountSidebar.memberSubtitle', 'Points, wishlist, cart and checkout details are grouped here.')
            : t('accountSidebar.guestSubtitle', 'This Dock entry is now reserved for your personal account area.') }}
        </p>
      </div>

      <button v-if="isAuthenticated" type="button" class="account-sidebar__logout" @click="logout">
        <Icon name="lucide:log-out" />
        {{ t('user.logout', 'Logout') }}
      </button>
    </header>

    <AccountLoginPrompt
      v-if="!isAuthenticated"
      @login="openAuthForm('login')"
      @register="openAuthForm('register')"
    />

    <template v-else>
      <div class="account-sidebar__stats" :aria-label="t('accountSidebar.summary.ariaLabel', 'Account summary')">
        <div>
          <span>{{ t('accountSidebar.points.unit', 'pts') }}</span>
          <strong>{{ pointsNumber }}</strong>
        </div>
        <div>
          <span>{{ t('accountSidebar.summary.saved', 'Saved') }}</span>
          <strong>{{ wishlistCount }}</strong>
        </div>
        <div>
          <span>{{ t('accountSidebar.summary.cart', 'Cart') }}</span>
          <strong>{{ cartCount }}</strong>
        </div>
      </div>

      <nav class="account-sidebar__tabs" role="tablist" :aria-label="t('accountSidebar.tabs.ariaLabel', 'Account sections')">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          class="account-sidebar__tab"
          :class="{ 'account-sidebar__tab--active': activeTab === tab.id }"
          role="tab"
          :aria-selected="activeTab === tab.id"
          @click="activeTab = tab.id"
        >
          <Icon :name="tab.icon" />
          <span>{{ t(tab.labelKey, tab.label) }}</span>
        </button>
      </nav>

      <div class="account-sidebar__content">
        <LazyAccountPointsTab
          v-if="openedAccountTabIds.has('points')"
          v-show="activeTab === 'points'"
          :level-name="String(levelName || '—')"
          :points="pointsNumber"
          :tier-info="tierInfo"
          :level-discounts="levelDiscounts"
        />

        <LazyAccountOrdersTab
          v-if="openedAccountTabIds.has('orders')"
          v-show="activeTab === 'orders'"
          :active="activeTab === 'orders'"
          @close="closeSidebar"
        />

        <LazyAccountWishlistTab
          v-if="openedAccountTabIds.has('wishlist')"
          v-show="activeTab === 'wishlist'"
          :active="activeTab === 'wishlist'"
          @close="closeSidebar"
        />

        <LazyAccountCartTab
          v-if="openedAccountTabIds.has('cart')"
          v-show="activeTab === 'cart'"
          @close="closeSidebar"
        />

        <LazyAccountAddressesTab
          v-if="openedAccountTabIds.has('addresses')"
          v-show="activeTab === 'addresses'"
          @close="closeSidebar"
        />

        <LazyAccountReferralTab
          v-if="openedAccountTabIds.has('referral')"
          v-show="activeTab === 'referral'"
          :active="activeTab === 'referral'"
        />
      </div>

      <footer class="account-sidebar__actions">
        <button type="button" :disabled="membershipLoading" @click="refreshData">
          <Icon name="lucide:refresh-cw" :class="{ 'account-sidebar__refresh-spin': membershipLoading }" />
          <span>{{ membershipLoading ? t('common.loading', 'Loading...') : t('accountSidebar.actions.refresh', 'Refresh') }}</span>
        </button>
        <NuxtLink :to="localePath('/resources/membershipandpoints')" @click="closeAccountSidebarForMembershipNavigation">
          {{ t('accountSidebar.points.viewFull', 'Membership center') }}
        </NuxtLink>
      </footer>
    </template>

    <LazyAuthModal
      v-if="showAuthModal"
      v-model="showAuthModal"
      :default-mode="authMode"
      embedded
      @mode-change="authMode = $event"
      @success="handleAuthSuccess"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import AccountLoginPrompt from '~/components/account/AccountLoginPrompt.vue'
import { useAuth } from '~/composables/useAuth'
import { useCart } from '~/composables/useCart'
import { useMembership } from '~/composables/useMembership'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'
import { useWishlist } from '~/composables/useWishlist'

type AccountTabId = 'points' | 'orders' | 'wishlist' | 'cart' | 'addresses' | 'referral'

const { t } = useI18n()
const localePath = useLocalePath()
const overlayBackStack = useOverlayBackStack()
const auth = useAuth()
const { cartCount } = useCart()
const { items: wishlistItems, loadWishlist } = useWishlist()
const {
  levelName,
  points,
  tierInfo,
  levelDiscounts,
  tierConfigsLoading,
  initMembership,
  refreshData,
  doLogout,
} = useMembership()

const sidePanel = inject<{ closeLeft?: () => void }>('sidePanel', {})
const showAuthModal = ref(false)
const authMode = ref<'login' | 'register'>('login')
const activeTab = ref<AccountTabId>('points')
const openedAccountTabIds = ref(new Set<AccountTabId>(['points']))

watch(activeTab, (activeAccountTabId) => {
  openedAccountTabIds.value.add(activeAccountTabId)
})

const tabs: Array<{ id: AccountTabId; icon: string; labelKey: string; label: string }> = [
  { id: 'points', icon: 'lucide:gem', labelKey: 'accountSidebar.tabs.points', label: 'Points' },
  { id: 'orders', icon: 'lucide:receipt-text', labelKey: 'accountSidebar.tabs.orders', label: 'Orders' },
  { id: 'wishlist', icon: 'lucide:heart', labelKey: 'accountSidebar.tabs.wishlist', label: 'Wishlist' },
  { id: 'cart', icon: 'lucide:shopping-cart', labelKey: 'accountSidebar.tabs.cart', label: 'Cart' },
  { id: 'addresses', icon: 'lucide:map-pin', labelKey: 'accountSidebar.tabs.addresses', label: 'Address' },
  { id: 'referral', icon: 'lucide:users-round', labelKey: 'accountSidebar.tabs.referral', label: 'Refer a friend' },
]

const isAuthenticated = computed(() => auth.isAuthenticated.value)
const pointsNumber = computed(() => Number(points.value || 0))
const wishlistCount = computed(() => wishlistItems.value.length)
const membershipLoading = computed(() => tierConfigsLoading.value || auth.loading.value)

const displayName = computed(() => {
  const user = auth.user.value
  const profile = user?.profile
  return profile?.fullName || user?.display_name || user?.username || user?.email || t('accountSidebar.memberTitle', 'My account')
})

const closeSidebar = () => {
  sidePanel.closeLeft?.()
}

const closeAccountSidebarForMembershipNavigation = () => {
  void overlayBackStack.close('account-sidebar', 'navigate')
}

const openAuthForm = (mode: 'login' | 'register') => {
  authMode.value = mode
  showAuthModal.value = true
}

const handleAuthSuccess = async () => {
  showAuthModal.value = false
  await refreshData()
  await loadWishlist()
}

const logout = async () => {
  await doLogout()
  activeTab.value = 'points'
}

const initialiseAccountPanel = async () => {
  await initMembership()
  if (auth.isAuthenticated.value) {
    await loadWishlist()
  }
}

onMounted(() => {
  initialiseAccountPanel()
})

watch(
  () => auth.isAuthenticated.value,
  async (logged) => {
    if (logged) {
      await refreshData()
      await loadWishlist()
    }
  },
)
</script>

<style scoped>
.account-sidebar {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  gap: 0.9rem;
  overflow: hidden;
  padding: 0.35rem 0.15rem 0.75rem;
  color: var(--tz-text-primary);
}

.account-sidebar__hero {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.85rem;
  border-radius: 1.55rem;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-card-surface);
  box-shadow: 0 18px 44px -26px rgb(15 23 42 / 0.14);
  padding: 1rem;
}

.account-sidebar__hero-main {
  min-width: 0;
}

.account-sidebar__kicker {
  margin: 0 0 0.35rem;
  color: #059669;
  font-size: var(--tz-type-micro-label);
  font-weight: 900;
  letter-spacing: 0.18em;
  text-transform: uppercase;
}

.account-sidebar__hero h2 {
  margin: 0;
  overflow: hidden;
  color: var(--tz-text-primary);
  font-size: clamp(1.12rem, 3.5vw, 1.55rem);
  font-weight: 900;
  line-height: 1.08;
  text-overflow: ellipsis;
}

.account-sidebar__hero p:last-child {
  margin: 0.45rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.45;
}

.account-sidebar__logout {
  display: inline-flex;
  min-height: 2rem;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.35rem;
  border-radius: 999px;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  padding: 0 0.7rem;
  font-size: var(--tz-type-micro-label);
  font-weight: 800;
}

.account-sidebar__logout :deep(svg) {
  width: 0.86rem;
  height: 0.86rem;
}

.account-sidebar__stats {
  display: grid;
  flex: 0 0 auto;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.55rem;
}

.account-sidebar__stats div {
  min-height: 4.1rem;
  border-radius: 1.05rem;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-input-surface);
  padding: 0.75rem;
}

.account-sidebar__stats span,
.account-sidebar__stats strong {
  display: block;
}

.account-sidebar__stats span {
  color: var(--tz-text-muted);
  font-size: var(--tz-type-micro-label);
  font-weight: 750;
  overflow-wrap: anywhere;
}

.account-sidebar__stats strong {
  margin-top: 0.35rem;
  color: var(--tz-text-primary);
  font-size: 1.15rem;
  font-weight: 900;
}

.account-sidebar__tabs {
  display: flex;
  flex: 0 0 auto;
  gap: 0.42rem;
  overflow-x: auto;
  overflow-y: hidden;
  border-radius: 1.25rem;
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-input-surface);
  padding: 0.35rem;
  scrollbar-width: thin;
}

.account-sidebar__tab {
  display: inline-flex;
  flex: 1 0 auto;
  min-height: 2.35rem;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  border-radius: 0.95rem;
  color: var(--tz-text-secondary);
  padding-inline: 0.75rem;
  font-size: var(--tz-type-micro-label);
  font-weight: 850;
  transition: background 0.18s ease, color 0.18s ease, transform 0.18s ease;
}

.account-sidebar__tab :deep(svg) {
  width: 0.95rem;
  height: 0.95rem;
  flex: 0 0 auto;
}

.account-sidebar__tab span {
  white-space: nowrap;
}

.account-sidebar__tab--active {
  background: var(--tz-site-accent);
  color: #ffffff;
  transform: translateY(-1px);
}

.account-sidebar__content {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
  padding-right: 0.15rem;
}

.account-sidebar__content::-webkit-scrollbar {
  width: 0.32rem;
}

.account-sidebar__content::-webkit-scrollbar-thumb {
  border-radius: 999px;
  background: rgba(160, 160, 160, 0.5);
}

.account-sidebar__actions {
  display: grid;
  flex: 0 0 auto;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.65rem;
  border-top: 1px solid var(--tz-border-subtle);
  padding-top: 0.75rem;
}

.account-sidebar__actions button,
.account-sidebar__actions a {
  display: inline-flex;
  min-width: 0;
  min-height: var(--tz-pill-button-min-height);
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  border-radius: 999px;
  padding: var(--tz-pill-button-padding-block) 0.65rem;
  font-size: 14px;
  font-weight: 800;
  line-height: var(--tz-pill-button-line-height);
  text-align: center;
  text-decoration: none;
  overflow-wrap: anywhere;
}

.account-sidebar__actions button {
  border: 1px solid var(--tz-border-strong);
  background: var(--tz-surface-subtle);
  color: var(--tz-text-primary);
}

.account-sidebar__actions button:disabled {
  opacity: 0.68;
}

.account-sidebar__actions a {
  background: var(--tz-site-accent);
  color: #ffffff;
}

.account-sidebar__actions :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.account-sidebar__refresh-spin {
  animation: account-sidebar-refresh-spin 0.85s linear infinite;
}

@keyframes account-sidebar-refresh-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (min-width: 768px) {
  .account-sidebar {
    padding-inline: 0.25rem;
  }
}

@media (max-width: 520px) {
  .account-sidebar__member-subtitle {
    display: none;
  }

  .account-sidebar__hero {
    flex-direction: column;
  }

  .account-sidebar__logout {
    align-self: flex-start;
  }
}
</style>

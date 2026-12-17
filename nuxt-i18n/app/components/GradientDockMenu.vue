<template>
  <div
    v-show="!isWheelsetSelectionAssistantOpen"
    class="dock-bar fixed inset-x-0 bottom-0 w-full z-[101] pointer-events-auto"
  >
    <div
      id="storefront-dock-actions"
      class="dock-surface mx-auto w-full md:max-w-[500px] rounded-none px-1 py-2.5 md:px-4 md:py-3 items-center"
      :class="{ 'dock-surface--mobile-navigation': isStorefrontHeaderUsingMobileNavigation }"
      role="group"
      :aria-label="$t('dockMenu.menu')"
    >
      <!-- 1. User center -->
      <button
        v-if="!isStorefrontHeaderUsingMobileNavigation"
        class="dock-icon-button h-11 md:h-12 tz-text-secondary hover:tz-text-primary"
        @click="openUserCenterFromDock"
        :aria-label="$t('dockMenu.userCenter')"
      >
        <span class="dock-icon-slot">
          <Icon name="lucide:user-round-check" class="w-full h-full" />
        </span>
      </button>

      <!-- 2. Tools -->
      <button
        v-if="isStorefrontHeaderUsingMobileNavigation"
        :class="[
          'dock-icon-button h-11 md:h-12',
          isToolsMegaMenuOpen ? 'text-[#059669]' : 'tz-text-secondary hover:tz-text-primary'
        ]"
        type="button"
        :aria-label="toolsDockButtonLabel"
        :aria-expanded="isToolsMegaMenuOpen"
        aria-controls="header-primary-mega-menu"
        aria-haspopup="dialog"
        @pointerenter="warmToolsMegaNavigationFromDock"
        @focus="warmToolsMegaNavigationFromDock"
        @click.stop="toggleToolsMegaNavigationFromDock"
      >
        <span class="dock-icon-slot">
          <Icon name="lucide:wrench" class="w-full h-full" aria-hidden="true" />
        </span>
      </button>

      <button
        class="dock-icon-button dock-chat-button h-11 md:h-12 tz-text-secondary hover:tz-text-primary"
        type="button"
        :aria-label="chatDockButtonLabel"
        :title="$t('dockMenu.chat')"
        :aria-expanded="isChatOpen"
        aria-haspopup="dialog"
        @pointerenter="warmStorefrontChatModalFromDock"
        @focus="warmStorefrontChatModalFromDock"
        @click="openStorefrontChatFromDock"
      >
        <span class="dock-icon-slot">
          <Icon name="lucide:headset" class="w-full h-full" aria-hidden="true" />
        </span>
        <span v-if="chatUnreadCount > 0" class="dock-chat-unread-count" aria-hidden="true">
          {{ chatUnreadBadge }}
        </span>
      </button>

      <!-- Quick Buy -->
      <ClientOnly>
        <LazyGradientDockQuickBuy
          v-if="quickBuyDockMounted"
          @open="isOpen = false"
        />
        <button
          v-else
          class="dock-icon-button dock-quick-buy-button h-11 md:h-12 tz-text-secondary hover:text-[#059669]"
          type="button"
          :aria-label="$t('dockMenu.quickBuy')"
          @click="openDeferredQuickBuyDock"
        >
          <span class="dock-icon-slot dock-quick-buy-frame">
            <svg
              class="w-full h-full"
              viewBox="0 0 24 24"
              xmlns="http://www.w3.org/2000/svg"
              aria-hidden="true"
            >
              <title>Honeybadger</title>
              <path
                d="M11.999 0c-.346 0-.691.131-.955.395L.394 11.045a1.35 1.35 0 0 0 0 1.91l6.243 6.24.915-1.95L2.306 12l9.693-9.693 1.158 1.157 1.432-1.432L12.954.395A1.346 1.346 0 0 0 11.999 0Zm5.54 1.106a.331.331 0 0 0-.218.102l-1.777 1.778-1.432 1.432-8.393 8.392h4.726l-3.76 9.26c-.139.34.29.626.55.366l1.321-1.32v-.001l1.432-1.432h.001l8.56-8.561h-4.727l2.083-4.91v.001l.854-2.012 1.112-2.623c.108-.256-.108-.485-.333-.472Zm.25 4.125-.853 2.012 4.756 4.756L12 21.693l-1.056-1.055-1.432 1.432 1.533 1.534a1.35 1.35 0 0 0 1.91 0l10.65-10.65a1.35 1.35 0 0 0 0-1.91z"
                fill="currentColor"
              />
            </svg>
          </span>
        </button>
        <template #fallback>
          <button
            class="dock-icon-button dock-quick-buy-button h-11 md:h-12 tz-text-secondary hover:text-[#059669]"
            type="button"
            :aria-label="$t('dockMenu.quickBuy')"
          >
            <span class="dock-icon-slot dock-quick-buy-frame">
              <svg
                class="w-full h-full"
                viewBox="0 0 24 24"
                xmlns="http://www.w3.org/2000/svg"
                aria-hidden="true"
              >
                <title>Honeybadger</title>
                <path
                  d="M11.999 0c-.346 0-.691.131-.955.395L.394 11.045a1.35 1.35 0 0 0 0 1.91l6.243 6.24.915-1.95L2.306 12l9.693-9.693 1.158 1.157 1.432-1.432L12.954.395A1.346 1.346 0 0 0 11.999 0Zm5.54 1.106a.331.331 0 0 0-.218.102l-1.777 1.778-1.432 1.432-8.393 8.392h4.726l-3.76 9.26c-.139.34.29.626.55.366l1.321-1.32v-.001l1.432-1.432h.001l8.56-8.561h-4.727l2.083-4.91v.001l.854-2.012 1.112-2.623c.108-.256-.108-.485-.333-.472Zm.25 4.125-.853 2.012 4.756 4.756L12 21.693l-1.056-1.055-1.432 1.432 1.533 1.534a1.35 1.35 0 0 0 1.91 0l10.65-10.65a1.35 1.35 0 0 0 0-1.91z"
                  fill="currentColor"
                />
              </svg>
            </span>
          </button>
        </template>
      </ClientOnly>

      <button
        v-if="isStorefrontHeaderUsingMobileNavigation"
        class="dock-icon-button dock-announcement-button h-11 md:h-12 tz-text-secondary hover:tz-text-primary"
        type="button"
        :aria-label="announcementDockButtonLabel"
        :aria-expanded="isAnnouncementDialogOpen"
        aria-haspopup="dialog"
        @click="openAnnouncementDialog"
      >
        <span class="dock-icon-slot">
          <Icon name="lucide:bell" class="w-full h-full" aria-hidden="true" />
        </span>
        <span
          v-if="hasUnreadAnnouncement"
          class="dock-announcement-unread-count"
          aria-hidden="true"
        >
          1
        </span>
      </button>

      <!-- 4. Cart -->
      <button
        class="dock-cart-button"
        type="button"
        :class="{ 'dock-cart-button--active': itemsCount > 0 }"
        @click="openCartDrawer"
        :aria-label="cartActionAriaLabel"
      >
        <span class="dock-cart-content">
          <span class="dock-cart-currency notranslate" translate="no" aria-hidden="true">
            <Icon :name="currencyIconName" class="h-full w-full" />
          </span>
          <span class="dock-cart-total notranslate" translate="no">{{ priceDisplay }}</span>
          <span class="dock-cart-count">{{ itemsCount }}</span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onBeforeUnmount, watch } from 'vue'
import { useI18n, useRequestHeaders, useState } from '#imports'
import { useChatWidget } from '~/composables/useChatWidget'
import { usePrimaryMegaNavState } from '~/composables/usePrimaryMegaNavState'
import { useSidePanelState } from '~/composables/useSidePanelState'
import { useQuickBuyOpenRequestState } from '~/composables/useQuickBuyOpenRequestState'
import { useStorefrontChatUnreadCount } from '~/composables/useStorefrontChatUnreadCount'
import { useStorefrontAnnouncementReadAndDialogState } from '~/composables/useStorefrontAnnouncementReadAndDialogState'
import { useWheelsetSelectionAssistantModalState } from '~/composables/useWheelsetSelectionAssistantModalState'
import { isStorefrontMobileUserAgent } from '~/utils/storefrontLoadingPolicy'
import { loadStorefrontCustomerServiceChatModal } from '~/utils/loadStorefrontCustomerServiceChatModal'
import {
  dispatchSiteHeaderMegaNavigationToggleEvent,
  dispatchSiteHeaderMegaNavigationWarmEvent,
} from '~/utils/siteHeaderMegaNavigationEvents'

const isOpen = ref(false)
const quickBuyDockMounted = ref(false)
const { openRequestCount, requestOpen: requestQuickBuyOpen } = useQuickBuyOpenRequestState()
const { openLeft } = useSidePanelState()
const { isOpen: isWheelsetSelectionAssistantOpen } = useWheelsetSelectionAssistantModalState()
const { t: $t } = useI18n()
const { isChatOpen, openChat } = useChatWidget()
const {
  isAnnouncementDialogOpen,
  hasUnreadAnnouncement,
  openAnnouncementDialog,
} = useStorefrontAnnouncementReadAndDialogState()
const chatUnreadCount = useStorefrontChatUnreadCount()
const chatUnreadBadge = computed(() => chatUnreadCount.value > 99 ? '99+' : String(chatUnreadCount.value))
const chatDockButtonLabel = computed(() => chatUnreadCount.value > 0
  ? `${$t('dockMenu.chat')} (${chatUnreadBadge.value})`
  : $t('dockMenu.chat'))
const announcementDockButtonLabel = computed(() => hasUnreadAnnouncement.value
  ? `${$t('dockMenu.announcements')}: ${$t('dockMenu.unreadAnnouncements', { count: 1 })}`
  : String($t('dockMenu.announcements')))
// Share the header layout state so compact desktop windows and mobile devices
// keep their Tools entry whenever the full desktop navigation is unavailable.
const isStorefrontHeaderUsingMobileNavigation = useState(
  'site-header-is-mobile-viewport',
  () => isStorefrontMobileUserAgent(useRequestHeaders(['user-agent'])['user-agent']),
)
const { isPrimaryMegaNavSectionActive } = usePrimaryMegaNavState()
const isToolsMegaMenuOpen = isPrimaryMegaNavSectionActive('tools')
const toolsDockButtonLabel = computed(() => String($t('toolsNavigation.label', 'Tools')))

const closeAll = () => {
  isOpen.value = false
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new Event('quickbuy:close-all'))
  }
}

const warmStorefrontChatModalFromDock = () => {
  void loadStorefrontCustomerServiceChatModal().catch(() => undefined)
}

const openStorefrontChatFromDock = (event: MouseEvent) => {
  if (isChatOpen.value) return

  closeAll()
  openChat({ showAgentList: true, source: 'storefront-dock-chat' }, {
    returnFocusTo: event.currentTarget as HTMLButtonElement,
  })
}

const openDeferredQuickBuyDock = async () => {
  requestQuickBuyOpen()
  quickBuyDockMounted.value = true
  await nextTick()
}

const warmToolsMegaNavigationFromDock = () => {
  dispatchSiteHeaderMegaNavigationWarmEvent('tools')
}

const toggleToolsMegaNavigationFromDock = () => {
  closeAll()
  dispatchSiteHeaderMegaNavigationToggleEvent('tools')
}

const openQuickBuyFromGlobalEvent = () => {
  requestQuickBuyOpen()
  quickBuyDockMounted.value = true
}

const openUserCenterFromDock = () => {
  openLeft()
}

const { cartCount, subtotal, cartCurrency, openCart } = useCart()
const itemsCount = computed(() => cartCount.value)

const priceDisplay = computed(() => {
  try {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: cartCurrency.value || 'USD',
    }).formatToParts(subtotal.value)
      .filter(part => part.type !== 'currency' && part.type !== 'literal')
      .map(part => part.value)
      .join('')
      .trim()
  } catch {
    return Number(subtotal.value || 0).toFixed(2)
  }
})

const currencyIconName = computed(() => {
  switch (cartCurrency.value) {
    case 'EUR':
      return 'lucide:badge-euro'
    case 'GBP':
      return 'lucide:badge-pound-sterling'
    case 'JPY':
    case 'CNY':
      return 'lucide:badge-japanese-yen'
    case 'INR':
      return 'lucide:badge-indian-rupee'
    case 'CHF':
      return 'lucide:badge-swiss-franc'
    case 'TRY':
      return 'lucide:badge-turkish-lira'
    case 'RUB':
      return 'lucide:badge-russian-ruble'
    case 'USD':
    case 'AUD':
    case 'CAD':
    case 'HKD':
    case 'NZD':
    case 'SGD':
      return 'lucide:badge-dollar-sign'
    default:
      return 'lucide:banknote'
  }
})

const cartActionAriaLabel = computed(() => {
  const openCartLabel = String($t('dockMenu.openCart'))
  if (itemsCount.value <= 0) return openCartLabel
  return `${openCartLabel}: ${itemsCount.value} ${String($t('cart.summary.items', 'Items'))}, ${priceDisplay.value} ${cartCurrency.value || 'USD'}`
})

const openCartDrawer = () => {
  openCart()
}

watch(
  openRequestCount,
  count => {
    if (count > 0) {
      quickBuyDockMounted.value = true
    }
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('dock:open-quick-buy', openQuickBuyFromGlobalEvent)
  window.addEventListener('dock:open-cart', openCartDrawer)
})

onBeforeUnmount(() => {
  window.removeEventListener('dock:open-quick-buy', openQuickBuyFromGlobalEvent)
  window.removeEventListener('dock:open-cart', openCartDrawer)
})
</script>

<style scoped>
.dock-bar {
  min-height: var(--tz-bottom-dock-height, 4.5rem);
  background: var(--tz-input-surface);
  border-top: 1px solid var(--tz-border-subtle);
  box-shadow:
    0 -12px 32px rgba(20, 32, 43, 0.12),
    inset 0 1px 0 rgba(255, 255, 255, 0.9);
}

.dock-surface {
  display: grid;
  grid-template-columns: repeat(3, minmax(3rem, 1fr)) minmax(9.25rem, 1.85fr);
  column-gap: 0.25rem;
  max-width: min(100%, 500px);
}

.dock-surface--mobile-navigation {
  grid-template-columns: repeat(4, minmax(3rem, 1fr)) minmax(9.25rem, 1.85fr);
}

.dock-icon-button {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: center;
}

.dock-chat-button,
.dock-announcement-button {
  position: relative;
}

.dock-chat-unread-count,
.dock-announcement-unread-count {
  position: absolute;
  top: 0;
  inset-inline-start: calc(50% + 0.45rem);
  min-width: 1.1rem;
  padding: 0 0.2rem;
  border: 1px solid var(--tz-card-surface);
  border-radius: 9999px;
  background: #b91c1c;
  color: #fff;
  font-size: 0.6875rem;
  font-weight: 700;
  line-height: 1rem;
  text-align: center;
  pointer-events: none;
}

.dock-icon-slot {
  display: inline-flex;
  flex: 0 0 32px;
  width: 32px;
  height: 32px;
  align-items: center;
  justify-content: center;
}

.dock-quick-buy-button {
  --dock-quickbuy-active-edge: color-mix(in srgb, var(--tz-site-accent, #059669) 74%, transparent);
}

.dock-quick-buy-frame {
  border-radius: 999px;
}

.dock-quick-buy-button--active {
  color: var(--tz-site-accent, #059669);
}

.dock-quick-buy-button--active .dock-quick-buy-frame {
  background: rgba(5, 150, 105, 0.08);
  box-shadow:
    inset 0 0 0 1px var(--dock-quickbuy-active-edge),
    0 0 0 4px rgba(5, 150, 105, 0.075);
}

.dock-cart-button {
  display: flex;
  width: 100%;
  min-width: 0;
  height: 2.5rem;
  align-items: center;
  justify-content: center;
  padding-inline: 0.6rem;
  border: 1px solid rgba(255, 255, 255, 0.82);
  border-radius: 999px;
  background: #ffffff;
  color: var(--tz-text-primary);
  font-weight: 900;
  line-height: 1;
  white-space: nowrap;
  box-shadow:
    0 10px 24px rgba(0, 0, 0, 0.18),
    inset 0 1px 0 rgba(255, 255, 255, 0.82);
}

.dock-cart-content {
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
}

.dock-cart-currency {
  display: inline-flex;
  width: 1.25rem;
  height: 1.25rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
}

.dock-cart-button:hover {
  background: var(--tz-surface-inset);
  color: var(--tz-text-primary);
}

.dock-cart-button--active {
  border-color: #ffffff;
  background: #ffffff;
  color: var(--tz-text-primary);
}

.dock-cart-button--active:hover {
  background: var(--tz-surface-inset);
  color: var(--tz-text-primary);
}

.dock-cart-count {
  display: inline-flex;
  min-width: 1.875rem;
  height: 1.875rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 0;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 900;
  padding: 0 0.35rem;
}

.dock-cart-total {
  min-width: 0;
  max-width: 7rem;
  overflow: hidden;
  font-size: 1.2rem;
  letter-spacing: 0;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (min-width: 768px) {
  .dock-cart-button {
    height: 2.75rem;
  }

  .dock-cart-total {
    max-width: 7.75rem;
    font-size: 1.3rem;
  }

  .dock-cart-currency {
    width: 1.35rem;
    height: 1.35rem;
  }
}

@media (max-width: 767.98px) {
  .dock-bar {
    left: 0;
    right: 0;
    bottom: 0;
    width: 100%;
    min-height: 0;
    padding: 0;
    border: 1px solid var(--tz-border-subtle);
    border-bottom: 0;
    border-radius: 0;
    background: var(--tz-mobile-bottom-chrome-surface);
  }

  .dock-icon-slot {
    flex-basis: 28px;
    width: 28px;
    height: 28px;
  }

  .dock-surface {
    grid-template-columns: repeat(4, minmax(2.75rem, 1fr)) minmax(9.15rem, 1.85fr);
    gap: 0.25rem;
    max-width: none;
    min-height: var(--tz-bottom-dock-height, 4rem);
    padding: 0.625rem 0.25rem calc(0.625rem + var(--tz-safe-area-bottom, 0px));
  }

  .dock-cart-button {
    height: 2.5rem;
    padding-inline: 0.4rem;
  }

  .dock-cart-content {
    gap: 0.3rem;
  }

  .dock-cart-total {
    max-width: 5.75rem;
    font-size: 1.05rem;
  }
}

@media (max-width: 360px) {
  .dock-surface {
    grid-template-columns: repeat(4, minmax(1.95rem, 1fr)) minmax(7.25rem, 2.2fr);
    column-gap: 0.125rem;
  }

  .dock-cart-button {
    padding-inline: 0.35rem;
  }

  .dock-cart-content {
    gap: 0.25rem;
  }

  .dock-cart-currency {
    width: 1.15rem;
    height: 1.15rem;
  }

  .dock-cart-count {
    min-width: 1.75rem;
    height: 1.75rem;
    font-size: 0.95rem;
    padding-inline: 0.3rem;
  }

  .dock-cart-total {
    max-width: 3.25rem;
    font-size: 0.9rem;
  }
}
</style>

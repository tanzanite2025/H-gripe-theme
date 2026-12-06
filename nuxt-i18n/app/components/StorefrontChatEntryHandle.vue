<template>
  <button
    v-if="!isChatOpen || !isChatModalReady"
    type="button"
    class="storefront-chat-entry-handle"
    :class="{ 'storefront-chat-entry-handle--chat-pending': isChatOpen && !isChatModalReady }"
    data-storefront-chat-entry-handle
    :aria-label="isChatOpen ? closeChatLabel : chatEntryLabel"
    :title="isChatOpen ? closeChatLabel : chatEntryLabel"
    :aria-expanded="isChatOpen && isChatModalReady ? !isChatCollapsed : false"
    :aria-busy="isChatOpen && !isChatModalReady"
    @click="handleStorefrontChatEntryHandleClick"
    @pointerenter="preloadChatModalOnIntent"
    @focus="preloadChatModalOnIntent"
  >
    <span class="storefront-chat-entry-handle__icon" aria-hidden="true">
      <Icon name="lucide:headset" />
    </span>
    <span
      v-if="totalUnreadCount > 0"
      class="storefront-chat-entry-handle__unread-count"
      aria-hidden="true"
    >
      {{ totalUnreadCount > 99 ? '99+' : totalUnreadCount }}
    </span>
  </button>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n, useState } from '#imports'
import { useChatWidget } from '~/composables/useChatWidget'
import { scheduleDeferredClientWork } from '~/utils/clientDeferredWork'
import { STOREFRONT_READ_COUNT_WARMUP } from '~/utils/storefrontLoadingPolicy'

type StorefrontAuthenticatedUserState = {
  id?: number | string | null
} | null

const { t } = useI18n()
const {
  isChatOpen,
  isChatCollapsed,
  isChatModalReady,
  openChat,
  closeChat,
  toggleChatCollapse,
} = useChatWidget()
const authenticatedUserState = useState<StorefrontAuthenticatedUserState>('auth-user', () => null)
const totalUnreadCount = ref(0)
const chatEntryLabel = computed(() => String(t('dockMenu.chat')))
const closeChatLabel = computed(() => String(t('chatModal.actions.close')))

let unreadStorageModulePromise: Promise<typeof import('~/composables/chat/useChatStorage')> | null = null
let cancelUnreadWarmup: (() => void) | null = null
let unreadInterval: ReturnType<typeof setInterval> | null = null
let hasUnreadWarmupRun = false

const loadChatUnreadStorageModule = () => {
  unreadStorageModulePromise ??= import('~/composables/chat/useChatStorage')
  return unreadStorageModulePromise
}

const calculateStorefrontChatUnreadCount = async () => {
  try {
    const {
      countUnreadCustomerServiceMessagesForOwner,
      getChatOwnerStorageScope,
      getOrCreateAnonymousChatOwnerId,
    } = await loadChatUnreadStorageModule()
    const ownerStorageScope = getChatOwnerStorageScope(
      authenticatedUserState.value?.id,
      getOrCreateAnonymousChatOwnerId(),
    )
    totalUnreadCount.value = countUnreadCustomerServiceMessagesForOwner(ownerStorageScope)
  } catch {
    totalUnreadCount.value = 0
  }
}

const handleStorefrontChatEntryHandleClick = () => {
  if (isChatOpen.value) {
    if (isChatModalReady.value) {
      toggleChatCollapse()
    } else {
      closeChat()
    }
    return
  }

  window.dispatchEvent(new Event('quickbuy:close-all'))
  openChat({
    showAgentList: true,
    source: 'storefront-chat-entry-handle',
  })
}

const preloadChatModalOnIntent = () => {
  void import('./WhatsAppChatModal.vue').catch(() => undefined)
}

watch(
  () => authenticatedUserState.value?.id,
  () => {
    if (hasUnreadWarmupRun && typeof window !== 'undefined') {
      void calculateStorefrontChatUnreadCount()
    }
  },
)

onMounted(() => {
  cancelUnreadWarmup = scheduleDeferredClientWork(() => {
    hasUnreadWarmupRun = true
    void calculateStorefrontChatUnreadCount()
  }, STOREFRONT_READ_COUNT_WARMUP)
  unreadInterval = setInterval(() => {
    void calculateStorefrontChatUnreadCount()
  }, 30000)
})

onBeforeUnmount(() => {
  cancelUnreadWarmup?.()
  cancelUnreadWarmup = null
  if (unreadInterval) clearInterval(unreadInterval)
  unreadInterval = null
})
</script>

<style scoped>
.storefront-chat-entry-handle {
  position: fixed;
  top: 50%;
  right: env(safe-area-inset-right, 0px);
  z-index: 102;
  display: grid;
  width: 2.75rem;
  height: 5.25rem;
  transform: translateY(-50%);
  place-items: center;
  border: 1px solid var(--tz-border-subtle);
  border-right: 0;
  border-radius: 1.5rem 0 0 1.5rem;
  color: #fff;
  border-color: #059669;
  background: #404040;
  box-shadow:
    -4px 8px 22px rgba(15, 23, 42, 0.16),
    0 0 0 2px rgba(5, 150, 105, 0.2);
  cursor: pointer;
  transition: color 160ms ease, background-color 160ms ease, transform 160ms ease;
}

.storefront-chat-entry-handle:hover {
  background: #262626;
  transform: translateY(-50%) translateX(-2px);
}

.storefront-chat-entry-handle--chat-pending {
  right: calc(clamp(22.5rem, 42vw, 47.5rem) + var(--tz-safe-area-right, 0px));
  z-index: 10051;
}

.storefront-chat-entry-handle:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 3px;
}

.storefront-chat-entry-handle__icon {
  display: inline-flex;
  width: 1.5rem;
  height: 1.5rem;
  align-items: center;
  justify-content: center;
}

.storefront-chat-entry-handle__icon svg {
  display: block;
  width: 100%;
  height: 100%;
}

.storefront-chat-entry-handle__unread-count {
  position: absolute;
  top: 0.45rem;
  left: 0.35rem;
  display: inline-flex;
  min-width: 1.1rem;
  height: 1.1rem;
  align-items: center;
  justify-content: center;
  padding: 0 0.2rem;
  border: 1px solid var(--tz-card-surface);
  border-radius: 9999px;
  background: #ef4444;
  color: #fff;
  font-size: 14px;
  font-weight: 800;
  line-height: 1;
}

@media (max-width: 767.98px) {
  .storefront-chat-entry-handle {
    width: 2.5rem;
    height: 4.75rem;
  }

  .storefront-chat-entry-handle--chat-pending {
    right: calc(100vw - 2.5rem + var(--tz-safe-area-right, 0px));
  }

}

@media (prefers-reduced-motion: reduce) {
  .storefront-chat-entry-handle {
    transition: none;
  }
}

@media print {
  .storefront-chat-entry-handle {
    display: none;
  }
}
</style>

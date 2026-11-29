<template>
  <button
    v-if="!isChatOpen"
    type="button"
    class="storefront-chat-entry-handle"
    data-storefront-chat-entry-handle
    :aria-label="chatEntryLabel"
    :title="chatEntryLabel"
    @click="openChatFromStorefrontChatEntryHandle"
  >
    <span class="storefront-chat-entry-handle__icon" aria-hidden="true">
      <svg viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg">
        <path
          d="M31 12H15.5C12.46 12 10 14.46 10 17.5V30C10 33.04 12.46 35.5 15.5 35.5H20V42L28 35.5H37C40.04 35.5 42.5 33.04 42.5 30V21"
          stroke="currentColor"
          stroke-width="3.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
        <path
          d="M29.5 18.5L40 8M33 8H40V15"
          stroke="currentColor"
          stroke-width="3.5"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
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
const { isChatOpen, openChat } = useChatWidget()
const authenticatedUserState = useState<StorefrontAuthenticatedUserState>('auth-user', () => null)
const totalUnreadCount = ref(0)
const chatEntryLabel = computed(() => String(t('dockMenu.chat')))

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

const openChatFromStorefrontChatEntryHandle = () => {
  window.dispatchEvent(new Event('quickbuy:close-all'))
  openChat({
    showAgentList: true,
    source: 'storefront-chat-entry-handle',
  })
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
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  box-shadow: -4px 8px 22px rgba(15, 23, 42, 0.16);
  cursor: pointer;
  transition: color 160ms ease, background-color 160ms ease, transform 160ms ease;
}

.storefront-chat-entry-handle:hover {
  background: var(--tz-surface-subtle);
  color: var(--tz-site-accent, #059669);
  transform: translateY(-50%) translateX(-2px);
}

.storefront-chat-entry-handle:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 3px;
}

.storefront-chat-entry-handle__icon {
  display: inline-flex;
  width: 1.55rem;
  height: 1.55rem;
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
  font-size: 0.62rem;
  font-weight: 800;
  line-height: 1;
}

@media (max-width: 767.98px) {
  .storefront-chat-entry-handle {
    width: 2.5rem;
    height: 4.75rem;
  }

  .storefront-chat-entry-handle__icon {
    width: 1.4rem;
    height: 1.4rem;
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

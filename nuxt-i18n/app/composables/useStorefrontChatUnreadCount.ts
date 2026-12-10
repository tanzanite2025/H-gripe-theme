import { onBeforeUnmount, onMounted, watch } from 'vue'
import { useState } from '#imports'
import { scheduleDeferredClientWork } from '~/utils/clientDeferredWork'
import { STOREFRONT_READ_COUNT_WARMUP } from '~/utils/storefrontLoadingPolicy'

export const useStorefrontChatUnreadCount = () => useState('storefront-chat-unread-count', () => 0)

export const scheduleStorefrontChatUnreadCountUpdates = (
  authenticatedUserId: () => number | string | null | undefined,
) => {
  const unreadCount = useStorefrontChatUnreadCount()
  let unreadStorageModulePromise: Promise<typeof import('~/composables/chat/useChatStorage')> | null = null
  let cancelUnreadWarmup: (() => void) | null = null
  let unreadInterval: ReturnType<typeof setInterval> | null = null
  let hasUnreadWarmupRun = false

  const refreshStorefrontChatUnreadCount = async () => {
    try {
      unreadStorageModulePromise ??= import('~/composables/chat/useChatStorage')
      const {
        countUnreadCustomerServiceMessagesForOwner,
        getChatOwnerStorageScope,
        getOrCreateAnonymousChatOwnerId,
      } = await unreadStorageModulePromise
      const ownerStorageScope = getChatOwnerStorageScope(
        authenticatedUserId(),
        getOrCreateAnonymousChatOwnerId(),
      )
      unreadCount.value = countUnreadCustomerServiceMessagesForOwner(ownerStorageScope)
    } catch {
      unreadCount.value = 0
    }
  }

  watch(authenticatedUserId, () => {
    if (hasUnreadWarmupRun) void refreshStorefrontChatUnreadCount()
  })

  onMounted(() => {
    cancelUnreadWarmup = scheduleDeferredClientWork(() => {
      hasUnreadWarmupRun = true
      void refreshStorefrontChatUnreadCount()
    }, STOREFRONT_READ_COUNT_WARMUP)
    unreadInterval = setInterval(refreshStorefrontChatUnreadCount, 30000)
  })

  onBeforeUnmount(() => {
    cancelUnreadWarmup?.()
    if (unreadInterval) clearInterval(unreadInterval)
  })
}

import { onBeforeUnmount, onMounted, watch } from 'vue'
import { useState } from '#imports'
import { scheduleDeferredClientWork } from '~/utils/clientDeferredWork'
import { STOREFRONT_READ_COUNT_WARMUP } from '~/utils/storefrontLoadingPolicy'

type AuthRequest = <T = any>(path: string, options?: any, errorMessage?: string) => Promise<T>

export const useStorefrontChatUnreadCount = () => useState('storefront-chat-unread-count', () => 0)
export const useStorefrontChatUnreadCountRevision = () => useState('storefront-chat-unread-count-revision', () => 0)

export const scheduleStorefrontChatUnreadCountUpdates = (
  authenticatedUserId: () => number | string | null | undefined,
  authRequest: AuthRequest,
) => {
  const unreadCount = useStorefrontChatUnreadCount()
  const unreadCountRevision = useStorefrontChatUnreadCountRevision()
  let cancelUnreadWarmup: (() => void) | null = null
  let unreadInterval: ReturnType<typeof setInterval> | null = null
  let unreadRequestGeneration = 0

  const refreshStorefrontChatUnreadCount = async () => {
    const requestGeneration = ++unreadRequestGeneration
    const requestedUnreadCountRevision = unreadCountRevision.value
    const requestedUserId = String(authenticatedUserId() ?? '')

    try {
      const response = await authRequest<any>(
        '/customer-service/unread-summary',
        { credentials: 'include' },
        'Failed to load customer-service unread summary',
      )
      if (requestGeneration !== unreadRequestGeneration) return
      if (requestedUnreadCountRevision !== unreadCountRevision.value) return
      if (String(authenticatedUserId() ?? '') !== requestedUserId) return

      const unreadSummary = response?.data && !Array.isArray(response.data)
        ? response.data
        : response
      const serverUnreadCount = Number(unreadSummary?.customer_unread_count ?? unreadSummary?.unread_count)
      if (Number.isSafeInteger(serverUnreadCount) && serverUnreadCount >= 0) {
        unreadCount.value = serverUnreadCount
      }
    } catch {
      // Keep the last server-confirmed value until the next successful refresh.
    }
  }

  watch(authenticatedUserId, () => {
    unreadCountRevision.value += 1
    unreadCount.value = 0
    void refreshStorefrontChatUnreadCount()
  })

  onMounted(() => {
    cancelUnreadWarmup = scheduleDeferredClientWork(() => {
      void refreshStorefrontChatUnreadCount()
    }, STOREFRONT_READ_COUNT_WARMUP)
    unreadInterval = setInterval(refreshStorefrontChatUnreadCount, 30000)
  })

  onBeforeUnmount(() => {
    unreadRequestGeneration += 1
    cancelUnreadWarmup?.()
    if (unreadInterval) clearInterval(unreadInterval)
  })
}

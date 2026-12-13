import { ref, watch, nextTick, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from '#imports'
import { useAuth } from '~/composables/useAuth'
import { useCart } from '~/composables/useCart'
import { useMembership } from '~/composables/useMembership'
import { ApiRequestError } from '~/composables/useApiRequest'
import { createOverlayInstanceId, useOverlayBackStack } from '~/composables/useOverlayBackStack'
import { normalizeShopProduct } from '~/composables/useShopProducts'
import { isProductCategoryVisibleInStorefront, useProductCategories } from '~/composables/useProductCategories'
import { createStorefrontMediaContext } from '~/utils/storefrontMedia'
import { loadChatAgentDirectory, normalizeChatAgentOnlineStatus } from '~/composables/chat/useChatAgentDirectory'
import { useCustomerServiceChatSync } from '~/composables/chat/useCustomerServiceChatSync'
import { useChatMessageComposer } from '~/composables/chat/useChatMessageComposer'
import {
  useStorefrontChatUnreadCount,
  useStorefrontChatUnreadCountRevision,
} from '~/composables/useStorefrontChatUnreadCount'
import { validateStorefrontUploadFiles } from '~/utils/uploadSpecs'
import { majorToMinor } from '~/utils/money'
import {
  CHAT_STORAGE_EXPIRY_DAYS,
  clearStoredChatConversationId,
  createEmptyChatRoom,
  getChatDraftStorageKey,
  getChatOwnerStorageScope,
  getChatStorageKey,
  getOrCreateAnonymousChatOwnerId,
  getLastSelectedAgentId,
  hasLocalChatHistory,
  loadChatConversationIdFromStorage,
  loadChatDraftFromStorage,
  loadChatRoomFromStorage,
  migrateChatDraftStorage,
  migrateChatRoomStorage,
  restoreChatRoomDraftFromStoredSources,
  saveChatConversationIdToStorage,
  saveChatDraftToStorage,
  saveChatRoomToStorage,
  saveLastSelectedAgentId
} from '~/composables/chat/useChatStorage'
import type { ChatRoomState, ChatTab } from '~/composables/chat/useChatStorage'
import type { WheelsetSelectionRequestDraft } from '~/types/wheelsetSelectionAssistant'

export const useWhatsAppState = (
  emit: any,
  options: { initialSelectionRequest?: WheelsetSelectionRequestDraft | null } = {},
) => {
    const { t, locale } = useI18n()
  const { user, baseURL: apiBaseURL, request: authRequest } = useAuth()
  const { addToCart, openCartFromChat } = useCart()
  const overlayBackStack = useOverlayBackStack()
  const productDrawerOverlayId = createOverlayInstanceId('chat-product-search')
  const customerProductSearchOverlayId = createOverlayInstanceId('chat-customer-product-search')
  const {
    isLogged: isMemberLogged,
    levelName,
    points,
    tierInfo,
    levelDiscounts,
    initMembership,
    refreshData: refreshMembershipData,
  } = useMembership()
  const config = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(config)
  const {
    categories: visibleProductCategories,
    loadCategories,
  } = useProductCategories()
  const apiBase = computed(() => apiBaseURL)
  
  // 客服选择面板状态。Nuxt 前台只承接客户侧聊天，不承接客服工作台。
  const showAgentSelectionPanel = ref(false)
  
  // 是否有历史对话（用于显示 "Continue" 或 "Start"）
  const hasHistoryChat = ref(false)
  
  // 检查本地是否有历史对话（同步，立即返回）
  const checkLocalHistoryChat = (): boolean => {
    if (typeof window === 'undefined') return false
    try {
      return hasLocalChatHistory(chatOwnerStorageScope.value)
    } catch (error) {
      console.error('检查本地历史对话失败:', error)
    }
    return false
  }
  
  // 从后端 API 检查是否有历史对话（异步校验）
  const checkApiHistoryChat = async (): Promise<boolean> => {
    try {
      // 获取访客ID
      const response = await authRequest<{ hasConversation: boolean; conversation_id?: string }>('/customer-service/has-conversation', {
        credentials: 'include'
      }, 'Failed to check customer-service conversation history')
      if (response?.conversation_id) {
        conversationId.value = response.conversation_id
      }
      
      return response?.hasConversation || false
    } catch (error) {
      // API 失败时不影响用户体验，保持 localStorage 的结果
      console.error('检查后端历史对话失败:', error)
      return hasHistoryChat.value
    }
  }
  
  // 初始化历史对话检查
  const initHistoryChatCheck = async () => {
    // 1. 先从 localStorage 同步读取（立即显示）
    hasHistoryChat.value = checkLocalHistoryChat()
    
    // 2. 后台 API 校验（如果结果不同则更新）
    const apiResult = await checkApiHistoryChat()
    if (apiResult) {
      hasHistoryChat.value = true
    }
  }
  
  // 客服列表和选中状态
  const agents = ref<any[]>([])
  const selectedAgent = ref<any>(null)
  const isLoadingAgents = ref(false)

  const agentSelectionAgents = computed(() => {
    const result: any[] = []
    const usedAgentIDs = new Set<string>()

    for (const agent of agents.value) {
      const agentID = String(agent?.id ?? '')
      if (!agentID || usedAgentIDs.has(agentID)) continue
      usedAgentIDs.add(agentID)
      result.push(agent)
      if (result.length === 3) break
    }
    return result
  })
  
  // 在线客服数量
  const onlineAgentsCount = computed(() => {
    return agents.value.filter(agent => normalizeChatAgentOnlineStatus(agent) === 'online').length
  })
  
  watch([showAgentSelectionPanel, agentSelectionAgents], () => {
    if (!showAgentSelectionPanel.value) return
    if (!agentSelectionAgents.value.length) return

    const ids = agentSelectionAgents.value.map(agent => String(agent?.id ?? ''))
    const currentId = selectedAgent.value?.id != null ? String(selectedAgent.value.id) : ''
    if (!currentId || !ids.includes(currentId)) {
      selectedAgent.value = agentSelectionAgents.value[1] || agentSelectionAgents.value[0]
    }
  }, { immediate: true })
  
  // 全局邮箱设置
  const emailSettings = ref({
    preSalesEmail: '',
    afterSalesEmail: ''
  })
  const visitorEmail = ref('')
  const showVisitorEmailCapture = computed(() => !user.value)

  if (import.meta.client) {
    visitorEmail.value = localStorage.getItem('commerce_platform_chat_visitor_email') || ''
  }

  watch(visitorEmail, (value) => {
    if (!import.meta.client) return
    const normalized = value.trim().toLowerCase()
    if (normalized) {
      localStorage.setItem('commerce_platform_chat_visitor_email', normalized)
    } else {
      localStorage.removeItem('commerce_platform_chat_visitor_email')
    }
  })
  
  const chatRooms = ref<Record<number, ChatRoomState>>({})
  const storefrontChatUnreadCount = useStorefrontChatUnreadCount()
  const storefrontChatUnreadCountRevision = useStorefrontChatUnreadCountRevision()
  let isRestoringChatRoomFromStorage = false
  
  const isSending = ref(false)
  
  const ensureChatRoom = (agentId: number): ChatRoomState => {
    if (!chatRooms.value[agentId]) {
      chatRooms.value[agentId] = createEmptyChatRoom()
    }
    return chatRooms.value[agentId]
  }
  
  const currentChatRoom = computed<ChatRoomState | null>(() => {
    const agentId = selectedAgent.value?.id
    if (!agentId) return null
    return ensureChatRoom(agentId)
  })
  
  const messages = computed<any[]>(
    {
      get: () => { if (!currentChatRoom.value) return []; if (!currentChatRoom.value.messages) throw new Error('[CRITICAL] messages array missing in current chat room'); return currentChatRoom.value.messages; },
      set: (val) => {
        if (currentChatRoom.value) currentChatRoom.value.messages = val
      }
    }
  )
  
  const activeTab = computed({
    get: () => { if (!currentChatRoom.value) return 'chat'; if (!currentChatRoom.value.activeTab) throw new Error('[CRITICAL] activeTab missing in current chat room'); return currentChatRoom.value.activeTab; },
    set: (val: ChatTab) => {
      if (currentChatRoom.value) {
        currentChatRoom.value.activeTab = val
      }
    }
  })
  
  const newMessage = computed({
    get: () => { if (!currentChatRoom.value) return ''; if (currentChatRoom.value.newMessage === undefined) throw new Error('[CRITICAL] newMessage missing in current chat room'); return currentChatRoom.value.newMessage; },
    set: (val) => {
      if (currentChatRoom.value) currentChatRoom.value.newMessage = val
    }
  })

  const pendingProductReference = computed({
    get: () => currentChatRoom.value?.pendingProductReference || null,
    set: (val) => {
      if (currentChatRoom.value) currentChatRoom.value.pendingProductReference = val
    }
  })
  
  const searchQuery = computed({
    get: () => { if (!currentChatRoom.value) return ''; if (currentChatRoom.value.searchQuery === undefined) throw new Error('[CRITICAL] searchQuery missing in current chat room'); return currentChatRoom.value.searchQuery; },
    set: (val) => {
      if (currentChatRoom.value) currentChatRoom.value.searchQuery = val
    }
  })
  
  const searchResults = computed<any[]>({
    get: () => { if (!currentChatRoom.value) return []; if (!currentChatRoom.value.searchResults) throw new Error('[CRITICAL] searchResults missing in current chat room'); return currentChatRoom.value.searchResults; },
    set: (val) => {
      if (currentChatRoom.value) currentChatRoom.value.searchResults = val
    }
  })
  
  const isSearching = computed({
    get: () => currentChatRoom.value?.isSearching || false,
    set: (val: boolean) => {
      if (currentChatRoom.value) currentChatRoom.value.isSearching = val
    }
  })
  
  const ordersList = computed<any[]>({
    get: () => { if (!currentChatRoom.value) return []; if (!currentChatRoom.value.ordersList) throw new Error('[CRITICAL] ordersList missing in current chat room'); return currentChatRoom.value.ordersList; },
    set: (val) => {
      if (currentChatRoom.value) currentChatRoom.value.ordersList = val
    }
  })
  
  const isLoadingOrders = computed({
    get: () => currentChatRoom.value?.isLoadingOrders || false,
    set: (val: boolean) => {
      if (currentChatRoom.value) currentChatRoom.value.isLoadingOrders = val
    }
  })
  
  const productDrawerVisible = ref(false)
  const productDrawerError = ref<string | null>(null)
  const productDrawerQuery = ref('')
  const customerServiceProductSearchModalVisible = ref(false)
  const historyDrawerVisible = ref(false)
  const wishlistDrawerVisible = ref(false)

  const closeProductDrawerState = () => {
    productDrawerVisible.value = false
    productDrawerError.value = null
    productDrawerQuery.value = ''
    searchQuery.value = ''
    searchResults.value = []
    isSearching.value = false
  }

  const openProductDrawer = () => {
    productDrawerVisible.value = true
    overlayBackStack.open(productDrawerOverlayId, closeProductDrawerState, { mode: 'push' })
  }
  
  // 图片上传
  const isUploadingImage = ref(false)
  
  // 会话 ID 按当前登录用户或本浏览器访客身份持久恢复。
  const conversationId = ref('')
  const anonymousChatOwnerId = ref(import.meta.client ? getOrCreateAnonymousChatOwnerId() : '')
  const chatOwnerStorageScope = computed(() => {
    return getChatOwnerStorageScope(user.value?.id, anonymousChatOwnerId.value)
  })
  const STORAGE_KEY = computed(() => {
    return getChatStorageKey(conversationId.value, selectedAgent.value?.id, chatOwnerStorageScope.value)
  })
  const STORAGE_EXPIRY_DAYS = CHAT_STORAGE_EXPIRY_DAYS

  const migratePendingChatStorageForSelectedAgent = () => {
    const agentId = selectedAgent.value?.id
    if (!agentId || !conversationId.value) return

    const ownerStorageScope = chatOwnerStorageScope.value
    const pendingRoomStorageKey = getChatStorageKey('', agentId, ownerStorageScope)
    const currentRoomStorageKey = STORAGE_KEY.value
    const pendingDraftStorageKey = getChatDraftStorageKey('', agentId, ownerStorageScope)
    const currentDraftStorageKey = getChatDraftStorageKey(conversationId.value, agentId, ownerStorageScope)
    const legacyRoomStorageKey = getChatStorageKey(conversationId.value, agentId)
    const legacyDraftStorageKey = getChatDraftStorageKey(conversationId.value, agentId)

    try {
      if (legacyRoomStorageKey !== currentRoomStorageKey) {
        migrateChatRoomStorage(legacyRoomStorageKey, currentRoomStorageKey, STORAGE_EXPIRY_DAYS)
        migrateChatDraftStorage(legacyDraftStorageKey, currentDraftStorageKey)
      }
      migrateChatRoomStorage(pendingRoomStorageKey, currentRoomStorageKey, STORAGE_EXPIRY_DAYS)
      migrateChatDraftStorage(pendingDraftStorageKey, currentDraftStorageKey)
    } catch (error) {
      console.error('迁移客服聊天本地记录失败:', error)
    }
  }
  // Toast 提示
  const showToast = ref(false)
  const toastMessage = ref('')
  let toastTimer: ReturnType<typeof setTimeout> | null = null
  
  const messagePressTimer = ref<number | null>(null)
  const pressedMessage = ref<any | null>(null)
  
  // 保修查询登录状态
  const isLoggedInForWarranty = computed(() => !!user.value)
  
  // 聊天内登录弹窗状态
  const showAuthModal = ref(false)
  const authMode = ref<'login' | 'register'>('login')
  const pendingAttachmentAction = ref<'order' | null>(null)
  
  // 打开聊天内 AuthModal（用于会员 / 保修登录）
  const openMemberAuth = (mode: 'login' | 'register') => {
    authMode.value = mode
    showAuthModal.value = true
  }
  
  // 从聊天中的保修查询触发登录：打开 AuthModal
  const handleWarrantyLoginRequest = () => {
    openMemberAuth('login')
  }
  
  const handleChatAuthSuccess = async () => {
    showAuthModal.value = false
    await refreshMembershipData()
    if (pendingAttachmentAction.value === 'order') {
      pendingAttachmentAction.value = null
      activeTab.value = 'orders'
    }
  }

  const closeCustomerServiceProductSearchModalState = () => {
    customerServiceProductSearchModalVisible.value = false
  }

  const openOrderPicker = () => {
    if (!user.value) {
      pendingAttachmentAction.value = 'order'
      openMemberAuth('login')
      return
    }
    activeTab.value = 'orders'
  }

  const openCustomerServiceProductSearchModal = () => {
    customerServiceProductSearchModalVisible.value = true
    overlayBackStack.open(
      customerProductSearchOverlayId,
      closeCustomerServiceProductSearchModalState,
      { mode: 'push' },
    )
  }

  const closeCustomerServiceProductSearchModal = () => {
    void overlayBackStack.close(customerProductSearchOverlayId)
  }

  const clearPendingProductReference = () => {
    pendingProductReference.value = null
    saveMessagesToStorage()
  }
  
  // 关闭弹窗
  const handleClose = () => {
    emit('close')
  }
  
  // 进入聊天（从客服选择面板）
  const enterChat = () => {
    if (selectedAgent.value) {
      showAgentSelectionPanel.value = false
      void sendPendingSelectionRequest()
    }
  }
  
  // 在客服选择面板选择客服
  const selectAgentFromAgentSelectionPanel = (agent: any) => {
    selectedAgent.value = agent
    ensureChatRoom(agent.id)
    loadMessagesFromStorage()
  }
  
  // 显示 Toast 提示
  const displayToast = (message: string, duration = 2000) => {
    toastMessage.value = message
    showToast.value = true
    
    if (toastTimer) clearTimeout(toastTimer)
    toastTimer = setTimeout(() => {
      showToast.value = false
    }, duration)
  }
  
  const canDeleteMessage = (message: any) => !message.is_agent
  
  const confirmDeleteMessage = (message: any) => {
    if (!canDeleteMessage(message)) return
    const ok = confirm('Delete this message from your local history?')
    if (ok) {
      deleteMessage(message)
    }
  }
  
  const deleteMessage = (message: any) => {
    if (!currentChatRoom.value) return
    currentChatRoom.value.messages = currentChatRoom.value.messages.filter((msg) => msg.id !== message.id)
    saveMessagesToStorage()
    displayToast('Message deleted', 1800)
  }
  
  const clearMessagePressTimer = () => {
    if (messagePressTimer.value) {
      clearTimeout(messagePressTimer.value)
      messagePressTimer.value = null
    }
    pressedMessage.value = null
  }
  
  const startMessagePress = (message: any) => {
    if (!canDeleteMessage(message)) return
    pressedMessage.value = message
    clearMessagePressTimer()
    messagePressTimer.value = window.setTimeout(() => {
      messagePressTimer.value = null
      if (pressedMessage.value) {
        confirmDeleteMessage(pressedMessage.value)
        pressedMessage.value = null
      }
    }, 600)
  }
  
  const handleMessageTouchStart = (message: any) => {
    startMessagePress(message)
  }
  
  const handleMessageTouchEnd = () => {
    clearMessagePressTimer()
  }
  
  const handleMessageMouseDown = (message: any) => {
    // Only handle long press for non-touch devices when mouse button held
    if ((window as any)?.ontouchstart !== undefined) return
    startMessagePress(message)
  }
  
  const handleMessageMouseUp = () => {
    clearMessagePressTimer()
  }
  
  const handleMessageContextMenu = (message: any) => {
    confirmDeleteMessage(message)
  }
  
  // 滚动到底部
  const scrollToBottom = () => {
    nextTick()
  }
  
  // 监听消息变化，自动滚动到底部
  watch(messages, () => {
    scrollToBottom()
  }, { deep: true })
  
  // 监听客服切换，加载对应的聊天记录
  watch(() => selectedAgent.value?.id, (newId, oldId) => {
    if (newId && newId !== oldId) {
      saveLastSelectedAgentId(newId)
      loadMessagesFromStorage()
      if (conversationId.value) {
        loadMessagesFromAPI()
        connectCustomerServiceRealtime()
      }
      scrollToBottom()
    }
  })

  watch(conversationId, (newId, oldId) => {
    if (!import.meta.client) return
    if (newId && newId !== oldId) {
      try {
        saveChatConversationIdToStorage(chatOwnerStorageScope.value, newId)
      } catch (error) {
        console.error('保存客服聊天会话 ID 失败:', error)
      }
      migratePendingChatStorageForSelectedAgent()
      loadMessagesFromStorage()
      loadMessagesFromAPI()
      connectCustomerServiceRealtime()
      return
    }
    if (!newId) {
      if (oldId) {
        try {
          clearStoredChatConversationId(chatOwnerStorageScope.value, oldId)
        } catch (error) {
          console.error('清除无效客服聊天会话 ID 失败:', error)
        }
      }
      closeCustomerServiceRealtime()
    }
  }, { flush: 'sync' })

  watch(chatOwnerStorageScope, (ownerStorageScope) => {
    if (!import.meta.client || !selectedAgent.value) return

    chatRooms.value = {}
    ensureChatRoom(selectedAgent.value.id)
    conversationId.value = loadChatConversationIdFromStorage(ownerStorageScope)
    loadMessagesFromStorage()

    if (!conversationId.value) {
      void ensureCustomerServiceConversation().catch((error) => {
        console.warn('恢复客服聊天会话失败:', error)
      })
    }
  }, { flush: 'sync' })
  
  // 监听标签切换，按需加载订单
  watch(activeTab, (tab) => {
    if (tab === 'orders' && !ordersList.value.length && !isLoadingOrders.value) {
      loadOrders()
    }
  })
  
  // 从 localStorage 加载消息
  const loadMessagesFromStorage = () => {
    if (!selectedAgent.value) return
    const currentRoom = ensureChatRoom(selectedAgent.value.id)
    const draftStorageKey = getChatDraftStorageKey(
      conversationId.value,
      selectedAgent.value.id,
      chatOwnerStorageScope.value,
    )
  
    isRestoringChatRoomFromStorage = true
    try {
      migratePendingChatStorageForSelectedAgent()
      const storedRoom = loadChatRoomFromStorage(STORAGE_KEY.value, STORAGE_EXPIRY_DAYS)
      const storedDraft = loadChatDraftFromStorage(draftStorageKey, STORAGE_EXPIRY_DAYS)
      const restoredDraft = restoreChatRoomDraftFromStoredSources({
        currentDraft: currentRoom.newMessage,
        legacyRoomDraft: storedRoom?.room.newMessage || '',
        versionedDraft: storedDraft,
      })

      if (storedRoom) {
        Object.assign(currentRoom, { ...storedRoom.room, newMessage: restoredDraft })

        if (storedRoom.hasExpiredMessages) {
          saveMessagesToStorage()
        }
      } else {
        currentRoom.messages = []
      }

      currentRoom.newMessage = restoredDraft

      if (storedDraft === null && restoredDraft) {
        saveChatDraftToStorage(draftStorageKey, restoredDraft)
      }
    } catch (error) {
      console.error('加载消息失败:', error)
    } finally {
      isRestoringChatRoomFromStorage = false
    }
  }
  
  // 保存消息到 localStorage
  const saveMessagesToStorage = () => {
    if (!selectedAgent.value) return
    const currentRoom = ensureChatRoom(selectedAgent.value.id)
    try {
      saveChatRoomToStorage(STORAGE_KEY.value, currentRoom)
    } catch (error) {
      console.error('保存消息失败:', error)
    }
  }

  const markVisibleCustomerServiceMessagesAsRead = () => {
    if (showAgentSelectionPanel.value || !conversationId.value) return
    void markCurrentCustomerServiceMessagesAsRead()
  }

  watch([messages, showAgentSelectionPanel], markVisibleCustomerServiceMessagesAsRead, {
    deep: true,
    flush: 'post',
  })

  const {
    currentSenderEmail,
    ensureCustomerServiceConversation,
    loadMessagesFromAPI,
    loadOlderMessagesFromAPI,
    markCurrentCustomerServiceMessagesAsRead,
    hasOlderMessages,
    isLoadingOlderMessages,
    sendMessageToAPI,
    uploadCustomerServiceAttachment,
    sendTypingIndicator,
    replaceLocalMessageWithServerMessage,
    markLocalMessageFailed,
    connectCustomerServiceRealtime,
    closeCustomerServiceRealtime,
    agentTyping,
    clearAgentTyping
  } = useCustomerServiceChatSync({
    apiBase,
    locale,
    conversationId,
    selectedAgent,
    messages,
    user,
    visitorEmail,
    authRequest,
    saveMessagesToStorage,
    onUnreadCountChanged: unreadCount => {
      storefrontChatUnreadCountRevision.value += 1
      storefrontChatUnreadCount.value = unreadCount
    },
  })

  const {
    sendTextMessage,
    sendImageMessage,
    sendProductMessage,
    sendProductConfigConfirmMessage,
    sendOrderMessage,
    sendWheelsetSelectionRequestMessage,
  } = useChatMessageComposer({
    conversationId,
    selectedAgent,
    messages,
    user,
    isSending,
    currentSenderEmail,
    saveMessagesToStorage,
    scrollToBottom,
    sendMessageToAPI,
    replaceLocalMessageWithServerMessage,
    markLocalMessageFailed
  })

  const pendingSelectionRequest = ref(options.initialSelectionRequest || null)
  const pendingSelectionRequestAttempted = ref(false)

  const sendPendingSelectionRequest = async () => {
    const draft = pendingSelectionRequest.value
    if (!draft || pendingSelectionRequestAttempted.value || !selectedAgent.value || isSending.value) return false

    pendingSelectionRequestAttempted.value = true
    const sent = await sendWheelsetSelectionRequestMessage(draft)
    if (!sent) {
      displayToast('Message was not delivered', 2400)
    }
    return sent
  }

  const queueWheelsetSelectionRequest = (draft: WheelsetSelectionRequestDraft) => {
    if (pendingSelectionRequest.value === draft) return

    pendingSelectionRequest.value = draft
    pendingSelectionRequestAttempted.value = false
    if (selectedAgent.value && !isSending.value) {
      void sendPendingSelectionRequest()
    }
  }

  watch(isSending, (sending) => {
    if (!sending) void sendPendingSelectionRequest()
  }, { flush: 'post' })

  const retryMessage = async (message: any) => {
    if (!message || message.is_agent || message.sync_state !== 'failed' || isSending.value) return

    const localId = message.id
    const localMessage = messages.value.find((item) => String(item.id) === String(localId))
    if (!localMessage) return

    isSending.value = true
    localMessage.sync_state = 'sending'
    localMessage.sync_error = ''
    saveMessagesToStorage()

    try {
      const response = await sendMessageToAPI(localMessage)
      replaceLocalMessageWithServerMessage(localId, response)
      displayToast('Message sent', 1800)
    } catch (error) {
      markLocalMessageFailed(localId)
      displayToast('Message was not delivered', 2400)
      console.error('重试发送消息失败:', error)
    } finally {
      isSending.value = false
    }
  }

  const customerTypingSignalGapMs = 2500
  let lastCustomerTypingSignalAt = 0
  let customerTypingIdleTimer: number | null = null

  const notifyCustomerTyping = (isTyping = true) => {
    if (!import.meta.client || !selectedAgent.value) return

    if (isTyping) {
      const now = Date.now()
      if (now - lastCustomerTypingSignalAt < customerTypingSignalGapMs) return
      lastCustomerTypingSignalAt = now
    } else {
      lastCustomerTypingSignalAt = 0
    }

    sendTypingIndicator(isTyping)
  }

  watch(newMessage, (value) => {
    if (!import.meta.client) return

    if (selectedAgent.value) {
      try {
        // Drafts remain isolated by account identity while the conversation ID is pending.
        saveChatDraftToStorage(
          getChatDraftStorageKey(
            conversationId.value,
            selectedAgent.value.id,
            chatOwnerStorageScope.value,
          ),
          String(value || ''),
        )
        if (value === '' && !isRestoringChatRoomFromStorage) saveMessagesToStorage()
      } catch (error) {
        console.error('保存客服聊天草稿失败:', error)
      }
    }

    if (activeTab.value !== 'chat') return

    if (!String(value || '').trim()) {
      if (customerTypingIdleTimer) {
        window.clearTimeout(customerTypingIdleTimer)
        customerTypingIdleTimer = null
      }
      notifyCustomerTyping(false)
      return
    }

    notifyCustomerTyping(true)
    if (customerTypingIdleTimer) {
      window.clearTimeout(customerTypingIdleTimer)
    }
    customerTypingIdleTimer = window.setTimeout(() => {
      customerTypingIdleTimer = null
      notifyCustomerTyping(false)
    }, 3500)
  }, { flush: 'sync' })

  // 发送消息
  const handleSendMessage = async () => {
    if ((!newMessage.value.trim() && !pendingProductReference.value) || !selectedAgent.value || isSending.value) {
      return
    }
  
    const messageText = newMessage.value.trim()
    const productReference = pendingProductReference.value
    newMessage.value = ''

    if (productReference) {
      const sent = await sendProductMessage(productReference, () => {
        pendingProductReference.value = null
        activeTab.value = 'chat'
        saveMessagesToStorage()
        scrollToBottom()
      })

      if (!sent) {
        newMessage.value = messageText
        return
      }
    }

    if (messageText) {
      await sendTextMessage(messageText)
    }
  }
  
  // 搜索商品
  const searchProducts = async () => {
    const trimmedQuery = searchQuery.value.trim()
  
    // 如果关键字为空：仍然打开抽屉，只显示空状态，方便确认组件是否挂载
    if (!trimmedQuery) {
      productDrawerQuery.value = ''
      productDrawerError.value = null
      openProductDrawer()
      searchResults.value = []
      isSearching.value = false
      return
    }
  
    productDrawerQuery.value = trimmedQuery
    productDrawerError.value = null
    openProductDrawer()
  
    isSearching.value = true
    try {
      const response = await authRequest<any>('/customer-service/products', {
        params: {
          keyword: trimmedQuery,
          per_page: 20
        }
      }, 'Failed to search customer-service products')
      
      // 转换数据格式以适配前端显示
      if (!response || !Array.isArray(response.items)) { throw new Error('[CRITICAL] Invalid response format for products API'); }

      await loadCategories()
      const normalizedProducts = (response.items as any[]).map((item: any) => {
        const normalized = normalizeShopProduct(item, 'USD', mediaContext)
        return {
          ...normalized,
          name: normalized.title,
          priceValue: normalized.priceNumber,
          currency: normalized.currency,
          price: normalized.priceLabel,
        }
      })

      searchResults.value = normalizedProducts.filter(product => isProductCategoryVisibleInStorefront(
        visibleProductCategories.value,
        product.productCategoryId,
        product.productCategorySlug,
      ))
      
    } catch (error) {
      console.error('搜索失败:', error)
      productDrawerError.value = 'Search failed, please try again.'
      searchResults.value = []
    } finally {
      isSearching.value = false
    }
  }
  
  const handleAddProductToCart = (product: any) => {
    const variants = Array.isArray(product?.variants) ? product.variants : []
    const selectedVariant = product.defaultVariantId
      ? variants.find((variant: any) => Number(variant.id) === Number(product.defaultVariantId)) || null
      : variants.find((variant: any) => variant.isDefault) || variants[0] || null
    const thumbnail = selectedVariant?.thumbnail || selectedVariant?.image || product.thumbnail
    const result = addToCart({
      id: product.id,
      product_id: product.id,
      variant_id: selectedVariant?.id || product.defaultVariantId || null,
      title: product.title || product.name || 'Product',
      name: product.name || product.title || 'Product',
      slug: product.slug,
      sku: selectedVariant?.sku || product.sku,
      thumbnail,
      price_minor: majorToMinor(Number(product.priceValue || 0), product.currency),
      currency: product.currency,
    })
  
    if (result.success) {
      openCartFromChat()
    } else {
      productDrawerError.value = result.message || 'Unable to add this product to cart.'
    }
  }
  
  const handleProductDrawerClose = () => {
    void overlayBackStack.close(productDrawerOverlayId)
  }
  
  const handleHistoryDrawerClose = () => {
    historyDrawerVisible.value = false
  }
  
  const shareProductMessageToChat = async (product: any, errorLabel: string) => {
    const sent = await sendProductMessage(product, () => {
      activeTab.value = 'chat'
      if (productDrawerVisible.value) {
        handleProductDrawerClose()
      }
      closeCustomerServiceProductSearchModal()
      scrollToBottom()
    })
    if (!sent) {
      console.error(errorLabel)
    }
  }

  // 分享商品到聊天
  const shareProductToChat = (product: any) => {
    return shareProductMessageToChat(product, '分享商品失败:')
  }

  const handleSelectCustomerServiceProductFromSearchModal = (product: any) => {
    pendingProductReference.value = product
    activeTab.value = 'chat'
    closeCustomerServiceProductSearchModal()
    saveMessagesToStorage()
  }

  const shareProductConfigConfirmToChat = async (payload: any) => {
    const product = payload?.product || payload
    const variant = payload?.variant || payload?.selectedVariant || null
    if (!product) return

    await sendProductConfigConfirmMessage(product, variant, () => {
      activeTab.value = 'chat'
      handleProductDrawerClose()
      displayToast('Configuration request sent', 1800)
      scrollToBottom()
    })
  }
  
  // 从浏览历史分享商品到聊天
  const handleShareProductFromHistory = (product: any) => {
    return shareProductMessageToChat(product, '从浏览历史分享商品失败:')
  }
  
  // 加载订单列表
  const loadOrders = async () => {
    isLoadingOrders.value = true
    try {
      const response = await authRequest<any[]>('/customer-service/orders?limit=10', {
        headers: { accept: 'application/json' }
      }, 'Failed to load customer-service orders')
      if (!Array.isArray(response)) throw new Error('[CRITICAL] Invalid response format for orders API');
      ordersList.value = response
    } catch (error) {
      if (error instanceof ApiRequestError && (error.status === 401 || error.status === 403)) {
        ordersList.value = []
        return
      }
      console.error('加载订单失败:', error)
      ordersList.value = []
    } finally {
      isLoadingOrders.value = false
    }
  }
  
  // 分享订单到聊天
  const shareOrderToChat = async (order: any) => {
    await sendOrderMessage(order, () => {
      activeTab.value = 'chat'
      scrollToBottom()
    })
  }
  
  // 获取客服列表（带缓存）
  const fetchAgents = async () => {
    isLoadingAgents.value = true
    try {
      const directory = await loadChatAgentDirectory({
        request: authRequest,
        currentUserId: user.value?.id,
        allowDevFallback: false
      })

      if (directory.emailSettings) {
        emailSettings.value = directory.emailSettings
      }

      if (directory.agents.length > 0) {
        agents.value = directory.agents
        await initializeSelectedAgent()
      }
    } catch (error) {
      console.error('获取客服列表失败:', error)
    } finally {
      isLoadingAgents.value = false
    }
  }
  
  const initializeSelectedAgent = async () => {
    if (!agents.value.length) {
      selectedAgent.value = null
      return
    }
  
    let defaultAgent = agents.value[0]
    const storedId = getLastSelectedAgentId()
    if (storedId) {
      const matched = agents.value.find(agent => String(agent.id) === storedId)
      if (matched) {
        defaultAgent = matched
      }
    }
  
    if (!selectedAgent.value || selectedAgent.value.id !== defaultAgent.id) {
      selectedAgent.value = defaultAgent
      ensureChatRoom(defaultAgent.id)
      const storedConversationId = loadChatConversationIdFromStorage(chatOwnerStorageScope.value)
      if (storedConversationId && storedConversationId !== conversationId.value) {
        conversationId.value = storedConversationId
      }
      loadMessagesFromStorage()
      if (!conversationId.value) {
        await ensureCustomerServiceConversation()
      }
    }
  }
  
  // 选择客服
  const selectAgent = (agent: any) => {
    if (selectedAgent.value?.id === agent.id) return
    selectedAgent.value = agent
    ensureChatRoom(agent.id)
    loadMessagesFromStorage()
  }
  
  const agentThemePalette = ['#059669', '#047857', '#10b981'] as const
  const getAgentThemeColor = (agentId: number) => {
    return agentThemePalette[(agentId - 1) % agentThemePalette.length] || agentThemePalette[0]
  }
  
  const currentThemeColor = computed(() => {
    if (!selectedAgent.value?.id) return agentThemePalette[0]
    return getAgentThemeColor(selectedAgent.value.id)
  })
  
  // ...
  // 图片上传处理
  const handleImageUpload = async (event: Event, source: 'library' | 'camera' = 'library') => {
    const target = event.target as HTMLInputElement
    const files = Array.from(target.files || [])

    if (files.length === 0) return

    const maxAttachments = user.value ? 4 : 1
    if (files.length > maxAttachments) {
      alert(user.value ? '一次最多上传 4 张图片' : '游客一次只能上传 1 张图片')
      return
    }

    const validation = await validateStorefrontUploadFiles(files, 'customer_service_attachment')
    if (!validation.ok) {
      alert(validation.error || '请选择符合规范的图片文件')
      return
    }

    isUploadingImage.value = true

    try {
      const uploadedAssets: any[] = []
      for (const file of files) {
        uploadedAssets.push(await uploadCustomerServiceAttachment(file, source))
      }

      const attachmentUrls = uploadedAssets.map(asset => asset.url).filter(Boolean)
      const sent = await sendImageMessage(
        attachmentUrls,
        {
          kind: 'image',
          source,
          asset_id: uploadedAssets[0]?.id || null,
          file_name: uploadedAssets[0]?.original_filename || files[0]?.name || '',
          mime_type: uploadedAssets[0]?.mime_type || files[0]?.type || '',
          size: uploadedAssets[0]?.size || files[0]?.size || 0,
          files: uploadedAssets.map((asset, index) => ({
            asset_id: asset.id || null,
            file_name: asset.original_filename || files[index]?.name || '',
            mime_type: asset.mime_type || files[index]?.type || '',
            size: asset.size || files[index]?.size || 0,
            url: asset.url || ''
          }))
        }
      )
      if (!sent) {
        throw new Error('image message was not sent')
      }
    } catch (error) {
      console.error('上传图片失败:', error)
      alert('上传失败，请重试')
    } finally {
      isUploadingImage.value = false
      if (target) {
        target.value = ''
      }
    }
  }
  
  // 组件挂载时获取客服列表、会员数据和检查历史对话
  onMounted(async () => {
    await initMembership()
    await fetchAgents()
    await sendPendingSelectionRequest()
    initHistoryChatCheck()
    scrollToBottom()
  })

  onBeforeUnmount(() => {
    if (customerTypingIdleTimer) {
      window.clearTimeout(customerTypingIdleTimer)
      customerTypingIdleTimer = null
    }
    notifyCustomerTyping(false)
    clearAgentTyping()
    closeCustomerServiceRealtime()
  })
  
  return {
    user,
    showAgentSelectionPanel,
    hasHistoryChat,
    agents,
    selectedAgent,
    agentSelectionAgents,
    onlineAgentsCount,
    emailSettings,
    visitorEmail,
    showVisitorEmailCapture,
    isSending,
    messages,
    hasOlderMessages,
    isLoadingOlderMessages,
    activeTab,
    newMessage,
    pendingProductReference,
    searchQuery,
    searchResults,
    isSearching,
    ordersList,
    isLoadingOrders,
    productDrawerVisible,
    productDrawerError,
    productDrawerQuery,
    customerServiceProductSearchModalVisible,
    historyDrawerVisible,
    wishlistDrawerVisible,
    isUploadingImage,
    agentTyping,
    showToast,
    toastMessage,
    isMemberLogged,
    levelName,
    points,
    tierInfo,
    levelDiscounts,
    isLoggedInForWarranty,
    showAuthModal,
    authMode,
    currentThemeColor,
    openMemberAuth,
    openOrderPicker,
    openCustomerServiceProductSearchModal,
    closeCustomerServiceProductSearchModal,
    clearPendingProductReference,
    handleWarrantyLoginRequest,
    handleChatAuthSuccess,
    handleClose,
    enterChat,
    queueWheelsetSelectionRequest,
    selectAgent,
    selectAgentFromAgentSelectionPanel,
    handleMessageContextMenu,
    retryMessage,
    handleSendMessage,
    loadOlderMessages: loadOlderMessagesFromAPI,
    searchProducts,
    handleAddProductToCart,
    handleProductDrawerClose,
    handleHistoryDrawerClose,
    shareProductToChat,
    handleSelectCustomerServiceProductFromSearchModal,
    shareProductConfigConfirmToChat,
    handleShareProductFromHistory,
    shareOrderToChat,
    openCartFromChat,
    handleImageUpload
  }
}

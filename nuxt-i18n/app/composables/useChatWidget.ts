import { computed, nextTick, ref } from 'vue'
import { useOverlayBackStack, type OverlayOpenMode } from '~/composables/useOverlayBackStack'
import { activateStorefrontClientOverlays } from '~/utils/clientOverlays'

// 对话对象目前只在前端控制聊天窗口展示用，保持为 any 以兼容现有调用
export type ChatWidgetConversation = any

// 全局单例状态：是否打开聊天窗口 & 当前会话配置
const currentConversation = ref<ChatWidgetConversation | null>(null)
const overlayBackStack = useOverlayBackStack()
let chatOpeningButton: HTMLElement | null = null

const isChatOpen = computed(() => !!currentConversation.value)

const closeChatState = () => {
  const returnFocusTo = chatOpeningButton
  chatOpeningButton = null
  currentConversation.value = null
  if (returnFocusTo) {
    void nextTick(() => {
      if (!isChatOpen.value && returnFocusTo.isConnected) returnFocusTo.focus({ preventScroll: true })
    })
  }
}

/**
 * 打开聊天窗口
 * @param conversation 用于传递给 WhatsAppChatModal 的会话配置，默认展示客服列表
 */
const openChat = (
  conversation: ChatWidgetConversation = { showAgentList: true },
  { mode, returnFocusTo }: { mode?: OverlayOpenMode, returnFocusTo?: HTMLElement } = {},
) => {
  activateStorefrontClientOverlays()
  chatOpeningButton = returnFocusTo ?? null
  currentConversation.value = conversation
  overlayBackStack.open('whatsapp-chat', closeChatState, { mode })
}

/** 关闭聊天窗口 */
const closeChat = () => {
  void overlayBackStack.close('whatsapp-chat')
  closeChatState()
}

export const useChatWidget = () => {
  return {
    // 状态
    currentConversation,
    isChatOpen,
    // 操作方法
    openChat,
    closeChat,
  }
}

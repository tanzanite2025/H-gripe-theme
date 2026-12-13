<template>
  <div class="flex flex-col h-full min-h-0">
    <!-- Container -->
    <div class="flex flex-col h-full min-h-0">
      <!-- 二级导航栏 -->
      <div class="chat-tools-tab-bar flex-none px-1 pt-2 pb-2 md:py-3 md:px-4 md:border-b md:tz-border-strong/[0.08] md:tz-surface-subtle">
        <nav class="chat-tools-tab-navigation flex min-w-0 items-center gap-1" aria-label="Chat tools">
          <button
            type="button"
            class="chat-tools-tab-arrow ml-3 flex shrink-0 items-center justify-center rounded-full border md:hidden"
            :disabled="!canScrollTabsLeft"
            aria-label="Scroll chat tools left"
            @click="scrollChatTools('left')"
          >
            <Icon name="lucide:chevron-left" class="h-5 w-5" aria-hidden="true" />
          </button>

          <div
            ref="chatToolsScrollContainer"
            class="chat-tools-tab-scroll min-w-0 flex-1 overflow-x-auto overscroll-x-contain scroll-smooth"
            @scroll.passive="updateChatToolsScrollState"
          >
            <div class="chat-tools-tab-list flex min-w-max items-center justify-start gap-2 px-1 md:min-w-0 md:flex-wrap md:justify-center md:gap-2 md:px-0">
              <button
                v-for="tab in tabs"
                :key="tab.id"
                type="button"
                @click="handleTabClick(tab.id)"
                class="chat-tools-tab-button relative flex h-11 min-w-[2.75rem] shrink-0 items-center justify-center gap-2 rounded-full border px-3 font-medium transition-all"
                :class="[
                  activeTab === tab.id
                    ? 'chat-tools-tab-button--active border-emerald-700 bg-emerald-700 text-white shadow-lg ring-2 ring-emerald-200 ring-offset-1'
                    : 'tz-border-subtle tz-surface-subtle tz-text-primary shadow-[0_3px_9px_rgba(20,32,43,0.1)] hover:border-[#059669]/60 hover:tz-surface-muted',
                  tab.id === 'chat' && activeTab !== 'chat' ? 'chat-return-attention' : ''
                ]"
                :title="t(tab.labelKey)"
                :aria-label="t(tab.labelKey)"
                :aria-pressed="activeTab === tab.id"
              >
                <Icon :name="tab.icon" class="h-[18px] w-[18px] shrink-0 md:h-5 md:w-5" aria-hidden="true" />
                <span class="whitespace-nowrap text-sm">{{ t(tab.labelKey) }}</span>
              </button>
            </div>
          </div>

          <button
            type="button"
            class="chat-tools-tab-arrow mr-3 flex shrink-0 items-center justify-center rounded-full border md:hidden"
            :disabled="!canScrollTabsRight"
            aria-label="Scroll chat tools right"
            @click="scrollChatTools('right')"
          >
            <Icon name="lucide:chevron-right" class="h-5 w-5" aria-hidden="true" />
          </button>
        </nav>
      </div>

      <!-- 内容区域 -->
      <div class="flex-1 min-h-0 overflow-hidden relative">
        <!-- 聊天 Tab -->
        <ChatTab
          v-if="activeTab === 'chat'"
          :messages="messages"
          :has-older-messages="hasOlderMessages"
          :is-loading-older-messages="isLoadingOlderMessages"
          :new-message="newMessage"
          :visitor-email="visitorEmail"
          :show-visitor-email-capture="showVisitorEmailCapture"
          :is-sending="isSending"
          :is-uploading-image="isUploadingImage"
          :pending-product-reference="pendingProductReference"
          :agent-typing="agentTyping"
          :current-theme-color="currentThemeColor"
          @update:new-message="$emit('update:newMessage', $event)"
          @update:visitor-email="$emit('update:visitorEmail', $event)"
          @send-message="$emit('sendMessage')"
          @load-older-messages="$emit('loadOlderMessages')"
          @upload-image="handleUploadImage"
          @open-order-picker="$emit('openOrderPicker')"
          @open-customer-service-product-search-modal="$emit('openCustomerServiceProductSearchModal')"
          @clear-pending-product-reference="$emit('clearPendingProductReference')"
          @delete-message="$emit('deleteMessage', $event)"
          @retry-message="$emit('retryMessage', $event)"
        />

        <!-- 订单 Tab -->
        <OrderTab
          v-else-if="activeTab === 'orders'"
          :orders-list="ordersList"
          :is-loading-orders="isLoadingOrders"
          @share-order="$emit('shareOrder', $event)"
        />

        <!-- 会员 Tab -->
        <MemberTab
          v-else-if="activeTab === 'member'"
          :is-member-logged="isMemberLogged"
          :level-name="levelName"
          :points="points"
          :tier-info="tierInfo"
          :level-discounts="levelDiscounts"
          @open-auth="$emit('openAuth', $event)"
        />

        <!-- 保修 Tab -->
        <WarrantyTab
          v-else-if="activeTab === 'warranty'"
          :is-logged-in="isLoggedInForWarranty"
          @login-request="$emit('loginRequest')"
        />

        <!-- Calculator Tab -->
        <div v-else-if="activeTab === 'calculator'" class="h-full overflow-y-auto p-4 custom-scrollbar">
          <SpokeSmartSearch />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from '#imports'
import ChatTab from './ChatTab.vue'
import OrderTab from './OrderTab.vue'
import MemberTab from './MemberTab.vue'
import WarrantyTab from './WarrantyTab.vue'
import SpokeSmartSearch from '~/components/SpokeSmartSearch.vue'

const { t } = useI18n()
const chatToolsScrollContainer = ref<HTMLElement | null>(null)
const canScrollTabsLeft = ref(false)
const canScrollTabsRight = ref(false)

const props = defineProps<{
  activeTab: string
  currentThemeColor: string
  // Chat Props
  messages: any[]
  hasOlderMessages: boolean
  isLoadingOlderMessages: boolean
  newMessage: string
  visitorEmail: string
  showVisitorEmailCapture: boolean
  isSending: boolean
  isUploadingImage: boolean
  pendingProductReference?: any | null
  agentTyping?: { active: boolean; displayName?: string }
  // Order Props
  ordersList: any[]
  isLoadingOrders: boolean
  // Member Props
  isMemberLogged: boolean
  levelName: string | number
  points: number | string
  tierInfo: any
  levelDiscounts: any
  // Warranty Props
  isLoggedInForWarranty: boolean
}>()

const emit = defineEmits<{
  'update:activeTab': [value: string]
  // Chat Emits
  'update:newMessage': [value: string]
  'update:visitorEmail': [value: string]
  'sendMessage': []
  'loadOlderMessages': []
  'uploadImage': [event: Event, source: 'library' | 'camera']
  'openOrderPicker': []
  'openCustomerServiceProductSearchModal': []
  'clearPendingProductReference': []
  'deleteMessage': [message: any]
  'retryMessage': [message: any]
  // Order Emits
  'shareOrder': [order: any]
  // Member Emits
  'openAuth': [mode: 'login' | 'register']
  // Warranty Emits
  'loginRequest': []
}>()

const tabs = computed(() => [
  { id: 'chat', labelKey: 'chatModal.tabs.chat', icon: 'lucide:message-circle' },
  { id: 'orders', labelKey: 'chatModal.tabs.orders', icon: 'lucide:receipt-text' },
  { id: 'warranty', labelKey: 'chatModal.tabs.warranty', icon: 'lucide:shield-check' },
  { id: 'member', labelKey: 'chatModal.tabs.member', icon: 'lucide:user-round' },
  { id: 'calculator', labelKey: 'chatModal.tabs.calculator', icon: 'lucide:calculator' },
])

const availableTabIds = computed(() => new Set(['chat', ...tabs.value.map((tab) => tab.id)]))

watch(
  () => props.activeTab,
  (activeTab) => {
    if (!availableTabIds.value.has(activeTab)) {
      emit('update:activeTab', 'chat')
    }
  },
  { immediate: true },
)

const handleTabClick = (id: string) => {
  emit('update:activeTab', id)
}

const updateChatToolsScrollState = () => {
  const scrollElement = chatToolsScrollContainer.value
  if (!scrollElement) return

  canScrollTabsLeft.value = scrollElement.scrollLeft > 1
  canScrollTabsRight.value = (
    scrollElement.scrollLeft + scrollElement.clientWidth < scrollElement.scrollWidth - 1
  )
}

const scrollChatTools = (direction: 'left' | 'right') => {
  const scrollElement = chatToolsScrollContainer.value
  if (!scrollElement) return

  scrollElement.scrollBy({
    left: direction === 'left' ? -scrollElement.clientWidth * 0.75 : scrollElement.clientWidth * 0.75,
    behavior: 'smooth',
  })
}

onMounted(() => {
  nextTick(updateChatToolsScrollState)
  window.addEventListener('resize', updateChatToolsScrollState)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateChatToolsScrollState)
})

const handleUploadImage = (event: Event, source: 'library' | 'camera') => {
  emit('uploadImage', event, source)
}
</script>

<style scoped>
@keyframes chat-return-halo {
  0%,
  100% {
    opacity: 0;
    box-shadow: 0 0 0 0 rgba(5, 150, 105, 0);
  }

  18% {
    opacity: 1;
    box-shadow:
      0 0 0 1px rgba(5, 150, 105, 0.28),
      0 0 10px rgba(5, 150, 105, 0.18);
  }

  64% {
    opacity: 0.18;
    box-shadow:
      0 0 0 5px rgba(5, 150, 105, 0),
      0 0 14px rgba(5, 150, 105, 0.1);
  }
}

.chat-return-attention {
  isolation: isolate;
}

.chat-tools-tab-scroll {
  margin-block: -1rem;
  padding-block: 1rem;
  scrollbar-width: none;
  -webkit-overflow-scrolling: touch;
}

.chat-tools-tab-scroll::-webkit-scrollbar {
  display: none;
}

@media (max-width: 767px) {
  .chat-tools-tab-button {
    min-width: 7.5rem;
  }
}

@media (max-height: 480px) {
  .chat-tools-tab-bar {
    padding-block: 0.25rem;
  }
}

@media (max-width: 767px) {
  .chat-tools-tab-button,
  .chat-tools-tab-arrow {
    border-color: #cbd5e1;
    background: #e2e8f0;
    color: #0f172a;
    box-shadow: 0 3px 9px rgba(15, 23, 42, 0.14);
  }

  .chat-tools-tab-arrow {
    width: var(--tz-mobile-directional-arrow-button-size);
    height: var(--tz-mobile-directional-arrow-button-size);
  }

  .chat-tools-tab-arrow:disabled {
    border-color: #e2e8f0;
    background: #f8fafc;
    color: #94a3b8;
    box-shadow: none;
    opacity: 0.72;
  }
}

.chat-tools-tab-button--active {
  border-color: #047857;
  background: #047857;
  color: #fff;
  box-shadow: 0 4px 12px rgba(4, 120, 87, 0.3);
}

.chat-tools-tab-button:focus-visible {
  outline: 3px solid #10b981;
  outline-offset: 3px;
}

.chat-return-attention::after {
  content: '';
  position: absolute;
  inset: -3px;
  z-index: -1;
  border-radius: 9999px;
  pointer-events: none;
  animation: chat-return-halo 2.4s ease-out infinite;
}
</style>

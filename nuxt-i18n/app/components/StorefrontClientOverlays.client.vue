<template>
  <component
    :is="cartDrawerComponent"
    v-if="isCartOpen && cartDrawerComponent"
  />
  <component
    :is="checkoutModalComponent"
    v-if="isCheckoutOpen && checkoutModalComponent"
  />
  <component
    :is="shopSearchSheetComponent"
    v-if="isShopSearchSheetOpen && shopSearchSheetComponent"
  />
  <component
    :is="pagesSearchOverlayComponent"
    v-if="isPagesSearchOpen && pagesSearchOverlayComponent"
  />
  <component
    :is="globalProductDetailBottomSheetComponent"
    v-if="isGlobalProductDetailBottomSheetOpen && globalProductDetailBottomSheetComponent"
  />
  <StorefrontCustomerServiceChatLoadingPanel
    v-if="currentConversation && isWhatsAppChatModalLoading"
  />
  <component
    :is="whatsAppChatModalComponent"
    v-if="currentConversation && whatsAppChatModalComponent"
    :conversation="currentConversation"
    @close="closeChat"
  />
</template>

<script setup lang="ts">
import {
  defineAsyncComponent,
  ref,
  shallowRef,
  watch,
  type Component,
  type ShallowRef,
} from 'vue'
import { useChatWidget } from '~/composables/useChatWidget'
import { useCart } from '~/composables/useCart'
import { useGlobalProductDetailBottomSheet } from '~/composables/useGlobalProductDetailBottomSheet'
import { usePagesSearchOverlayState } from '~/composables/usePagesSearchOverlayState'
import { useShopSearchSheet } from '~/composables/useShopSearchSheet'
import StorefrontCustomerServiceChatLoadingPanel from './StorefrontCustomerServiceChatLoadingPanel.vue'

const { currentConversation, closeChat } = useChatWidget()
const { isCartOpen, isCheckoutOpen } = useCart()
const { isGlobalProductDetailBottomSheetOpen } = useGlobalProductDetailBottomSheet()
const { isPagesSearchOpen } = usePagesSearchOverlayState()
const { isOpen: isShopSearchSheetOpen } = useShopSearchSheet()
const isWhatsAppChatModalLoading = ref(false)
const whatsAppChatModalComponent: ShallowRef<Component | null> = shallowRef(null)
let whatsAppChatModalModulePromise: Promise<{ default: Component }> | null = null

const loadWhatsAppChatModal = () => {
  whatsAppChatModalModulePromise ??= import('./WhatsAppChatModal.vue')
  return whatsAppChatModalModulePromise
}

const createDeferredOverlay = (
  loader: () => Promise<{ default: Component }>,
) => {
  const component = shallowRef(null) as ShallowRef<Component | null>

  const load = () => {
    if (component.value) return
    component.value = defineAsyncComponent(async () => (await loader()).default)
  }

  return { component, load }
}

const {
  component: cartDrawerComponent,
  load: loadCartDrawer,
} = createDeferredOverlay(() => import('./CartDrawer.vue'))
const {
  component: checkoutModalComponent,
  load: loadCheckoutModal,
} = createDeferredOverlay(() => import('./CheckoutModal.vue'))
const {
  component: shopSearchSheetComponent,
  load: loadShopSearchSheet,
} = createDeferredOverlay(() => import('./ShopSearchSheet.vue'))
const {
  component: pagesSearchOverlayComponent,
  load: loadPagesSearchOverlay,
} = createDeferredOverlay(() => import('./search/GlobalPagesSearchOverlay.vue'))
const {
  component: globalProductDetailBottomSheetComponent,
  load: loadGlobalProductDetailBottomSheet,
} = createDeferredOverlay(() => import('./global/product-detail/GlobalProductDetailBottomSheet.vue'))
watch(isCartOpen, (open) => {
  if (open) loadCartDrawer()
}, { immediate: true })

watch(isCheckoutOpen, (open) => {
  if (open) loadCheckoutModal()
}, { immediate: true })

watch(isShopSearchSheetOpen, (open) => {
  if (open) loadShopSearchSheet()
}, { immediate: true })

watch(isPagesSearchOpen, (open) => {
  if (open) loadPagesSearchOverlay()
}, { immediate: true })

watch(isGlobalProductDetailBottomSheetOpen, (open) => {
  if (open) loadGlobalProductDetailBottomSheet()
}, { immediate: true })

watch(currentConversation, async (conversation) => {
  if (!conversation || whatsAppChatModalComponent.value) return

  isWhatsAppChatModalLoading.value = true
  try {
    whatsAppChatModalComponent.value = (await loadWhatsAppChatModal()).default
  } catch (error) {
    whatsAppChatModalModulePromise = null
    console.error('Failed to load storefront customer-service chat modal', error)
    closeChat()
  } finally {
    isWhatsAppChatModalLoading.value = false
  }
}, { immediate: true })
</script>

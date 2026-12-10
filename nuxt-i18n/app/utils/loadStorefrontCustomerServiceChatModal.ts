let storefrontCustomerServiceChatModalPromise: Promise<typeof import('~/components/WhatsAppChatModal.vue')> | undefined

export const loadStorefrontCustomerServiceChatModal = () => {
  storefrontCustomerServiceChatModalPromise ??= import('~/components/WhatsAppChatModal.vue').catch((error) => {
    storefrontCustomerServiceChatModalPromise = undefined
    throw error
  })
  return storefrontCustomerServiceChatModalPromise
}

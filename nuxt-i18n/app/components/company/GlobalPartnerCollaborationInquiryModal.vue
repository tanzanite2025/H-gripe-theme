<template>
  <Teleport to="body">
    <Transition name="global-partner-inquiry" appear>
      <div
        v-if="modelValue"
        class="global-partner-inquiry__mask fixed inset-0 z-[10040] flex items-center justify-center p-2 md:p-4 tz-mobile-safe-modal-mask tz-mobile-dialog-mask"
        role="presentation"
        @click.self="closeModal"
      >
        <div class="absolute inset-0 bg-[rgba(20,32,43,0.32)] backdrop-blur-sm" aria-hidden="true" @click="closeModal" />
        <section
          ref="dialogElement"
          class="global-partner-inquiry__dialog tz-mobile-dialog-surface tz-surface-card relative flex max-h-[calc(100dvh-1rem)] w-full max-w-2xl flex-col overflow-hidden rounded-2xl tz-text-primary shadow-[0_30px_90px_rgba(20,32,43,0.2)]"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="dialogTitleId"
          tabindex="-1"
          @click.stop
        >
          <header class="flex shrink-0 items-start justify-between gap-4 border-b tz-border-subtle px-4 py-4 sm:px-6">
            <div class="min-w-0">
              <p class="text-[14px] font-bold uppercase tracking-[0.14em] tz-text-accent">
                {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.eyebrow') }}
              </p>
              <h2 :id="dialogTitleId" class="mt-1 text-lg font-semibold leading-snug tz-text-primary">
                {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.title') }}
              </h2>
              <p class="mt-1 text-sm leading-relaxed tz-text-secondary">
                {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.description') }}
              </p>
            </div>
            <button
              ref="closeButtonElement"
              type="button"
              class="tz-global-close-btn shrink-0"
              :aria-label="t('common.close', 'Close')"
              :title="t('common.close', 'Close')"
              @click="closeModal"
            >
              <Icon name="lucide:x" class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </header>

          <form v-if="!hasSubmittedWithoutEmail" class="flex min-h-0 flex-col" @submit.prevent="submitInquiry">
            <div class="min-h-0 flex-1 overflow-y-auto px-4 py-4 sm:px-6">
              <div class="grid gap-4 sm:grid-cols-2">
                <label class="global-partner-inquiry__field sm:col-span-2">
                  <span>
                    {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.partnershipType') }}
                    <span class="global-partner-inquiry__required" aria-hidden="true">*</span>
                  </span>
                  <select v-model="form.partnershipType" required>
                    <option v-for="channel in globalPartnerCollaborationChannelDefinitions" :key="channel.id" :value="channel.id">
                      {{ t(channel.titleKey) }}
                    </option>
                  </select>
                </label>

                <label class="global-partner-inquiry__field">
                  <span>
                    {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessType') }}
                    <span class="global-partner-inquiry__required" aria-hidden="true">*</span>
                  </span>
                  <select v-model="form.businessType" required>
                    <option v-for="businessType in businessTypes" :key="businessType.value" :value="businessType.value">
                      {{ t(businessType.labelKey) }}
                    </option>
                  </select>
                </label>

                <label class="global-partner-inquiry__field">
                  <span>{{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.organization') }}</span>
                  <input v-model.trim="form.organization" type="text" maxlength="200" autocomplete="organization">
                </label>

                <label class="global-partner-inquiry__field">
                  <span>
                    {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.name') }}
                    <span class="global-partner-inquiry__required" aria-hidden="true">*</span>
                  </span>
                  <input v-model.trim="form.name" type="text" maxlength="100" autocomplete="name" required>
                </label>

                <label class="global-partner-inquiry__field">
                  <span>
                    {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.email') }}
                    <span class="global-partner-inquiry__required" aria-hidden="true">*</span>
                  </span>
                  <input v-model.trim="form.email" type="email" maxlength="254" autocomplete="email" required>
                </label>

                <label class="global-partner-inquiry__field">
                  <span>{{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.whatsapp') }}</span>
                  <input v-model.trim="form.whatsapp" type="tel" maxlength="100" autocomplete="tel">
                </label>

                <label class="global-partner-inquiry__field">
                  <span>{{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.wechat') }}</span>
                  <input v-model.trim="form.wechat" type="text" maxlength="100" autocomplete="off">
                </label>

                <label class="global-partner-inquiry__field sm:col-span-2">
                  <span>
                    {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.message') }}
                    <span class="global-partner-inquiry__required" aria-hidden="true">*</span>
                  </span>
                  <textarea v-model.trim="form.message" rows="5" maxlength="5000" required />
                </label>
              </div>

              <p class="mt-4 text-[14px] leading-relaxed tz-text-muted">
                {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.deliveryNote') }}
              </p>
              <p v-if="submissionError" class="mt-3 text-sm font-medium text-red-700" role="alert">
                {{ submissionError }}
              </p>
            </div>

            <footer class="flex shrink-0 flex-col-reverse justify-end gap-2 border-t tz-border-subtle bg-[var(--tz-form-panel-surface)] px-4 py-3 sm:flex-row sm:px-6">
              <button type="button" class="premium-button w-full sm:w-auto" @click="closeModal">
                {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.cancel') }}
              </button>
              <button
                type="submit"
                class="premium-button premium-button--active w-full gap-2 sm:w-auto"
                :disabled="isSubmitting"
                :class="{ 'cursor-wait opacity-70': isSubmitting }"
              >
                <Icon v-if="isSubmitting" name="lucide:loader-circle" class="h-4 w-4 animate-spin" aria-hidden="true" />
                <Icon v-else name="lucide:send" class="h-4 w-4" aria-hidden="true" />
                {{ isSubmitting
                  ? t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.sending')
                  : t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.submit') }}
              </button>
            </footer>
          </form>

          <div v-else class="p-5 sm:p-6" role="status" aria-live="polite">
            <p class="flex items-start gap-2 text-sm leading-relaxed tz-text-primary">
              <Icon name="lucide:circle-alert" class="mt-0.5 h-5 w-5 shrink-0 text-amber-700" aria-hidden="true" />
              {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.emailDeliveryFailed') }}
            </p>
            <button type="button" class="premium-button premium-button--active mt-5 w-full gap-2 sm:w-auto" @click="openSubmittedInquiryInChat">
              <Icon name="lucide:messages-square" class="h-4 w-4" aria-hidden="true" />
              {{ t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.openChat') }}
            </button>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, reactive, ref, useId, watch } from 'vue'
import { useI18n } from '#imports'
import { useFocusTrap } from '@vueuse/integrations/useFocusTrap'
import { useScrollLock } from '@vueuse/core'
import { useApiRequest } from '~/composables/useApiRequest'
import { useChatWidget } from '~/composables/useChatWidget'
import { createDialogStackId, useDialogStack } from '~/composables/useDialogStack'
import { globalPartnerCollaborationChannelDefinitions } from '~/data/company/globalPartnerCollaborationChannelDefinitions'

const props = defineProps<{
  modelValue: boolean
  partnershipChannelId: string
}>()
const emit = defineEmits<{
  close: []
}>()

const { locale, t } = useI18n()
const { request } = useApiRequest()
const { openChat } = useChatWidget()
const dialogElement = ref<HTMLElement | null>(null)
const closeButtonElement = ref<HTMLButtonElement | null>(null)
const documentBodyElement = ref<HTMLElement | null>(null)
const isDocumentBodyScrollLocked = useScrollLock(documentBodyElement)
const dialogTitleId = `global-partner-inquiry-title-${useId()}`
const dialogStack = useDialogStack()
const dialogStackId = createDialogStackId('global-partner-collaboration-inquiry')
const { activate, deactivate } = useFocusTrap(dialogElement, {
  escapeDeactivates: false,
  allowOutsideClick: true,
  initialFocus: () => closeButtonElement.value!,
})
const businessTypes = [
  { value: 'brand', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.brand' },
  { value: 'bike_shop', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.bikeShop' },
  { value: 'wheel_builder', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.wheelBuilder' },
  { value: 'team', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.team' },
  { value: 'rider', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.rider' },
  { value: 'other', labelKey: 'companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.businessTypes.other' },
] as const
const form = reactive({
  partnershipType: props.partnershipChannelId,
  businessType: props.partnershipChannelId === 'oem-odm'
    ? 'brand'
    : props.partnershipChannelId === 'teams-ambassadors'
      ? 'team'
      : 'bike_shop',
  organization: '',
  name: '',
  email: '',
  whatsapp: '',
  wechat: '',
  message: '',
})
const isSubmitting = ref(false)
const hasSubmittedWithoutEmail = ref(false)
const submissionError = ref('')
const clientMessageId = ref('')
let unregisterDialogStack: (() => void) | null = null

watch(form, () => {
  clientMessageId.value = ''
}, { deep: true })

const closeModal = () => emit('close')

const openSubmittedInquiryInChat = () => {
  openChat({ showAgentList: true, source: 'company-global-partners-inquiry' })
  closeModal()
}

const createPartnershipInquiryClientMessageId = () => (
  `partner-${Date.now()}-${Math.random().toString(36).slice(2, 12)}`
)

const submitInquiry = async () => {
  if (isSubmitting.value || hasSubmittedWithoutEmail.value) return

  submissionError.value = ''
  isSubmitting.value = true
  if (!clientMessageId.value) clientMessageId.value = createPartnershipInquiryClientMessageId()
  try {
    const response = await request<{
      success?: boolean
      email_sent?: boolean
    }>('/customer-service/partnership-inquiries', {
      method: 'POST',
      headers: {
        accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        client_message_id: clientMessageId.value,
        partnership_type: form.partnershipType,
        business_type: form.businessType,
        organization: form.organization,
        name: form.name,
        email: form.email,
        whatsapp: form.whatsapp,
        wechat: form.wechat,
        message: form.message,
        locale: locale.value,
      }),
    }, 'Unable to send your partnership enquiry')

    if (!response?.success) throw new Error('Partnership enquiry was not accepted')
    if (response.email_sent) {
      openSubmittedInquiryInChat()
      return
    }

    hasSubmittedWithoutEmail.value = true
  } catch {
    submissionError.value = t('companyPartnerCollaborationInquiry.partnershipChannels.inquiryForm.submitFailed')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(async () => {
  documentBodyElement.value = document.body
  isDocumentBodyScrollLocked.value = true
  unregisterDialogStack = dialogStack.register(dialogStackId, closeModal, {
    priority: 10040,
    closeOnBrowserBack: closeModal,
  })
  await nextTick()
  activate()
})

onBeforeUnmount(() => {
  deactivate()
  isDocumentBodyScrollLocked.value = false
  unregisterDialogStack?.()
  unregisterDialogStack = null
})
</script>

<style scoped>
.global-partner-inquiry__dialog {
  background: var(--tz-form-panel-surface);
}

.global-partner-inquiry__field {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.4rem;
  color: var(--tz-text-primary);
  font-size: 14px;
  font-weight: 600;
}

.global-partner-inquiry__required {
  color: #b91c1c;
}

.global-partner-inquiry__field input,
.global-partner-inquiry__field select,
.global-partner-inquiry__field textarea {
  width: 100%;
  min-width: 0;
  border: 1px solid var(--tz-form-control-border);
  border-radius: 0.7rem;
  background: var(--tz-form-control-surface);
  color: var(--tz-text-primary);
  font: inherit;
  font-size: 0.875rem;
  font-weight: 400;
  line-height: 1.4;
}

.global-partner-inquiry__field input,
.global-partner-inquiry__field select {
  min-height: 2.75rem;
  padding: 0.65rem 0.8rem;
}

.global-partner-inquiry__field textarea {
  min-height: 8rem;
  padding: 0.65rem 0.8rem;
  resize: vertical;
}

.global-partner-inquiry__field :is(input, select, textarea):focus {
  border-color: var(--tz-form-control-focus-border);
  outline: none;
  box-shadow: 0 0 0 1px var(--tz-form-control-focus-ring);
}

.global-partner-inquiry-enter-active,
.global-partner-inquiry-leave-active {
  transition: opacity 0.2s ease;
}

.global-partner-inquiry-enter-active .global-partner-inquiry__dialog,
.global-partner-inquiry-leave-active .global-partner-inquiry__dialog {
  transition: transform 0.2s ease;
}

.global-partner-inquiry-enter-from,
.global-partner-inquiry-leave-to {
  opacity: 0;
}

.global-partner-inquiry-enter-from .global-partner-inquiry__dialog,
.global-partner-inquiry-leave-to .global-partner-inquiry__dialog {
  transform: translateY(0.5rem);
}

@media (max-width: 639px) {
  .global-partner-inquiry__dialog {
    max-height: calc(var(--tz-mobile-safe-viewport-height, 100dvh) - var(--tz-mobile-dialog-inset, 2px) * 2);
  }
}
</style>

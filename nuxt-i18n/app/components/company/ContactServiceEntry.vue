<template>
  <section class="contact-service-entry" aria-labelledby="contact-service-entry-title">
    <div class="contact-service-entry__copy">
      <p class="contact-service-entry__eyebrow">
        <Icon name="lucide:sparkles" class="h-4 w-4" aria-hidden="true" />
        {{ t(selectedPartnershipChannel ? 'companyGlobalPartners.partnershipChannels.contactEyebrow' : 'companyContact.serviceEntry.eyebrow') }}
      </p>
      <h2
        id="contact-service-entry-title"
        class="contact-service-entry__title"
        :class="{ 'contact-service-entry__title--partnership': selectedPartnershipChannel }"
      >
        {{ t(selectedPartnershipChannel?.titleKey || 'companyContact.serviceEntry.title') }}
      </h2>
      <p class="contact-service-entry__description">
        {{ t(selectedPartnershipChannel?.contactDescriptionKey || 'companyContact.serviceEntry.description') }}
      </p>

      <div class="contact-service-entry__actions">
        <a
          v-if="contactEmail"
          :href="emailHref"
          class="contact-service-entry__action"
          @click="emit('email-open')"
        >
          <Icon name="lucide:mail" class="h-5 w-5 shrink-0" aria-hidden="true" />
          <span class="min-w-0 text-left">
            <span class="contact-service-entry__action-label">{{ t('companyContact.serviceEntry.actions.email.label') }}</span>
            <span class="contact-service-entry__action-value">{{ contactEmail }}</span>
          </span>
          <Icon name="lucide:arrow-up-right" class="h-4 w-4 shrink-0" aria-hidden="true" />
        </a>
        <span v-else class="contact-service-entry__action contact-service-entry__action--unavailable" aria-disabled="true">
          <Icon name="lucide:mail" class="h-5 w-5 shrink-0" aria-hidden="true" />
          <span class="min-w-0 text-left">
            <span class="contact-service-entry__action-label">{{ t('companyContact.serviceEntry.actions.email.label') }}</span>
            <span class="contact-service-entry__action-value">{{ t('companyContact.serviceEntry.actions.email.unavailable') }}</span>
          </span>
        </span>

        <button
          type="button"
          class="contact-service-entry__action contact-service-entry__action--chat"
          @click="openSupportChat"
        >
          <Icon name="lucide:messages-square" class="h-5 w-5 shrink-0" aria-hidden="true" />
          <span class="min-w-0 text-left">
            <span class="contact-service-entry__action-label">{{ t('companyContact.serviceEntry.actions.chat.label') }}</span>
            <span class="contact-service-entry__action-value">{{ t('companyContact.serviceEntry.actions.chat.value') }}</span>
          </span>
          <Icon name="lucide:arrow-up-right" class="h-4 w-4 shrink-0" aria-hidden="true" />
        </button>
      </div>
    </div>

    <aside class="contact-service-entry__panel">
      <div class="contact-service-entry__status">
        <span class="contact-service-entry__status-dot" aria-hidden="true"></span>
        {{ t('companyContact.serviceEntry.panel.status') }}
      </div>
      <div class="contact-service-entry__panel-icon" aria-hidden="true">
        <Icon name="lucide:headset" class="h-8 w-8" />
      </div>
      <h3>{{ t(selectedPartnershipChannel ? 'companyGlobalPartners.partnershipChannels.contactPanelTitle' : 'companyContact.serviceEntry.panel.title') }}</h3>
      <p>{{ t(selectedPartnershipChannel ? 'companyGlobalPartners.partnershipChannels.contactPanelDescription' : 'companyContact.serviceEntry.panel.description') }}</p>
      <button type="button" class="contact-service-entry__chat-button" @click="openSupportChat">
        <Icon name="lucide:message-circle" class="h-4 w-4" aria-hidden="true" />
        {{ t('companyContact.serviceEntry.panel.button') }}
      </button>
    </aside>
  </section>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from '#imports'
import { useChatWidget } from '~/composables/useChatWidget'
import { usePageMessages } from '~/composables/usePageMessages'
import { useSiteSettings } from '~/composables/usePublicSettings'
import { globalPartnerCollaborationChannelDefinitions } from '~/data/company/globalPartnerCollaborationChannelDefinitions'

const { openChat } = useChatWidget()
const { siteSettings } = useSiteSettings()
const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('companyContact')
const { loadPageMessages: loadPartnershipPageMessages } = usePageMessages('companyGlobalPartners')
const { loadPageMessages: loadPartnershipInquiryPageMessages } = usePageMessages('companyPartnerCollaborationInquiry')

const props = withDefaults(defineProps<{
  chatSource?: string
  partnershipChannelId?: string
}>(), {
  chatSource: 'company-contact',
  partnershipChannelId: '',
})
const emit = defineEmits<{
  'email-open': []
  'open-chat': []
}>()

const selectedPartnershipChannel = computed(() => (
  globalPartnerCollaborationChannelDefinitions.find(channel => channel.id === props.partnershipChannelId)
))

async function loadContactAndSelectedPartnershipTranslationMessages(requestedLocale: string): Promise<void> {
  await Promise.all([
    loadPageMessages(requestedLocale),
    selectedPartnershipChannel.value ? loadPartnershipPageMessages(requestedLocale) : Promise.resolve(),
    selectedPartnershipChannel.value ? loadPartnershipInquiryPageMessages(requestedLocale) : Promise.resolve(),
  ])
}

await loadContactAndSelectedPartnershipTranslationMessages(locale.value)

watch([locale, selectedPartnershipChannel], ([nextLocale]) => {
  void loadContactAndSelectedPartnershipTranslationMessages(nextLocale)
})

const contactEmail = computed(() => siteSettings.value.contactEmail?.trim() || '')
const emailHref = computed(() => {
  const channel = selectedPartnershipChannel.value
  const subject = channel ? `?subject=${encodeURIComponent(t(channel.emailSubjectKey))}` : ''
  return `mailto:${contactEmail.value}${subject}`
})

const openSupportChat = () => {
  openChat({
    showAgentList: true,
    source: selectedPartnershipChannel.value
      ? `${props.chatSource}-${selectedPartnershipChannel.value.id}`
      : props.chatSource,
  })
  emit('open-chat')
}
</script>

<style scoped>
.contact-service-entry {
  display: grid;
  gap: 1.5rem;
  padding: 1.5rem;
  border-radius: 1rem;
  background: var(--tz-card-surface);
  box-shadow: 0 18px 38px rgba(20, 32, 43, 0.12);
}

.contact-service-entry__copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: flex-start;
}

.contact-service-entry__eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  margin: 0;
  color: #059669;
  font-size: var(--tz-type-caption);
  font-weight: 700;
  line-height: 1.3;
  text-transform: uppercase;
}

.contact-service-entry__title {
  max-width: 14ch;
  margin: 0.75rem 0 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.75rem, 2.8vw, 3.25rem);
  font-weight: 700;
  line-height: 1.08;
}

.contact-service-entry__description {
  max-width: 57ch;
  margin: 0.875rem 0 0;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-description);
  line-height: 1.65;
}

.contact-service-entry__title--partnership {
  max-width: none;
  font-size: clamp(1.5rem, 2.4vw, 2.5rem);
  line-height: 1.2;
}

.contact-service-entry__actions {
  display: grid;
  width: 100%;
  max-width: 43rem;
  gap: 0.75rem;
  margin-top: 1.5rem;
}

.contact-service-entry__action {
  display: grid;
  width: 100%;
  min-height: 4.5rem;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem 0.875rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 6px;
  background: var(--tz-surface-subtle);
  color: var(--tz-text-primary);
  text-decoration: none;
  transition: border-color 0.18s ease, background-color 0.18s ease, transform 0.18s ease;
}

.contact-service-entry__action:hover {
  border-color: rgba(5, 150, 105, 0.72);
  background: var(--tz-surface-muted);
  transform: translateY(-1px);
}

.contact-service-entry__action--chat {
  cursor: pointer;
  font: inherit;
  text-align: inherit;
}

.contact-service-entry__action--unavailable {
  border-style: dashed;
  color: var(--tz-text-muted);
  opacity: 0.72;
}

.contact-service-entry__action-label,
.contact-service-entry__action-value {
  display: block;
  overflow-wrap: anywhere;
}

.contact-service-entry__action-label {
  color: var(--tz-text-muted);
  font-size: var(--tz-type-caption);
  font-weight: 600;
  line-height: 1.25;
}

.contact-service-entry__action-value {
  margin-top: 0.125rem;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-description);
  font-weight: 600;
  line-height: 1.35;
}

.contact-service-entry__panel {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: flex-start;
  padding: 1.25rem;
  border-radius: 1rem;
  background: var(--tz-surface-subtle);
}

.contact-service-entry__status {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.375rem 0.625rem;
  border: 1px solid rgba(5, 150, 105, 0.18);
  border-radius: 999px;
  background: rgba(5, 150, 105, 0.09);
  color: var(--tz-site-accent);
  font-size: var(--tz-type-caption);
  font-weight: 600;
  line-height: 1.25;
}

.contact-service-entry__status-dot {
  width: 0.5rem;
  height: 0.5rem;
  border-radius: 999px;
  background: #059669;
  box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.1);
}

.contact-service-entry__panel-icon {
  display: grid;
  width: 3.5rem;
  height: 3.5rem;
  margin-top: auto;
  place-items: center;
  border: 1px solid rgba(5, 150, 105, 0.28);
  border-radius: 999px;
  color: #059669;
}

.contact-service-entry__panel h3 {
  margin: 1rem 0 0;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-section-title);
  font-weight: 700;
  line-height: 1.3;
}

.contact-service-entry__panel p {
  margin: 0.5rem 0 0;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-description);
  line-height: 1.6;
}

.contact-service-entry__chat-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  min-height: 2.625rem;
  margin-top: 1.25rem;
  padding: 0.625rem 0.875rem;
  border: 1px solid var(--tz-action-primary);
  border-radius: 6px;
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
  cursor: pointer;
  font-size: var(--tz-type-caption);
  font-weight: 700;
  line-height: 1.2;
  transition: background-color 0.18s ease, border-color 0.18s ease, transform 0.18s ease;
}

.contact-service-entry__chat-button:hover {
  border-color: var(--tz-action-primary-hover);
  background: var(--tz-action-primary-hover);
  transform: translateY(-1px);
}

@media (min-width: 900px) {
  .contact-service-entry {
    grid-template-columns: minmax(0, 1.45fr) minmax(18rem, 0.55fr);
    align-items: stretch;
    padding: 2rem;
  }

  .contact-service-entry__panel {
    padding: 1.5rem;
  }
}

@media (max-width: 639px) {
  .contact-service-entry {
    padding: 1rem;
  }

  .contact-service-entry__title {
    max-width: 13ch;
  }

  .contact-service-entry__title--partnership {
    max-width: none;
  }
}
</style>

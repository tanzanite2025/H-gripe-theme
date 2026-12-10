<template>
  <div class="w-full pb-6">
    <nav
      class="mb-4"
      :aria-label="t('companyOemOdm.navigation.ariaLabel')"
    >
      <NuxtLink
        :to="localePath('/company/global-partners')"
        class="inline-flex min-h-10 items-center gap-2 rounded-full border tz-border-subtle tz-surface-subtle px-4 text-sm font-semibold tz-text-secondary transition-colors hover:tz-text-primary"
      >
        <Icon name="lucide:arrow-left" class="h-4 w-4" aria-hidden="true" />
        {{ t('companyOemOdm.navigation.allPartnershipOptions') }}
      </NuxtLink>
    </nav>

    <div class="w-full max-w-none">
      <OemOdmServices @open-inquiry="isOemOdmInquiryModalOpen = true" />
    </div>

    <div class="mt-4 flex justify-end">
      <StorefrontPageShareToolbar
        :title="t('companyOemOdm.hero.title')"
        :description="t('companyOemOdm.hero.description')"
      />
    </div>

    <!-- Feedback Section -->
    <div class="w-full max-w-none px-0 mt-4">
      <UserFeedbackThread
        threadKey="company-oem-odm"
        :title="t('companyOemOdm.feedbackTitle')"
      />
    </div>

    <GlobalPartnerCollaborationInquiryModal
      v-if="isOemOdmInquiryModalOpen"
      :model-value="isOemOdmInquiryModalOpen"
      partnership-channel-id="oem-odm"
      @close="isOemOdmInquiryModalOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { definePageMeta, useHead, useI18n, useLocalePath } from '#imports'
import GlobalPartnerCollaborationInquiryModal from '~/components/company/GlobalPartnerCollaborationInquiryModal.vue'
import OemOdmServices from '~/components/company/OemOdmServices.vue'
import StorefrontPageShareToolbar from '~/components/StorefrontPageShareToolbar.vue'
import UserFeedbackThread from '~/components/UserFeedbackThread.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { canonicalUrl } = useStorefrontSeoLinks()
const { loadPageMessages: loadOemOdmPageMessages } = usePageMessages('companyOemOdm')
const { loadPageMessages: loadPartnershipInquiryPageMessages } = usePageMessages('companyPartnerCollaborationInquiry')
const isOemOdmInquiryModalOpen = ref(false)

await Promise.all([
  loadOemOdmPageMessages(locale.value),
  loadPartnershipInquiryPageMessages(locale.value),
])

watch(locale, (nextLocale) => {
  void Promise.all([
    loadOemOdmPageMessages(nextLocale),
    loadPartnershipInquiryPageMessages(nextLocale),
  ])
})

definePageMeta({
  layout: 'products',
  pageShareToolbarInContent: true,
  footerLabelKey: 'company.nav.oemOdm',
  footerLabelFallback: 'OEM & ODM',
})

useHead(() => {
  const title = t('companyOemOdm.hero.title')
  const description = t('companyOemOdm.hero.description')
  return {
    title,
    titleTemplate: null,
    meta: [
      { name: 'description', content: description },
      { property: 'og:type', content: 'website' },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:url', content: canonicalUrl.value },
      { name: 'twitter:card', content: 'summary' },
      { name: 'twitter:title', content: title },
      { name: 'twitter:description', content: description },
    ],
    link: [{ rel: 'canonical', href: canonicalUrl.value }],
  }
})
</script>

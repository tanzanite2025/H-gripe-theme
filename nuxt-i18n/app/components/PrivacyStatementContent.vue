<template>
  <div class="text-sm tz-text-secondary leading-relaxed space-y-4">
    <p class="font-semibold tz-text-primary">
      {{ t('privacy.policyHeading') }}
    </p>
    <p class="tz-text-muted text-[14px]">
      {{ t('privacy.effectiveDate') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section1Title') }}
    </p>
    <p>
      {{ t('privacy.section1Body') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section2Title') }}
    </p>
    <p>
      {{ t('privacy.section2Intro') }}
    </p>
    <ul class="list-disc list-inside space-y-1">
      <li>
        <span class="font-semibold">
          {{ t('privacy.identityLabel') }}:
        </span>
        {{ t('privacy.identityDesc') }}
      </li>
      <li>
        <span class="font-semibold">
          {{ t('privacy.contactLabel') }}:
        </span>
        {{ t('privacy.contactDesc') }}
      </li>
      <li>
        <span class="font-semibold">
          {{ t('privacy.transactionLabel') }}:
        </span>
        {{ t('privacy.transactionDesc') }}
      </li>
      <li>
        <span class="font-semibold">
          {{ t('privacy.technicalLabel') }}:
        </span>
        {{ t('privacy.technicalDesc') }}
      </li>
      <li>
        <span class="font-semibold">
          {{ t('privacy.marketingLabel') }}:
        </span>
        {{ t('privacy.marketingDesc') }}
      </li>
    </ul>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section3Title') }}
    </p>
    <p>
      {{ t('privacy.section3Intro') }}
    </p>
    <ul class="list-disc list-inside space-y-1">
      <li>
        {{ t('privacy.useProcessOrders') }}
      </li>
      <li>
        {{ t('privacy.useManageAccount') }}
      </li>
      <li>
        {{ t('privacy.useImproveSite') }}
      </li>
      <li>
        {{ t('privacy.usePromotions') }}
      </li>
      <li>
        {{ t('privacy.useLegal') }}
      </li>
    </ul>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section4Title') }}
    </p>
    <p>
      {{ t('privacy.section4Intro') }}
    </p>
    <ul class="list-disc list-inside space-y-1">
      <li>
        {{ t('privacy.shareServiceProviders') }}
      </li>
      <li>
        {{ t('privacy.shareLegalAuthorities') }}
      </li>
      <li>
        {{ t('privacy.shareBusinessTransfers') }}
      </li>
    </ul>
    <p>
      {{ t('privacy.shareNoSale') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section5Title') }}
    </p>
    <p>
      {{ t('privacy.section5Intro') }}
    </p>
    <ul class="list-disc list-inside space-y-1">
      <li>
        {{ t('privacy.cookiesRemember') }}
      </li>
      <li>
        {{ t('privacy.cookiesAnalytics') }}
      </li>
      <li>
        {{ t('privacy.cookiesPersonalize') }}
      </li>
    </ul>
    <p>
      {{ t('privacy.cookiesSettings') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section6Title') }}
    </p>
    <p>
      {{ t('privacy.section6Body') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section7Title') }}
    </p>
    <p>
      {{ t('privacy.section7Intro') }}
    </p>
    <ul class="list-disc list-inside space-y-1">
      <li>
        {{ t('privacy.rightsAccess') }}
      </li>
      <li>
        {{ t('privacy.rightsWithdrawConsent') }}
      </li>
      <li>
        {{ t('privacy.rightsObjectProcessing') }}
      </li>
      <li>
        {{ t('privacy.rightsPortability') }}
      </li>
    </ul>
    <p>
      {{ t('privacy.rightsContact') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section8Title') }}
    </p>
    <p>
      {{ t('privacy.section8Body') }}
    </p>

    <p class="font-semibold tz-text-primary mt-4">
      {{ t('privacy.section9Title') }}
    </p>
    <p>
      {{ t('privacy.section9Body') }}
    </p>

    <div class="my-8 flex justify-center">
      <StorefrontPageShareToolbar
        :title="t('privacy.title')"
        :description="t('privacy.pageIntro')"
      />
    </div>

    <PageFaq
      class="mt-10"
      :page-id="privacyFaqData.pageId"
      :title="privacyFaqData.title"
      :data="privacyFaqData"
      heading-tag="h2"
      :render-faq-structured-data="false"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from '#imports'
import StorefrontPageShareToolbar from '~/components/StorefrontPageShareToolbar.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import type { PageFaqData } from '~/data/faq/types'

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('privacy')

const privacyFaqData = computed<PageFaqData>(() => ({
  pageId: 'privacy-policy',
  title: t('privacy.faqTitle'),
  items: [
    { id: 'privacy-question-1', question: t('privacy.faqQuestion1'), answer: t('privacy.faqAnswer1') },
    { id: 'privacy-question-2', question: t('privacy.faqQuestion2'), answer: t('privacy.faqAnswer2') },
    { id: 'privacy-question-3', question: t('privacy.faqQuestion3'), answer: t('privacy.faqAnswer3') },
    { id: 'privacy-question-4', question: t('privacy.faqQuestion4'), answer: t('privacy.faqAnswer4') },
    { id: 'privacy-question-5', question: t('privacy.faqQuestion5'), answer: t('privacy.faqAnswer5') },
    { id: 'privacy-question-6', question: t('privacy.faqQuestion6'), answer: t('privacy.faqAnswer6') },
  ],
}))

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

</script>

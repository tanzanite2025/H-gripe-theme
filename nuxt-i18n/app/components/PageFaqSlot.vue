<template>
  <div v-if="staticFaqData" class="page-faq-slot">
    <LazyPageFaq
      :hydrate-on-visible="{ rootMargin: '0px 0px 300px 0px' }"
      :page-id="staticFaqData.pageId"
      :data="staticFaqData"
      heading-tag="h3"
    />
  </div>
  <div
    v-else-if="shouldLoadFaqSlot && (pending || error || resolvedFaqData)"
    class="page-faq-slot"
    :aria-busy="pending"
  >
    <StorefrontFaqLoadingAndFailurePlaceholder
      :loading="pending"
      :failed="Boolean(error)"
      :has-saved-answers="Boolean(resolvedFaqData)"
      @retry="refresh()"
    />
    <LazyPageFaq
      v-if="resolvedFaqData && resolvedFaqPageId"
      :hydrate-on-visible="{ rootMargin: '0px 0px 300px 0px' }"
      :page-id="resolvedFaqPageId"
      :data="resolvedFaqData"
      :render-faq-structured-data="false"
      :heading-tag="faqLookupRoutePath === innerTubeGuideCanonicalRoutePath
        || faqLookupRoutePath === '/guides/tireguides/how-to-choose-tire'
        || faqLookupRoutePath === '/company/about/appearance'
        || faqLookupRoutePath === '/company/about/hole-patterns'
        || faqLookupRoutePath === '/company/global-partners'
        || faqLookupRoutePath === '/technology/wheel-building-quality-checks'
        || faqLookupRoutePath === '/tools/freehub-cassette-fitment-engine'
        ? 'h2'
        : 'h3'"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useHead, useNuxtApp, useRoute } from '#imports'
import StorefrontFaqLoadingAndFailurePlaceholder from '~/components/faq/StorefrontFaqLoadingAndFailurePlaceholder.vue'
import { useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse } from '~/composables/useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse'
import { innerTubeGuideCanonicalRoutePath } from '~/utils/seo/innerTubeGuidePublishedLocaleIndexingPolicy'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'
import { createFaqPageJsonLd, createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { fetchFaqData, fetchFaqDataByRoutePath, getPageFaqId, resolveFaqRouteLookupPath, shouldAutoInsertFaqForRoute } from '~/data/faq'
import type { PageFaqData } from '~/data/faq/types'

const route = useRoute()
const { locale } = useI18n()
const { canonicalUrl } = useStorefrontSeoLinks()
const staticTireRimWidthCompatibilityFaqRoutePath = '/tools/tire-rim-width-compatibility-engine'

if (import.meta.server) {
  useNuxtApp().hook('app:rendered', ({ ssrContext }) => {
    // Nuxt collects stylesheet dependencies before processing lazy hydration.
    // Remove this subtree's registrations before that result also caches JS
    // preload hints. Eager consumers still preload these shared dependencies
    // through their own static imports; SSR HTML and inline styles are retained.
    for (const faqSubtreeModuleId of [
      'components/PageFaq.vue',
      'components/FaqAnswerContent.vue',
      'components/faq/DesktopFaqMasterDetail.vue',
      'components/SafeRichText.vue',
    ]) {
      ssrContext?.modules?.delete(faqSubtreeModuleId)
    }
  })
}

const shouldLoadFaqSlot = computed(() => shouldAutoInsertFaqForRoute(route.path))
const faqLookupRoutePath = computed(() => resolveFaqRouteLookupPath(route.path))
const staticFaqData = ref<PageFaqData | null>(null)
const loadStaticTireRimWidthCompatibilityFaqForRoute = async (routePath: string, localeCode: string): Promise<void> => {
  if (routePath !== staticTireRimWidthCompatibilityFaqRoutePath) {
    staticFaqData.value = null
    return
  }

  staticFaqData.value = null
  const faqContentModule = await import('~/data/tireguides/tireRimWidthCompatibilityFaqContentByLocale')
  if (faqLookupRoutePath.value !== routePath || locale.value !== localeCode) return
  staticFaqData.value = faqContentModule.tireRimWidthCompatibilityFaqContentByLocale[localeCode]
    ?? faqContentModule.tireRimWidthCompatibilityFaqContentByLocale.en
    ?? null
}

await loadStaticTireRimWidthCompatibilityFaqForRoute(faqLookupRoutePath.value, locale.value)
watch([faqLookupRoutePath, locale], ([routePath, localeCode]) => {
  void loadStaticTireRimWidthCompatibilityFaqForRoute(routePath, localeCode)
})

const configuredFaqContentPageId = computed(() => (
  typeof route.meta.faqPageId === 'string' ? route.meta.faqPageId.trim() : ''
))
const faqParentWebPageId = computed(() => {
  const fragment = faqLookupRoutePath.value === '/guides/tireguides/how-to-choose-tire'
    ? 'webpage'
    : route.meta.structuredDataPageIdFragment
  const publishedLocales = route.meta.publishedSeoLocales
  if (typeof fragment !== 'string' || !fragment) return undefined
  if (Array.isArray(publishedLocales) && !publishedLocales.includes(locale.value)) return undefined
  return `${canonicalUrl.value}#${fragment}`
})

const { data: faqData, pending, error, refresh } = await useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse(
  () => `faq-slot-${locale.value}-${shouldLoadFaqSlot.value ? configuredFaqContentPageId.value || faqLookupRoutePath.value : 'disabled'}`,
  () => shouldLoadFaqSlot.value
    ? configuredFaqContentPageId.value
      ? fetchFaqData(configuredFaqContentPageId.value)
      : fetchFaqDataByRoutePath(faqLookupRoutePath.value)
    : Promise.resolve(null),
)

const resolvedFaqData = computed(() => faqData.value)
const resolvedFaqPageId = computed(() => resolvedFaqData.value ? getPageFaqId(resolvedFaqData.value) : '')

// Keep ownership of the SSR head entry even before the FAQ UI hydrates, so a
// client navigation replaces the previous page's schema rather than leaving it.
const pageFaqStructuredData = computed(() => shouldLoadFaqSlot.value && resolvedFaqData.value
  ? createFaqPageJsonLd({
    canonicalUrl: canonicalUrl.value,
    pageId: resolvedFaqPageId.value,
    parentWebPageId: faqParentWebPageId.value,
    inLanguage: getStorefrontLocaleLanguageTag(locale.value),
    visibleQuestionsAndAnswers: resolvedFaqData.value.items,
  })
  : null)

useHead(() => ({
  script: pageFaqStructuredData.value
    ? [{ ...createSeoJsonLdScript(pageFaqStructuredData.value), key: 'storefront-page-faq-structured-data' }]
    : [],
}))
</script>

<style scoped>
.page-faq-slot {
  width: 100%;
  margin-top: clamp(1.25rem, 2vw, 2rem);
  padding: 0;
}
</style>

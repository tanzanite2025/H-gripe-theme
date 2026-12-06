<template>
  <WheelsetLacingTopologySelectionAndPreview mode="full" />
</template>
<script setup>
import { computed, ref, watch } from 'vue'
import { useAsyncData, useHead, useI18n, useRoute, useSwitchLocalePath } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import {
  useStorefrontSeoLinks,
  useStorefrontSeoRouteOverride,
} from '~/composables/seo/useStorefrontSeoLinks'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { fetchFaqDataByRoutePath } from '~/data/faq'
import localeManifest from '~/i18n/locales.manifest'
import WheelsetLacingTopologySelectionAndPreview from '~/components/WheelsetLacingTopologySelectionAndPreview.vue'
definePageMeta({
  path: '/tools/spoke-lacing-topology-simulator',
  layout: 'products',
  footerLabelKey: 'toolsNavigation.spokeLacingTopologySimulatorLabel',
  footerLabelFallback: 'Spoke lacing topology simulator',
  breadcrumbLabelKey: 'wheelsetLacingTopology.breadcrumb',
  breadcrumbLabelFallback: 'Wheelset lacing topology',
})
const { locale, t } = useI18n()
const wheelsetLacingPageRoute = useRoute()
const switchLocalePath = useSwitchLocalePath()
const { loadPageMessages } = usePageMessages('wheelsetLacingTopology')
const pageMessagesVersion = ref(0)
const wheelsetLacingFaqRoutePath = '/tools/spoke-lacing-topology-simulator'
const { data: wheelsetLacingFaqData } = await useAsyncData(
  'wheelset-lacing-topology-faq-structured-data',
  () => fetchFaqDataByRoutePath(wheelsetLacingFaqRoutePath),
  { watch: [locale], default: () => null },
)


await loadPageMessages(locale.value)
watch(locale, async nextLocale => {
  await loadPageMessages(nextLocale)
  pageMessagesVersion.value += 1
})
const supportedSeoLocaleCodes = new Set(['en', 'zh_cn'])
const localizedSeoRoutes = computed(() => localeManifest
  .filter(entry => supportedSeoLocaleCodes.has(entry.code))
  .map(({ code }) => ({
    code,
    path: new URL(switchLocalePath(code) || '/tools/spoke-lacing-topology-simulator', 'https://wheelset-lacing-seo.invalid').pathname,
  })))

const isPublicSeoLocale = computed(() => supportedSeoLocaleCodes.has(locale.value))
const { canonicalUrl } = useStorefrontSeoLinks()
const wheelsetLacingSeoRouteOverride = useStorefrontSeoRouteOverride(localizedSeoRoutes)
// Keep the published-locale policy after shared SEO consumers clear state on
// client query/hash navigation. These parameters do not configure the workbench.
watch(() => wheelsetLacingPageRoute.fullPath, () => {
  wheelsetLacingSeoRouteOverride.value = localizedSeoRoutes.value
}, { flush: 'post' })

const wheelsetLacingFaqSchema = () => {
  const items = wheelsetLacingFaqData.value?.items || []
  if (items.length === 0) return null

  return {
    '@type': 'FAQPage',
    '@id': `${canonicalUrl.value}#faq`,
    url: `${canonicalUrl.value}#faq`,
    mainEntity: items.map(item => ({
      '@type': 'Question',
      name: item.question,
      acceptedAnswer: {
        '@type': 'Answer',
        text: item.answer,
      },
    })),
  }
}

const topologySchema = () => ({
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'TechArticle',
      '@id': `${canonicalUrl.value}#topology-reference`,
      url: canonicalUrl.value,
      mainEntityOfPage: canonicalUrl.value,
      headline: t('wheelsetLacingTopology.seo.headline'),
      description: t('wheelsetLacingTopology.seo.description'),
      inLanguage: localeManifest.find(entry => entry.code === locale.value)?.iso || locale.value,
      articleSection: t('wheelsetLacingTopology.seo.articleSection'),
      keywords: t('wheelsetLacingTopology.seo.keywords'),
      isAccessibleForFree: true,
      author: {
        '@type': 'Person',
        name: 'wangguangen',
      },
      about: {
        '@type': 'Thing',
        name: t('wheelsetLacingTopology.seo.about'),
      },
    },
    wheelsetLacingFaqSchema(),
  ].filter(Boolean),
})

// Keep JSON-LD as an SSR/head-entry snapshot for the loaded locale. Updating a
// script text node during a client-side locale switch is blocked by the site's
// Trusted Types policy; crawlers receive the correct localized snapshot from
// the server response for each public route.
useHead({
  script: [createSeoJsonLdScript(topologySchema())],
})

useHead(() => {
  // Keep the head factory reactive to lazy namespace merges on client-side
  // locale switches. The value itself is intentionally not emitted to head.
  void pageMessagesVersion.value
  return {
    title: t('wheelsetLacingTopology.seo.title'),
    meta: [
      {
        name: 'description',
        content: t('wheelsetLacingTopology.seo.description'),
        key: 'description',
      },
      {
        name: 'robots',
        content: isPublicSeoLocale.value ? 'index,follow' : 'noindex,follow,noarchive',
        key: 'robots',
      },
      {
        property: 'og:type',
        content: 'article',
        key: 'og:type',
      },
      {
        property: 'og:title',
        content: t('wheelsetLacingTopology.seo.title'),
        key: 'og:title',
      },
      {
        property: 'og:description',
        content: t('wheelsetLacingTopology.seo.description'),
        key: 'og:description',
      },
      {
        property: 'og:url',
        content: canonicalUrl.value,
        key: 'og:url',
      },
    ],
  }
})

</script>

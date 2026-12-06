<template>
  <article id="wheel-building-guide" class="technology-wheel-building-quality-checks-page" :lang="contentLanguage">
    <header class="mb-6 text-center">
      <h1 class="text-xl font-semibold tz-text-primary">{{ t('supportTestReport.tabs.assembly.label') }}</h1>
      <p class="wheel-building-publication mt-1 flex flex-wrap items-baseline justify-center gap-x-2 text-sm tz-text-secondary">
        <span>{{ t('supportTestReport.tabs.assembly.authorByline', { author: wheelBuildingArticleAuthorName }) }}</span>
        <span aria-hidden="true">·</span>
        <time :datetime="wheelBuildingArticlePublicationDate">{{ formattedWheelBuildingArticlePublicationDate }}</time>
      </p>
    </header>
    <SupportWheelsetAssemblySection />
    <section id="spoke-tension" class="wheel-building-spoke-tension-section" aria-labelledby="wheel-building-spoke-tension-heading">
      <TechnicalTensionSection />
    </section>
  </article>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { definePageMeta, useHead, useI18n, useLocalePath, useRoute } from '#imports'
import SupportWheelsetAssemblySection from '~/components/SupportWheelsetAssemblySection.vue'
import TechnicalTensionSection from '~/components/TechnicalTensionSection.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { useSiteTitle } from '~/composables/useSiteTitle'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

definePageMeta({
  layout: 'products',
  footerLabelKey: 'supportTestReport.tabs.assembly.label',
  footerLabelFallback: 'Wheel Building & Quality Checks',
  publishedSeoLocales: ['en', 'zh_cn'],
  structuredDataPageIdFragment: 'webpage',
})

const { locale, t } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const { siteTitle } = useSiteTitle()
const { canonicalUrl } = useStorefrontSeoLinks()
const { loadPageMessages, resolvedLocale } = usePageMessages('supportTestReport')
await loadPageMessages(locale.value)
watch(locale, nextLocale => { void loadPageMessages(nextLocale) })

const contentLanguage = computed(() => getStorefrontLocaleLanguageTag(resolvedLocale.value, 'en-US'))
const wheelBuildingArticleAuthorName = 'wangguangen'
const wheelBuildingArticlePublicationDate = '2026-12-06'
const formattedWheelBuildingArticlePublicationDate = computed(() => new Intl.DateTimeFormat(contentLanguage.value, {
  dateStyle: 'long',
  timeZone: 'Asia/Shanghai',
}).format(new Date(`${wheelBuildingArticlePublicationDate}T00:00:00+08:00`)))

useHead(() => {
  const pageUrl = canonicalUrl.value
  const publishedSeoLocales = route.meta.publishedSeoLocales
  const isPublishedLanguage = Array.isArray(publishedSeoLocales) && publishedSeoLocales.includes(locale.value)
  const headline = t('supportTestReport.tabs.assembly.label')
  const searchTitle = t('supportTestReport.tabs.assembly.searchTitle')
  const description = t('supportTestReport.tabs.assembly.description')
  const imageCaption = t('supportTestReport.tabs.assembly.searchImageAlt')
  const imageUrl = new URL('/testreport/wheelsetassembly/4/wheelsbuilding-and-check-spoke-tension.webp', pageUrl).href
  const publisherName = siteTitle.value.trim()
  const title = publisherName ? `${searchTitle} | ${publisherName}` : searchTitle
  const pageId = `${pageUrl}#${route.meta.structuredDataPageIdFragment}`
  const articleId = `${pageUrl}#wheel-building-guide`
  const assemblySectionId = `${pageUrl}#wheelset-assembly-instructions`
  const spokeTensionSectionId = `${pageUrl}#spoke-tension`
  const breadcrumbId = `${pageUrl}#breadcrumbs`
  const imageId = `${pageUrl}#wheel-building-photo`
  const imageWidth = 1280
  const imageHeight = 720

  return {
    title,
    titleTemplate: null,
    meta: [
      { key: 'description', name: 'description', content: description },
      { name: 'author', content: wheelBuildingArticleAuthorName },
      { key: 'robots', name: 'robots', content: isPublishedLanguage ? 'index,follow,max-image-preview:large' : 'noindex,follow' },
      { property: 'og:type', content: 'article' },
      { property: 'article:published_time', content: wheelBuildingArticlePublicationDate },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:url', content: pageUrl },
      { property: 'og:locale', content: contentLanguage.value.replace(/-/g, '_') },
      ...(publisherName ? [{ property: 'og:site_name', content: publisherName }] : []),
      { property: 'og:image', content: imageUrl },
      { property: 'og:image:type', content: 'image/webp' },
      { property: 'og:image:width', content: String(imageWidth) },
      { property: 'og:image:height', content: String(imageHeight) },
      { property: 'og:image:alt', content: imageCaption },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: title },
      { name: 'twitter:description', content: description },
      { name: 'twitter:image', content: imageUrl },
      { name: 'twitter:image:alt', content: imageCaption },
    ],
    script: isPublishedLanguage ? [{
      key: 'wheel-building-quality-checks-structured-data',
      ...createSeoJsonLdScript({
        '@context': 'https://schema.org',
        '@graph': [
          {
            '@type': 'WebPage',
            '@id': pageId,
            url: pageUrl,
            name: headline,
            description,
            inLanguage: contentLanguage.value,
            breadcrumb: { '@id': breadcrumbId },
            mainEntity: { '@id': articleId },
            primaryImageOfPage: { '@id': imageId },
          },
          {
            '@type': ['Article', 'TechArticle'],
            '@id': articleId,
            url: pageUrl,
            mainEntityOfPage: { '@id': pageId },
            headline,
            description,
            inLanguage: contentLanguage.value,
            author: { '@type': 'Person', name: wheelBuildingArticleAuthorName },
            datePublished: wheelBuildingArticlePublicationDate,
            image: { '@id': imageId },
            hasPart: [{ '@id': assemblySectionId }, { '@id': spokeTensionSectionId }],
            ...(publisherName ? { publisher: { '@type': 'Organization', name: publisherName } } : {}),
            isAccessibleForFree: true,
          },
          {
            '@type': 'WebPageElement',
            '@id': assemblySectionId,
            url: assemblySectionId,
            name: t('supportTestReport.tabs.assembly.structuredDataAssemblyName'),
            description: t('supportTestReport.tabs.assembly.structuredDataAssemblyDescription'),
            inLanguage: contentLanguage.value,
          },
          {
            '@type': 'WebPageElement',
            '@id': spokeTensionSectionId,
            url: spokeTensionSectionId,
            name: t('supportTestReport.tabs.assembly.structuredDataTensionName'),
            description: t('supportTestReport.tabs.assembly.structuredDataTensionDescription'),
            inLanguage: contentLanguage.value,
          },
          {
            '@type': 'BreadcrumbList',
            '@id': breadcrumbId,
            itemListElement: [
              { '@type': 'ListItem', position: 1, name: t('supportTestReport.tabs.assembly.breadcrumbHome'), item: new URL(localePath('/'), pageUrl).href },
              { '@type': 'ListItem', position: 2, name: headline, item: pageUrl },
            ],
          },
          {
            '@type': 'ImageObject',
            '@id': imageId,
            url: imageUrl,
            contentUrl: imageUrl,
            caption: imageCaption,
            encodingFormat: 'image/webp',
            width: imageWidth,
            height: imageHeight,
          },
        ],
      }),
    }] : [],
  }
})
</script>

<style scoped>
.wheel-building-spoke-tension-section {
  margin-top: 2rem;
  scroll-margin-top: calc(var(--tz-site-header-spacer-height, 120px) + 1rem);
}
</style>

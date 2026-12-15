<template>
  <main class="tire-selection-guide">
    <header class="tire-selection-guide__header">
      <h1 class="tire-selection-guide__title">{{ t('guidesTireSelectionGuide.title') }}</h1>
      <p class="tire-selection-guide__summary">{{ t('guidesTireSelectionGuide.summary') }}</p>
    </header>

    <ol class="tire-selection-guide__paths">
      <li class="tire-selection-guide__path-card tire-selection-guide__path-card--known-rim">
        <div class="tire-selection-guide__path-heading">
          <span class="tire-selection-guide__path-number" aria-hidden="true">1</span>
          <h2 id="tire-selection-known-rim-title" class="tire-selection-guide__path-title">
            {{ t('guidesTireSelectionGuide.paths.knownRim.title') }}
          </h2>
          <button
            type="button"
            class="tire-selection-guide__fit-guidance-trigger"
            aria-labelledby="tire-selection-known-rim-title"
            aria-haspopup="dialog"
            aria-controls="tire-selection-fit-guidance-dialog"
            :aria-expanded="isTireSelectionFitGuidanceDialogOpen"
            @click="openTireSelectionFitGuidanceDialog"
          >
            <Icon name="lucide:circle-help" class="h-4 w-4" aria-hidden="true" />
          </button>
        </div>
        <ul class="tire-selection-guide__fit-guidance tire-selection-guide__fit-guidance--inline">
          <li v-for="guidanceKey in tireSelectionFitGuidanceKeys" :key="guidanceKey">{{ t(guidanceKey) }}</li>
        </ul>
        <dialog
          id="tire-selection-fit-guidance-dialog"
          ref="tireSelectionFitGuidanceDialog"
          class="tire-selection-guide__fit-guidance-dialog tz-mobile-dialog-surface"
          aria-labelledby="tire-selection-fit-guidance-dialog-title"
          @click.self="closeTireSelectionFitGuidanceDialog"
          @close="isTireSelectionFitGuidanceDialogOpen = false"
        >
          <div class="tire-selection-guide__fit-guidance-dialog-content">
            <header class="tire-selection-guide__fit-guidance-dialog-heading">
              <h3 id="tire-selection-fit-guidance-dialog-title" class="tire-selection-guide__path-title">
                {{ t('guidesTireSelectionGuide.paths.knownRim.title') }}
              </h3>
              <button
                type="button"
                class="tz-global-close-btn shrink-0"
                :aria-label="t('common.close')"
                autofocus
                @click="closeTireSelectionFitGuidanceDialog"
              >
                <Icon name="lucide:x" class="h-4 w-4" aria-hidden="true" />
              </button>
            </header>
            <ul class="tire-selection-guide__fit-guidance">
              <li v-for="guidanceKey in tireSelectionFitGuidanceKeys" :key="guidanceKey">{{ t(guidanceKey) }}</li>
            </ul>
          </div>
        </dialog>
        <div class="tire-selection-guide__calculator-section">
          <div class="tire-selection-guide__calculator-layout" id="tire-rim-width-calculator">
            <TireRimHelper
              hide-search-button
              compact-results
              split-results-layout
              initial-calculation-mode="rim"
              server-render-initial-rim-recommendation
              :title="t('guidesTireSelectionGuide.paths.knownRim.calculatorTitle')"
              :description="t('guidesTireSelectionGuide.paths.knownRim.calculatorDescription')"
              :compact-best-fitment-aero-note="t('guidesTireSelectionGuide.results.bestFitmentAeroNote')"
              :compact-best-fitment-general-note="t('guidesTireSelectionGuide.results.bestFitmentGeneralNote')"
              :compact-normal-range-note="t('guidesTireSelectionGuide.results.normalRangeNote')"
            />
          </div>
          <NuxtLink
            :to="localePath('/tools/tire-rim-width-compatibility-engine')"
            class="tire-selection-guide__button tire-selection-guide__button--details"
          >
            {{ t('guidesTireSelectionGuide.paths.knownRim.detailsAction') }}
            <Icon name="lucide:arrow-right" aria-hidden="true" />
          </NuxtLink>
        </div>
      </li>

      <li class="tire-selection-guide__path-card">
        <span class="tire-selection-guide__path-number" aria-hidden="true">2</span>
        <div class="tire-selection-guide__path-content">
          <h2 class="tire-selection-guide__path-title">{{ t('guidesTireSelectionGuide.paths.unsureRim.title') }}</h2>
          <p class="tire-selection-guide__description">{{ t('guidesTireSelectionGuide.paths.unsureRim.description') }}</p>
          <NuxtLink
            :to="localePath('/company/contact')"
            class="tire-selection-guide__button"
          >
            {{ t('guidesTireSelectionGuide.paths.unsureRim.action') }}
            <Icon name="lucide:arrow-right" aria-hidden="true" />
          </NuxtLink>
        </div>
      </li>

      <li class="tire-selection-guide__path-card">
        <span class="tire-selection-guide__path-number" aria-hidden="true">3</span>
        <div class="tire-selection-guide__path-content">
          <h2 class="tire-selection-guide__path-title">{{ t('guidesTireSelectionGuide.paths.haveTire.title') }}</h2>
          <p class="tire-selection-guide__description">{{ t('guidesTireSelectionGuide.paths.haveTire.description') }}</p>
          <NuxtLink
            :to="localePath('/tools/tire-size-marking-converter')"
            class="tire-selection-guide__button"
          >
            {{ t('guidesTireSelectionGuide.paths.haveTire.action') }}
            <Icon name="lucide:arrow-right" aria-hidden="true" />
          </NuxtLink>
        </div>
      </li>

      <li class="tire-selection-guide__path-card">
        <span class="tire-selection-guide__path-number" aria-hidden="true">4</span>
        <div class="tire-selection-guide__path-content">
          <h2 class="tire-selection-guide__path-title">{{ t('guidesTireSelectionGuide.paths.computer.title') }}</h2>
          <p class="tire-selection-guide__description">{{ t('guidesTireSelectionGuide.paths.computer.description') }}</p>
          <NuxtLink
            :to="localePath('/guides/tireguides/schwalbe-tire-circumference')"
            class="tire-selection-guide__button"
          >
            {{ t('guidesTireSelectionGuide.paths.computer.action') }}
            <Icon name="lucide:arrow-right" aria-hidden="true" />
          </NuxtLink>
        </div>
      </li>

    </ol>

    <section class="tire-selection-guide__installation-callout" aria-labelledby="tire-selection-tubeless-installation-heading">
      <div>
        <h2 id="tire-selection-tubeless-installation-heading" class="tire-selection-guide__installation-callout-title">
          {{ t('guidesTireSelectionGuide.paths.tubelessInstallation.title') }}
        </h2>
        <p class="tire-selection-guide__description">
          {{ t('guidesTireSelectionGuide.paths.tubelessInstallation.description') }}
        </p>
      </div>
      <NuxtLink
        :to="localePath('/guides/tireguides/tubeless')"
        class="tire-selection-guide__button tire-selection-guide__installation-callout-button"
      >
        {{ t('guidesTireSelectionGuide.paths.tubelessInstallation.action') }}
        <Icon name="lucide:arrow-right" aria-hidden="true" />
      </NuxtLink>
    </section>

    <section class="tire-selection-guide__checklist" aria-labelledby="tire-selection-four-step-heading">
      <header class="tire-selection-guide__checklist-header">
        <h2 id="tire-selection-four-step-heading" class="tire-selection-guide__checklist-title">
          {{ t('guidesTireSelectionGuide.checklist.title') }}
        </h2>
        <p class="tire-selection-guide__summary">
          {{ t('guidesTireSelectionGuide.checklist.description') }}
        </p>
      </header>
      <ol class="tire-selection-guide__checklist-grid">
        <li v-for="step in tireSelectionGuideChecklistSteps" :key="step.id" class="tire-selection-guide__checklist-card">
          <span class="tire-selection-guide__checklist-number" aria-hidden="true">{{ step.number }}</span>
          <div>
            <h3>{{ t(step.titleKey) }}</h3>
            <p>{{ t(step.descriptionKey) }}</p>
            <NuxtLink v-if="step.to" :to="localePath(step.to)" class="tire-selection-guide__checklist-link">
              {{ t(step.actionKey) }}
              <Icon name="lucide:arrow-right" aria-hidden="true" />
            </NuxtLink>
            <NuxtLink
              v-if="step.secondaryTo && step.secondaryActionKey"
              :to="localePath(step.secondaryTo)"
              class="tire-selection-guide__checklist-link"
            >
              {{ t(step.secondaryActionKey) }}
              <Icon name="lucide:arrow-right" aria-hidden="true" />
            </NuxtLink>
            <a v-if="!step.to" href="#tire-rim-width-calculator" class="tire-selection-guide__checklist-link">
              {{ t(step.actionKey) }}
              <Icon name="lucide:arrow-up" aria-hidden="true" />
            </a>
          </div>
        </li>
      </ol>
    </section>

    <nav class="tire-selection-guide__next-checks" :aria-label="t('guidesTireSelectionGuide.nextChecks.title')">
      <span class="tire-selection-guide__next-checks-title">{{ t('guidesTireSelectionGuide.nextChecks.title') }}</span>
      <NuxtLink
        :to="localePath('/guides/tireguides/tire-frame-clearance')"
        class="tire-selection-guide__secondary-link"
      >
        {{ t('guidesTireSelectionGuide.nextChecks.clearance') }}
      </NuxtLink>
      <NuxtLink
        :to="localePath('/guides/tireguides/schwalbe-tire-circumference')"
        class="tire-selection-guide__secondary-link"
      >
        {{ t('guidesTireSelectionGuide.nextChecks.computer') }}
      </NuxtLink>
    </nav>
  </main>
</template>

<script setup lang="ts">
import { useHead, useI18n, useLocalePath } from '#imports'
import { ref } from 'vue'
import TireRimHelper from '~/components/TireRimHelper.vue'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { canonicalUrl, alternateLinks, xDefaultLink } = useStorefrontSeoLinks()

const tireSelectionFitGuidanceKeys = [
  'guidesTireSelectionGuide.paths.knownRim.widthGuidance',
  'guidesTireSelectionGuide.paths.knownRim.systemGuidance',
  'guidesTireSelectionGuide.paths.knownRim.mismatchGuidance',
]

const tireSelectionFitGuidanceDialog = ref<HTMLDialogElement | null>(null)
const isTireSelectionFitGuidanceDialogOpen = ref(false)

function openTireSelectionFitGuidanceDialog() {
  tireSelectionFitGuidanceDialog.value?.showModal()
  isTireSelectionFitGuidanceDialogOpen.value = tireSelectionFitGuidanceDialog.value?.open ?? false
}

function closeTireSelectionFitGuidanceDialog() {
  tireSelectionFitGuidanceDialog.value?.close()
}

useVisibleOverlayBackRegistration(
  'tire-selection-fit-guidance-dialog',
  () => isTireSelectionFitGuidanceDialogOpen.value,
  closeTireSelectionFitGuidanceDialog,
)

interface TireSelectionGuideChecklistStep {
  id: string
  number: string
  titleKey: string
  descriptionKey: string
  actionKey: string
  to?: string
  secondaryActionKey?: string
  secondaryTo?: string
}

const tireSelectionGuideChecklistSteps: TireSelectionGuideChecklistStep[] = [
  {
    id: 'confirm-size',
    number: '1',
    titleKey: 'guidesTireSelectionGuide.checklist.steps.size.title',
    descriptionKey: 'guidesTireSelectionGuide.checklist.steps.size.description',
    actionKey: 'guidesTireSelectionGuide.checklist.steps.size.action',
  },
  {
    id: 'choose-tire-system',
    number: '2',
    titleKey: 'guidesTireSelectionGuide.checklist.steps.system.title',
    descriptionKey: 'guidesTireSelectionGuide.checklist.steps.system.description',
    actionKey: 'guidesTireSelectionGuide.checklist.steps.system.action',
    to: '/guides/tireguides/tubeless',
    secondaryActionKey: 'guidesTireSelectionGuide.checklist.steps.system.installationAction',
    secondaryTo: '/guides/tireguides/tubeless',
  },
  {
    id: 'measure-clearance',
    number: '3',
    titleKey: 'guidesTireSelectionGuide.checklist.steps.clearance.title',
    descriptionKey: 'guidesTireSelectionGuide.checklist.steps.clearance.description',
    actionKey: 'guidesTireSelectionGuide.checklist.steps.clearance.action',
    to: '/guides/tireguides/tire-frame-clearance',
  },
  {
    id: 'choose-tread-and-pressure',
    number: '4',
    titleKey: 'guidesTireSelectionGuide.checklist.steps.tread.title',
    descriptionKey: 'guidesTireSelectionGuide.checklist.steps.tread.description',
    actionKey: 'guidesTireSelectionGuide.checklist.steps.tread.action',
    to: '/tools/schwalbe-tire-selector',
    secondaryActionKey: 'guidesTireSelectionGuide.checklist.steps.tread.pressureAction',
    secondaryTo: '/tools/dynamic-tire-pressure-calculator',
  },
]

useHead(() => {
  const pageUrl = canonicalUrl.value
  const title = t('guidesTireSelectionGuide.title')
  const description = t('guidesTireSelectionGuide.seoDescription')
  const language = getStorefrontLocaleLanguageTag(locale.value)
  const imageUrl = new URL('/images/guides/tireguides/choose/bicycle-tire-selection-guide-social-preview.jpg', pageUrl).href
  const image = { url: imageUrl, width: 1200, height: 630 }
  const breadcrumbId = `${pageUrl}#breadcrumb`
  const breadcrumbItems = [
    { name: t('breadcrumbs.home'), url: new URL(localePath('/'), pageUrl).href },
    { name: t('breadcrumbs.guides'), url: new URL(localePath('/guides'), pageUrl).href },
    { name: t('products.nav.tireSizeCharts'), url: new URL(localePath('/guides/tireguides'), pageUrl).href },
    { name: title, url: pageUrl },
  ]

  return {
    title,
    link: [
      { rel: 'canonical', href: pageUrl },
      ...alternateLinks.value.map(link => ({ rel: 'alternate', hreflang: link.hreflang, href: link.href })),
      { rel: 'alternate', hreflang: 'x-default', href: xDefaultLink.value },
    ],
    meta: [
      { name: 'description', content: description },
      { property: 'og:type', content: 'article' },
      { property: 'og:title', content: title },
      { property: 'og:description', content: description },
      { property: 'og:url', content: pageUrl },
      { property: 'og:locale', content: language.replace(/-/g, '_') },
      { property: 'og:image', content: image.url },
      { property: 'og:image:type', content: 'image/jpeg' },
      { property: 'og:image:width', content: String(image.width) },
      { property: 'og:image:height', content: String(image.height) },
      { property: 'og:image:alt', content: title },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: title },
      { name: 'twitter:description', content: description },
      { name: 'twitter:image', content: image.url },
      { name: 'twitter:image:alt', content: title },
    ],
    script: [{
      key: 'tire-selection-guide-structured-data',
      ...createSeoJsonLdScript({
        '@context': 'https://schema.org',
        '@graph': [
          {
            '@type': 'WebPage',
            '@id': `${pageUrl}#webpage`,
            url: pageUrl,
            name: title,
            description,
            inLanguage: language,
            primaryImageOfPage: { '@type': 'ImageObject', ...image },
            breadcrumb: { '@id': breadcrumbId },
          },
          {
            '@type': 'BreadcrumbList',
            '@id': breadcrumbId,
            itemListElement: breadcrumbItems.map((item, index) => ({
              '@type': 'ListItem',
              position: index + 1,
              name: item.name,
              item: item.url,
            })),
          },
        ],
      }),
    }],
  }
})
</script>

<style scoped>
.tire-selection-guide {
  width: 100%;
  color: var(--tz-text-primary);
}

.tire-selection-guide__header {
  margin: 0 auto 1.5rem;
  text-align: center;
}

.tire-selection-guide__title {
  margin: 0;
  font-size: clamp(1.75rem, 4vw, 2.4rem);
  font-weight: 800;
  line-height: 1.15;
}

.tire-selection-guide__summary {
  margin: 0.55rem 0 0;
  color: var(--tz-text-secondary);
  line-height: 1.5;
}

.tire-selection-guide__fit-guidance {
  display: grid;
  gap: 0.4rem;
  margin: 0;
  padding-inline-start: 1.1rem;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.5;
  text-align: start;
}

.tire-selection-guide__paths {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 0.85rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.tire-selection-guide__path-card {
  display: grid;
  grid-template-columns: 2rem minmax(0, 1fr);
  align-content: start;
  gap: 0.75rem;
  min-width: 0;
  padding: 1.1rem;
  border: 1px solid var(--tz-border-subtle, #d8e1e8);
  border-radius: 0.85rem;
  background: var(--tz-card-surface, #fff);
}

.tire-selection-guide__path-card--known-rim {
  grid-column: 1 / -1;
  grid-template-columns: minmax(0, 1fr);
}

.tire-selection-guide__path-heading {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.tire-selection-guide__path-heading .tire-selection-guide__path-number {
  flex: none;
}

.tire-selection-guide__fit-guidance-trigger {
  display: none;
  width: 1.5rem;
  height: 1.5rem;
  flex: none;
  place-items: center;
  border: 1px solid var(--tz-site-accent);
  border-radius: 50%;
  background: var(--tz-site-accent);
  color: var(--tz-action-primary-foreground);
  box-shadow: 0 3px 10px rgba(5, 150, 105, 0.28);
}

.tire-selection-guide__fit-guidance-trigger:hover,
.tire-selection-guide__fit-guidance-trigger:focus-visible {
  border-color: var(--tz-site-accent-hover);
  background: var(--tz-site-accent-hover);
  outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 45%, transparent);
  outline-offset: 2px;
}

.tire-selection-guide__fit-guidance-dialog {
  width: min(32rem, calc(100% - 2rem));
  max-height: min(80dvh, var(--tz-mobile-safe-viewport-height, 80dvh));
  margin: auto;
  padding: 0;
  overflow: auto;
  overscroll-behavior: contain;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.85rem;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
}

.tire-selection-guide__fit-guidance-dialog::backdrop {
  background: rgba(15, 23, 42, 0.38);
  backdrop-filter: blur(3px);
}

.tire-selection-guide__fit-guidance-dialog-content {
  padding: 1rem;
}

.tire-selection-guide__fit-guidance-dialog-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
}

.tire-selection-guide__calculator-section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.7rem;
}

.tire-selection-guide__calculator-layout :deep(.tire-rim-helper-card) {
  margin-top: 0;
}

.tire-selection-guide__calculator-section .tire-selection-guide__button--details {
  justify-self: start;
  margin-top: 0;
}

.tire-selection-guide__path-number {
  display: grid;
  width: 2rem;
  height: 2rem;
  place-items: center;
  border-radius: 50%;
  background: var(--tz-text-accent, #047857);
  color: #fff;
  font-size: 0.85rem;
  font-weight: 800;
}

.tire-selection-guide__path-content {
  min-width: 0;
}

.tire-selection-guide__path-title {
  margin: 0.1rem 0 0;
  font-size: 1rem;
  font-weight: 800;
  line-height: 1.4;
}

.tire-selection-guide__description {
  margin: 0.45rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.55;
}

.tire-selection-guide__button {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  width: fit-content;
  max-width: 100%;
  margin-top: 0.8rem;
  padding: 0.48rem 0.7rem;
  border: 1px solid var(--tz-text-accent, #047857);
  border-radius: 999px;
  color: var(--tz-text-accent, #047857);
  font-size: 0.88rem;
  font-weight: 750;
  line-height: 1.35;
  text-decoration: none;
  transition: background-color 0.18s ease, color 0.18s ease;
}

.tire-selection-guide__button:hover,
.tire-selection-guide__button:focus-visible {
  background: var(--tz-text-accent, #047857);
  color: #fff;
}

.tire-selection-guide__button :deep(svg) {
  flex: 0 0 auto;
  width: 0.95rem;
  height: 0.95rem;
}

.tire-selection-guide__installation-callout {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-top: 1rem;
  padding: 1rem 1.1rem;
  border: 1px solid var(--tz-border-subtle, #d8e1e8);
  border-radius: 0.85rem;
  background: var(--tz-card-surface, #fff);
}

.tire-selection-guide__installation-callout-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 800;
  line-height: 1.4;
}

.tire-selection-guide__installation-callout-button {
  flex: 0 0 auto;
  margin-top: 0;
}

.tire-selection-guide__next-checks {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 0.55rem 1rem;
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid var(--tz-border-subtle, #d8e1e8);
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
}

.tire-selection-guide__next-checks-title {
  font-weight: 700;
}

.tire-selection-guide__checklist {
  margin-top: 2rem;
}

.tire-selection-guide__checklist-header {
  margin-bottom: 0.9rem;
  text-align: center;
}

.tire-selection-guide__checklist-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.25rem, 2.8vw, 1.65rem);
  font-weight: 800;
  line-height: 1.25;
}

.tire-selection-guide__checklist-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.75rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.tire-selection-guide__checklist-card {
  display: grid;
  grid-template-columns: 1.7rem minmax(0, 1fr);
  align-content: start;
  gap: 0.6rem;
  min-width: 0;
  padding: 0.9rem;
  border: 1px solid var(--tz-border-subtle, #d8e1e8);
  border-radius: 0.8rem;
  background: var(--tz-card-surface, #fff);
}

.tire-selection-guide__checklist-number {
  display: grid;
  width: 1.7rem;
  height: 1.7rem;
  place-items: center;
  border-radius: 50%;
  background: var(--tz-text-accent, #047857);
  color: #fff;
  font-size: 0.78rem;
  font-weight: 800;
}

.tire-selection-guide__checklist-card h3 {
  margin: 0.1rem 0 0;
  color: var(--tz-text-primary);
  font-size: 0.93rem;
  font-weight: 800;
  line-height: 1.4;
}

.tire-selection-guide__checklist-card p {
  margin: 0.4rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.83rem;
  line-height: 1.5;
}

.tire-selection-guide__checklist-link {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.6rem;
  color: var(--tz-text-accent, #047857);
  font-size: 0.82rem;
  font-weight: 750;
  line-height: 1.35;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.tire-selection-guide__checklist-link :deep(svg) {
  width: 0.85rem;
  height: 0.85rem;
}

.tire-selection-guide__secondary-link {
  color: var(--tz-text-accent, #047857);
  font-weight: 700;
  text-underline-offset: 3px;
}

@media (max-width: 1080px) {
  .tire-selection-guide__paths {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 850px) {
  .tire-selection-guide__paths {
    grid-template-columns: 1fr;
  }

  .tire-selection-guide__path-card {
    padding: 1rem;
  }

  .tire-selection-guide__fit-guidance-trigger {
    display: inline-grid;
  }

  .tire-selection-guide__fit-guidance--inline {
    display: none;
  }

  .tire-selection-guide__path-card:not(.tire-selection-guide__path-card--known-rim) {
    position: relative;
    display: block;
  }

  .tire-selection-guide__path-card > .tire-selection-guide__path-number {
    position: absolute;
    top: 1rem;
    inset-inline-start: 1rem;
  }

  .tire-selection-guide__path-content {
    width: 100%;
  }

  .tire-selection-guide__path-content > .tire-selection-guide__path-title {
    display: flex;
    min-height: 2rem;
    align-items: center;
    margin: 0 0 0.65rem;
    margin-inline-start: 2.75rem;
  }

  .tire-selection-guide__installation-callout {
    display: grid;
    justify-items: start;
  }

  .tire-selection-guide__checklist-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .tire-selection-guide__checklist-card {
    position: relative;
    display: block;
  }

  .tire-selection-guide__checklist-number {
    position: absolute;
    top: 0.9rem;
    inset-inline-start: 0.9rem;
  }

  .tire-selection-guide__checklist-card h3 {
    display: flex;
    min-height: 1.7rem;
    align-items: center;
    margin-inline-start: 2.3rem;
  }
}

@media (max-width: 520px) {
  .tire-selection-guide__checklist-grid {
    grid-template-columns: 1fr;
  }
}

@media (prefers-reduced-motion: reduce) {
  .tire-selection-guide__button {
    transition: none;
  }
}
</style>

<template>
  <div class="freehub-fitment-content space-y-8">
    <section class="freehub-fitment-overview" aria-labelledby="freehub-cassette-fitment-section-title">
      <header class="freehub-fitment-overview__heading">
        <h2 id="freehub-cassette-fitment-section-title" class="freehub-fitment-overview__title">
          {{ t('guidesWheelsetBuyersChooseFreehub.intro.title') }}
        </h2>
        <p class="freehub-fitment-overview__description">
          {{ t('guidesWheelsetBuyersChooseFreehub.intro.body') }}
        </p>
      </header>
      <FreehubGroupsetHelper class="freehub-fitment-overview__finder" />
      <slot name="after-helper" />
    </section>

    <article
      v-for="ecosystem in ecosystems"
      :key="ecosystem.id"
      class="rounded-2xl bg-[var(--tz-card-surface)] shadow-md p-5 md:p-6 hover:translate-y-[-2px] transition-transform duration-300"
    >
      <div
        class="flex items-center gap-3 mb-6 pb-3 border-b"
        :class="ecosystem.borderClass"
      >
        <h3 class="tz-section-title tz-text-primary">{{ ecosystem.title }}</h3>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-6" :class="ecosystem.gridClass">
        <div
          v-for="card in ecosystem.cards"
          :key="card.id"
          class="rounded-xl p-3 border"
          :class="card.surfaceClass"
        >
          <GuideImage
            :src="card.src"
            :alt="t(card.altKey)"
            :zoomOnClick="true"
            :caption="t(card.captionKey)"
            class="rounded-lg mb-2"
          />
          <strong class="block tz-description font-semibold mb-1 text-center" :class="card.accentClass">
            {{ t(card.nameKey) }}
          </strong>
          <p class="tz-caption tz-text-secondary text-center">{{ t(card.bodyKey) }}</p>
        </div>
      </div>

      <div class="tz-surface-panel rounded-xl p-4">
        <h4 class="tz-description font-semibold tz-text-primary mb-3">
          {{ t(ecosystem.cheatsheetTitleKey) }}
        </h4>
        <ul class="space-y-3">
          <li
            v-for="item in ecosystem.cheatsheet"
            :key="item.key"
            class="flex items-start gap-3 tz-description tz-text-secondary"
          >
            <span class="mt-0.5 w-1.5 h-1.5 rounded-full shrink-0" :class="item.dotClass"></span>
            <span>{{ t(item.key) }}</span>
          </li>
        </ul>
      </div>
    </article>

    <div class="pt-6 border-t tz-border-subtle">
      <p class="mb-4 px-2 tz-caption tz-text-secondary">
        {{ `Compatibility rules verified through ${knowledgeAsOf}. This is a versioned knowledge base, not a live manufacturer lookup.` }}
      </p>
      <h3 class="tz-section-title tz-text-primary mb-4 px-2 border-l-4 border-slate-500">
        {{ t('guidesWheelsetBuyersChooseFreehub.reference.standardsTitle') }}
      </h3>
      <div class="overflow-x-auto rounded-xl shadow-md bg-[var(--tz-card-surface)]">
        <table class="min-w-full text-left tz-description tz-text-secondary">
          <thead class="tz-surface-panel font-semibold tz-text-primary tz-caption">
            <tr>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.standardsHeaders.type') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.standardsHeaders.groupsets') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.standardsHeaders.features') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200/50">
            <tr
              v-for="row in standardsRows"
              :key="`${row.type}-${row.groupsets}`"
              class="hover:tz-surface-panel transition-colors"
            >
              <td class="px-4 py-3 font-medium tz-text-primary">{{ row.type }}</td>
              <td class="px-4 py-3">{{ row.groupsets }}</td>
              <td class="px-4 py-3">{{ row.features }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <h3 class="tz-section-title tz-text-primary mt-8 mb-4 px-2 border-l-4 border-slate-500">
        {{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixTitle') }}
      </h3>
      <section
        class="mb-4 rounded-xl border border-slate-200/60 bg-[var(--tz-card-surface)] p-4"
        aria-label="Direct compatibility answers"
      >
        <h4 class="tz-card-title font-semibold tz-text-primary mb-2">
          Direct compatibility answers
        </h4>
        <ul class="space-y-2 tz-description tz-text-secondary">
          <li v-for="row in drivetrainMatrixRows" :key="`${row.anchor}-answer`">
            <span>
              {{ row.directAnswer }}
            </span>
          </li>
        </ul>
      </section>
      <div class="overflow-x-auto rounded-xl shadow-md bg-[var(--tz-card-surface)]">
        <table class="min-w-full text-left tz-description tz-text-secondary">
          <thead class="tz-surface-panel font-semibold tz-text-primary tz-caption">
            <tr>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixHeaders.brand') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixHeaders.freehub') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixHeaders.cassette') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixHeaders.spacer') }}</th>
              <th class="px-4 py-3">{{ t('guidesWheelsetBuyersChooseFreehub.reference.matrixHeaders.mechanicalFact') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200/50">
            <tr
              v-for="row in drivetrainMatrixRows"
              :id="row.anchor"
              :key="row.anchor"
              :data-rule-id="row.ruleId"
              class="hover:tz-surface-panel transition-colors"
            >
              <td class="px-4 py-3 font-medium" :class="brandClass(row.tone)">{{ row.brand }}</td>
              <td class="px-4 py-3">{{ row.freehub }}</td>
              <td class="px-4 py-3">{{ row.cassette }}</td>
              <td class="px-4 py-3" :class="spacerClass(row.spacerTone)">{{ row.spacer }}</td>
              <td class="px-4 py-3">{{ row.mechanical }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { useAsyncData, useHead, useI18n } from '#imports'
import GuideImage from '~/components/GuideImage.vue'
import FreehubGroupsetHelper from '~/components/FreehubGroupsetHelper.vue'
import { useDrivetrainFitmentApi } from '~/composables/useDrivetrainFitmentApi'
import { usePageMessages } from '~/composables/usePageMessages'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import type { DrivetrainCassetteRule } from '~/types/drivetrainFitment'
import {
  localizedFreehubName,
  localizedMechanicalNotes,
  localizedRuleDisplayName,
  localizedRuleHintGroupsets,
  localizedSpacerDescription,
} from '~/utils/drivetrainFitmentLocalization'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import {
  DRIVETRAIN_BRAND_ALIASES,
  DRIVETRAIN_PAGE_LAST_MODIFIED,
  drivetrainDirectAnswer,
  drivetrainRuleAnchor,
} from '~/utils/drivetrainFitmentGEO'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

type EcosystemId = 'shimano' | 'sram' | 'campagnolo'
type Tone = 'shimano' | 'sram' | 'campagnolo' | 'mavic'
type SpacerTone = 'ok' | 'warning'

interface EcosystemCard {
  id: string
  src: string
  altKey: string
  captionKey: string
  nameKey: string
  bodyKey: string
  accentClass: string
  surfaceClass: string
}

interface Ecosystem {
  id: EcosystemId
  title: string
  borderClass: string
  gridClass: string
  cards: EcosystemCard[]
  cheatsheetTitleKey: string
  cheatsheet: { key: string; dotClass: string }[]
}

const { locale, t, tm, rt } = useI18n()
const { canonicalUrl } = useStorefrontSeoLinks()
const { loadPageMessages } = usePageMessages('guidesWheelsetBuyersChooseFreehub')
const { fetchMatrix } = useDrivetrainFitmentApi()

await loadPageMessages(locale.value)

const { data: drivetrainMatrixResponse } = await useAsyncData(
  'drivetrain-fitment-matrix',
  fetchMatrix,
)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const ecosystems = computed<Ecosystem[]>(() => [
  {
    id: 'shimano',
    title: t('guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.title'),
    borderClass: 'border-emerald-200',
    gridClass: 'md:grid-cols-3',
    cards: [
      {
        id: 'micro-spline',
        src: '/public/wheelsetbuyersguide/choose freehub/shimano-micro-spline-11-12-speed-mountain-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.microSpline.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.microSpline.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.microSpline.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.microSpline.body',
        accentClass: 'text-emerald-600',
        surfaceClass: 'bg-emerald-50 border-emerald-200',
      },
      {
        id: 'hg-road',
        src: '/public/wheelsetbuyersguide/choose freehub/shimano-8-9-10-11-speed-road-hyper-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgRoad.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgRoad.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgRoad.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgRoad.body',
        accentClass: 'text-emerald-600',
        surfaceClass: 'bg-emerald-50 border-emerald-200',
      },
      {
        id: 'hg-mountain',
        src: '/public/wheelsetbuyersguide/choose freehub/shimano-8-9-10-11-speed-mountain-hyper-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgMountain.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgMountain.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgMountain.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cards.hgMountain.body',
        accentClass: 'text-emerald-600',
        surfaceClass: 'bg-emerald-50 border-emerald-200',
      },
    ],
    cheatsheetTitleKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cheatsheetTitle',
    cheatsheet: [
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cheatsheet.microSpline',
        dotClass: 'bg-emerald-500',
      },
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.shimano.cheatsheet.hyperglide',
        dotClass: 'bg-emerald-500',
      },
    ],
  },
  {
    id: 'sram',
    title: t('guidesWheelsetBuyersChooseFreehub.ecosystems.sram.title'),
    borderClass: 'border-red-500/10',
    gridClass: 'md:grid-cols-2',
    cards: [
      {
        id: 'xd',
        src: '/public/wheelsetbuyersguide/choose freehub/sram-xd-11-12-speed-mountain-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xd.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xd.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xd.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xd.body',
        accentClass: 'text-red-400',
        surfaceClass: 'bg-red-500/5 border-red-500/10',
      },
      {
        id: 'xdr',
        src: '/public/wheelsetbuyersguide/choose freehub/sram-xdr-road-11-12-speed-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xdr.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xdr.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xdr.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cards.xdr.body',
        accentClass: 'text-red-400',
        surfaceClass: 'bg-red-500/5 border-red-500/10',
      },
    ],
    cheatsheetTitleKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cheatsheetTitle',
    cheatsheet: [
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cheatsheet.xd',
        dotClass: 'bg-red-500',
      },
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.sram.cheatsheet.xdr',
        dotClass: 'bg-red-500',
      },
    ],
  },
  {
    id: 'campagnolo',
    title: t('guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.title'),
    borderClass: 'border-emerald-200',
    gridClass: 'md:grid-cols-2',
    cards: [
      {
        id: 'n3w',
        src: '/public/wheelsetbuyersguide/choose freehub/Campagnolo-8-9-10-11-N3W-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.n3w.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.n3w.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.n3w.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.n3w.body',
        accentClass: 'text-emerald-600',
        surfaceClass: 'bg-emerald-50 border-emerald-200',
      },
      {
        id: 'classic',
        src: '/public/wheelsetbuyersguide/choose freehub/Campagnolo-8-9-10-11-spd-freehub.webp',
        altKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.classic.name',
        captionKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.classic.caption',
        nameKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.classic.name',
        bodyKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cards.classic.body',
        accentClass: 'text-emerald-600',
        surfaceClass: 'bg-emerald-50 border-emerald-200',
      },
    ],
    cheatsheetTitleKey: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cheatsheetTitle',
    cheatsheet: [
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cheatsheet.n3w',
        dotClass: 'bg-emerald-500',
      },
      {
        key: 'guidesWheelsetBuyersChooseFreehub.ecosystems.campagnolo.cheatsheet.classic',
        dotClass: 'bg-emerald-500',
      },
    ],
  },
])

const standardsRows = computed(() => {
  const rows = tm('guidesWheelsetBuyersChooseFreehub.reference.standardsRows') as {
    type: string
    groupsets: string
    features: string
  }[]
  return rows.map(row => ({
    type: rt(row.type),
    groupsets: rt(row.groupsets),
    features: rt(row.features),
  }))
})

const toneForBrand = (brand: string): Tone => {
  const normalized = brand.toLowerCase()
  if (normalized.includes('sram')) return 'sram'
  if (normalized.includes('campagnolo')) return 'campagnolo'
  if (normalized.includes('shimano')) return 'shimano'
  return 'mavic'
}

const drivetrainRules = computed<DrivetrainCassetteRule[]>(() => drivetrainMatrixResponse.value?.data?.rules || [])

const schemaLanguage = computed(() => getStorefrontLocaleLanguageTag(locale.value, 'en-US'))

const matrixApiUrl = computed(() => {
  try {
    const url = new URL(canonicalUrl.value)
    url.pathname = '/api/v1/fitment/drivetrain/matrix'
    url.search = ''
    url.hash = ''
    return url.toString()
  } catch {
    return '/api/v1/fitment/drivetrain/matrix'
  }
})

const knowledgeAsOf = computed(() => drivetrainMatrixResponse.value?.data?.knowledge_as_of || 'unknown')

const drivetrainSchema = computed(() => {
  const rules = drivetrainRules.value
  const version = drivetrainMatrixResponse.value?.data?.rule_version || 'v1.0'
  const verifiedThrough = knowledgeAsOf.value
  const pageUrl = canonicalUrl.value
  const brandEntities = DRIVETRAIN_BRAND_ALIASES.map(brand => ({
    '@type': 'Thing',
    name: brand.name,
    alternateName: [...brand.alternateNames],
  }))
  const ruleEntities = rules.flatMap(rule => rule.fitment_options.map(option => ({
    '@type': 'Dataset',
    '@id': `${pageUrl}#${drivetrainRuleAnchor(rule, option)}`,
    identifier: `${rule.rule_id}:${option.standard}`,
    name: `${rule.brand} ${rule.display_name} -> ${option.standard}`,
  })))

  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'TechArticle',
        '@id': `${pageUrl}#tech-article`,
        url: pageUrl,
        mainEntityOfPage: pageUrl,
        headline: t('guidesWheelsetBuyersChooseFreehub.seo.title'),
        description: t('guidesWheelsetBuyersChooseFreehub.seo.description'),
        proficiencyLevel: 'Expert',
        inLanguage: schemaLanguage.value,
        version,
        keywords: [
          'freehub body compatibility',
          'Shimano HG-11',
          'Micro Spline',
          'SRAM XD',
          'SRAM XDR',
          'Campagnolo N3W',
          '1.85 mm spacer',
          ...DRIVETRAIN_BRAND_ALIASES.flatMap(brand => [brand.name, ...brand.alternateNames]),
        ],
        dateModified: DRIVETRAIN_PAGE_LAST_MODIFIED,
        about: brandEntities,
        additionalProperty: [
          { '@type': 'PropertyValue', name: 'knowledge_as_of', value: verifiedThrough },
          { '@type': 'PropertyValue', name: 'rule_version', value: version },
        ],
      },
      {
        '@type': 'HowTo',
        '@id': `${pageUrl}#installation-howto`,
        name: t('guidesWheelsetBuyersChooseFreehub.seo.howToName'),
        inLanguage: schemaLanguage.value,
        step: [
          {
            '@type': 'HowToStep',
            name: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep1Name'),
            text: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep1Text'),
          },
          {
            '@type': 'HowToStep',
            name: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep2Name'),
            text: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep2Text'),
          },
          {
            '@type': 'HowToStep',
            name: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep3Name'),
            text: t('guidesWheelsetBuyersChooseFreehub.seo.howToStep3Text'),
          },
        ],
      },
      {
        '@type': 'Dataset',
        '@id': `${pageUrl}#drivetrain-dataset`,
        url: pageUrl,
        name: 'Bicycle Freehub & Cassette Mechanical Compatibility Matrix',
        description: t('guidesWheelsetBuyersChooseFreehub.seo.datasetDescription', { count: rules.length }),
        version,
        inLanguage: schemaLanguage.value,
        measurementTechnique: 'Manufacturer compatibility specifications and cassette cog geometry',
        variableMeasured: ['freehub standard', 'minimum cassette cog teeth', 'spacer requirement', 'mechanical interference rule'],
        numberOfItems: rules.length,
        dateModified: DRIVETRAIN_PAGE_LAST_MODIFIED,
        temporalCoverage: verifiedThrough,
        hasPart: ruleEntities,
        distribution: [{
          '@type': 'DataDownload',
          contentUrl: matrixApiUrl.value,
          encodingFormat: 'application/json',
        }],
      },
    ],
  }
})

useHead(() => ({
  script: [createSeoJsonLdScript(drivetrainSchema.value)],
}))

const drivetrainMatrixRows = computed(() => drivetrainRules.value.flatMap(rule => rule.fitment_options.map(option => {
  const cassette = `${localizedRuleDisplayName(rule, locale.value)} (${localizedRuleHintGroupsets(rule, locale.value)})`
  const freehub = localizedFreehubName(option, locale.value)
  const spacer = localizedSpacerDescription(option.spacer, locale.value)
  const mechanical = localizedMechanicalNotes(rule, locale.value)
  return {
    ruleId: rule.rule_id,
    anchor: drivetrainRuleAnchor(rule, option),
    brand: rule.brand,
    freehub,
    cassette,
    spacer,
    mechanical,
    directAnswer: drivetrainDirectAnswer({ rule, option, cassette, freehub, mechanical }),
    tone: toneForBrand(rule.brand),
    spacerTone: option.spacer.required ? 'warning' as SpacerTone : 'ok' as SpacerTone,
  }
})))

const brandClass = (tone: Tone) => ({
  shimano: 'text-emerald-600',
  sram: 'text-red-400',
  campagnolo: 'text-emerald-600',
  mavic: 'text-yellow-400',
}[tone])

const spacerClass = (tone: SpacerTone) => (
  tone === 'warning' ? 'text-amber-400' : 'text-emerald-600'
)
</script>

<style scoped>
.freehub-fitment-content {
  min-width: 0;
  font-size: var(--tz-type-description);
  line-height: 1.58;
}

.freehub-fitment-content :deep(.guide-image__caption) {
  font-size: var(--tz-type-caption);
  line-height: 1.5;
}

.freehub-fitment-overview {
  display: grid;
  gap: 1.25rem;
  min-width: 0;
  border-top: 3px solid #64748b;
  border-radius: 1rem;
  padding: clamp(1rem, 2vw, 2rem);
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  font-size: var(--tz-type-description);
  line-height: 1.58;
  text-align: start;
  box-shadow: 0 2px 8px rgb(15 23 42 / 0.06);
}

.freehub-fitment-overview__heading,
.freehub-fitment-overview__finder {
  width: 100%;
  min-width: 0;
  margin: 0 auto;
}

.freehub-fitment-overview__title {
  margin: 0 0 0.5rem;
  font-size: var(--tz-type-section-title);
  font-weight: 600;
  line-height: 1.35;
}

.freehub-fitment-overview__description {
  margin: 0;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-description);
  line-height: 1.58;
  text-align: start;
}

@media (max-width: 639px) {
  .freehub-fitment-overview__description {
    display: none;
  }
}

.freehub-fitment-overview__finder {
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.75rem;
  padding: clamp(1rem, 1.5vw, 1.5rem);
  font-size: var(--tz-type-description);
  text-align: start;
  box-shadow: none;
}

.freehub-fitment-overview__finder :deep(p) {
  text-align: start;
}

.freehub-fitment-overview__finder :deep(> h3) {
  margin-bottom: 0.5rem;
  color: var(--tz-text-primary);
  font-size: var(--tz-type-card-title);
  font-weight: 600;
  line-height: 1.35;
}

.freehub-fitment-overview__finder :deep(> p) {
  margin-bottom: 1rem;
  font-size: var(--tz-type-description);
  line-height: 1.58;
}

.freehub-fitment-overview__finder :deep(label) {
  font-size: var(--tz-type-caption);
  font-weight: 500;
  line-height: 1.5;
}

.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__status p),
.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__result-copy .tz-caption),
.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__fact-callout),
.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__fact-copy) {
  font-size: var(--tz-type-caption);
  line-height: 1.5;
}

.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__status .tz-text-muted),
.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__result-copy .tz-text-muted) {
  color: var(--tz-text-secondary);
}

.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__fact-heading h4) {
  font-size: var(--tz-type-description);
  line-height: 1.5;
}

.freehub-fitment-overview__finder :deep(.freehub-groupset-helper__fact-label) {
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-micro-label);
  line-height: 1.5;
}
</style>

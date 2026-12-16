<template>
  <main class="min-h-[100dvh] tz-text-primary">
    <div class="site-header-layout-spacer" aria-hidden="true"></div>
    <HomeHero />

    <div class="lg:mt-4">
      <HomeDeferredSection
        min-height="8rem"
        module-id="components/home/HomeRideCategoryStrip.vue"
        show-mobile-category-card-swipe-peek
        :loader="loadHomeRideCategoryStrip"
        :root-margin="sectionMountRootMargin"
      />
    </div>

    <HomeDeferredSection
      min-height="26rem"
      module-id="components/home/HomeMainProductCategories.vue"
      section-anchor-id="home-main-product-categories"
      show-mobile-category-card-swipe-peek
      :loader="loadHomeMainProductCategories"
      :root-margin="sectionMountRootMargin"
      paginate-cards
    />

    <HomeDeferredSection
      min-height="18rem"
      module-id="components/home/HomeInteractiveToolsCarousel.vue"
      :loader="loadHomeInteractiveToolsCarousel"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="14rem"
      module-id="components/home/HomeStorePicksGuide.vue"
      :loader="loadHomeStorePicksGuide"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="26rem"
      module-id="components/home/HomePurchasePath.vue"
      section-anchor-id="home-buying-path"
      :loader="loadHomePurchasePath"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="46rem"
      module-id="components/home/HomeWheelsetStandardsAndBrandPhotos.vue"
      :loader="loadHomeWheelsetStandardsAndBrandPhotos"
      :root-margin="sectionMountRootMargin"
    >
      <template #placeholder>
        <HomeWheelsetStandardsAndBrandPhotosSkeleton />
      </template>
    </HomeDeferredSection>

    <HomeDeferredSection
      min-height="33rem"
      module-id="components/home/HomeShopWithConfidence.vue"
      :loader="loadHomeShopWithConfidence"
      :root-margin="sectionMountRootMargin"
    />

    <HomeDeferredSection
      min-height="30rem"
      module-id="components/home/HomeFeaturesTabs.vue"
      :loader="loadHomeFeaturesTabs"
      :root-margin="sectionMountRootMargin"
    />

    <div class="page-content-shell my-6 lg:my-8">
      <StorefrontPageShareToolbar />
    </div>

    <!-- FAQ Preview Section -->
    <div>
      <div class="page-content-shell">
        <HomeDeferredSection
          min-height="23rem"
          module-id="components/HomeFaqPreview.vue"
          :loader="loadHomeFaqPreview"
          :root-margin="sectionMountRootMargin"
          :max-pages="4"
          :max-items="3"
          wide
          fluid
        />
      </div>
    </div>

    <HomeDeferredSection
      min-height="23rem"
      module-id="components/home/HomeFinalCta.vue"
      :loader="loadHomeFinalCta"
      :root-margin="sectionMountRootMargin"
    />
  </main>
</template>

<script setup lang="ts">
import { onMounted, type Component } from 'vue'
import StorefrontPageShareToolbar from '~/components/StorefrontPageShareToolbar.vue'
import HomeDeferredSection from '~/components/home/HomeDeferredSection.vue'
import HomeWheelsetStandardsAndBrandPhotosSkeleton from '~/components/home/HomeWheelsetStandardsAndBrandPhotosSkeleton.vue'
import HomeHero from '~/components/home/HomeHero.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { STOREFRONT_NEAR_FOLD_HYDRATION_OPTIONS } from '~/utils/storefrontLoadingPolicy'

type DeferredHomeSectionLoader = () => Promise<{ default: Component }>

const sectionMountRootMargin = STOREFRONT_NEAR_FOLD_HYDRATION_OPTIONS.rootMargin
const loadHomeRideCategoryStrip: DeferredHomeSectionLoader = () => import('~/components/home/HomeRideCategoryStrip.vue')
const loadHomeMainProductCategories: DeferredHomeSectionLoader = () => import('~/components/home/HomeMainProductCategories.vue')
const loadHomeInteractiveToolsCarousel: DeferredHomeSectionLoader = () => import('~/components/home/HomeInteractiveToolsCarousel.vue')
const loadHomeStorePicksGuide: DeferredHomeSectionLoader = () => import('~/components/home/HomeStorePicksGuide.vue')
const loadHomePurchasePath: DeferredHomeSectionLoader = () => import('~/components/home/HomePurchasePath.vue')
const loadHomeWheelsetStandardsAndBrandPhotos: DeferredHomeSectionLoader = () => import('~/components/home/HomeWheelsetStandardsAndBrandPhotos.vue')
const loadHomeShopWithConfidence: DeferredHomeSectionLoader = () => import('~/components/home/HomeShopWithConfidence.vue')
const loadHomeFeaturesTabs: DeferredHomeSectionLoader = () => import('~/components/home/HomeFeaturesTabs.vue')
const loadHomeFaqPreview: DeferredHomeSectionLoader = () => import('~/components/HomeFaqPreview.vue')
const loadHomeFinalCta: DeferredHomeSectionLoader = () => import('~/components/home/HomeFinalCta.vue')

const homepageLegacySectionHashes = new Set(['#home-buying-path'])

onMounted(() => {
  if (!homepageLegacySectionHashes.has(window.location.hash)) return

  window.history.replaceState(
    window.history.state,
    '',
    `${window.location.pathname}${window.location.search}`,
  )

  requestAnimationFrame(() => {
    window.scrollTo({ top: 0, left: 0, behavior: 'auto' })
  })
})

const { locale } = useI18n()
await usePageMessages('home').loadPageMessages(locale.value)
</script>

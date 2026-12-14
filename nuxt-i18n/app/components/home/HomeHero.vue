<template>
  <section class="home-hero bg-transparent tz-text-primary">
    <div class="page-content-shell px-0 md:px-4 pb-6 pt-1 sm:pt-2 lg:pb-4 lg:pt-3">
      <div class="flex flex-col items-center text-center">
        <div class="home-hero__content mt-3 grid w-full gap-7 sm:mt-5 lg:mt-2 lg:grid-cols-[minmax(0,3fr)_minmax(0,7fr)] lg:items-center lg:gap-12">
          <div class="home-hero__copy flex flex-col items-center px-2 text-center lg:h-full lg:justify-center lg:items-start lg:px-0 lg:text-left">
            <div class="mb-4 flex items-center justify-center gap-2.5 text-base font-medium leading-tight tz-text-primary sm:gap-3 sm:text-lg lg:justify-start">
              <span class="welcome-hand-wave inline-flex shrink-0" aria-hidden="true">
                <Icon
                  name="lucide:hand"
                  class="h-7 w-7 text-[#059669] sm:h-8 sm:w-8"
                />
              </span>
              <span>{{ welcomeText }}</span>
            </div>
            <h1 class="text-xl font-semibold leading-[1.05] tracking-tight sm:text-3xl lg:text-4xl">
              <template v-if="heroTitle.accent">
                {{ heroTitle.before }}<span class="text-[#059669]">{{ heroTitle.accent }}</span>{{ heroTitle.after }}
              </template>
              <template v-else>
                {{ heroTitle.full }}
              </template>
            </h1>
            <p class="home-hero__subtitle mt-3 max-w-2xl text-sm leading-relaxed tz-text-secondary sm:text-lg">
              {{ t('home.hero.subtitle') }}
            </p>

            <div class="home-hero__actions mt-5 flex w-full flex-row items-center justify-center gap-2 sm:w-auto sm:gap-3 lg:justify-start">
              <NuxtLink
                :to="`${localePath('/guides/wheelset-buyers')}#wheelset-guide-navigation`"
                class="premium-button premium-button--active home-hero__cta inline-flex min-w-0 flex-1 items-center justify-center sm:w-auto sm:flex-none"
                @click.capture="scrollToHomepageSectionFromHeroLink($event, 'home-buying-path')"
              >
                <Icon name="lucide:route" class="mr-2 h-4 w-4" aria-hidden="true" />
                {{ t('home.hero.cta.findWheelset') }}
              </NuxtLink>
              <NuxtLink
                :to="`${localePath('/shop/flagship-products/carbon-wheelset')}#shop-category-products`"
                class="premium-button home-hero__cta inline-flex min-w-0 flex-1 items-center justify-center sm:w-auto sm:flex-none"
              >
                <Icon name="lucide:shopping-bag" class="mr-2 h-4 w-4" aria-hidden="true" />
                {{ t('home.hero.cta.shopBestSellers') }}
              </NuxtLink>
            </div>
          </div>

          <div class="home-hero__media relative w-full lg:justify-self-stretch">
            <HomeHeroVisualShowcaseDesktopCollage
              v-if="showDesktopHero"
              :items="homeHeroVisualShowcaseItems"
              :ariaLabel="t('home.hero.stackAriaLabel')"
            />
            <HomeHeroVisualShowcaseMobilePairGallery
              v-else
              :items="homeHeroVisualShowcaseItems"
              :ariaLabel="t('home.hero.stackAriaLabel')"
            />
            <StorefrontDataNotice
              v-if="heroVisualNotice"
              class="home-hero__visual-notice"
              :tone="heroVisualNotice.tone"
              :title="heroVisualNotice.title"
              :description="heroVisualNotice.description"
              :role="heroVisualNotice.role"
              compact
            >
              <template v-if="showHeroVisualRetry" #actions>
                <button
                  type="button"
                  class="storefront-data-notice-action"
                  :disabled="homeHeroVisualShowcasePending"
                  @click="retryHomeHeroVisualShowcase"
                >
                  <Icon name="lucide:refresh-cw" aria-hidden="true" />
                  {{ t('common.retry') }}
                </button>
              </template>
            </StorefrontDataNotice>
          </div>
        </div>

      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, useI18n, useLocalePath, useRequestHeaders, useState } from '#imports'
import StorefrontDataNotice from '~/components/StorefrontDataNotice.vue'
import HomeHeroVisualShowcaseDesktopCollage from '~/components/home/HomeHeroVisualShowcaseDesktopCollage.vue'
import HomeHeroVisualShowcaseMobilePairGallery from '~/components/home/HomeHeroVisualShowcaseMobilePairGallery.vue'
import { useHomeHeroVisualShowcase } from '~/composables/useHomeHeroVisualShowcase'
import { isStorefrontMobileUserAgent } from '~/utils/storefrontLoadingPolicy'

const { t } = useI18n()
const localePath = useLocalePath()
const {
  homeHeroVisualShowcaseItems,
  homeHeroVisualShowcaseSource,
  homeHeroVisualShowcasePending,
  refreshHomeHeroVisualShowcase,
} = await useHomeHeroVisualShowcase()
const showDesktopHero = useState(
  'home-hero-show-desktop',
  () => !isStorefrontMobileUserAgent(useRequestHeaders(['user-agent'])['user-agent']),
)

const welcomeText = computed(() => {
  const translated = t('home.hero.welcome')
  return translated === 'home.hero.welcome' ? 'WELCOME!' : translated
})

const heroTitle = computed(() => {
  const full = t('home.hero.title')
  const accent = 'Factory-Direct'
  const accentIndex = full.indexOf(accent)

  if (accentIndex === -1) {
    return { full, before: '', accent: '', after: '' }
  }

  return {
    full,
    before: full.slice(0, accentIndex),
    accent,
    after: full.slice(accentIndex + accent.length),
  }
})

const scrollToHomepageSectionFromHeroLink = (event: MouseEvent, targetId: string) => {
  if (!import.meta.client || event.defaultPrevented || event.button !== 0
    || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return

  const targetSection = document.getElementById(targetId)
  if (!targetSection) return

  // Handle the local scroll before NuxtLink's navigation, keeping the href
  // available for crawlers, modified clicks, and navigation without JavaScript.
  event.preventDefault()
  targetSection.scrollIntoView({
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    block: 'start',
  })
}

const heroVisualNotice = computed(() => {
  switch (homeHeroVisualShowcaseSource.value) {
    case 'loading':
      return {
        tone: 'empty' as const,
        role: 'status' as const,
        title: t('storefrontDataNotice.hero.loading.title'),
        description: t('storefrontDataNotice.hero.loading.description'),
      }
    case 'error':
      return {
        tone: 'error' as const,
        role: 'alert' as const,
        title: t('storefrontDataNotice.hero.error.title'),
        description: t('storefrontDataNotice.hero.error.description'),
      }
    default:
      return null
  }
})

const showHeroVisualRetry = computed(() => homeHeroVisualShowcaseSource.value === 'error')

const retryHomeHeroVisualShowcase = () => {
  void refreshHomeHeroVisualShowcase()
}
</script>

<style scoped>
.home-hero__visual-notice {
  margin-top: 0.7rem;
}

.home-hero__cta {
  padding-inline: 0.85rem;
  white-space: nowrap;
}

@media (max-width: 380px) {
  .home-hero__cta {
    font-size: 14px;
    padding-inline: 0.65rem;
  }

  .home-hero__cta :deep(svg) {
    width: 0.9rem;
    height: 0.9rem;
    margin-right: 0.35rem;
  }
}

@media (max-width: 1023px) {
  .home-hero__actions {
    min-height: 3.25rem;
    padding: 0.25rem;
    border-radius: 999px;
    background: color-mix(in srgb, var(--tz-text-primary) 4%, transparent);
  }

  .home-hero__cta {
    min-height: 2.75rem;
  }
}

@media (max-width: 767px) {
  .home-hero__actions {
    width: 100%;
    min-height: 0;
    flex-direction: column;
    align-items: stretch;
    gap: 0.5rem;
    border-radius: 1rem;
  }

  .home-hero__cta {
    width: 100%;
    min-width: 0;
    flex: 0 0 auto;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .home-hero__subtitle {
    display: none;
  }
}

@media (max-width: 1023px) {
  .home-hero__content,
  .home-hero__media {
    min-width: 0;
    max-width: 100%;
  }

  .home-hero__media {
    overflow-x: clip;
    overflow-y: visible;
  }
}

@media (min-width: 640px) {
  .home-hero__cta {
    padding-inline: 1.25rem;
  }
}

@keyframes welcome-hand-wave {
  0%,
  72%,
  100% {
    transform: rotate(0deg);
  }

  76% {
    transform: rotate(12deg);
  }

  80% {
    transform: rotate(-8deg);
  }

  84% {
    transform: rotate(10deg);
  }

  88% {
    transform: rotate(-4deg);
  }

  92% {
    transform: rotate(0deg);
  }
}

.welcome-hand-wave {
  transform-origin: 70% 90%;
  animation: welcome-hand-wave 4.5s ease-in-out infinite;
}

@media (prefers-reduced-motion: reduce) {
  .welcome-hand-wave {
    animation: none;
  }
}
</style>

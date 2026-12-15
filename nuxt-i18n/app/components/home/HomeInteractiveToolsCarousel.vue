<template>
  <section class="home-interactive-tools" :aria-labelledby="toolsHeadingId">
    <div class="page-content-shell px-0 md:px-6">
      <div class="home-interactive-tools__header">
        <h2 id="home-interactive-tools-heading" class="home-interactive-tools__heading">
          <Icon name="lucide:star" aria-hidden="true" />
          {{ t('toolsNavigation.label', 'Tools') }}
        </h2>

        <div class="home-interactive-tools__actions">
          <NuxtLink class="home-interactive-tools__view-all" :to="localePath('/tools')">
            {{ t('common.viewAll', 'View all') }}
            <Icon name="lucide:arrow-up-right" aria-hidden="true" />
          </NuxtLink>

          <button
            type="button"
            class="home-interactive-tools__scroll-button"
            :disabled="!canScrollToPreviousTools"
            :aria-label="t('common.previous', 'Previous')"
            @click="scrollToolCards(-1)"
          >
            <Icon name="lucide:chevron-left" aria-hidden="true" />
          </button>
          <button
            type="button"
            class="home-interactive-tools__scroll-button"
            :disabled="!canScrollToNextTools"
            :aria-label="t('common.next', 'Next')"
            @click="scrollToolCards(1)"
          >
            <Icon name="lucide:chevron-right" aria-hidden="true" />
          </button>
        </div>
      </div>

      <nav
        ref="toolCardRail"
        class="home-interactive-tools__rail"
        :aria-label="t('toolsNavigation.label', 'Tools')"
        @scroll.passive="updateToolScrollControls"
      >
        <NuxtLink
          v-for="card in toolCards"
          :key="card.id"
          class="home-interactive-tools__card"
          :to="localePath(card.to)"
        >
          <span class="home-interactive-tools__card-image" aria-hidden="true">
            <img
              v-if="getToolCardImageUrl(card)"
              class="home-interactive-tools__card-image-file"
              :src="getToolCardImageUrl(card)"
              alt=""
              loading="lazy"
              decoding="async"
            />
            <span v-else class="home-interactive-tools__card-image-placeholder">
              <Icon :name="card.icon" aria-hidden="true" />
            </span>
          </span>

          <span class="home-interactive-tools__card-title">
            {{ getToolCardTitle(card) }}
          </span>
          <Icon
            class="home-interactive-tools__card-arrow"
            name="lucide:arrow-up-right"
            aria-hidden="true"
          />
        </NuxtLink>
      </nav>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import type { PrimaryMegaNavCard } from '~/utils/primaryMegaNav'
import { primaryMegaNavSections } from '~/utils/primaryMegaNav'

const { t, te, locale } = useI18n()
const localePath = useLocalePath()
const toolCardRail = ref<HTMLElement | null>(null)
const canScrollToPreviousTools = ref(false)
const canScrollToNextTools = ref(true)
const toolsHeadingId = 'home-interactive-tools-heading'

const toolCards = computed(() => (
  primaryMegaNavSections.find(section => section.id === 'tools')?.cards ?? []
))

const toolCardImageAssets = import.meta.glob<string>(
  '../../assets/images/tools/*/*.webp',
  { eager: true, query: '?url', import: 'default' },
)

const toolCardImageUrlsByRoute = new Map(
  Object.entries(toolCardImageAssets).flatMap(([assetPath, imageUrl]) => {
    const imagePathParts = assetPath.match(/\/tools\/([^/]+)\/([^/]+)\.webp$/)
    const routeFolder = imagePathParts?.[1]
    const imageFileName = imagePathParts?.[2]
    return routeFolder && routeFolder === imageFileName
      ? [[routeFolder, imageUrl] as const]
      : []
  }),
)

const getToolCardTitle = (card: PrimaryMegaNavCard) => (
  te(card.labelKey) ? t(card.labelKey) : card.labelFallback
)

const getToolCardImageUrl = (card: PrimaryMegaNavCard) => {
  const routeFolder = card.to === '/tools'
    ? 'overview'
    : card.to.replace(/^\/tools\//, '').split('/')[0]
  if (!routeFolder) return undefined

  return toolCardImageUrlsByRoute.get(routeFolder)
}

const updateToolScrollControls = () => {
  const rail = toolCardRail.value
  if (!rail) return

  const maximumScrollLeft = rail.scrollWidth - rail.clientWidth
  canScrollToPreviousTools.value = rail.scrollLeft > 1
  canScrollToNextTools.value = rail.scrollLeft < maximumScrollLeft - 1
}

const scrollToolCards = (direction: -1 | 1) => {
  const rail = toolCardRail.value
  if (!rail) return

  rail.scrollBy({
    left: direction * rail.clientWidth,
    behavior: 'auto',
  })
}

onMounted(() => {
  void nextTick(updateToolScrollControls)
})

watch(locale, () => {
  void nextTick(updateToolScrollControls)
})
</script>

<style scoped>
.home-interactive-tools {
  padding-block: 1.5rem;
  color: var(--tz-text-primary);
}

.home-interactive-tools__header {
  display: grid;
  min-height: 2.75rem;
  align-items: center;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 1rem;
  margin-block-end: 0.875rem;
}

.home-interactive-tools__heading {
  grid-column: 2;
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  margin: 0;
  border: 1px solid rgb(5 150 105 / 0.3);
  border-radius: 999px;
  padding: 0.25rem 0.75rem;
  background: rgb(5 150 105 / 0.1);
  color: var(--tz-site-accent);
  font-size: 0.875rem;
  font-weight: 600;
  letter-spacing: 0.16em;
  line-height: 1.25;
  text-transform: uppercase;
}

.home-interactive-tools__heading :deep(svg) {
  width: 0.875rem;
  height: 0.875rem;
}

.home-interactive-tools__actions {
  display: flex;
  grid-column: 3;
  justify-self: end;
  align-items: center;
  gap: 0.5rem;
}

.home-interactive-tools__view-all {
  display: inline-flex;
  min-height: 2.5rem;
  align-items: center;
  gap: 0.25rem;
  margin-inline-end: 0.25rem;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  font-weight: 700;
  text-decoration: none;
  white-space: nowrap;
}

.home-interactive-tools__view-all:hover {
  color: var(--tz-site-accent);
}

.home-interactive-tools__view-all :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.home-interactive-tools__scroll-button {
  display: inline-flex;
  width: 2.5rem;
  height: 2.5rem;
  flex: 0 0 2.5rem;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 999px;
  background: var(--tz-card-surface);
  color: var(--tz-text-muted);
  cursor: pointer;
}

.home-interactive-tools__scroll-button:not(:disabled) {
  border-color: var(--tz-action-primary);
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground, #ffffff);
}

.home-interactive-tools__scroll-button:hover:not(:disabled) {
  border-color: var(--tz-action-primary-hover);
  background: var(--tz-action-primary-hover);
}

.home-interactive-tools__scroll-button:focus-visible,
.home-interactive-tools__view-all:focus-visible,
.home-interactive-tools__card:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 72%, transparent);
  outline-offset: 2px;
}

.home-interactive-tools__scroll-button:disabled {
  cursor: default;
  background: var(--tz-card-surface);
  color: var(--tz-text-muted);
}

.home-interactive-tools__scroll-button :deep(svg) {
  width: 1.125rem;
  height: 1.125rem;
}

.home-interactive-tools__rail {
  --home-interactive-tools-gap: 0.875rem;

  display: grid;
  grid-auto-columns: calc((100% - 5 * var(--home-interactive-tools-gap)) / 6);
  grid-auto-flow: column;
  grid-template-rows: minmax(0, 1fr);
  gap: var(--home-interactive-tools-gap);
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scroll-behavior: smooth;
  scroll-snap-type: x mandatory;
  scrollbar-width: none;
  touch-action: pan-x pan-y;
  -webkit-overflow-scrolling: touch;
}

.home-interactive-tools__rail::-webkit-scrollbar {
  display: none;
}

.home-interactive-tools__card {
  position: relative;
  display: flex;
  min-width: 0;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1rem;
  background: var(--tz-card-surface);
  color: inherit;
  text-decoration: none;
  box-shadow: 0 2px 8px -5px rgb(20 32 43 / 0.24);
  scroll-snap-align: start;
  transition:
    border-color 180ms ease,
    box-shadow 180ms ease,
    transform 180ms ease;
}

.home-interactive-tools__card:hover {
  border-color: color-mix(in srgb, var(--tz-site-accent) 52%, var(--tz-border-subtle));
  box-shadow: 0 10px 24px -16px rgb(20 32 43 / 0.42);
  transform: translateY(-2px);
}

.home-interactive-tools__card-image {
  display: flex;
  width: 100%;
  aspect-ratio: 16 / 9;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: var(--tz-surface-subtle);
}

.home-interactive-tools__card-image-file {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.home-interactive-tools__card-image-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  color: var(--tz-site-accent);
}

.home-interactive-tools__card-image-placeholder :deep(svg) {
  width: 2.25rem;
  height: 2.25rem;
}

.home-interactive-tools__card-title {
  display: -webkit-box;
  min-height: 3.6em;
  flex: 1 1 auto;
  overflow: hidden;
  padding: 0.625rem 2.25rem 0.625rem 0.75rem;
  color: var(--tz-text-primary);
  font-size: clamp(0.8125rem, 0.95vw, 1rem);
  font-weight: 750;
  line-height: 1.35;
  overflow-wrap: anywhere;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.home-interactive-tools__card-arrow {
  position: absolute;
  right: 0.625rem;
  bottom: 0.75rem;
  width: 1rem;
  height: 1rem;
  color: var(--tz-text-muted);
}

@media (min-width: 768px) and (max-width: 1023px) {
  .home-interactive-tools__rail {
    grid-auto-columns: calc((100% - 3 * var(--home-interactive-tools-gap)) / 4);
  }
}

@media (min-width: 1024px) {
  .home-interactive-tools {
    padding-block: 2rem;
  }
}

@media (max-width: 767px) {
  .home-interactive-tools {
    padding-block: 1.5rem;
  }

  .home-interactive-tools__header {
    grid-template-columns: minmax(0, 1fr);
    gap: 0.5rem;
    margin-block-end: 0.75rem;
  }

  .home-interactive-tools__heading,
  .home-interactive-tools__actions {
    grid-column: 1;
  }

  .home-interactive-tools__actions {
    justify-self: end;
  }

  .home-interactive-tools__actions {
    gap: 0.375rem;
  }

  .home-interactive-tools__view-all {
    min-height: 2.25rem;
    margin-inline-end: 0;
    font-size: 0.8125rem;
  }

  .home-interactive-tools__scroll-button {
    width: 2.25rem;
    height: 2.25rem;
    flex-basis: 2.25rem;
  }

  .home-interactive-tools__rail {
    --home-interactive-tools-gap: 0.625rem;

    grid-auto-columns: 100%;
    grid-template-rows: repeat(2, minmax(0, 1fr));
  }

  .home-interactive-tools__card-title {
    min-height: 3.4em;
    padding: 0.5rem 2rem 0.5rem 0.625rem;
    font-size: 0.8125rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .home-interactive-tools__rail {
    scroll-behavior: auto;
  }

  .home-interactive-tools__card {
    transition: none;
  }
}
</style>

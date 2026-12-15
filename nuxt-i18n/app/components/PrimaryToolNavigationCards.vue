<template>
  <nav
    class="primary-tool-navigation-card-grid"
    :class="{ 'primary-tool-navigation-card-grid--compact': props.compact }"
    :aria-label="t('toolsNavigation.label', 'Tools')"
  >
    <NuxtLink
      v-for="card in props.cards"
      :key="card.id"
      class="primary-tool-navigation-card"
      :to="localePath(card.to)"
      @click="emit('navigate')"
    >
      <span class="primary-tool-navigation-card__image" aria-hidden="true">
        <img
          v-if="toolCardImageUrl(card)"
          class="primary-tool-navigation-card__image-file"
          :src="toolCardImageUrl(card)"
          alt=""
          loading="lazy"
          decoding="async"
        />
        <span v-else class="primary-tool-navigation-card__image-placeholder">
          <Icon :name="card.icon" />
        </span>
      </span>

      <span class="primary-tool-navigation-card__body">
        <span class="primary-tool-navigation-card__title">{{ toolCardTitle(card) }}</span>
        <span class="primary-tool-navigation-card__arrow" aria-hidden="true">
          <Icon name="lucide:arrow-up-right" />
        </span>
      </span>
    </NuxtLink>
  </nav>
</template>

<script setup lang="ts">
import { useI18n, useLocalePath } from '#imports'
import type { PrimaryMegaNavCard } from '~/utils/primaryMegaNav'

const props = withDefaults(defineProps<{
  cards: PrimaryMegaNavCard[]
  compact?: boolean
}>(), {
  compact: false,
})

const emit = defineEmits<{
  navigate: []
}>()

const { t, te } = useI18n()
const localePath = useLocalePath()

const toolCardImageAssets = import.meta.glob<string>(
  '../assets/images/tools/*/*.webp',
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

const toolCardTitle = (card: PrimaryMegaNavCard) => (
  te(card.labelKey) ? t(card.labelKey) : card.labelFallback
)

const toolCardImageUrl = (card: PrimaryMegaNavCard) => {
  const routeFolder = card.to === '/tools'
    ? 'overview'
    : card.to.replace(/^\/tools\//, '').split('/')[0]
  if (!routeFolder) return undefined

  return toolCardImageUrlsByRoute.get(routeFolder)
}
</script>

<style scoped>
.primary-tool-navigation-card-grid {
  display: grid;
  width: 100%;
  max-width: 1680px;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  align-items: stretch;
  align-content: start;
  gap: 14px;
  margin-inline: auto;
}

.primary-tool-navigation-card {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-self: stretch;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 14px;
  background: var(--tz-card-surface);
  color: inherit;
  text-decoration: none;
  box-shadow: 0 2px 8px -5px rgba(20, 32, 43, 0.24);
  transition:
    border-color 0.18s ease,
    box-shadow 0.18s ease,
    transform 0.18s ease;
}

.primary-tool-navigation-card:hover {
  border-color: color-mix(in srgb, var(--tz-site-accent) 52%, var(--tz-border-subtle));
  box-shadow: 0 10px 24px -16px rgba(20, 32, 43, 0.42);
  transform: translateY(-2px);
}

.primary-tool-navigation-card:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 72%, transparent);
  outline-offset: 2px;
}

.primary-tool-navigation-card__image {
  display: flex;
  width: 100%;
  aspect-ratio: 16 / 9;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: var(--tz-surface-subtle);
}

.primary-tool-navigation-card__image-file {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.primary-tool-navigation-card__image-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--tz-surface-subtle), var(--tz-card-surface));
  color: var(--tz-site-accent);
}

.primary-tool-navigation-card__image-placeholder :deep(svg) {
  width: 2.25rem;
  height: 2.25rem;
  stroke-width: 1.7;
}

.primary-tool-navigation-card__body {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.25rem;
  padding: 10px 8px 10px 12px;
}

.primary-tool-navigation-card__title {
  min-width: 0;
  color: var(--tz-text-primary);
  font-size: clamp(0.875rem, 0.95vw, 1rem);
  font-weight: 800;
  line-height: 1.35;
  overflow-wrap: anywhere;
}

.primary-tool-navigation-card__arrow {
  display: inline-flex;
  width: 24px;
  height: 24px;
  flex: 0 0 24px;
  align-items: center;
  justify-content: center;
  color: var(--tz-text-muted);
}

.primary-tool-navigation-card__arrow :deep(svg) {
  width: 16px;
  height: 16px;
}

@media (max-width: 1279px) {
  .primary-tool-navigation-card-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }
}

@media (max-width: 767px) {
  .primary-tool-navigation-card-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 9px;
  }

  .primary-tool-navigation-card-grid--compact {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 9px;
  }

  .primary-tool-navigation-card__body {
    padding: 8px 6px 8px 9px;
  }

  .primary-tool-navigation-card__title {
    font-size: 0.875rem;
  }

  .primary-tool-navigation-card__arrow {
    width: 22px;
    height: 22px;
    flex-basis: 22px;
  }
}

.primary-tool-navigation-card-grid--compact {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px;
}
</style>

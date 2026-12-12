<template>
  <div class="home-hero-visual-showcase-mobile">
    <div
      class="home-hero-visual-showcase-mobile__grid"
      role="tabpanel"
      aria-live="polite"
      @touchstart.passive="heroPairSwipe.handleTouchStart"
      @touchend.passive="heroPairSwipe.handleTouchEnd"
      @touchcancel="heroPairSwipe.handleTouchCancel"
      @click.capture="heroPairSwipe.suppressClickAfterSwipe"
    >
      <button
        v-for="({ item, index }) in activePair"
        :key="`${activePairIndex}-${item.id}`"
        type="button"
        class="home-hero-visual-showcase-mobile__card"
        :class="{ 'is-active': item.src && index === activeItemIndex, 'is-empty': !item.src }"
        :aria-label="`${item.title || ariaLabel} ${index + 1}`"
        :aria-pressed="item.src ? index === activeItemIndex : false"
        :disabled="!item.src"
        @click="setActiveItem(index)"
      >
        <HomeHeroVisualShowcaseFigure
          :item="item"
          :loading="index === 0 ? 'eager' : 'lazy'"
          :fetchpriority="index === 0 ? 'high' : 'low'"
          :preload="index === 0 ? { fetchPriority: 'high', media: '(max-width: 1023px)' } : false"
          caption-visibility="sr-only"
        />
      </button>
    </div>

    <div
      v-if="activeItem"
      class="home-hero-visual-showcase-mobile__detail"
      role="region"
      aria-live="polite"
      :aria-label="activeItem.title || ariaLabel"
    >
      <div class="home-hero-visual-showcase-mobile__detail-copy">
        <template v-if="hasActiveItemContent">
          <p v-if="activeItem.title" class="home-hero-visual-showcase-mobile__detail-title">{{ activeItem.title }}</p>
          <p v-if="activeItem.caption" class="home-hero-visual-showcase-mobile__detail-description">
            {{ activeItem.caption }}
          </p>
        </template>
        <span v-else class="home-hero-visual-showcase-mobile__placeholder-dots" aria-hidden="true">
          <span
            v-for="dotIndex in 8"
            :key="dotIndex"
            class="home-hero-visual-showcase-mobile__placeholder-dot"
            :style="{ '--dot-index': dotIndex - 1 }"
          />
        </span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import HomeHeroVisualShowcaseFigure from '~/components/home/HomeHeroVisualShowcaseFigure.vue'
import { useHorizontalSwipeForMobilePaginatedCards } from '~/composables/useHorizontalSwipeForMobilePaginatedCards'
import {
  HOME_HERO_VISUAL_SHOWCASE_MOBILE_ITEM_COUNT,
  type HomeHeroVisualShowcaseItem,
} from '~/types/homeHeroVisualShowcase'

const props = defineProps<{
  items: HomeHeroVisualShowcaseItem[]
  ariaLabel: string
}>()

const mobileItems = computed(() => props.items.slice(0, HOME_HERO_VISUAL_SHOWCASE_MOBILE_ITEM_COUNT))
const activePairIndex = ref(0)
const activeItemIndex = ref(0)
const mobilePairCount = computed(() => Math.ceil(mobileItems.value.length / 2))
const activePair = computed(() => (
  mobileItems.value
    .slice(activePairIndex.value * 2, activePairIndex.value * 2 + 2)
    .map((item, pairOffset) => ({
      item,
      index: activePairIndex.value * 2 + pairOffset,
    }))
))
const activeItem = computed(() => mobileItems.value[activeItemIndex.value] ?? null)
const hasActiveItemContent = computed(() => Boolean(
  activeItem.value?.title || activeItem.value?.caption,
))
const heroPairSwipe = useHorizontalSwipeForMobilePaginatedCards((direction) => {
  setActivePair(activePairIndex.value + (direction === 'next' ? 1 : -1))
})

const closestConfiguredItemIndex = (preferredIndex: number): number => {
  const configuredIndices = mobileItems.value
    .map((item, index) => item.src ? index : -1)
    .filter((index) => index >= 0)
  if (configuredIndices.length === 0) return 0

  return configuredIndices.reduce((closestIndex, index) => (
    Math.abs(index - preferredIndex) < Math.abs(closestIndex - preferredIndex)
      ? index
      : closestIndex
  ))
}

watch(
  () => mobileItems.value.map((item) => item.src).join('|'),
  () => {
    const length = mobileItems.value.length
    if (length <= 0) {
      activePairIndex.value = 0
      activeItemIndex.value = 0
      return
    }

    const pairCount = Math.ceil(length / 2)
    activePairIndex.value = Math.min(activePairIndex.value, pairCount - 1)
    if (!mobileItems.value[activeItemIndex.value]?.src) {
      activeItemIndex.value = closestConfiguredItemIndex(activePairIndex.value * 2)
      activePairIndex.value = Math.floor(activeItemIndex.value / 2)
    }
  },
  { immediate: true },
)

const setActivePair = (pairIndex: number) => {
  if (pairIndex < 0 || pairIndex >= mobilePairCount.value) return
  activePairIndex.value = pairIndex
  activeItemIndex.value = Math.min(pairIndex * 2, Math.max(0, mobileItems.value.length - 1))
}

const setActiveItem = (index: number) => {
  if (index < 0 || index >= mobileItems.value.length || !mobileItems.value[index]?.src) return
  activeItemIndex.value = index
}
</script>

<style scoped>
.home-hero-visual-showcase-mobile {
  width: 100%;
  min-width: 0;
  max-width: 100%;
  box-sizing: border-box;
  padding: 0.75rem;
  overflow: visible;
}

.home-hero-visual-showcase-mobile__grid {
  display: flex;
  width: 100%;
  min-width: 0;
  max-width: 100%;
  box-sizing: border-box;
  gap: clamp(0.45rem, 0.8vw, 0.75rem);
  overflow: visible;
  touch-action: pan-y;
}

.home-hero-visual-showcase-mobile__card {
  display: block;
  flex: 0 0 min(82vw, 20rem);
  min-width: 0;
  padding: 0;
  border: 0;
  border-radius: 0.75rem;
  background: transparent;
  cursor: pointer;
}

.home-hero-visual-showcase-mobile__card.is-active {
  box-shadow: 0 0 0 2px rgba(5, 150, 105, 0.9);
}

.home-hero-visual-showcase-mobile__card.is-empty {
  cursor: default;
}

.home-hero-visual-showcase-mobile__card:focus-visible {
  outline: 2px solid rgba(5, 150, 105, 0.95);
  outline-offset: 3px;
}

.home-hero-visual-showcase-mobile__detail {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 4.8rem;
  margin-top: 0.55rem;
  padding: 0 0.1rem;
  color: var(--tz-text-secondary);
  text-align: left;
}

.home-hero-visual-showcase-mobile__detail-copy {
  width: 100%;
  min-width: 0;
}

.home-hero-visual-showcase-mobile__placeholder-dots {
  position: relative;
  display: block;
  width: 3rem;
  height: 3rem;
  margin-inline: auto;
}

.home-hero-visual-showcase-mobile__placeholder-dot {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 0.38rem;
  height: 0.38rem;
  margin: -0.19rem;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  opacity: calc(0.2 + (var(--dot-index) * 0.1));
  transform: rotate(calc(-120deg + (var(--dot-index) * 30deg))) translateY(-1.05rem);
}

.home-hero-visual-showcase-mobile__detail-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 14px;
  font-weight: 800;
  line-height: 1.2;
}

.home-hero-visual-showcase-mobile__detail-description {
  margin: 0.3rem 0 0;
  font-size: 14px;
  line-height: 1.4;
}

</style>

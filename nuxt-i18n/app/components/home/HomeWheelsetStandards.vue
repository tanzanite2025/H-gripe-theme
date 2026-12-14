<template>
  <section
    class="wheelset-standards"
    aria-labelledby="wheelset-standards-title"
  >
    <div class="wheelset-standards__head">
      <div class="wheelset-standards__heading">
        <p class="wheelset-standards__eyebrow">
          <Icon name="lucide:badge-check" aria-hidden="true" />
          {{ t('home.wheelsetStandards.eyebrow') }}
        </p>
        <h3
          id="wheelset-standards-title"
          class="wheelset-standards__title mt-3 max-w-3xl text-2xl font-semibold leading-tight tz-text-primary sm:text-3xl"
        >
          {{ t('home.wheelsetStandards.title') }}
        </h3>
      </div>

      <div class="wheelset-standards__controls">
        <button
          type="button"
          class="wheelset-standards__arrow"
          :disabled="!canScrollToPreviousStep"
          :aria-label="t('home.wheelsetStandards.previous')"
          @click="scrollSteps(-1)"
        >
          <Icon name="lucide:arrow-left" class="h-4 w-4" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="wheelset-standards__arrow"
          :disabled="!canScrollToNextStep"
          :aria-label="t('home.wheelsetStandards.next')"
          @click="scrollSteps(1)"
        >
          <Icon name="lucide:arrow-right" class="h-4 w-4" aria-hidden="true" />
        </button>
      </div>
    </div>

    <div
      ref="rail"
      class="wheelset-standards__rail"
      role="region"
      :aria-label="t('home.wheelsetStandards.ariaLabel')"
      @scroll.passive="updateStepScrollControls"
    >
      <article
        v-for="step in steps"
        :key="step.messageKey"
        class="wheelset-standards__card"
      >
        <div class="wheelset-standards__visual" aria-hidden="true">
          <Icon :name="step.icon" class="wheelset-standards__visual-icon" />
          <span class="wheelset-standards__visual-label">{{ t(`${step.messageKey}.visualLabel`) }}</span>
          <strong>{{ t(`${step.messageKey}.visualValue`) }}</strong>
          <span class="wheelset-standards__visual-line" />
        </div>

        <div class="wheelset-standards__copy">
          <span class="wheelset-standards__step">{{ t(`${step.messageKey}.step`) }}</span>
          <h4>{{ t(`${step.messageKey}.title`) }}</h4>
          <p>{{ t(`${step.messageKey}.description`) }}</p>
        </div>
      </article>
    </div>

    <div class="mt-3 text-center">
      <NuxtLink
        :to="wheelBuildingGuidePath"
        target="_blank"
        rel="noopener noreferrer"
        class="premium-button inline-flex items-center gap-2"
      >
        {{ t('testReportAssembly.homePreview.viewGuide') }}
        <Icon name="lucide:arrow-up-right" class="h-4 w-4" aria-hidden="true" />
        <span class="sr-only">{{ t('testReportAssembly.homePreview.opensInNewTab') }}</span>
      </NuxtLink>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import { usePageMessages } from '~/composables/usePageMessages'
import { isSimplifiedChineseStorefrontLocale } from '~/utils/storefrontLocales'

const { locale, t } = useI18n()
const localePath = useLocalePath()
const { loadPageMessages } = usePageMessages('testReportAssembly')
await loadPageMessages(locale.value)
watch(locale, nextLocale => { void loadPageMessages(nextLocale) })

const wheelBuildingGuidePath = computed(() => localePath(
  '/technology/wheel-building-quality-checks',
  isSimplifiedChineseStorefrontLocale(locale.value) ? 'zh_cn' : 'en',
))
const rail = ref<HTMLElement | null>(null)
const canScrollToPreviousStep = ref(false)
const canScrollToNextStep = ref(false)
let stepRailResizeObserver: ResizeObserver | null = null

const steps = [
  { messageKey: 'testReportAssembly.homePreview.preparationAndLacing', icon: 'lucide:sliders-horizontal' },
  { messageKey: 'testReportAssembly.homePreview.spokeTension', icon: 'lucide:scale' },
  { messageKey: 'testReportAssembly.homePreview.truingAndDish', icon: 'lucide:move-horizontal' },
  { messageKey: 'testReportAssembly.homePreview.stressRelief', icon: 'lucide:refresh-cw' },
  { messageKey: 'testReportAssembly.homePreview.finalInspection', icon: 'lucide:crosshair' },
  { messageKey: 'testReportAssembly.homePreview.packing', icon: 'lucide:badge-check' },
] as const

const scrollSteps = (direction: -1 | 1) => {
  const currentRail = rail.value
  if (!currentRail) return
  if (direction < 0 && !canScrollToPreviousStep.value) return
  if (direction > 0 && !canScrollToNextStep.value) return

  const firstCard = currentRail.querySelector<HTMLElement>('.wheelset-standards__card')
  const cardWidth = firstCard?.getBoundingClientRect().width ?? currentRail.clientWidth * 0.8
  const gap = Number.parseFloat(
    getComputedStyle(currentRail).columnGap || getComputedStyle(currentRail).gap,
  ) || 0

  currentRail.scrollBy({
    left: direction * (cardWidth + gap),
    behavior: 'smooth',
  })
}

const updateStepScrollControls = () => {
  const currentRail = rail.value
  if (!currentRail) return

  const maximumScrollLeft = Math.max(0, currentRail.scrollWidth - currentRail.clientWidth)
  canScrollToPreviousStep.value = currentRail.scrollLeft > 1
  canScrollToNextStep.value = currentRail.scrollLeft < maximumScrollLeft - 1
}

onMounted(() => {
  updateStepScrollControls()

  if (typeof ResizeObserver !== 'undefined' && rail.value) {
    stepRailResizeObserver = new ResizeObserver(updateStepScrollControls)
    stepRailResizeObserver.observe(rail.value)
  }

  window.addEventListener('resize', updateStepScrollControls)
})

onBeforeUnmount(() => {
  stepRailResizeObserver?.disconnect()
  window.removeEventListener('resize', updateStepScrollControls)
})

</script>

<style scoped>
.wheelset-standards {
  padding-top: 0.25rem;
  overflow-x: hidden;
}

.wheelset-standards__head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: center;
  gap: 1rem;
  padding-bottom: 0.875rem;
  border-bottom: 1px solid rgba(5, 150, 105, 0.22);
}

.wheelset-standards__heading {
  grid-column: 2;
  max-width: 48rem;
  justify-self: center;
  text-align: center;
}

.wheelset-standards__eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  margin: 0;
  border: 1px solid rgba(5, 150, 105, 0.3);
  border-radius: 999px;
  padding: 0.25rem 0.75rem;
  background: rgba(5, 150, 105, 0.1);
  color: var(--tz-site-accent);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.16em;
  line-height: 1.25;
  text-transform: uppercase;
}

.wheelset-standards__eyebrow :deep(svg) {
  width: 0.875rem;
  height: 0.875rem;
}

.wheelset-standards__controls {
  display: flex;
  grid-column: 3;
  flex: none;
  gap: 0.5rem;
  justify-self: end;
}

.wheelset-standards__arrow {
  display: inline-grid;
  width: 2rem;
  height: 2rem;
  place-items: center;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 999px;
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  transition: border-color 160ms ease, background-color 160ms ease, color 160ms ease;
}

.wheelset-standards__arrow:hover,
.wheelset-standards__arrow:focus-visible {
  border-color: rgba(5, 150, 105, 0.75);
  background: rgba(5, 150, 105, 0.08);
  color: #059669;
}

.wheelset-standards__rail {
  display: flex;
  gap: 0.875rem;
  margin: 0 -0.5rem;
  padding: 1rem 0.5rem 0.75rem;
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scroll-padding-inline: 0.5rem;
  scroll-behavior: smooth;
  scroll-snap-type: x mandatory;
  scrollbar-width: none;
  -webkit-overflow-scrolling: touch;
  touch-action: pan-x;
}

.wheelset-standards__rail::-webkit-scrollbar {
  display: none;
}

.wheelset-standards__card {
  display: grid;
  flex: 0 0 clamp(16rem, 29vw, 19.5rem);
  grid-template-rows: minmax(0, 0.56fr) minmax(0, 0.44fr);
  aspect-ratio: 1 / 1;
  overflow: hidden;
  scroll-snap-align: start;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.5rem;
  background: var(--tz-card-surface);
}

.wheelset-standards__visual {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  min-height: 0;
  overflow: hidden;
  padding: 1rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  background:
    linear-gradient(135deg, rgba(5, 150, 105, 0.12), transparent 42%),
    repeating-linear-gradient(0deg, transparent 0, transparent 1.65rem, rgba(20, 32, 43, 0.05) 1.7rem),
    var(--tz-surface-muted);
}

.wheelset-standards__visual::after {
  position: absolute;
  top: 1rem;
  right: 1rem;
  width: 2.25rem;
  height: 2.25rem;
  border-top: 1px solid rgba(5, 150, 105, 0.8);
  border-right: 1px solid rgba(5, 150, 105, 0.8);
  content: '';
}

.wheelset-standards__visual-icon {
  position: absolute;
  top: 1rem;
  left: 1rem;
  width: 1.25rem;
  height: 1.25rem;
  color: #059669;
}

.wheelset-standards__visual-label {
  position: relative;
  color: var(--tz-text-secondary);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0;
  line-height: 1.2;
  text-transform: uppercase;
}

.wheelset-standards__visual strong {
  position: relative;
  display: block;
  max-width: 85%;
  margin-top: 0.35rem;
  color: var(--tz-text-primary);
  font-size: clamp(1.25rem, 2.4vw, 1.75rem);
  font-weight: 700;
  letter-spacing: 0;
  line-height: 1;
}

.wheelset-standards__visual-line {
  position: relative;
  display: block;
  width: 42%;
  height: 0.2rem;
  margin-top: 0.8rem;
  border-radius: 999px;
  background: #059669;
}

.wheelset-standards__copy {
  min-height: 0;
  padding: 0.875rem;
}

.wheelset-standards__step {
  display: inline-flex;
  color: #059669;
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0;
  line-height: 1.2;
  text-transform: uppercase;
}

.wheelset-standards__copy h4 {
  margin: 0.4rem 0 0;
  color: var(--tz-text-primary);
  font-size: 0.9375rem;
  font-weight: 700;
  letter-spacing: 0;
  line-height: 1.25;
}

.wheelset-standards__copy p {
  display: -webkit-box;
  margin: 0.4rem 0 0;
  overflow: hidden;
  color: var(--tz-text-secondary);
  font-size: 14px;
  letter-spacing: 0;
  line-height: 1.4;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
}

@media (min-width: 768px) {
  .wheelset-standards__arrow {
    width: 2.5rem;
    height: 2.5rem;
    flex: 0 0 2.5rem;
    border-color: var(--tz-action-primary);
    background: var(--tz-action-primary);
    color: var(--tz-action-primary-foreground, #ffffff);
    cursor: pointer;
  }

  .wheelset-standards__arrow:hover:not(:disabled),
  .wheelset-standards__arrow:focus-visible {
    border-color: var(--tz-action-primary-hover);
    background: var(--tz-action-primary-hover);
    color: var(--tz-action-primary-foreground, #ffffff);
  }

  .wheelset-standards__arrow:focus-visible {
    outline: 2px solid color-mix(in srgb, var(--tz-site-accent) 72%, transparent);
    outline-offset: 2px;
  }

  .wheelset-standards__arrow:disabled {
    border-color: var(--tz-border-subtle);
    background: var(--tz-card-surface);
    color: var(--tz-text-muted);
    cursor: not-allowed;
    opacity: 0.55;
  }

  .wheelset-standards__arrow :deep(svg) {
    width: 1.125rem;
    height: 1.125rem;
  }
}

@media (max-width: 767px) {
  .wheelset-standards__head {
    grid-template-columns: minmax(0, 1fr);
  }

  .wheelset-standards__heading,
  .wheelset-standards__controls {
    grid-column: 1;
  }

  .wheelset-standards__controls {
    gap: 1rem;
    justify-self: end;
  }

  .wheelset-standards__arrow {
    width: var(--tz-mobile-directional-arrow-button-size);
    height: var(--tz-mobile-directional-arrow-button-size);
    border-color: #748399;
    background: var(--tz-surface-muted);
    color: var(--tz-text-secondary);
  }

  .wheelset-standards__arrow:hover,
  .wheelset-standards__arrow:focus-visible {
    border-color: #64748b;
    background: var(--tz-site-accent-soft-surface);
    color: var(--tz-text-secondary);
  }

  .wheelset-standards__arrow :deep(svg) {
    width: 1.375rem;
    height: 1.375rem;
    stroke-width: 2.25;
  }

  .wheelset-standards__card {
    flex-basis: min(82vw, 20rem);
  }

  .wheelset-standards__rail {
    padding-inline-end: 1rem;
    scroll-padding-inline-end: 1rem;
  }

  .wheelset-standards__pagination {
    display: none;
  }
}
</style>

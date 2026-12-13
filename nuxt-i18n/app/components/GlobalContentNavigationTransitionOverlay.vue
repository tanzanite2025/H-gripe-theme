<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200 ease-out"
      leave-active-class="transition-opacity duration-150 ease-in"
      enter-from-class="opacity-0"
      leave-to-class="opacity-0"
    >
      <section
        v-if="open"
        class="global-content-navigation-transition-overlay"
        data-mobile-page-scroll-lock="true"
        :aria-label="$t(
          'header.globalNavigationTransition.ariaLabel',
          'Global content navigation',
        )"
      >
        <div
          class="global-content-navigation-transition-overlay__backdrop"
          aria-hidden="true"
          @click="emit('close')"
        />
        <div
          ref="panelRef"
          class="global-content-navigation-transition-overlay__inner"
          :style="panelStyle"
        >
          <div class="global-content-navigation-transition-overlay__content">
            <div
              class="global-content-navigation-transition-overlay__options"
              role="group"
              :aria-label="$t(
                'header.globalNavigationTransition.optionsLabel',
                'Choose a destination',
              )"
            >
              <button
                v-for="option in options"
                :key="option.id"
                type="button"
                class="global-content-navigation-transition-overlay__option"
                @click="emit('select', option.id)"
              >
                <span class="global-content-navigation-transition-overlay__icon" aria-hidden="true">
                  <Icon :name="option.icon" />
                </span>
                <span class="global-content-navigation-transition-overlay__copy">
                  <span class="global-content-navigation-transition-overlay__label">
                    {{ $t(option.labelKey, option.fallback) }}
                  </span>
                  <span class="global-content-navigation-transition-overlay__description">
                    {{ $t(option.descriptionKey, option.descriptionFallback) }}
                  </span>
                </span>
              </button>
            </div>

            <div class="global-content-navigation-transition-overlay__after-sales">
              <span class="global-content-navigation-transition-overlay__icon" aria-hidden="true">
                <Icon name="lucide:shield-check" />
              </span>
              <span class="global-content-navigation-transition-overlay__copy">
                <span class="global-content-navigation-transition-overlay__label">
                  {{ $t('header.globalNavigationTransition.afterSalesTitle', 'After-sales support') }}
                </span>
              </span>
              <NuxtLink
                :to="localePath('/support/after-sales')"
                class="global-content-navigation-transition-overlay__after-sales-link"
                target="_blank"
                rel="noopener noreferrer"
              >
                {{ $t('header.globalNavigationTransition.afterSalesAction', 'View details') }}
                <Icon name="lucide:arrow-up-right" aria-hidden="true" />
              </NuxtLink>
            </div>

            <div class="global-content-navigation-transition-overlay__quick-links">
              <NuxtLink
                v-for="link in quickLinks"
                :key="link.id"
                :to="localePath(link.to)"
                class="global-content-navigation-transition-overlay__quick-link"
              >
                <span class="global-content-navigation-transition-overlay__icon" aria-hidden="true">
                  <Icon :name="link.icon" />
                </span>
                <span class="global-content-navigation-transition-overlay__quick-link-copy">
                  <span class="global-content-navigation-transition-overlay__label">
                    {{ $t(link.labelKey, link.labelFallback) }}
                  </span>
                </span>
                <span class="global-content-navigation-transition-overlay__quick-link-action">
                  {{ $t(link.actionKey, link.actionFallback) }}
                  <Icon name="lucide:arrow-up-right" aria-hidden="true" />
                </span>
              </NuxtLink>
            </div>

            <div class="global-content-navigation-transition-overlay__contact-help">
              <span class="global-content-navigation-transition-overlay__contact-prompt">
                <Icon name="lucide:messages-square" aria-hidden="true" />
                {{ $t('header.globalNavigationTransition.contactSupportPrompt', 'Questions about buying? Contact us.') }}
              </span>
              <button
                type="button"
                class="global-content-navigation-transition-overlay__contact-button"
                aria-haspopup="dialog"
                @click="emit('contact-service')"
              >
                {{ $t('header.globalNavigationTransition.contactSupportAction', 'Contact support') }}
                <Icon name="lucide:arrow-up-right" aria-hidden="true" />
              </button>
            </div>
          </div>
        </div>
      </section>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useLocalePath } from '#imports'

type GlobalContentNavigationOptionId = 'products' | 'faq' | 'pages' | 'blog'

interface GlobalContentNavigationOption {
  id: GlobalContentNavigationOptionId
  icon: string
  labelKey: string
  fallback: string
  descriptionKey: string
  descriptionFallback: string
}

const props = defineProps<{
  open: boolean
  desktopAnchor?: HTMLElement | null
  mobileAnchor?: HTMLElement | null
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'select', option: GlobalContentNavigationOptionId): void
  (event: 'contact-service'): void
}>()

const panelRef = ref<HTMLElement | null>(null)
const localePath = useLocalePath()
const panelStyle = ref<Record<string, string>>({
  left: 'auto',
  top: 'calc(var(--site-header-overlay-offset, 0px) + 0.75rem)',
  '--global-navigation-arrow-left': '50%',
})

const options: GlobalContentNavigationOption[] = [
  {
    id: 'products',
    icon: 'lucide:package-search',
    labelKey: 'header.globalNavigationTransition.options.products',
    fallback: 'Products',
    descriptionKey: 'header.globalNavigationTransition.options.productsDescription',
    descriptionFallback: 'Find products by name or keyword.',
  },
  {
    id: 'faq',
    icon: 'lucide:circle-help',
    labelKey: 'header.globalNavigationTransition.options.faq',
    fallback: 'FAQ',
    descriptionKey: 'header.globalNavigationTransition.options.faqDescription',
    descriptionFallback: 'Find questions and answers in our FAQs.',
  },
  {
    id: 'pages',
    icon: 'lucide:file-text',
    labelKey: 'header.globalNavigationTransition.options.pages',
    fallback: 'Pages',
    descriptionKey: 'header.globalNavigationTransition.options.pagesDescription',
    descriptionFallback: 'Find pages by title, keyword, or URL.',
  },
  {
    id: 'blog',
    icon: 'lucide:notebook-tabs',
    labelKey: 'header.globalNavigationTransition.options.blog',
    fallback: 'Blog',
    descriptionKey: 'header.globalNavigationTransition.options.blogDescription',
    descriptionFallback: 'Browse articles and topics in our blog.',
  },
]

const quickLinks = [
  {
    id: 'warranty',
    icon: 'lucide:badge-check',
    to: '/support/warranty',
    labelKey: 'header.globalNavigationTransition.quickLinks.warrantyTitle',
    labelFallback: 'Warranty policy',
    actionKey: 'header.globalNavigationTransition.quickLinks.viewAction',
    actionFallback: 'View',
  },
  {
    id: 'company',
    icon: 'lucide:building-2',
    to: '/company/about',
    labelKey: 'header.globalNavigationTransition.quickLinks.companyTitle',
    labelFallback: 'About us',
    actionKey: 'header.globalNavigationTransition.quickLinks.viewAction',
    actionFallback: 'View',
  },
  {
    id: 'wheel-building-quality',
    icon: 'lucide:clipboard-check',
    to: '/technology/wheel-building-quality-checks',
    labelKey: 'header.globalNavigationTransition.quickLinks.wheelBuildingTitle',
    labelFallback: 'Wheel building & QC',
    actionKey: 'header.globalNavigationTransition.quickLinks.viewAction',
    actionFallback: 'View',
  },
  {
    id: 'spoke-length-calculator',
    icon: 'lucide:calculator',
    to: '/tools/spoke-length-calculator',
    labelKey: 'header.globalNavigationTransition.quickLinks.spokeCalculatorTitle',
    labelFallback: 'Spoke length calculator',
    actionKey: 'header.globalNavigationTransition.quickLinks.calculateAction',
    actionFallback: 'Calculate',
  },
]

let positionFrame: number | null = null

const isVisibleAnchor = (element?: HTMLElement | null) => {
  if (!element) return false

  const rect = element.getBoundingClientRect()
  const styles = getComputedStyle(element)
  return (
    rect.width > 0
    && rect.height > 0
    && styles.display !== 'none'
    && styles.visibility !== 'hidden'
  )
}

const getActiveAnchor = (isMobileLayout: boolean) => {
  const preferredAnchor = isMobileLayout
    ? props.mobileAnchor
    : props.desktopAnchor
  const fallbackAnchor = isMobileLayout
    ? props.desktopAnchor
    : props.mobileAnchor

  if (isVisibleAnchor(preferredAnchor)) return preferredAnchor
  if (isVisibleAnchor(fallbackAnchor)) return fallbackAnchor
  return null
}

const updatePanelPosition = () => {
  if (typeof window === 'undefined' || !props.open) return

  const panel = panelRef.value
  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const isMobileLayout = window.matchMedia('(max-width: 767px)').matches
  const anchor = getActiveAnchor(isMobileLayout)
  const panelRect = panel?.getBoundingClientRect()
  const panelWidth = panelRect?.width || Math.min(
    384,
    viewportWidth - (isMobileLayout ? 2 : 24),
  )
  const panelHeight = panelRect?.height || 0
  const viewportPadding = 12
  const horizontalPadding = isMobileLayout ? 0 : viewportPadding
  const gap = 12

  if (!anchor) {
    const fallbackTop = Number.parseFloat(
      getComputedStyle(document.documentElement)
        .getPropertyValue('--site-header-overlay-offset'),
    ) || 0
    const fallbackLeft = Math.max(
      horizontalPadding,
      viewportWidth - panelWidth - horizontalPadding,
    )

    panelStyle.value = {
      left: `${fallbackLeft}px`,
      top: `${fallbackTop + gap}px`,
      '--global-navigation-arrow-left': `${Math.min(
        Math.max(panelWidth - 42, 24),
        panelWidth - 24,
      )}px`,
    }
    return
  }

  const anchorRect = anchor.getBoundingClientRect()
  const preferredLeft = isMobileLayout
    ? (viewportWidth - panelWidth) / 2
    : anchorRect.right + gap
  const maxLeft = Math.max(
    horizontalPadding,
    viewportWidth - panelWidth - horizontalPadding,
  )
  const left = Math.min(
    Math.max(preferredLeft, horizontalPadding),
    maxLeft,
  )
  const preferredTop = anchorRect.bottom + gap
  const maxTop = window.innerHeight - panelHeight - viewportPadding
  const top = Math.min(
    Math.max(preferredTop, viewportPadding),
    Math.max(viewportPadding, maxTop),
  )
  const arrowLeft = anchorRect.left + anchorRect.width / 2 - left

  panelStyle.value = {
    left: `${left}px`,
    top: `${top}px`,
    '--global-navigation-arrow-left': `${Math.min(
      Math.max(arrowLeft, 24),
      Math.max(24, panelWidth - 24),
    )}px`,
  }
}

const schedulePanelPositionUpdate = () => {
  if (typeof window === 'undefined') return

  if (positionFrame !== null) {
    window.cancelAnimationFrame(positionFrame)
  }

  positionFrame = window.requestAnimationFrame(() => {
    positionFrame = null
    updatePanelPosition()
  })
}

const handleViewportChange = () => {
  schedulePanelPositionUpdate()
}

watch(
  () => [props.open, props.desktopAnchor, props.mobileAnchor],
  () => {
    schedulePanelPositionUpdate()
  },
  { flush: 'post' },
)

onMounted(() => {
  window.addEventListener('resize', handleViewportChange)
  window.addEventListener('scroll', handleViewportChange, true)
  schedulePanelPositionUpdate()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleViewportChange)
  window.removeEventListener('scroll', handleViewportChange, true)

  if (positionFrame !== null) {
    window.cancelAnimationFrame(positionFrame)
    positionFrame = null
  }
})
</script>

<style scoped>
.global-content-navigation-transition-overlay {
  position: fixed;
  inset: 0;
  z-index: 1100;
  width: 100%;
  pointer-events: none;
}

.global-content-navigation-transition-overlay__inner {
  --global-navigation-shell-surface: var(--tz-card-surface);
  --global-navigation-panel-surface: var(--tz-card-surface);
  --global-navigation-panel-surface-raised: var(--tz-surface-subtle);
  --global-navigation-accent-edge: color-mix(
    in srgb,
    var(--tz-site-accent, #059669) 74%,
    transparent
  );
  width: min(24rem, calc(100vw - 1.5rem));
  max-height: calc(100dvh - 1.5rem);
  overflow: visible;
  position: absolute;
  z-index: 1;
  padding: 0.75rem;
  border: 1px solid var(--global-navigation-accent-edge);
  border-radius: 0.9rem;
  background: var(--global-navigation-shell-surface);
  box-shadow:
    0 20px 54px rgba(20, 32, 43, 0.16),
    0 0 0 4px rgba(5, 150, 105, 0.08);
  pointer-events: auto;
}

.global-content-navigation-transition-overlay__content {
  max-height: calc(100dvh - 3rem);
  overflow-y: auto;
  overscroll-behavior: contain;
}

.global-content-navigation-transition-overlay__inner::after {
  position: absolute;
  top: -0.5rem;
  left: var(--global-navigation-arrow-left, 50%);
  width: 1rem;
  height: 1rem;
  border-top: 1px solid var(--global-navigation-accent-edge);
  border-left: 1px solid var(--global-navigation-accent-edge);
  background: var(--global-navigation-shell-surface);
  box-shadow: -4px -4px 12px rgba(20, 32, 43, 0.08);
  content: "";
  transform: translateX(-50%) rotate(45deg);
}

.global-content-navigation-transition-overlay__options {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.5rem;
}

.global-content-navigation-transition-overlay__after-sales {
  display: flex;
  min-height: 3.75rem;
  align-items: center;
  gap: 0.65rem;
  margin-top: 0.5rem;
  padding: 0.55rem 0.75rem;
  border-radius: 0.75rem;
  background: var(--global-navigation-panel-surface-raised);
  box-shadow: 0 8px 20px rgba(20, 32, 43, 0.08);
}

.global-content-navigation-transition-overlay__after-sales-link {
  display: inline-flex;
  width: 6.5rem;
  box-sizing: border-box;
  flex: 0 0 6.5rem;
  align-items: center;
  justify-content: center;
  margin-left: auto;
  gap: 0.25rem;
  min-height: 2.25rem;
  padding: 0.45rem 0.6rem;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  text-decoration: none;
  white-space: nowrap;
}

.global-content-navigation-transition-overlay__after-sales-link :deep(svg) {
  width: 0.85rem;
  height: 0.85rem;
}

.global-content-navigation-transition-overlay__after-sales-link:hover,
.global-content-navigation-transition-overlay__after-sales-link:focus-visible {
  background: var(--tz-site-accent-strong, #047857);
}

.global-content-navigation-transition-overlay__after-sales .global-content-navigation-transition-overlay__label,
.global-content-navigation-transition-overlay__quick-link .global-content-navigation-transition-overlay__label {
  font-size: 14px;
  font-weight: 800;
}

.global-content-navigation-transition-overlay__quick-links {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 0.4rem;
  margin-top: 0.45rem;
}

.global-content-navigation-transition-overlay__quick-link {
  display: flex;
  min-width: 0;
  min-height: 3.75rem;
  align-items: center;
  gap: 0.65rem;
  padding: 0.55rem 0.75rem;
  border-radius: 0.75rem;
  border: 0;
  background: var(--global-navigation-panel-surface-raised);
  box-shadow: 0 8px 20px rgba(20, 32, 43, 0.08);
  color: var(--tz-text-primary);
  text-decoration: none;
  transition:
    background-color 0.18s ease,
    transform 0.18s ease;
}

.global-content-navigation-transition-overlay__quick-link:hover,
.global-content-navigation-transition-overlay__quick-link:focus-visible {
  background: var(--tz-surface-muted);
  transform: translateY(-1px);
}

.global-content-navigation-transition-overlay__quick-link-copy {
  min-width: 0;
}

.global-content-navigation-transition-overlay__quick-link-action {
  display: inline-flex;
  width: 6.5rem;
  box-sizing: border-box;
  flex: 0 0 6.5rem;
  min-height: 2.25rem;
  align-items: center;
  justify-content: center;
  margin-left: auto;
  gap: 0.2rem;
  padding: 0.3rem 0.5rem;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  white-space: nowrap;
}

.global-content-navigation-transition-overlay__quick-link-action :deep(svg) {
  width: 0.8rem;
  height: 0.8rem;
}

.global-content-navigation-transition-overlay__contact-help {
  display: flex;
  min-height: 2.75rem;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  margin-top: 0.55rem;
  padding: 0.45rem 0.15rem 0;
  border-top: 1px solid var(--tz-border-subtle);
}

.global-content-navigation-transition-overlay__contact-prompt {
  display: inline-flex;
  min-width: 0;
  align-items: center;
  gap: 0.4rem;
  color: var(--tz-text-secondary);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.35;
}

.global-content-navigation-transition-overlay__contact-prompt :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
  color: var(--tz-site-accent, #059669);
}

.global-content-navigation-transition-overlay__contact-button {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
  min-height: 2.1rem;
  padding: 0.4rem 0.6rem;
  border: 0;
  border-radius: 999px;
  background: var(--tz-text-primary);
  color: #ffffff;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  cursor: pointer;
}

.global-content-navigation-transition-overlay__contact-button :deep(svg) {
  width: 0.85rem;
  height: 0.85rem;
}

.global-content-navigation-transition-overlay__contact-button:hover,
.global-content-navigation-transition-overlay__contact-button:focus-visible {
  background: var(--tz-site-accent-strong, #047857);
}

.global-content-navigation-transition-overlay__backdrop {
  position: fixed;
  inset: 0;
  z-index: 0;
  background: rgba(20, 32, 43, 0.42);
  backdrop-filter: blur(4px);
  opacity: 0;
  pointer-events: none;
}

.global-content-navigation-transition-overlay__option {
  display: flex;
  min-width: 0;
  min-height: 4.5rem;
  align-items: center;
  justify-content: flex-start;
  gap: 0.65rem;
  overflow: hidden;
  border: 1px solid var(--tz-action-primary, #0f172a);
  border-radius: 0.75rem;
  background: var(--tz-action-primary, #0f172a);
  box-shadow: 0 8px 20px rgba(20, 32, 43, 0.08);
  color: var(--tz-action-primary-foreground, #ffffff);
  padding: 0.75rem;
  font-size: 14px;
  font-weight: 800;
  line-height: 1.25;
  text-align: left;
  transition:
    background-color 0.18s ease,
    background 0.18s ease,
    transform 0.18s ease;
}

.global-content-navigation-transition-overlay__option:hover,
.global-content-navigation-transition-overlay__option:focus-visible {
  border-color: var(--tz-action-primary-hover, #1e293b);
  background: var(--tz-action-primary-hover, #1e293b);
  transform: translateY(-1px);
}

.global-content-navigation-transition-overlay__option .global-content-navigation-transition-overlay__description {
  color: rgba(255, 255, 255, 0.76);
}

.global-content-navigation-transition-overlay__icon {
  display: grid;
  width: 2rem;
  height: 2rem;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 999px;
  background: #ffffff;
  color: var(--tz-text-primary);
  box-shadow: 0 8px 18px rgba(20, 32, 43, 0.12);
}

.global-content-navigation-transition-overlay__icon :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.global-content-navigation-transition-overlay__label {
  min-width: 0;
  overflow-wrap: anywhere;
}

.global-content-navigation-transition-overlay__copy {
  display: grid;
  min-width: 0;
  gap: 0.25rem;
}

.global-content-navigation-transition-overlay__description {
  color: var(--tz-text-secondary);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.35;
}

@media (max-width: 767px) {
  .global-content-navigation-transition-overlay__backdrop {
    opacity: 1;
    pointer-events: auto;
  }

  .global-content-navigation-transition-overlay__inner {
    width: calc(100% - 2px);
    max-height: calc(100dvh - 1.5rem);
    padding: 0.65rem;
  }

  .global-content-navigation-transition-overlay__options {
    grid-template-columns: minmax(0, 1fr);
    gap: 0.45rem;
  }

  .global-content-navigation-transition-overlay__option {
    gap: 0.25rem;
    min-height: 4.15rem;
    align-items: center;
    padding: 0.6rem;
    font-size: 14px;
  }

  .global-content-navigation-transition-overlay__icon {
    width: 1.75rem;
    height: 1.75rem;
  }

  .global-content-navigation-transition-overlay__icon :deep(svg) {
    width: 0.9rem;
    height: 0.9rem;
  }

  .global-content-navigation-transition-overlay__description {
    font-size: 11px;
  }

  .global-content-navigation-transition-overlay__after-sales {
    min-height: 3.5rem;
    gap: 0.4rem;
    margin-top: 0.45rem;
    padding: 0.45rem 0.55rem;
  }

  .global-content-navigation-transition-overlay__after-sales-link {
    width: 6.5rem;
    min-height: 2rem;
    padding: 0.4rem 0.45rem;
    font-size: 11px;
  }

  .global-content-navigation-transition-overlay__quick-link {
    min-height: 3.5rem;
    gap: 0.4rem;
    padding: 0.45rem 0.55rem;
  }

  .global-content-navigation-transition-overlay__quick-link-action {
    width: 6.5rem;
    min-height: 2rem;
    padding: 0.4rem 0.45rem;
    font-size: 11px;
  }

  .global-content-navigation-transition-overlay__contact-help {
    min-height: 2.5rem;
    gap: 0.35rem;
    margin-top: 0.45rem;
  }

  .global-content-navigation-transition-overlay__contact-prompt,
  .global-content-navigation-transition-overlay__contact-button {
    font-size: 11px;
  }

  .global-content-navigation-transition-overlay__contact-button {
    min-height: 1.9rem;
    padding: 0.35rem 0.45rem;
  }
}
</style>

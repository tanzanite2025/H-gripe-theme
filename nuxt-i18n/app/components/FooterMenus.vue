<template>
  <nav v-if="sections.length" class="footer-menus" :aria-label="$t('footer.accessibility.navigation')">
    <div v-if="firstRowSections.length" class="footer-menus__first-row">
      <div class="footer-menus__grid">
        <section
          v-for="section in firstRowSections"
          :key="section.id"
          class="footer-menus__column"
          :class="{ 'is-open': isOpen(section.id) }"
        >
          <h3
            :id="`footer-menu-section-title-${section.id}`"
            class="footer-menus__title"
            @click="toggleSection(section.id)"
          >
            <NuxtLink
              v-if="section.titleLinkTo"
              class="footer-menus__title-link"
              :to="localePath(section.titleLinkTo)"
              @click.stop
            >
              <Icon
                :name="footerMenuSectionIconNames[section.id] || 'lucide:folder'"
                class="footer-menus__section-icon"
                aria-hidden="true"
              />
              <span>{{ $t(section.titleKey, section.fallback || section.id) }}</span>
            </NuxtLink>
            <span v-else class="footer-menus__title-text">
              <Icon
                :name="footerMenuSectionIconNames[section.id] || 'lucide:folder'"
                class="footer-menus__section-icon"
                aria-hidden="true"
              />
              <span>{{ $t(section.titleKey, section.fallback || section.id) }}</span>
            </span>
            <button
              v-if="section.links.length"
              type="button"
              class="footer-menus__toggle-icon footer-menus__toggle-button"
              :aria-labelledby="`footer-menu-section-title-${section.id}`"
              :aria-controls="`footer-menu-section-links-${section.id}`"
              :aria-expanded="isOpen(section.id)"
              @click.stop="toggleSection(section.id)"
            >
              <svg width="12" height="12" viewBox="0 0 12 12" fill="none" aria-hidden="true">
                <path d="M2.5 4.5L6 8L9.5 4.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </button>
          </h3>

          <!-- Route groups, nested pages, and runtime SHOP links. -->
          <ul :id="`footer-menu-section-links-${section.id}`" class="footer-menus__list mobile-accordion-content">
            <FooterMenuNavigationItem
              v-for="(item, itemIndex) in section.links"
              :key="getFooterMenuNavigationItemKey(item, itemIndex)"
              :item="item"
            />
          </ul>
        </section>
      </div>
    </div>

    <div
      v-if="secondRowSections.length"
      class="footer-menus__second-row"
      :class="{ 'footer-menus__second-row--single-section': secondRowSections.length === 1 }"
    >
      <section
        v-for="section in secondRowSections"
        :key="section.id"
        class="footer-menus__column"
        :class="{ 'is-open': isOpen(section.id) }"
      >
        <h3
          :id="`footer-menu-section-title-${section.id}`"
          class="footer-menus__title"
          @click="toggleSection(section.id)"
        >
          <NuxtLink
            v-if="section.titleLinkTo"
            class="footer-menus__title-link"
            :to="localePath(section.titleLinkTo)"
            @click.stop
          >
            <Icon
              :name="footerMenuSectionIconNames[section.id] || 'lucide:folder'"
              class="footer-menus__section-icon"
              aria-hidden="true"
            />
            <span>{{ $t(section.titleKey, section.fallback || section.id) }}</span>
          </NuxtLink>
          <span v-else class="footer-menus__title-text">
            <Icon
              :name="footerMenuSectionIconNames[section.id] || 'lucide:folder'"
              class="footer-menus__section-icon"
              aria-hidden="true"
            />
            <span>{{ $t(section.titleKey, section.fallback || section.id) }}</span>
          </span>
          <button
            v-if="section.links.length"
            type="button"
            class="footer-menus__toggle-icon footer-menus__toggle-button"
            :aria-labelledby="`footer-menu-section-title-${section.id}`"
            :aria-controls="`footer-menu-section-links-${section.id}`"
            :aria-expanded="isOpen(section.id)"
            @click.stop="toggleSection(section.id)"
          >
            <svg width="12" height="12" viewBox="0 0 12 12" fill="none" aria-hidden="true">
              <path d="M2.5 4.5L6 8L9.5 4.5" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>
            </svg>
          </button>
        </h3>

        <ul
          :id="`footer-menu-section-links-${section.id}`"
          class="footer-menus__list mobile-accordion-content"
        >
          <FooterMenuNavigationItem
            v-for="(item, itemIndex) in section.links"
            :key="getFooterMenuNavigationItemKey(item, itemIndex)"
            :item="item"
          />
        </ul>
      </section>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n, useLocalePath, useRouter } from '#imports'
import FooterMenuNavigationItem from '~/components/FooterMenuNavigationItem.vue'
import { pageMessageNamespaces, usePageMessages } from '~/composables/usePageMessages'
import type { FooterNavigationItem, FooterSection } from '~/utils/footerMenus'
import { createFooterMenusFromRoutes } from '~/utils/footerMenus'

const props = defineProps<{
  menus?: FooterSection[]
}>()

const footerMenuSectionIconNames: Readonly<Record<string, string>> = {
  shop: 'lucide:shopping-bag',
  resources: 'lucide:library',
  support: 'lucide:life-buoy',
  company: 'lucide:building-2',
  tools: 'lucide:wrench',
  policies: 'lucide:shield-check',
  technology: 'lucide:cpu',
  guides: 'lucide:book-open',
  siteOverview: 'lucide:globe',
}

const router = useRouter()
const localePath = useLocalePath()
const { locale } = useI18n()

const sections = computed<FooterSection[]>(() => {
  if (props.menus) {
    return props.menus
  }
  return createFooterMenusFromRoutes(router.getRoutes())
})

const footerNavigationTranslationMessageHandles = new Map(
  pageMessageNamespaces.map(namespace => [namespace, usePageMessages(namespace)]),
)
const footerNavigationTranslationMessageNamespaces = computed(() => {
  const namespaces = new Set<string>()
  const collectFooterNavigationItemTranslationMessageNamespaces = (
    items: readonly FooterNavigationItem[],
  ): void => {
    for (const item of items) {
      if (item.labelKey) namespaces.add(item.labelKey.split('.')[0] || '')
      if (item.children) collectFooterNavigationItemTranslationMessageNamespaces(item.children)
    }
  }

  for (const section of sections.value) {
    namespaces.add(section.titleKey.split('.')[0] || '')
    collectFooterNavigationItemTranslationMessageNamespaces(section.links)
  }

  return [...namespaces].filter(namespace => footerNavigationTranslationMessageHandles.has(namespace))
})

async function loadFooterNavigationTranslationMessagesBeforeRendering(): Promise<void> {
  const requestedLocale = locale.value
  await Promise.all(footerNavigationTranslationMessageNamespaces.value.map(namespace => (
    footerNavigationTranslationMessageHandles.get(namespace)?.loadPageMessages(requestedLocale)
  )))
}

// The footer appears on every page and cannot depend on a sibling page or
// header loading the translations used by its nested guide links.
await loadFooterNavigationTranslationMessagesBeforeRendering()
watch([footerNavigationTranslationMessageNamespaces, locale], () => {
  void loadFooterNavigationTranslationMessagesBeforeRendering()
})

const firstRowSections = computed<FooterSection[]>(() => sections.value.slice(0, 4))
const secondRowSections = computed<FooterSection[]>(() => sections.value.slice(4))

const openSections = ref<Record<string, boolean>>({})

const toggleSection = (id: string) => {
  openSections.value[id] = !openSections.value[id]
}

const isOpen = (id: string) => {
  return !!openSections.value[id]
}

const getFooterMenuNavigationItemKey = (
  item: FooterNavigationItem,
  index: number,
) => `${item.to || item.labelKey || item.fallback || 'group'}-${index}`
</script>

<style scoped>
.footer-menus {
  width: 100%;
}

.footer-menus__first-row {
  width: 100%;
}

.footer-menus__grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  align-items: start;
  gap: 1.5rem;
  width: 100%;
}

.footer-menus__column {
  min-width: 0;
  text-align: start;
}

.footer-menus__second-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  align-items: start;
  gap: 1.5rem;
  width: 100%;
  margin-top: 1.5rem;
  padding-top: 1.5rem;
  border-top: 1px solid var(--tz-border-subtle);
  text-align: start;
}

.footer-menus__second-row--single-section {
  grid-template-columns: minmax(0, 1fr);
}

.footer-menus__title {
  margin: 0 0 1.125rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  font-size: 0.95rem;
  font-weight: 800;
  line-height: 1.4;
  letter-spacing: 0.025em;
  text-transform: uppercase;
  color: var(--tz-text-primary);
  background: none;
  -webkit-text-fill-color: unset;
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer; /* Pointer for interactive feel */
  user-select: none;
}

.footer-menus__title-text,
.footer-menus__title-link {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
  max-width: 100%;
  padding: 0.3rem 0.75rem 0.3rem 0.375rem;
  border-radius: 999px;
  background: var(--tz-site-accent-soft-surface);
  box-shadow: inset 0 0 0 1px var(--tz-site-accent-selected-surface);
}

.footer-menus__title-text > span,
.footer-menus__title-link > span {
  overflow-wrap: anywhere;
}

.footer-menus__section-icon {
  box-sizing: content-box;
  flex: 0 0 auto;
  width: 1.125rem;
  height: 1.125rem;
  padding: 0.375rem;
  border-radius: 50%;
  color: var(--tz-text-accent);
  background: var(--tz-site-accent-selected-surface);
}

.footer-menus__title-link {
  color: inherit;
  text-decoration: none;
}

.footer-menus__title-link:hover,
.footer-menus__title-link:focus-visible {
  color: var(--tz-text-accent, #059669);
}

.footer-menus__title-link:hover {
  background: var(--tz-site-accent-selected-surface);
}

.footer-menus__title-link:focus-visible,
.footer-menus__toggle-button:focus-visible {
  outline: 2px solid var(--tz-text-accent, #059669);
  outline-offset: 3px;
}

.footer-menus__toggle-button {
  flex: 0 0 2.75rem;
  align-items: center;
  justify-content: center;
  min-width: 2.75rem;
  min-height: 2.75rem;
  padding: 0;
  border: 0;
  border-radius: 0.25rem;
  background: transparent;
  cursor: pointer;
}

.footer-menus__toggle-icon {
  display: none; /* Hidden on Desktop */
  color: var(--tz-text-muted);
  transition: transform 0.3s ease;
}

.footer-menus__toggle-icon svg {
  display: block;
}

.footer-menus__column.is-open .footer-menus__toggle-icon {
  transform: rotate(180deg);
}

.footer-menus__list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}

/* Mobile Accordion Styles */
@media (max-width: 768px) {
  .footer-menus__grid {
    display: flex;
    flex-direction: column; /* Vertical stack */
    align-items: stretch;
    width: 100%;
    min-width: 0;
    overflow-x: visible; /* No scroll */
    gap: 0; /* Gap handled by padding inside columns or items */
    margin: 0;
    padding: 0;
    scroll-snap-type: none;
    scrollbar-width: auto;
  }
  
  .footer-menus__column {
    min-width: auto;
    flex: 0 0 auto;
    flex-shrink: 1;
    border-bottom: 1px solid rgba(20, 32, 43, 0.12); /* Divider */
  }

  .footer-menus__column:last-child {
    padding-right: 0;
  }

  .footer-menus__second-row {
    display: block;
    margin-top: 0;
    padding-top: 0;
    border-top: none;
  }

  .footer-menus__title {
    box-sizing: border-box;
    min-height: 3.75rem;
    margin: 0;
    padding: 0.25rem 0;
    border-bottom: 0;
    font-size: 0.95rem;
    line-height: 1.5;
    background: none;
    -webkit-text-fill-color: unset; /* Reset text fill to allow color change */
    color: var(--tz-text-primary);
    display: flex;
    justify-content: space-between;
    gap: 0.5rem;
  }

  .footer-menus__title-link {
    display: inline-flex;
    align-items: center;
    min-height: 2.75rem;
  }

  .footer-menus__toggle-button {
    display: inline-flex;
  }

  /* Hide content by default, show when open */
  .mobile-accordion-content {
    display: none;
    padding-bottom: 1rem;
    padding-inline-start: 2.375rem;
    animation: slideDown 0.3s ease-out;
  }

  .footer-menus__column.is-open .mobile-accordion-content {
    display: block;
  }

  .footer-menus__column.is-open .footer-menus__list.mobile-accordion-content {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }

  @keyframes slideDown {
    from { opacity: 0; transform: translateY(-10px); }
    to { opacity: 1; transform: translateY(0); }
  }
}

@media (min-width: 769px) and (max-width: 1023px) {
  .footer-menus__grid,
  .footer-menus__second-row {
    gap: 1.25rem;
  }
}
</style>

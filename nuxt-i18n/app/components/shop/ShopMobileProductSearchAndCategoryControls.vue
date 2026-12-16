<template>
  <section class="shop-mobile-product-search-and-category-controls">
    <div class="shop-mobile-product-search-and-category-controls__buttons">
      <button
        type="button"
        class="shop-mobile-product-search-and-category-controls__button"
        @click="openGlobalProductSearch"
      >
        <Icon name="lucide:search" aria-hidden="true" />
        <span>{{ t('sidebar.searchProducts', 'Search products') }}</span>
      </button>

      <button
        type="button"
        class="shop-mobile-product-search-and-category-controls__button"
        :aria-expanded="categoryMenuIsOpen"
        :aria-controls="categoryMenuId"
        @click="toggleCategoryMenu"
      >
        <Icon name="lucide:layout-list" aria-hidden="true" />
        <span>{{ t('filter.categories', 'Categories') }}</span>
      </button>
    </div>

    <Teleport to="body">
      <Transition name="shop-mobile-category-drawer">
        <div
          v-if="categoryMenuIsOpen"
          class="shop-mobile-category-drawer"
          @click.self="closeCategoryMenu()"
        >
          <div
            class="shop-mobile-category-drawer__backdrop"
            aria-hidden="true"
            @click="closeCategoryMenu()"
          />
          <aside
            :id="categoryMenuId"
            class="shop-mobile-category-drawer__panel"
            role="dialog"
            aria-modal="true"
            :aria-label="t('filter.categories', 'Categories')"
            @click.stop
          >
            <header class="shop-mobile-category-drawer__header">
              <h2>{{ t('filter.categories', 'Categories') }}</h2>
              <button
                ref="closeCategoryButtonRef"
                type="button"
                class="tz-global-close-btn"
                :aria-label="t('common.close', 'Close')"
                @click="closeCategoryMenu()"
              >
                <Icon name="lucide:x" aria-hidden="true" />
              </button>
            </header>
            <div class="shop-mobile-category-drawer__content">
              <ShopCategoryVerticalMenu
                :categories="categories"
                :selected="selected"
                :loading="loading"
                :error="error"
                :show-product-search-button="false"
                @select="selectCategory"
              />
            </div>
          </aside>
        </div>
      </Transition>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useId } from '#imports'
import { useScrollLock } from '@vueuse/core'
import type { ProductCategory } from '~/composables/useProductCategories'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'
import { dispatchSiteHeaderOpenProductSearchEvent } from '~/utils/siteHeaderProductSearchEvents'
import ShopCategoryVerticalMenu from '~/components/shop/ShopCategoryVerticalMenu.vue'

defineProps<{
  categories: ProductCategory[]
  selected: ProductCategory | null
  loading?: boolean
  error?: string | null
}>()

const emit = defineEmits<{
  select: [category: ProductCategory | null]
}>()

const { t } = useI18n()
const categoryMenuId = `shop-mobile-product-category-list-${useId()}`
const categoryMenuIsOpen = ref(false)
const closeCategoryButtonRef = ref<HTMLButtonElement | null>(null)
const documentBodyElement = ref<HTMLElement | null>(null)
const isDocumentBodyScrollLocked = useScrollLock(documentBodyElement)
const overlayBackStack = useOverlayBackStack()
const categoryDrawerOverlayId = `shop-mobile-category-drawer-${categoryMenuId}`

const closeCategoryMenuState = () => {
  categoryMenuIsOpen.value = false
}

const openGlobalProductSearch = () => {
  dispatchSiteHeaderOpenProductSearchEvent()
}

const toggleCategoryMenu = () => {
  if (categoryMenuIsOpen.value) {
    closeCategoryMenu()
    return
  }

  categoryMenuIsOpen.value = true
  overlayBackStack.open(categoryDrawerOverlayId, closeCategoryMenuState)
}

const selectCategory = (category: ProductCategory | null) => {
  closeCategoryMenu('navigate')
  emit('select', category)
}

const closeCategoryMenu = (reason: 'user' | 'navigate' = 'user') => {
  void overlayBackStack.close(categoryDrawerOverlayId, reason)
  closeCategoryMenuState()
}

const handleCategoryDrawerKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && categoryMenuIsOpen.value) closeCategoryMenu()
}

onMounted(() => {
  documentBodyElement.value = document.body
  document.addEventListener('keydown', handleCategoryDrawerKeydown)
})

watch(categoryMenuIsOpen, (isOpen) => {
  isDocumentBodyScrollLocked.value = isOpen
  if (isOpen) void nextTick(() => closeCategoryButtonRef.value?.focus())
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleCategoryDrawerKeydown)
  isDocumentBodyScrollLocked.value = false
})
</script>

<style scoped>
.shop-mobile-product-search-and-category-controls {
  display: none;
}

@media (max-width: 768px) {
  .shop-mobile-product-search-and-category-controls {
    display: block;
    padding-inline: 0.75rem;
  }

  .shop-mobile-product-search-and-category-controls__buttons {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.5rem;
  }

  .shop-mobile-product-search-and-category-controls__button {
    display: flex;
    min-width: 0;
    min-height: 2.25rem;
    align-items: center;
    justify-content: center;
    gap: 0.45rem;
    padding: 0.4rem 0.65rem;
    border: 1px solid #111;
    border-radius: 9999px;
    background: #111;
    color: #fff;
    font-size: 0.875rem;
    font-weight: 750;
    cursor: pointer;
  }

  .shop-mobile-product-search-and-category-controls__button:hover {
    background: #292929;
  }

  .shop-mobile-product-search-and-category-controls__button:focus-visible {
    outline: 2px solid #111;
    outline-offset: 3px;
  }

  .shop-mobile-product-search-and-category-controls__button :deep(svg) {
    width: 1rem;
    height: 1rem;
    flex: 0 0 auto;
  }

}

.shop-mobile-category-drawer {
  position: fixed;
  inset: 0;
  z-index: 9998;
  pointer-events: auto;
}

.shop-mobile-category-drawer__backdrop {
  position: absolute;
  inset: 0;
  background: rgb(15 23 42 / 0.2);
  backdrop-filter: blur(4px);
  transition: opacity 160ms ease-out;
}

.shop-mobile-category-drawer__panel {
  position: absolute;
  top: var(--tz-safe-area-top, 0px);
  bottom: 0;
  left: 0;
  display: flex;
  width: 85vw;
  height: var(--tz-mobile-safe-viewport-height, 100vh);
  max-height: var(--tz-mobile-safe-viewport-height, 100vh);
  box-sizing: border-box;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-top-right-radius: 1rem;
  border-bottom-right-radius: 1rem;
  background: var(--tz-card-surface);
  box-shadow: 0 4px 12px rgb(15 23 42 / 0.14);
  pointer-events: auto;
  transform: translateX(0);
  transition: transform 280ms ease-in-out;
}

.shop-mobile-category-drawer__header {
  display: flex;
  min-height: 3.25rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.5rem 0.75rem 0.5rem 1rem;
  border-bottom: 1px solid var(--tz-border-subtle);
}

.shop-mobile-category-drawer__header h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 1rem;
  font-weight: 800;
}

.shop-mobile-category-drawer__content {
  min-height: 0;
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 1rem 0.75rem var(--tz-mobile-modal-safe-padding-bottom, 0.75rem);
}

.shop-mobile-category-drawer__content :deep(.shop-category-menu__eyebrow) {
  display: none;
}

.shop-mobile-category-drawer-enter-active,
.shop-mobile-category-drawer-leave-active {
  transition: opacity 160ms ease-out;
}

.shop-mobile-category-drawer-enter-active .shop-mobile-category-drawer__panel,
.shop-mobile-category-drawer-leave-active .shop-mobile-category-drawer__panel {
  transition: transform 280ms ease-in-out;
}

.shop-mobile-category-drawer-enter-from,
.shop-mobile-category-drawer-leave-to {
  opacity: 0;
}

.shop-mobile-category-drawer-enter-from .shop-mobile-category-drawer__panel,
.shop-mobile-category-drawer-leave-to .shop-mobile-category-drawer__panel {
  transform: translateX(-100%);
}

@media (prefers-reduced-motion: reduce) {
  .shop-mobile-category-drawer-enter-active,
  .shop-mobile-category-drawer-leave-active,
  .shop-mobile-category-drawer-enter-active .shop-mobile-category-drawer__panel,
  .shop-mobile-category-drawer-leave-active .shop-mobile-category-drawer__panel {
    transition-duration: 1ms;
  }
}
</style>

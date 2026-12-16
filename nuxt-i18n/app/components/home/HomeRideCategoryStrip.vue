<template>
  <section
    :id="props.sectionAnchorId"
    class="bg-transparent py-6 lg:py-8 tz-text-primary"
    :class="{ 'home-ride-category-strip--navigation-actions-at-bottom': props.pinNavigationActionsToBottom }"
    :aria-busy="showCategoryLoadingSkeleton || undefined"
  >
    <div class="page-content-shell px-0">
      <div v-if="props.allCategoriesLabel" class="home-ride-category-strip__navigation">
        <NuxtLink
          class="home-ride-category-strip__all-categories"
          :to="localePath('/shop')"
          @click="emit('navigate')"
        >
          {{ props.allCategoriesLabel }}
          <Icon name="lucide:arrow-up-right" aria-hidden="true" />
        </NuxtLink>
        <button
          type="button"
          class="home-ride-category-strip__product-filter"
          aria-haspopup="dialog"
          @click="emit('open-product-filter')"
        >
          <Icon name="lucide:sliders-horizontal" aria-hidden="true" />
          {{ t('shopCategoryMenu.productFilter', 'Product filter') }}
        </button>
      </div>

      <nav
        v-if="categoryGroups.length"
        class="home-ride-category-strip__groups"
        :class="{ 'home-ride-category-strip__groups--single-column': props.categoryGroupColumns === 1 }"
        :aria-label="t('sidebar.categories')"
      >
        <HomeProductCategoryGroupWithPagedCards
          v-for="{ parentCategory, childCategories } in categoryGroups"
          :key="parentCategory.id"
          :parent-category="parentCategory"
          :child-categories="childCategories"
          :category-group-id-prefix="props.categoryGroupIdPrefix"
          :show-mobile-category-card-swipe-peek="props.showMobileCategoryCardSwipePeek"
          @navigate="emit('navigate')"
        />
      </nav>

      <div v-else-if="showCategoryLoadingSkeleton" class="home-ride-category-strip__groups" aria-hidden="true">
        <HomeProductCategoryGroupWithPagedCards v-for="group in 2" :key="group" />
      </div>

      <p
        v-else-if="props.showCategoryDataStates && error"
        class="home-ride-category-strip__data-state"
        role="alert"
      >
        {{ error }}
      </p>

      <p
        v-else-if="props.showCategoryDataStates && loaded"
        class="home-ride-category-strip__data-state"
        role="status"
      >
        {{ t('shopCategoryMenu.empty') }}
      </p>

      <div v-else class="home-ride-category-strip__empty" aria-hidden="true" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onServerPrefetch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import HomeProductCategoryGroupWithPagedCards from '~/components/home/HomeProductCategoryGroupWithPagedCards.vue'
import { useProductCategories, type ProductCategory } from '~/composables/useProductCategories'

const props = withDefaults(defineProps<{
  sectionAnchorId?: string
  categoryGroupColumns?: 1 | 2
  categoryGroupIdPrefix?: string
  allCategoriesLabel?: string
  pinNavigationActionsToBottom?: boolean
  showMobileCategoryCardSwipePeek?: boolean
  showCategoryDataStates?: boolean
}>(), {
  sectionAnchorId: 'home-ride-category-strip',
  categoryGroupColumns: 2,
  categoryGroupIdPrefix: 'home-ride-category',
  allCategoriesLabel: '',
  pinNavigationActionsToBottom: false,
  showMobileCategoryCardSwipePeek: false,
  showCategoryDataStates: false,
})

const emit = defineEmits<{
  navigate: []
  'open-product-filter': []
}>()

const { t } = useI18n()
const localePath = useLocalePath()
const { tree, loading, loaded, error, loadCategories } = useProductCategories()
const showCategoryLoadingSkeleton = computed(() => (
  !tree.value.length && (loading.value || (!loaded.value && !error.value))
))

const sortDistinctCategories = (categories: ProductCategory[]): ProductCategory[] => {
  const seenIds = new Set<number>()
  return [...categories]
    .sort((left, right) => left.sortOrder - right.sortOrder)
    .filter((category) => {
      if (seenIds.has(category.id)) return false
      seenIds.add(category.id)
      return true
    })
}

const categoryGroups = computed(() => sortDistinctCategories(tree.value).map(parentCategory => ({
  parentCategory,
  childCategories: sortDistinctCategories(parentCategory.children),
})))

onServerPrefetch(() => loadCategories())
onMounted(() => {
  void loadCategories()
})
</script>

<style scoped>
#home-ride-category-strip {
  scroll-margin-top: calc(var(--tz-site-header-spacer-height) + 1rem);
}

.home-ride-category-strip__groups {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1rem;
}

.home-ride-category-strip__all-categories,
.home-ride-category-strip__product-filter {
  display: flex;
  min-width: 0;
  min-height: 2.25rem;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  flex: 1 1 0;
  border: 1px solid rgba(5, 150, 105, 0.48);
  border-radius: 999px;
  background: rgba(5, 150, 105, 0.14);
  padding: 0.375rem 0.875rem;
  color: var(--tz-text-primary);
  font-size: 0.875rem;
  font-weight: 750;
  line-height: 1.15;
  text-decoration: none;
  cursor: pointer;
}

.home-ride-category-strip__navigation {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  flex-wrap: nowrap;
  gap: 0.25rem;
  margin-block-end: 1rem;
  background: var(--tz-surface-subtle, #f1f5f9);
  outline: 1px solid var(--tz-border-strong);
  outline-offset: 4px;
  border-radius: 14px;
}

.home-ride-category-strip__product-filter {
  border: 1px solid var(--tz-border-strong);
  background: var(--tz-card-surface);
}

.home-ride-category-strip__product-filter:hover,
.home-ride-category-strip__product-filter:focus-visible {
  border-color: var(--tz-action-primary);
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground, #ffffff);
}

.home-ride-category-strip__product-filter:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 2px;
}

.home-ride-category-strip__all-categories:hover,
.home-ride-category-strip__all-categories:focus-visible {
  border-color: rgba(5, 150, 105, 0.75);
  background: rgba(5, 150, 105, 0.24);
}

.home-ride-category-strip__all-categories:focus-visible {
  outline: 2px solid var(--tz-form-control-focus-border);
  outline-offset: 2px;
}

.home-ride-category-strip__all-categories :deep(svg),
.home-ride-category-strip__product-filter :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.home-ride-category-strip__groups--single-column {
  grid-template-columns: minmax(0, 1fr);
}

.home-ride-category-strip__data-state {
  min-height: 44px;
  margin: 0;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 8px;
  background: var(--tz-card-surface);
  padding: 0.75rem;
  color: var(--tz-text-secondary);
  font-size: 0.875rem;
  line-height: 1.4;
}

.home-ride-category-strip__empty {
  min-height: 8rem;
}

@media (max-width: 767px) {
  .home-ride-category-strip--navigation-actions-at-bottom {
    display: flex;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
    overflow: hidden;
    padding-block: 0;
  }

  .home-ride-category-strip--navigation-actions-at-bottom :deep(.page-content-shell) {
    display: flex;
    width: 100%;
    height: 100%;
    min-height: 0;
    flex: 1 1 auto;
    flex-direction: column;
    box-sizing: border-box;
  }

  .home-ride-category-strip--navigation-actions-at-bottom .home-ride-category-strip__navigation {
    order: 1;
    flex: 0 0 auto;
    margin: 0;
    padding: 0.6rem 0.25rem;
    border: 0;
    border-top: 1px solid var(--tz-border-subtle);
    border-radius: 0;
    background: var(--tz-card-surface);
    box-shadow: 0 -10px 22px rgb(15 23 42 / 0.1);
    outline: none;
    outline-offset: 0;
  }

  .home-ride-category-strip--navigation-actions-at-bottom .home-ride-category-strip__groups {
    order: 0;
    min-height: 0;
    flex: 1 1 auto;
    align-content: start;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
}

@media (min-width: 768px) {
  .home-ride-category-strip__groups {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1.25rem;
  }

  .home-ride-category-strip__groups--single-column {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

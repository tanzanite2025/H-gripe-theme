<template>
  <section
    :id="props.sectionAnchorId"
    class="bg-transparent pb-3 tz-text-primary"
    :aria-busy="showCategoryLoadingSkeleton || undefined"
  >
    <div class="page-content-shell px-0">
      <NuxtLink
        v-if="props.allCategoriesLabel"
        class="home-ride-category-strip__all-categories"
        :to="localePath('/shop')"
        @click="emit('navigate')"
      >
        {{ props.allCategoriesLabel }}
        <Icon name="lucide:arrow-up-right" aria-hidden="true" />
      </NuxtLink>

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
  showCategoryDataStates?: boolean
}>(), {
  sectionAnchorId: 'home-ride-category-strip',
  categoryGroupColumns: 2,
  categoryGroupIdPrefix: 'home-ride-category',
  allCategoriesLabel: '',
  showCategoryDataStates: false,
})

const emit = defineEmits<{
  navigate: []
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

.home-ride-category-strip__all-categories {
  display: flex;
  width: fit-content;
  min-height: 2.25rem;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  margin-inline-start: auto;
  margin-block-end: 0.5rem;
  border: 1px solid rgba(5, 150, 105, 0.48);
  border-radius: 999px;
  background: rgba(5, 150, 105, 0.14);
  padding: 0.375rem 0.875rem;
  color: var(--tz-text-primary);
  font-size: 0.875rem;
  font-weight: 750;
  line-height: 1.15;
  text-decoration: none;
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

.home-ride-category-strip__all-categories :deep(svg) {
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

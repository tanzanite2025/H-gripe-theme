<template>
  <section
    id="home-ride-category-strip"
    class="bg-transparent pb-3 tz-text-primary"
    :aria-busy="showCategoryLoadingSkeleton || undefined"
  >
    <div class="page-content-shell px-0">
      <nav
        v-if="categoryGroups.length"
        class="home-ride-category-strip__groups"
        :aria-label="t('sidebar.categories')"
      >
        <HomeProductCategoryGroupWithPagedCards
          v-for="{ parentCategory, childCategories } in categoryGroups"
          :key="parentCategory.id"
          :parent-category="parentCategory"
          :child-categories="childCategories"
        />
      </nav>

      <div v-else-if="showCategoryLoadingSkeleton" class="home-ride-category-strip__groups" aria-hidden="true">
        <HomeProductCategoryGroupWithPagedCards v-for="group in 2" :key="group" />
      </div>

      <div v-else class="home-ride-category-strip__empty" aria-hidden="true" />
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, onServerPrefetch } from 'vue'
import { useI18n } from '#imports'
import HomeProductCategoryGroupWithPagedCards from '~/components/home/HomeProductCategoryGroupWithPagedCards.vue'
import { useProductCategories, type ProductCategory } from '~/composables/useProductCategories'

const { t } = useI18n()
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

.home-ride-category-strip__empty {
  min-height: 8rem;
}

@media (min-width: 768px) {
  .home-ride-category-strip__groups {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1.25rem;
  }
}
</style>

<template>
  <ul class="product-filter-category-branch">
    <li
      v-for="category in categories"
      :key="category.id"
      class="product-filter-category-entry"
      :class="{ 'product-filter-category-entry--parent': category.children.length }"
    >
      <h3 v-if="category.children.length && !selectableCategorySlugs.has(category.slug)" class="product-filter-category-heading">
        {{ category.name }}
      </h3>
      <label
        v-else
        class="product-filter-category-choice"
        :class="{
          'product-filter-category-choice--selected': selectedCategorySlug === category.slug,
          'product-filter-category-choice--unavailable': !selectableCategorySlugs.has(category.slug),
        }"
      >
        <input
          type="radio"
          name="storefront-product-filter-category"
          :value="category.slug"
          :checked="selectedCategorySlug === category.slug"
          :disabled="!selectableCategorySlugs.has(category.slug)"
          @change="emit('select', category.slug)"
        >
        <span>{{ category.name }}</span>
      </label>
      <StorefrontProductFilterCategoryTreeBranch
        v-if="category.children.length"
        :categories="category.children"
        :selected-category-slug="selectedCategorySlug"
        :selectable-category-slugs="selectableCategorySlugs"
        @select="emit('select', $event)"
      />
    </li>
  </ul>
</template>

<script setup lang="ts">
import type { ProductCategory } from '~/composables/useProductCategories'

defineProps<{
  categories: readonly ProductCategory[]
  selectedCategorySlug: string
  selectableCategorySlugs: ReadonlySet<string>
}>()

const emit = defineEmits<{
  select: [categorySlug: string]
}>()
</script>

<style scoped>
.product-filter-category-branch,
.product-filter-category-entry--parent {
  --product-filter-category-column-count: 4;
  display: grid;
  grid-template-columns: repeat(var(--product-filter-category-column-count), minmax(0, 1fr));
  gap: 0.4rem;
}

.product-filter-category-branch {
  margin: 0;
  padding: 0;
  list-style: none;
}

.product-filter-category-entry {
  min-width: 0;
}

.product-filter-category-entry--parent,
.product-filter-category-entry--parent > .product-filter-category-branch,
.product-filter-category-heading {
  grid-column: 1 / -1;
}

.product-filter-category-entry--parent > .product-filter-category-branch {
  margin-block-end: 0.65rem;
}

.product-filter-category-heading {
  margin: 0;
  color: var(--tz-text-primary, #111827);
  font-size: 0.95rem;
  font-weight: 650;
  overflow-wrap: anywhere;
}

.product-filter-category-branch .product-filter-category-branch .product-filter-category-heading {
  padding-inline-start: 0.55rem;
  border-inline-start: 2px solid var(--tz-border-subtle, #d7e0e5);
}

.product-filter-category-choice {
  box-sizing: border-box;
  display: flex;
  inline-size: 100%;
  min-height: 2.25rem;
  align-items: center;
  gap: 0.55rem;
  padding: 0.25rem 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--tz-text-secondary, #637080);
  font-size: 0.82rem;
  cursor: pointer;
  overflow-wrap: anywhere;
}

.product-filter-category-choice input {
  display: grid;
  width: 1.1rem;
  height: 1.1rem;
  flex: 0 0 auto;
  place-content: center;
  appearance: none;
  margin: 0;
  border: 1px solid var(--tz-text-muted, #77818c);
  border-radius: 50%;
  background: #fff;
  cursor: inherit;
}

.product-filter-category-choice input:checked::before {
  position: relative;
  box-sizing: border-box;
  left: 0.16rem;
  top: -0.25rem;
  width: 0.48rem;
  height: 0.95rem;
  border: solid #65ad3b;
  border-width: 0 2.5px 2.5px 0;
  border-radius: 0;
  background: transparent;
  content: '';
  transform: rotate(45deg);
  z-index: 1;
}

.product-filter-category-choice input:checked {
  overflow: visible;
  border: 2px solid #65ad3b;
}

.product-filter-category-choice:focus-within > span {
  text-decoration: underline;
  text-decoration-color: #059669;
  text-underline-offset: 0.2rem;
}

.product-filter-category-choice--selected {
  color: var(--tz-text-primary, #111827);
  font-weight: 700;
}

.product-filter-category-choice--unavailable {
  color: var(--tz-text-muted, #77818c);
  cursor: not-allowed;
}

.product-filter-category-choice--unavailable input {
  border-color: var(--tz-border-strong, #b8c2cc);
  cursor: not-allowed;
}

@media (max-width: 767px) {
  .product-filter-category-branch,
  .product-filter-category-entry--parent {
    --product-filter-category-column-count: 2;
  }
}
</style>

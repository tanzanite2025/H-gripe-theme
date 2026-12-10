import type { ProductCategoryRecord } from '@/api/productCategories'

interface ResolvedSystemProductCategoryPath {
  category: ProductCategoryRecord
  path: ProductCategoryRecord[]
}

export const resolveEnabledSystemProductCategoryPath = (
  categories: ProductCategoryRecord[],
  categorySlug: string,
  categoryLabel: string,
): ResolvedSystemProductCategoryPath => {
  const category = categories.find(item => item.slug === categorySlug)
  if (!category || category.id <= 0 || !category.is_enabled) {
    throw new Error(`${categoryLabel}系统分类不可用`)
  }

  const path: ProductCategoryRecord[] = []
  const visited = new Set<number>()
  let current = category

  for (let levels = 0; levels < 5; levels += 1) {
    if (!current.is_enabled || current.depth < 1 || current.depth > 5 || visited.has(current.id)) {
      throw new Error(`${categoryLabel}分类路径包含停用、重复或层级无效的分类`)
    }
    visited.add(current.id)
    path.unshift(current)

    if (current.parent_id == null) {
      if (current.depth !== 1) throw new Error(`${categoryLabel}分类路径的根分类层级无效`)
      return { category, path }
    }

    const parent = categories.find(item => item.id === current.parent_id)
    if (!parent || parent.depth + 1 !== current.depth) {
      throw new Error(`${categoryLabel}分类路径缺少有效的上级分类`)
    }
    current = parent
  }

  throw new Error(`${categoryLabel}分类路径超过允许层级`)
}

export const requireEnabledSystemProductCategory = (
  categories: ProductCategoryRecord[],
  categorySlug: string,
  categoryLabel: string,
): ProductCategoryRecord => (
  resolveEnabledSystemProductCategoryPath(categories, categorySlug, categoryLabel).category
)

export const buildEnabledSystemProductCategoryDisplayPath = (
  categories: ProductCategoryRecord[],
  categorySlug: string,
  categoryLabel: string,
): string => (
  resolveEnabledSystemProductCategoryPath(categories, categorySlug, categoryLabel)
    .path.map(category => category.name).join(' → ')
)

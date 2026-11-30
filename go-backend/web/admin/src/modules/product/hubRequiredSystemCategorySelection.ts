import type { ProductCategoryRecord } from '@/api/productCategories'

export const hubSystemCategorySlug = 'hub'
export const wheelComponentsSystemCategorySlug = 'wheel-components'

export const requireHubSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => {
  const category = categories.find(item => item.slug === hubSystemCategorySlug)
  const wheelComponents = categories.find(item => item.slug === wheelComponentsSystemCategorySlug)
  if (
    !category || category.id <= 0 || !category.is_enabled || category.depth !== 2 ||
    !wheelComponents || !wheelComponents.is_enabled || wheelComponents.depth !== 1 || wheelComponents.parent_id != null ||
    category.parent_id !== wheelComponents.id
  ) {
    throw new Error('花鼓系统分类不可用，请检查 Wheel Components → Hubs 分类配置')
  }
  return category
}

export const buildHubSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => {
  const category = requireHubSystemCategory(categories)
  const parent = categories.find(item => item.id === category.parent_id)
  return parent ? `${parent.name} → ${category.name}` : category.name
}

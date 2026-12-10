import type { ProductCategoryRecord } from '@/api/productCategories'
import { resolveEnabledSystemProductCategoryPath } from './requiredSystemProductCategorySelection'

export const carbonSpokesSystemCategorySlug = 'carbon-spokes'

export const resolveCarbonSpokesRequiredSystemCategory = (categories: ProductCategoryRecord[]) => {
  const { category, path } = resolveEnabledSystemProductCategoryPath(categories, carbonSpokesSystemCategorySlug, '碳纤维辐条')
  return { category, displayPath: path.map(item => item.name).join(' → ') }
}

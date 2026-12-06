import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

export const spokesSystemCategorySlug = 'spokes'

export const requireSpokesSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => {
  return requireEnabledSystemProductCategory(categories, spokesSystemCategorySlug, '辐条')
}

export const buildSpokesSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => {
  return buildEnabledSystemProductCategoryDisplayPath(categories, spokesSystemCategorySlug, '辐条')
}

import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

export const hubSystemCategorySlug = 'hub'

export const requireHubSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => {
  return requireEnabledSystemProductCategory(categories, hubSystemCategorySlug, '花鼓')
}

export const buildHubSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => {
  return buildEnabledSystemProductCategoryDisplayPath(categories, hubSystemCategorySlug, '花鼓')
}

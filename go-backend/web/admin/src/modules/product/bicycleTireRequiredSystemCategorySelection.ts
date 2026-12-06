import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

export const bicycleTireSystemCategorySlug = 'tire'

export const requireBicycleTireSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => {
  return requireEnabledSystemProductCategory(categories, bicycleTireSystemCategorySlug, '外胎')
}

export const buildBicycleTireSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => {
  return buildEnabledSystemProductCategoryDisplayPath(categories, bicycleTireSystemCategorySlug, '外胎')
}

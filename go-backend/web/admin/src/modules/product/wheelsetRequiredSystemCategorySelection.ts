import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

export const wheelsetSystemCategorySlug = 'wheelset'

export const requireWheelsetSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => {
  return requireEnabledSystemProductCategory(categories, wheelsetSystemCategorySlug, 'WHEELSET')
}

export const buildWheelsetSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => {
  return buildEnabledSystemProductCategoryDisplayPath(categories, wheelsetSystemCategorySlug, 'WHEELSET')
}

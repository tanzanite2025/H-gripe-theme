import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

export const carbonRimSystemCategorySlug = 'carbon-rim'

export const requireCarbonRimSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => (
  requireEnabledSystemProductCategory(categories, carbonRimSystemCategorySlug, '碳圈')
)

export const buildCarbonRimRequiredSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => (
  buildEnabledSystemProductCategoryDisplayPath(categories, carbonRimSystemCategorySlug, '碳圈')
)

import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildEnabledSystemProductCategoryDisplayPath, requireEnabledSystemProductCategory } from './requiredSystemProductCategorySelection'

export const spokeNipplesSystemCategorySlug = 'spoke-nipples'

export const requireSpokeNipplesSystemCategory = (categories: ProductCategoryRecord[]): ProductCategoryRecord => (
  requireEnabledSystemProductCategory(categories, spokeNipplesSystemCategorySlug, '辐条帽')
)

export const buildSpokeNipplesSystemCategoryDisplayPath = (categories: ProductCategoryRecord[]): string => (
  buildEnabledSystemProductCategoryDisplayPath(categories, spokeNipplesSystemCategorySlug, '辐条帽')
)

import {
  createEmptySpokeNippleProductSpecificationForm,
  createSpokeNippleProductSpecificationFormFromProduct,
  normalizeSpokeNippleProductSpecificationForSubmission,
  validateSpokeNippleDedicatedProductSubmission,
} from './spokeNippleDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildSpokeNipplesSystemCategoryDisplayPath, requireSpokeNipplesSystemCategory } from './spokeNipplesRequiredSystemCategorySelection'

const resolveSpokeNippleRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireSpokeNipplesSystemCategory(categories),
  displayPath: buildSpokeNipplesSystemCategoryDisplayPath(categories),
})

export const spokeNippleDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveSpokeNippleRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '辐条帽商品分类不正确，请先检查系统分类配置'
    : `辐条帽商品必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取辐条帽系统分类失败，请重试',
  initialProductStatus: 'inactive',
  initialProductVariantCount: 0,
  createEmptyProductFormFields: () => ({ spoke_nipple_specification: createEmptySpokeNippleProductSpecificationForm() }),
  resetProductFormFields: () => ({ spoke_nipple_specification: null }),
  normalizeProductFormFieldsForSubmission: form => ({
    spoke_nipple_specification: normalizeSpokeNippleProductSpecificationForSubmission(form.spoke_nipple_specification),
  }),
  createProductFormFieldsFromProduct: product => ({
    spoke_nipple_specification: createSpokeNippleProductSpecificationFormFromProduct(product.spoke_nipple_specification),
  }),
  validateProductSubmission: payload => validateSpokeNippleDedicatedProductSubmission(payload),
  allowsEmptyVariantList: form => form.status === 'inactive',
  getProductDeclarationIdentifierValidationRules: form => ({
    allowMissingRequiredIdentifiers: form.status === 'inactive' && (form.variants || []).length === 0,
    validateStandardProductIdentifierAsGtin: true,
  }),
}

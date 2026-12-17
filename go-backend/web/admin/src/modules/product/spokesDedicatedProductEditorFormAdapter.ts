import {
  createEmptySpokesProductSpecificationForm,
  createSpokesProductSpecificationFormFromProduct,
  normalizeSpokesProductSpecificationForSubmission,
  validateSpokesDedicatedProductSubmission,
} from './spokesDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildSpokesSystemCategoryDisplayPath, requireSpokesSystemCategory } from './spokesRequiredSystemCategorySelection'

const resolveSpokesRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireSpokesSystemCategory(categories),
  displayPath: buildSpokesSystemCategoryDisplayPath(categories),
})

export const spokesDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveSpokesRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '辐条商品分类不正确，请先检查系统分类配置'
    : `辐条商品必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取辐条系统分类失败，请重试',
  initialProductStatus: 'inactive',
  initialProductVariantCount: 0,
  createEmptyProductFormFields: () => ({ spoke_specification: createEmptySpokesProductSpecificationForm() }),
  resetProductFormFields: () => ({ spoke_specification: null }),
  normalizeProductFormFieldsForSubmission: form => ({
    spoke_specification: normalizeSpokesProductSpecificationForSubmission(form.spoke_specification),
  }),
  createProductFormFieldsFromProduct: product => ({
    spoke_specification: createSpokesProductSpecificationFormFromProduct(product.spoke_specification),
  }),
  validateProductSubmission: payload => validateSpokesDedicatedProductSubmission(payload),
  allowsEmptyVariantList: form => form.status === 'inactive',
  getProductDeclarationIdentifierValidationRules: form => ({
    allowMissingRequiredIdentifiers: form.status === 'inactive' && (form.variants || []).length === 0,
    validateStandardProductIdentifierAsGtin: true,
  }),
}

import {
  createCarbonSpokeProductSpecificationForm,
  normalizeCarbonSpokeSpecificationForSubmission,
  validateCarbonSpokeSpecificationForSubmission,
} from './carbonSpokeDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { resolveCarbonSpokesRequiredSystemCategory } from './carbonSpokesRequiredSystemCategorySelection'

const resolveCarbonSpokeRequiredSystemCategory = (categories: ProductCategoryRecord[]) => {
  const { category, displayPath } = resolveCarbonSpokesRequiredSystemCategory(categories)
  return { category, displayPath }
}

export const carbonSpokeDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveCarbonSpokeRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '碳纤维辐条商品分类不正确，请检查系统分类配置'
    : `碳纤维辐条商品必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取碳纤维辐条系统分类失败，请重试',
  initialProductVariantCount: 1,
  createEmptyProductFormFields: () => ({ carbon_spoke_specification: createCarbonSpokeProductSpecificationForm() }),
  resetProductFormFields: () => ({ carbon_spoke_specification: null }),
  normalizeProductFormFieldsForSubmission: form => ({
    carbon_spoke_specification: form.parent_id || !form.carbon_spoke_specification
      ? undefined
      : normalizeCarbonSpokeSpecificationForSubmission(form.carbon_spoke_specification),
  }),
  createProductFormFieldsFromProduct: product => ({
    carbon_spoke_specification: createCarbonSpokeProductSpecificationForm(product.carbon_spoke_specification),
  }),
  validateProductSubmission: payload => {
    if (payload.parent_id) return {}
    const error = validateCarbonSpokeSpecificationForSubmission(payload.carbon_spoke_specification)
    return error ? { carbon_spoke_specification: error } : {}
  },
}

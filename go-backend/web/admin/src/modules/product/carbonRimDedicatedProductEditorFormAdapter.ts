import {
  createCarbonRimSpecificationFormFromProduct,
  createCarbonRimVariantSpecificationFormFromProduct,
  createEmptyCarbonRimSpecificationForm,
  createEmptyCarbonRimVariantSpecificationForm,
  includeExistingCarbonRimVariantValuesInOptionCatalog,
  normalizeCarbonRimSpecificationForSubmission,
  normalizeCarbonRimVariantSpecificationForSubmission,
  validateCarbonRimDedicatedProductSubmission,
} from './carbonRimDedicatedSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildCarbonRimRequiredSystemCategoryDisplayPath, requireCarbonRimSystemCategory } from './carbonRimRequiredSystemCategorySelection'

const resolveCarbonRimRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireCarbonRimSystemCategory(categories),
  displayPath: buildCarbonRimRequiredSystemCategoryDisplayPath(categories),
})

export const carbonRimDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveCarbonRimRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '碳圈商品分类不正确，请先检查数据库迁移'
    : `碳圈商品必须属于 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取碳圈系统分类失败，请重试',
  initialProductStatus: 'inactive',
  initialProductVariantCount: 1,
  createEmptyProductFormFields: () => ({ carbon_rim_specification: createEmptyCarbonRimSpecificationForm() }),
  resetProductFormFields: () => ({ carbon_rim_specification: null }),
  createEmptyProductVariantFormFields: () => ({ carbon_rim_specification: createEmptyCarbonRimVariantSpecificationForm() }),
  createProductVariantFormFieldsFromProduct: variant => ({
    carbon_rim_specification: createCarbonRimVariantSpecificationFormFromProduct(variant.carbon_rim_specification),
  }),
  normalizeProductFormFieldsForSubmission: form => ({
    carbon_rim_specification: normalizeCarbonRimSpecificationForSubmission(form.carbon_rim_specification),
  }),
  normalizeProductVariantFormFieldsForSubmission: variant => ({
    carbon_rim_specification: normalizeCarbonRimVariantSpecificationForSubmission(variant.carbon_rim_specification),
  }),
  createProductFormFieldsFromProduct: (product, variants) => ({
    carbon_rim_specification: includeExistingCarbonRimVariantValuesInOptionCatalog(
      createCarbonRimSpecificationFormFromProduct(product.carbon_rim_specification),
      variants || [],
    ),
  }),
  validateProductSubmission: payload => validateCarbonRimDedicatedProductSubmission(payload),
  getProductDeclarationIdentifierValidationRules: form => ({
    allowMissingRequiredIdentifiers: form.status === 'inactive',
  }),
  filterProductVariantsForSubmission: (form, variants) => form.status === 'inactive'
    ? variants.filter(variant => variant.sku)
    : variants,
  allowsEmptyVariantList: form => form.status === 'inactive',
  allowsIncompleteVariantDraft: form => form.status === 'inactive',
  getAddProductVariantRestriction: form => form.parent_id
    ? '请在原语言商品中维护车圈 SKU'
    : '',
  getRemoveProductVariantRestriction: variant => variant?.id
    ? '已保存的车圈 SKU 请取消启用，保留销售记录'
    : '',
}

import {
  createEmptyHubSpecificationForm,
  createEmptyHubVariantSpecificationForm,
  createHubSpecificationFormFromProduct,
  createHubVariantSpecificationFormFromProduct,
  normalizeHubSpecificationForSubmission,
  normalizeHubVariantSpecificationForSubmission,
  validateHubDedicatedProductSubmission,
} from './hubDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildHubSystemCategoryDisplayPath, requireHubSystemCategory } from './hubRequiredSystemCategorySelection'

const resolveHubRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireHubSystemCategory(categories),
  displayPath: buildHubSystemCategoryDisplayPath(categories),
})

export const hubDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveHubRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '花鼓商品分类不正确，请先检查系统分类配置'
    : `花鼓商品必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取花鼓系统分类失败，请重试',
  initialProductVariantCount: 1,
  createEmptyProductFormFields: () => ({
    hub_specification: createEmptyHubSpecificationForm(),
  }),
  resetProductFormFields: () => ({
    hub_specification: null,
  }),
  createEmptyProductVariantFormFields: () => ({
    hub_variant_specification: createEmptyHubVariantSpecificationForm(),
  }),
  createProductVariantFormFieldsFromProduct: (variant) => ({
    manufacturer_product_identifier: String(variant.manufacturer_product_identifier || ''),
    standard_product_identifier: String(variant.standard_product_identifier || ''),
    hub_variant_specification: createHubVariantSpecificationFormFromProduct(variant.hub_variant_specification),
  }),
  normalizeProductFormFieldsForSubmission: (form) => ({
    hub_specification: normalizeHubSpecificationForSubmission(form.hub_specification),
  }),
  normalizeProductVariantFormFieldsForSubmission: (variant) => ({
    manufacturer_product_identifier: String(variant.manufacturer_product_identifier || '').trim(),
    standard_product_identifier: String(variant.standard_product_identifier || '').trim(),
    hub_variant_specification: normalizeHubVariantSpecificationForSubmission(variant.hub_variant_specification),
  }),
  createProductFormFieldsFromProduct: (product) => ({
    hub_specification: product.hub_specification
      ? createHubSpecificationFormFromProduct(product.hub_specification)
      : null,
  }),
  validateProductSubmission: (payload) => validateHubDedicatedProductSubmission(payload),
  getProductDeclarationIdentifierValidationRules: () => ({
    requireManufacturerProductIdentifier: false,
  }),
  getAddProductVariantRestriction: (form) => form.parent_id
    ? '请在原语言商品中维护花鼓 SKU'
    : '',
  getRemoveProductVariantRestriction: (variant) => variant?.id
    ? '已保存的花鼓 SKU 请取消启用，保留销售记录'
    : '',
}

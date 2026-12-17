import {
  createEmptyWheelsetSpecificationForm,
  createWheelsetSpecificationFormFromProduct,
  normalizeWheelsetSpecificationForSubmission,
  validateWheelsetDedicatedProductSubmission,
} from './wheelsetDedicatedProductSpecificationFormValuesAndValidation'
import {
  createWheelsetSalesVariantAxleInterfaceForm,
  normalizeWheelsetSalesVariantAxleInterfaceForSubmission,
} from './salesVariantSharedAxleInterfaceCatalogFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildWheelsetSystemCategoryDisplayPath, requireWheelsetSystemCategory } from './wheelsetRequiredSystemCategorySelection'

const resolveWheelsetRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireWheelsetSystemCategory(categories),
  displayPath: buildWheelsetSystemCategoryDisplayPath(categories),
})

export const wheelsetDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveWheelsetRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? 'WHEELSET 商品分类不正确，请先检查系统分类配置'
    : `WHEELSET 商品必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取 WHEELSET 系统分类失败，请重试',
  initialProductVariantCount: 1,
  createEmptyProductFormFields: () => ({ wheelset_specification: createEmptyWheelsetSpecificationForm() }),
  resetProductFormFields: () => ({ wheelset_specification: null }),
  createEmptyProductVariantFormFields: () => ({ wheelset_variant_specification: createWheelsetSalesVariantAxleInterfaceForm() }),
  createProductVariantFormFieldsFromProduct: variant => ({
    wheelset_variant_specification: createWheelsetSalesVariantAxleInterfaceForm(variant.wheelset_variant_specification),
  }),
  normalizeProductFormFieldsForSubmission: form => ({
    wheelset_specification: normalizeWheelsetSpecificationForSubmission(form.wheelset_specification),
  }),
  normalizeProductVariantFormFieldsForSubmission: variant => ({
    wheelset_variant_specification: normalizeWheelsetSalesVariantAxleInterfaceForSubmission(variant.wheelset_variant_specification),
  }),
  createProductFormFieldsFromProduct: product => ({
    wheelset_specification: createWheelsetSpecificationFormFromProduct(product.wheelset_specification),
  }),
  validateProductSubmission: payload => validateWheelsetDedicatedProductSubmission(payload),
  getProductDeclarationIdentifierValidationRules: () => ({
    validateStandardProductIdentifierAsGtin: true,
  }),
}

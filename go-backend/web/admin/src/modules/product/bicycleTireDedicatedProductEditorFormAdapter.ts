import {
  createEmptyBicycleTireSpecificationForm,
  normalizeBicycleTireSpecificationForSubmission,
  validateBicycleTireDedicatedProductSubmission,
} from './bicycleTireDedicatedSpecificationFormValuesAndValidation'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { buildBicycleTireSystemCategoryDisplayPath, requireBicycleTireSystemCategory } from './bicycleTireRequiredSystemCategorySelection'

const resolveBicycleTireRequiredSystemCategory = (categories: ProductCategoryRecord[]) => ({
  category: requireBicycleTireSystemCategory(categories),
  displayPath: buildBicycleTireSystemCategoryDisplayPath(categories),
})

export const bicycleTireDedicatedProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  resolveRequiredSystemCategory: resolveBicycleTireRequiredSystemCategory,
  getSystemCategoryMismatchMessage: (mode, displayPath) => mode === 'edit'
    ? '外胎商品分类不正确，请先检查数据库迁移'
    : `自行车外胎必须归入 ${displayPath}`,
  systemCategoryLoadErrorMessage: '读取外胎系统分类失败，请重试',
  initialProductVariantCount: 1,
  createEmptyProductFormFields: () => ({ bicycle_tire_specification: createEmptyBicycleTireSpecificationForm() }),
  resetProductFormFields: () => ({ bicycle_tire_specification: null }),
  normalizeProductFormFieldsForSubmission: form => ({
    bicycle_tire_specification: normalizeBicycleTireSpecificationForSubmission(form.bicycle_tire_specification),
  }),
  createProductFormFieldsFromProduct: product => ({
    bicycle_tire_specification: product.bicycle_tire_specification
      ? { ...createEmptyBicycleTireSpecificationForm(), ...product.bicycle_tire_specification }
      : createEmptyBicycleTireSpecificationForm(),
  }),
  validateProductSubmission: payload => validateBicycleTireDedicatedProductSubmission(payload),
}

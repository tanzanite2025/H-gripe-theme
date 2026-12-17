import type { ProductCategoryRecord } from '@/api/productCategories'
import type { ProductDeclarationIdentifierValidationRules } from './productRequiredMerchantManufacturerAndOptionalStandardIdentifierValidation'

export interface ProductEditorProductTypeFormAdapter {
  resolveRequiredSystemCategory?(categories: ProductCategoryRecord[]): {
    category: ProductCategoryRecord
    displayPath: string
  }
  getSystemCategoryMismatchMessage?(mode: 'edit' | 'submit', displayPath: string): string
  systemCategoryLoadErrorMessage?: string
  initialProductStatus?: string
  initialProductVariantCount?: number
  createEmptyProductFormFields?(): Record<string, any>
  resetProductFormFields?(): Record<string, any>
  createEmptyProductVariantFormFields?(): Record<string, any>
  createProductVariantFormFieldsFromProduct?(variant: Record<string, any>): Record<string, any>
  normalizeProductFormFieldsForSubmission?(form: Record<string, any>): Record<string, any>
  normalizeProductVariantFormFieldsForSubmission?(variant: Record<string, any>): Record<string, any>
  createProductFormFieldsFromProduct?(product: Record<string, any>, variants?: Record<string, any>[]): Record<string, any>
  validateProductSubmission?(payload: Record<string, any>): Record<string, string>
  getProductDeclarationIdentifierValidationRules?(fields: Record<string, any>): ProductDeclarationIdentifierValidationRules
  filterProductVariantsForSubmission?(form: Record<string, any>, variants: Record<string, any>[]): Record<string, any>[]
  allowsEmptyVariantList?(form: Record<string, any>): boolean
  allowsIncompleteVariantDraft?(form: Record<string, any>): boolean
  getAddProductVariantRestriction?(form: Record<string, any>): string
  getRemoveProductVariantRestriction?(variant: Record<string, any>): string
}

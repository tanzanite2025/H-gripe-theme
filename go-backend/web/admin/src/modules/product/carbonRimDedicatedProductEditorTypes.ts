import type { ProductVariantForm } from './productEditorTypes'
import type { ProductFormRecord } from './productEditorTypes'
import type { CarbonRimSpecificationForm } from './carbonRimDedicatedSpecificationFormValuesAndValidation'
import type { CarbonRimVariantSpecificationForm } from './carbonRimDedicatedSpecificationFormValuesAndValidation'

export interface CarbonRimDedicatedProductVariantForm extends ProductVariantForm {
  carbon_rim_specification?: CarbonRimVariantSpecificationForm
}

export interface CarbonRimDedicatedProductEditorForm extends ProductFormRecord {
  product_type: 'carbon_rim'
  carbon_rim_specification?: CarbonRimSpecificationForm | null
}

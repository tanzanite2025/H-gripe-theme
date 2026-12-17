import type { SpokeNippleProductSpecificationForm } from './spokeNippleDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

export interface SpokeNippleDedicatedProductEditorForm extends ProductFormRecord {
  spoke_nipple_specification?: SpokeNippleProductSpecificationForm | null
}

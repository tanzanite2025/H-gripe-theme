import type { CarbonSpokeProductSpecificationForm } from './carbonSpokeDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

export interface CarbonSpokeDedicatedProductEditorForm extends ProductFormRecord {
  product_type: 'carbon_spoke'
  carbon_spoke_specification?: CarbonSpokeProductSpecificationForm | null
}

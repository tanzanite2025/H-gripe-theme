import type { SpokesProductSpecificationForm } from './spokesDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

export interface SpokesDedicatedProductEditorForm extends ProductFormRecord {
  spoke_specification?: SpokesProductSpecificationForm | null
}

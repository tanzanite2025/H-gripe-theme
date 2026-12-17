import type { BicycleTireSpecificationForm } from './bicycleTireDedicatedSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

export interface BicycleTireDedicatedProductEditorForm extends ProductFormRecord {
  bicycle_tire_specification?: BicycleTireSpecificationForm | null
}

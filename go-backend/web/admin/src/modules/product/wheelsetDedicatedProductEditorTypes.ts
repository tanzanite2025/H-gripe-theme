import type { ProductVariantForm } from './productEditorTypes'
import type { WheelsetSalesVariantAxleInterfaceForm } from './salesVariantSharedAxleInterfaceCatalogFormValuesAndValidation'
import type { WheelsetSpecificationForm } from './wheelsetDedicatedProductSpecificationFormValuesAndValidation'
import type { ProductFormRecord } from './productEditorTypes'

export interface WheelsetDedicatedProductVariantForm extends ProductVariantForm {
  wheelset_variant_specification?: WheelsetSalesVariantAxleInterfaceForm
}

export interface WheelsetDedicatedProductEditorForm extends ProductFormRecord {
  wheelset_specification?: WheelsetSpecificationForm | null
}

import type { ProductFormRecord, ProductVariantForm } from './productEditorTypes'
import type {
  HubSpecificationForm,
  HubVariantSpecificationForm,
} from './hubDedicatedProductSpecificationFormValuesAndValidation'

export interface HubDedicatedProductVariantForm extends ProductVariantForm {
  hub_variant_specification?: HubVariantSpecificationForm
}

export interface HubDedicatedProductEditorForm extends ProductFormRecord {
  hub_specification?: HubSpecificationForm | null
}

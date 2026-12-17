import type { GenericProductSchemaForm } from './genericProductSchemaFormTypes'
import type { ProductFormRecord } from './productEditorTypes'

export interface GenericProductEditorForm extends ProductFormRecord {
  product_type?: ''
  generic_product_schema?: GenericProductSchemaForm | null
}

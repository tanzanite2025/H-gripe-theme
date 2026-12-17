import type { GenericProductSchemaForm } from './genericProductSchemaFormTypes'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'

const createEmptyGenericProductSchemaForm = (): GenericProductSchemaForm => ({
  schema_version: 1,
  model: '',
  material: '',
  color: '',
  size: '',
  weight_g: null,
})

const normalizeGenericProductSchemaForSubmission = (
  value: GenericProductSchemaForm | null | undefined,
): GenericProductSchemaForm | null | undefined => {
  if (!value) return undefined
  const model = String(value.model || '').trim()
  const material = String(value.material || '').trim()
  const color = String(value.color || '').trim()
  const size = String(value.size || '').trim()
  const weight = value.weight_g == null ? null : Number(value.weight_g)
  if (!model && !material && !color && !size && (!weight || !Number.isFinite(weight) || weight <= 0)) return null
  return {
    schema_version: 1,
    model,
    material,
    color,
    size,
    weight_g: weight && Number.isFinite(weight) && weight > 0 ? weight : null,
  }
}

export const genericProductEditorFormAdapter: ProductEditorProductTypeFormAdapter = {
  createEmptyProductFormFields: () => ({ generic_product_schema: createEmptyGenericProductSchemaForm() }),
  resetProductFormFields: () => ({ generic_product_schema: createEmptyGenericProductSchemaForm() }),
  normalizeProductFormFieldsForSubmission: form => ({
    generic_product_schema: normalizeGenericProductSchemaForSubmission(form.generic_product_schema),
  }),
  createProductFormFieldsFromProduct: product => ({
    generic_product_schema: product.generic_product_schema
      ? { ...createEmptyGenericProductSchemaForm(), ...product.generic_product_schema }
      : createEmptyGenericProductSchemaForm(),
  }),
}

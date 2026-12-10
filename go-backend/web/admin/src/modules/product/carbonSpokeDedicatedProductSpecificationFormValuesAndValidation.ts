export const carbonSpokeEndFittingMaterialChoices = [
  { value: 'aluminum_alloy', label: '铝合金' },
  { value: 'stainless_steel', label: '不锈钢' },
  { value: 'alloy_steel', label: '合金钢' },
  { value: 'titanium_alloy', label: '钛合金' },
  { value: 'carbon_fiber', label: '碳纤维' },
  { value: 'other', label: '其他材质' },
] as const

export const carbonSpokeMidsectionProfileChoices = [
  { value: 'bladed', label: '扁平截面（气动扁条）' },
  { value: 'round', label: '圆形截面' },
  { value: 'oval', label: '椭圆截面' },
  { value: 'other', label: '其他截面' },
] as const

export const carbonSpokeHubCompatibilityChoices = [
  { value: 'standard_hub', label: '适配常规花鼓' },
  { value: 'dedicated_hub_required', label: '需使用专用花鼓' },
] as const

export interface CarbonSpokeProductSpecificationForm {
  schema_version: 1
  model: string
  body_material: 'carbon_fiber'
  length_mm: number | string | null
  midsection_profile: '' | typeof carbonSpokeMidsectionProfileChoices[number]['value']
  body_width_mm: number | string | null
  body_thickness_mm: number | string | null
  hub_end_interface: string
  hub_end_material: '' | typeof carbonSpokeEndFittingMaterialChoices[number]['value']
  hub_end_material_detail: string
  rim_end_interface: string
  rim_end_material: '' | typeof carbonSpokeEndFittingMaterialChoices[number]['value']
  rim_end_material_detail: string
  hub_compatibility: '' | typeof carbonSpokeHubCompatibilityChoices[number]['value']
  hub_compatibility_notes: string
  net_weight_grams: number | string | null
  technical_notes: string
}

export const carbonSpokeMidsectionMeasurementFields = [
  { key: 'body_width_mm', label: '中段截面宽度（mm）' },
  { key: 'body_thickness_mm', label: '中段截面厚度（mm）' },
] as const

const carbonSpokeSpecificationMeasurementFields = [
  { key: 'length_mm', label: '辐条长度（mm）' },
  ...carbonSpokeMidsectionMeasurementFields,
  { key: 'net_weight_grams', label: '单支净重（g）' },
] as const

export const createCarbonSpokeProductSpecificationForm = (
  specification?: Partial<CarbonSpokeProductSpecificationForm> | null,
): CarbonSpokeProductSpecificationForm => ({
  schema_version: 1,
  body_material: 'carbon_fiber',
  model: specification?.model ?? '',
  length_mm: specification?.length_mm ?? null,
  midsection_profile: specification?.midsection_profile ?? '',
  body_width_mm: specification?.body_width_mm ?? null,
  body_thickness_mm: specification?.body_thickness_mm ?? null,
  hub_end_interface: specification?.hub_end_interface ?? '',
  hub_end_material: specification?.hub_end_material ?? '',
  hub_end_material_detail: specification?.hub_end_material_detail ?? '',
  rim_end_interface: specification?.rim_end_interface ?? '',
  rim_end_material: specification?.rim_end_material ?? '',
  rim_end_material_detail: specification?.rim_end_material_detail ?? '',
  hub_compatibility: specification?.hub_compatibility ?? '',
  hub_compatibility_notes: specification?.hub_compatibility_notes ?? '',
  net_weight_grams: specification?.net_weight_grams ?? null,
  technical_notes: specification?.technical_notes ?? '',
})

const normalizeOptionalCarbonSpokeMeasurement = (value: number | string | null): number | undefined => (
  value == null || String(value).trim() === '' ? undefined : Number(value)
)

export const normalizeCarbonSpokeSpecificationForSubmission = (form: CarbonSpokeProductSpecificationForm) => ({
  schema_version: form.schema_version,
  body_material: form.body_material,
  model: form.model.trim(),
  length_mm: normalizeOptionalCarbonSpokeMeasurement(form.length_mm),
  midsection_profile: form.midsection_profile || undefined,
  body_width_mm: normalizeOptionalCarbonSpokeMeasurement(form.body_width_mm),
  body_thickness_mm: normalizeOptionalCarbonSpokeMeasurement(form.body_thickness_mm),
  hub_end_interface: form.hub_end_interface.trim() || undefined,
  hub_end_material: form.hub_end_material || undefined,
  hub_end_material_detail: form.hub_end_material_detail.trim() || undefined,
  rim_end_interface: form.rim_end_interface.trim() || undefined,
  rim_end_material: form.rim_end_material || undefined,
  rim_end_material_detail: form.rim_end_material_detail.trim() || undefined,
  hub_compatibility: form.hub_compatibility || undefined,
  hub_compatibility_notes: form.hub_compatibility_notes.trim() || undefined,
  net_weight_grams: normalizeOptionalCarbonSpokeMeasurement(form.net_weight_grams),
  technical_notes: form.technical_notes.trim() || undefined,
})

export const validateCarbonSpokeSpecificationForSubmission = (
  specification?: ReturnType<typeof normalizeCarbonSpokeSpecificationForSubmission>,
): string | undefined => {
  if (!specification?.model) return '请填写碳纤维辐条型号'
  if (specification.hub_end_material === 'other' && !specification.hub_end_material_detail) return '请填写花鼓端接头的具体材质'
  if (specification.rim_end_material === 'other' && !specification.rim_end_material_detail) return '请填写轮圈端接头的具体材质'
  for (const field of carbonSpokeSpecificationMeasurementFields) {
    const value = specification[field.key]
    if (value !== undefined && (!Number.isFinite(value) || value <= 0)) {
      return `${field.label}必须大于 0`
    }
  }
}

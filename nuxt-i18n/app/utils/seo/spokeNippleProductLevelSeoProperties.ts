import type { SpokeNippleProductSpecification } from '~/types/productDetail'
import type { ProductSeoPropertyValue, ProductSeoQuantitativeValue } from './types'

export interface SpokeNippleProductLevelSeoProperties {
  model?: string
  material?: string
  color?: string
  additionalProperties: ProductSeoPropertyValue[]
}

const cleanText = (value: string | null | undefined): string => String(value || '').trim()

const quantitativeValue = (value: number | null | undefined, unitCode: string): ProductSeoQuantitativeValue | null => {
  const normalized = Number(value)
  if (!Number.isFinite(normalized) || normalized <= 0) return null
  return { '@type': 'QuantitativeValue', value: normalized, unitCode }
}

export function buildSpokeNippleProductLevelSeoProperties(
  specification?: SpokeNippleProductSpecification | null,
): SpokeNippleProductLevelSeoProperties {
  if (!specification) return { additionalProperties: [] }

  const additionalProperties: ProductSeoPropertyValue[] = []
  const appendText = (propertyID: string, name: string, value: string | null | undefined) => {
    const normalized = cleanText(value)
    if (normalized) additionalProperties.push({ '@type': 'PropertyValue', propertyID, name, value: normalized })
  }
  const appendTexts = (propertyID: string, name: string, values: string[] | null | undefined) => {
    for (const value of values || []) appendText(propertyID, name, value)
  }
  const appendQuantity = (propertyID: string, name: string, value: number | null | undefined) => {
    const normalized = quantitativeValue(value, 'MMT')
    if (normalized) additionalProperties.push({ '@type': 'PropertyValue', propertyID, name, value: normalized })
  }

  const model = cleanText(specification.model_name) || undefined
  const colors = (specification.color_options || []).map(cleanText).filter(Boolean)
  appendText('manufacturer-family', 'Manufacturer family', specification.manufacturer_family)
  appendText('thread-standard', 'Thread standard', specification.thread_standard)
  appendText('rim-nipple-position', 'Rim nipple position', specification.rim_nipple_position === 'internal' ? 'Internal' : specification.rim_nipple_position === 'external' ? 'External' : undefined)
  appendText('anti-loosening-method', 'Anti-loosening method', antiLooseningMethodLabel(specification.anti_loosening_method))
  appendText('head-type', 'Head type', specification.head_type)
  appendText('coating', 'Coating', specification.coating)
  appendText('manufacturer-description', 'Manufacturer description', specification.manufacturer_description)
  appendTexts('compatible-spoke-gauge', 'Compatible spoke gauge', specification.compatible_spoke_gauges)
  for (const [index, length] of (specification.length_options_mm || []).entries()) {
    appendQuantity(`length-option-${index + 1}-mm`, 'Available nipple length', length)
  }
  appendQuantity('head-diameter-mm', 'Head diameter', specification.head_diameter_mm)
  appendTexts('manufacturer-option', 'Manufacturer option', specification.manufacturer_options)
  appendTexts('manufacturer-claim', 'Manufacturer claim', specification.manufacturer_claims)

  return {
    ...(model ? { model } : {}),
    ...(cleanText(specification.material) ? { material: cleanText(specification.material) } : {}),
    ...(colors.length === 1 ? { color: colors[0] } : {}),
    additionalProperties,
  }
}

function antiLooseningMethodLabel(method: SpokeNippleProductSpecification['anti_loosening_method']): string | undefined {
  switch (method) {
    case 'none': return 'No anti-loosening feature (manufacturer specified)'
    case 'mechanical_self_locking': return 'Mechanical self-locking design'
    case 'thread_locking_treatment': return 'Thread locking treatment'
    case 'manufacturer_specific': return 'Manufacturer-specific anti-loosening system'
    default: return undefined
  }
}

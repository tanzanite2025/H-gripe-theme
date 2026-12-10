import type { CarbonSpokeEndFittingMaterial, CarbonSpokeProductSpecification } from '~/types/productDetail'
import type { ProductSeoPropertyValue } from './types'

const carbonSpokeEndFittingMaterialLabels: Record<CarbonSpokeEndFittingMaterial, string> = {
  aluminum_alloy: 'Aluminum alloy',
  stainless_steel: 'Stainless steel',
  alloy_steel: 'Alloy steel',
  titanium_alloy: 'Titanium alloy',
  carbon_fiber: 'Carbon fiber',
  other: 'Other material',
}

const carbonSpokeMidsectionProfileLabels: Record<NonNullable<CarbonSpokeProductSpecification['midsection_profile']>, string> = {
  bladed: 'Bladed',
  round: 'Round',
  oval: 'Oval',
  other: 'Other profile',
}

const carbonSpokeHubCompatibilityLabels: Record<NonNullable<CarbonSpokeProductSpecification['hub_compatibility']>, string> = {
  standard_hub: 'Compatible with standard hubs',
  dedicated_hub_required: 'Dedicated hub required',
}

export function buildCarbonSpokeProductLevelSeoProperties(specification?: CarbonSpokeProductSpecification) {
  if (!specification) return undefined

  const additionalProperties: ProductSeoPropertyValue[] = []
  for (const [propertyID, name, value, unitCode] of [
    ['length_mm', 'Spoke length', specification.length_mm, 'MMT'],
    ['body_width_mm', 'Midsection width', specification.body_width_mm, 'MMT'],
    ['body_thickness_mm', 'Midsection thickness', specification.body_thickness_mm, 'MMT'],
    ['net_weight_grams', 'Net weight per spoke', specification.net_weight_grams, 'GRM'],
  ] as const) {
    if (value == null || !Number.isFinite(value) || value <= 0) continue
    additionalProperties.push({
      '@type': 'PropertyValue',
      propertyID,
      name,
      value: { '@type': 'QuantitativeValue', value, unitCode },
    })
  }
  for (const [propertyID, name, value] of [
    ['midsection_profile', 'Spoke midsection profile', specification.midsection_profile && carbonSpokeMidsectionProfileLabels[specification.midsection_profile]],
    ['hub_end_interface', 'Hub-end interface', specification.hub_end_interface],
    ['hub_end_material', 'Hub-end fitting material', specification.hub_end_material && carbonSpokeEndFittingMaterialLabels[specification.hub_end_material]],
    ['hub_end_material_detail', 'Hub-end fitting material details', specification.hub_end_material_detail],
    ['rim_end_interface', 'Rim-end interface', specification.rim_end_interface],
    ['rim_end_material', 'Rim-end fitting material', specification.rim_end_material && carbonSpokeEndFittingMaterialLabels[specification.rim_end_material]],
    ['rim_end_material_detail', 'Rim-end fitting material details', specification.rim_end_material_detail],
    ['hub_compatibility', 'Hub compatibility requirement', specification.hub_compatibility && carbonSpokeHubCompatibilityLabels[specification.hub_compatibility]],
    ['hub_compatibility_notes', 'Hub compatibility details', specification.hub_compatibility_notes],
    ['technical_notes', 'Technical notes', specification.technical_notes],
  ] as const) {
    if (!value?.trim()) continue
    additionalProperties.push({ '@type': 'PropertyValue', propertyID, name, value })
  }
  return {
    model: specification.model,
    material: 'Carbon fiber',
    additionalProperties,
  }
}

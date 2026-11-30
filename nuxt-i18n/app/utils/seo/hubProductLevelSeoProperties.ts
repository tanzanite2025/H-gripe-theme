import type { HubProductSpecification, HubVariantPositionConfiguration, HubVariantSpecification } from '~/types/productDetail'
import type { ProductSeoPropertyValue, ProductSeoQuantitativeValue } from './types'

export interface HubProductLevelSeoProperties {
  model?: string
  material?: string
  additionalProperties: ProductSeoPropertyValue[]
}

export interface HubVariantSeoProperties {
  weightGrams?: number
  additionalProperties: ProductSeoPropertyValue[]
}

const cleanText = (value: string | null | undefined): string => String(value || '').trim()

const quantitativeValue = (value: number | null | undefined, unitCode: string): ProductSeoQuantitativeValue | null => {
  const normalized = Number(value)
  if (!Number.isFinite(normalized) || normalized <= 0) return null
  return { '@type': 'QuantitativeValue', value: normalized, unitCode }
}

const appendText = (properties: ProductSeoPropertyValue[], propertyID: string, name: string, value: string | null | undefined): void => {
  const normalized = cleanText(value)
  if (normalized) properties.push({ '@type': 'PropertyValue', propertyID, name, value: normalized })
}

const appendQuantity = (properties: ProductSeoPropertyValue[], propertyID: string, name: string, value: number | null | undefined, unitCode: string): void => {
  const normalized = quantitativeValue(value, unitCode)
  if (normalized) properties.push({ '@type': 'PropertyValue', propertyID, name, value: normalized })
}

const appendHubPositionFacts = (
  properties: ProductSeoPropertyValue[],
  position: 'front' | 'rear',
  facts?: HubProductSpecification['front_hub'],
): void => {
  if (!facts) return
  const label = position === 'front' ? 'Front hub' : 'Rear hub'
  appendText(properties, `${position}-hub-material`, `${label} material`, facts.material)
  appendText(properties, `${position}-hub-bearing-type`, `${label} bearing type`, facts.bearing_type)
  const geometry = facts.spoke_flange_geometry
  if (!geometry) return
  appendQuantity(properties, `${position}-left-flange-distance-from-center-mm`, `${label} left flange distance from center`, geometry.left_flange_distance_from_center_mm, 'MMT')
  appendQuantity(properties, `${position}-right-flange-distance-from-center-mm`, `${label} right flange distance from center`, geometry.right_flange_distance_from_center_mm, 'MMT')
  appendQuantity(properties, `${position}-left-flange-pcd-mm`, `${label} left flange PCD`, geometry.left_flange_pcd_mm, 'MMT')
  appendQuantity(properties, `${position}-right-flange-pcd-mm`, `${label} right flange PCD`, geometry.right_flange_pcd_mm, 'MMT')
}

export function buildHubProductLevelSeoProperties(specification?: HubProductSpecification | null): HubProductLevelSeoProperties {
  if (!specification) return { additionalProperties: [] }
  const additionalProperties: ProductSeoPropertyValue[] = []
  appendText(additionalProperties, 'sales-unit', 'Sales unit', specification.sales_unit)
  for (const use of specification.riding_uses || []) appendText(additionalProperties, 'riding-use', 'Intended riding use', use)
  appendHubPositionFacts(additionalProperties, 'front', specification.front_hub)
  appendHubPositionFacts(additionalProperties, 'rear', specification.rear_hub)
  const frontMaterial = cleanText(specification.front_hub?.material)
  const rearMaterial = cleanText(specification.rear_hub?.material)
  const material = frontMaterial && frontMaterial === rearMaterial
    ? frontMaterial
    : frontMaterial && !rearMaterial
      ? frontMaterial
      : rearMaterial && !frontMaterial
        ? rearMaterial
        : undefined
  return {
    model: cleanText(specification.model) || undefined,
    material,
    additionalProperties,
  }
}

const appendHubVariantPositionConfiguration = (
  properties: ProductSeoPropertyValue[],
  position: 'front' | 'rear',
  configuration?: HubVariantPositionConfiguration,
): void => {
  if (!configuration) return
  const label = position === 'front' ? 'Front hub' : 'Rear hub'
  appendText(properties, `${position}-axle-type`, `${label} axle type`, configuration.axle_type)
  appendText(properties, `${position}-axle-standard`, `${label} axle standard`, configuration.axle_standard)
  appendQuantity(properties, `${position}-axle-spacing-mm`, `${label} over-locknut spacing`, configuration.axle_spacing_mm, 'MMT')
  appendText(properties, `${position}-brake-interface`, `${label} brake interface`, configuration.brake_interface)
  appendQuantity(properties, `${position}-spoke-hole-count`, `${label} spoke hole count`, configuration.spoke_hole_count, 'C62')
  appendText(properties, `${position}-spoke-hole-distribution`, `${label} spoke hole distribution`, configuration.spoke_hole_distribution)
  appendText(properties, `${position}-spoke-head-style`, `${label} spoke head style`, configuration.spoke_head_style)
  appendQuantity(properties, `${position}-spoke-hole-diameter-mm`, `${label} spoke hole diameter`, configuration.spoke_hole_diameter_mm, 'MMT')
  appendQuantity(properties, `${position}-hub-weight-g`, `${label} net weight`, configuration.weight_g, 'GRM')
  if (position === 'rear') {
    appendText(properties, 'rear-drive-interface', 'Rear drive interface', configuration.drive_interface)
    appendText(properties, 'rear-freehub-body', 'Rear freehub body', configuration.freehub_body)
  }
}

export function buildHubVariantSeoProperties(specification?: HubVariantSpecification | null): HubVariantSeoProperties {
  if (!specification) return { additionalProperties: [] }
  const additionalProperties: ProductSeoPropertyValue[] = []
  appendHubVariantPositionConfiguration(additionalProperties, 'front', specification.front_hub)
  appendHubVariantPositionConfiguration(additionalProperties, 'rear', specification.rear_hub)
  const frontWeight = specification.front_hub?.weight_g
  const rearWeight = specification.rear_hub?.weight_g
  const weightValues = [frontWeight, rearWeight].filter((value): value is number => Number.isFinite(value) && Number(value) > 0)
  const expectedWeightCount = Number(Boolean(specification.front_hub)) + Number(Boolean(specification.rear_hub))
  const weightGrams = weightValues.length === expectedWeightCount
    ? weightValues.reduce((total, value) => total + value, 0)
    : undefined
  return { weightGrams, additionalProperties }
}

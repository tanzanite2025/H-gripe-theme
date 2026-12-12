import type { ProductSpecValue } from '~/types/productDetail'
import type { ProductSeoPropertyValue, ProductSeoQuantitativeValue } from './types'

export interface WheelsetProductLevelSeoProperties {
  weightGrams?: number
  additionalProperties: ProductSeoPropertyValue[]
}

const quantitativeValue = (value: number | null | undefined, unitCode: string): ProductSeoQuantitativeValue | null => {
  const normalized = Number(value)
  if (!Number.isFinite(normalized) || normalized <= 0) return null
  return { '@type': 'QuantitativeValue', value: normalized, unitCode }
}

export function buildWheelsetProductLevelSeoProperties(
  specificationValues?: ProductSpecValue[] | null,
): WheelsetProductLevelSeoProperties {
  const visibleSpecificationValues = (specificationValues || []).filter((item) => (
    item.definition?.is_visible !== false
    && Boolean(item.definition?.slug)
    && item.value != null
    && item.value !== ''
  ))
  const netWeightValue = visibleSpecificationValues.find((item) => item.definition?.slug === 'net-weight')?.value
  const netWeight = quantitativeValue(netWeightValue == null ? undefined : Number(netWeightValue), 'GRM')
  const additionalProperties: ProductSeoPropertyValue[] = visibleSpecificationValues
    .filter((item) => item.definition?.slug !== 'net-weight')
    .flatMap((item) => {
      const definition = item.definition
      const value = String(item.value).trim()
      if (!definition?.slug || !definition.name || !value) return []
      return [{
        '@type': 'PropertyValue' as const,
        propertyID: definition.slug,
        name: definition.name,
        value,
        ...(definition.unit ? { unitText: definition.unit } : {}),
      }]
    })

  return {
    ...(netWeight ? { weightGrams: netWeight.value } : {}),
    additionalProperties,
  }
}

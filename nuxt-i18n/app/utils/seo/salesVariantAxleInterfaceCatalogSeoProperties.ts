import type { ProductVariant } from '~/types/productDetail'
import type { ProductSeoPropertyValue } from './types'

export function buildSalesVariantAxleInterfaceCatalogSeoProperties(variant: ProductVariant): ProductSeoPropertyValue[] {
  const properties: ProductSeoPropertyValue[] = []
  for (const position of ['front', 'rear'] as const) {
    const codes = variant.wheelset_variant_specification?.[`${position}_wheel`]?.axle_interface_standard_codes
      || variant.hub_variant_specification?.[`${position}_hub`]?.axle_interface_standard_codes || []
    for (const code of codes) {
      const standard = variant.axle_interface_standards?.find(standard => standard.standard_code === code && standard.position === position)
      if (!standard || !['active', 'retired'].includes(standard.lifecycle_status)) continue
      properties.push({ '@type': 'PropertyValue', propertyID: `${position}-axle-interface-standard-code`, name: `${position} axle interface standard`, value: code })
      properties.push({ '@type': 'PropertyValue', propertyID: `${position}-axle-interface-standard-name`, name: `${position} axle interface`, value: standard.display_name })
      properties.push({ '@type': 'PropertyValue', propertyID: `${position}-hub-over-locknut-dimension-mm`, name: `${position} over-locknut dimension`, value: { '@type': 'QuantitativeValue', value: standard.hub_over_locknut_dimension_mm, unitCode: 'MMT' } })
      if (standard.dropout_interface_diameter_mm != null) properties.push({ '@type': 'PropertyValue', propertyID: `${position}-dropout-interface-diameter-mm`, name: `${position} dropout interface diameter`, value: { '@type': 'QuantitativeValue', value: standard.dropout_interface_diameter_mm, unitCode: 'MMT' } })
    }
  }
  return properties
}

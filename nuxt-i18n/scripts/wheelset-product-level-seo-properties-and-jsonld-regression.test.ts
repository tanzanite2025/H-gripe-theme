import assert from 'node:assert/strict'
import type { ProductSpecValue } from '../app/types/productDetail'
import { buildProductSeoDocument } from '../app/utils/seo/product'
import { buildWheelsetProductLevelSeoProperties } from '../app/utils/seo/wheelsetProductLevelSeoProperties'

const createWheelsetProductSpecificationSeoValue = (
  slug: string,
  name: string,
  value: string,
  unit = '',
): ProductSpecValue => ({
  value,
  definition: {
    slug,
    name,
    group: 'Wheelset specifications',
    field_type: 'text',
    unit,
    is_visible: true,
  },
})

const wheelsetSpecificationValues: ProductSpecValue[] = [
  createWheelsetProductSpecificationSeoValue('riding-uses', 'Intended riding uses', 'Gravel 碎石骑行 / 旅行 / Bikepacking'),
  createWheelsetProductSpecificationSeoValue('front-wheel-size', 'Front wheel size', '700C'),
  createWheelsetProductSpecificationSeoValue('front-spoke-hole-count', 'Front spoke hole count', '24', 'holes'),
  createWheelsetProductSpecificationSeoValue('front-lacing-pattern', 'Front lacing pattern', '2x, 3x'),
  createWheelsetProductSpecificationSeoValue('front-rim-material', 'Front rim material', 'Carbon fiber'),
  createWheelsetProductSpecificationSeoValue('front-hub-material', 'Front hub material', 'Aluminum'),
  createWheelsetProductSpecificationSeoValue('front-spoke-material', 'Front spoke material', 'Stainless steel'),
  createWheelsetProductSpecificationSeoValue('front-rim-depth', 'Front rim depth', '45', 'mm'),
  createWheelsetProductSpecificationSeoValue('rear-wheel-size', 'Rear wheel size', '650B'),
  createWheelsetProductSpecificationSeoValue('rear-spoke-hole-count', 'Rear spoke hole count', '28', 'holes'),
  createWheelsetProductSpecificationSeoValue('rear-freehub-body', 'Rear freehub body', 'XDR'),
  createWheelsetProductSpecificationSeoValue('net-weight', 'Wheelset net weight', '1590', 'g'),
  createWheelsetProductSpecificationSeoValue('maximum-system-weight', 'Maximum system weight', '120', 'kg'),
  createWheelsetProductSpecificationSeoValue('certifications', 'Certifications', 'UCI approval'),
]

const properties = buildWheelsetProductLevelSeoProperties(wheelsetSpecificationValues)
assert.equal(properties.weightGrams, 1590)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'front-spoke-hole-count'),
  { '@type': 'PropertyValue', propertyID: 'front-spoke-hole-count', name: 'Front spoke hole count', value: '24', unitText: 'holes' },
)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'front-rim-material'),
  { '@type': 'PropertyValue', propertyID: 'front-rim-material', name: 'Front rim material', value: 'Carbon fiber' },
)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'front-hub-material'),
  { '@type': 'PropertyValue', propertyID: 'front-hub-material', name: 'Front hub material', value: 'Aluminum' },
)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'front-spoke-material'),
  { '@type': 'PropertyValue', propertyID: 'front-spoke-material', name: 'Front spoke material', value: 'Stainless steel' },
)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'front-rim-depth'),
  { '@type': 'PropertyValue', propertyID: 'front-rim-depth', name: 'Front rim depth', value: '45', unitText: 'mm' },
)
assert.deepEqual(
  properties.additionalProperties.find((property) => property.propertyID === 'rear-freehub-body'),
  { '@type': 'PropertyValue', propertyID: 'rear-freehub-body', name: 'Rear freehub body', value: 'XDR' },
)
assert.ok(!properties.additionalProperties.some((property) => property.propertyID === 'net-weight'))

const document = buildProductSeoDocument({
  name: 'Mixed diameter wheelset',
  mpn: 'FACTORY-WHEELSET-001',
  gtin: '00012345678905',
  imageUrls: ['/wheelset.webp'],
  weightGrams: properties.weightGrams,
  additionalProperties: properties.additionalProperties,
  offer: { price: '1299.00', currency: 'USD', availability: 'in_stock' },
}, { siteOrigin: 'https://example.com', localizedPath: '/products/mixed-diameter-wheelset' })
assert.equal(document.schema?.['@type'], 'Product')
if (document.schema?.['@type'] !== 'Product') throw new Error('Expected a wheelset Product schema')
assert.equal(document.schema.mpn, 'FACTORY-WHEELSET-001')
assert.equal(document.schema.gtin, '00012345678905')
assert.deepEqual(document.schema.weight, { '@type': 'QuantitativeValue', value: 1590, unitCode: 'GRM' })
assert.equal(document.schema.additionalProperty?.find((property) => property.propertyID === 'front-wheel-size')?.value, '700C')
assert.equal(document.schema.additionalProperty?.find((property) => property.propertyID === 'rear-wheel-size')?.value, '650B')
assert.equal(document.schema.additionalProperty?.find((property) => property.propertyID === 'rear-spoke-hole-count')?.value, '28')
assert.ok(!Object.hasOwn(document.schema, 'material'))

const documentWithoutIdentifiers = buildProductSeoDocument({
  name: 'Wheelset without optional GTIN',
  mpn: 'FACTORY-WHEELSET-002',
  gtin: '',
  imageUrls: ['/wheelset.webp'],
}, { siteOrigin: 'https://example.com', localizedPath: '/products/wheelset-without-gtin' })
assert.equal(documentWithoutIdentifiers.schema?.['@type'], 'Product')
if (documentWithoutIdentifiers.schema?.['@type'] !== 'Product') throw new Error('Expected a Product schema without GTIN')
assert.equal(documentWithoutIdentifiers.schema.mpn, 'FACTORY-WHEELSET-002')
assert.ok(!Object.hasOwn(documentWithoutIdentifiers.schema, 'gtin'))

const emptyOptionalFacts = buildWheelsetProductLevelSeoProperties([])
assert.equal(emptyOptionalFacts.weightGrams, undefined)
assert.deepEqual(emptyOptionalFacts.additionalProperties, [])

console.log('PASS wheelset JSON-LD uses the backend-projected schema values and omits absent facts')

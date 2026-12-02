import { buildSalesVariantAxleInterfaceCatalogSeoProperties } from '../../app/utils/seo/salesVariantAxleInterfaceCatalogSeoProperties'
import type { ProductVariant, BicycleAxleInterfaceStandardReference } from '../../app/types/productDetail'
import assert from 'node:assert/strict'
import { buildProductSeoDocument } from '../../app/utils/seo/product'
import { createSeoJsonLdScript } from '../../app/utils/seo/jsonLd'
import { extractProductDetailPayload } from '../../app/utils/productDetail'
import { buildHubProductLevelSeoProperties, buildHubVariantSeoProperties } from '../../app/utils/seo/hubProductLevelSeoProperties'

assert.equal(extractProductDetailPayload({ data: [], items: [] }), null)
assert.equal(extractProductDetailPayload({ data: {} }), null)
assert.equal(extractProductDetailPayload([]), null)
assert.equal(
  extractProductDetailPayload(
    { data: { id: 42, name: 'Demo Product', slug: 'other-product' } },
    'demo-product',
  ),
  null,
)
assert.equal(
  extractProductDetailPayload({
    data: { id: 42, name: 'Demo Product', slug: 'demo-product' },
  })?.slug,
  'demo-product',
)

const seo = buildProductSeoDocument(
  {
    name: 'Demo Product',
    brand: 'HACK-GRIPE',
    category: ' 碳纤维车圈 ',
    metaTitle: 'Demo Product | Brand',
    metaDescription: '<p>Clean <strong>description</strong>.</p>',
    imageUrls: ['/media/demo.jpg', '', null, '/media/demo.jpg'],
    sku: 'SKU-001',
    offer: {
      price: 123.45,
      currency: 'usd',
      availability: 'in_stock',
    },
    aggregateRating: {
      ratingValue: 4.6,
      reviewCount: 12,
    },
    shippingDetails: {
      country: 'us',
      amount: 0,
      currency: 'usd',
      freeShipping: true,
      etaMinDays: 3,
      etaMaxDays: 7,
    },
  },
  {
    siteOrigin: 'https://example.com',
    localizedPath: '/zh_cn/products/demo-product',
  },
)

assert.equal(seo.title, 'Demo Product | Brand')
assert.equal(seo.description, 'Clean description.')
assert.deepEqual(seo.images, ['https://example.com/media/demo.jpg'])
assert.equal(seo.canonicalUrl, 'https://example.com/zh_cn/products/demo-product')
assert.equal(seo.schema?.name, 'Demo Product')
assert.equal(seo.schema?.category, '碳纤维车圈')
assert.deepEqual(seo.schema?.brand, { '@type': 'Brand', name: 'HACK-GRIPE' })
if (seo.schema?.['@type'] !== 'Product') {
  throw new Error('Expected a Product schema for a single configuration.')
}
assert.deepEqual(seo.schema.image, ['https://example.com/media/demo.jpg'])
assert.equal(seo.schema.sku, 'SKU-001')
assert.equal(seo.schema.offers?.price, '123.45')
assert.equal(seo.schema.offers?.priceCurrency, 'USD')
assert.equal(seo.schema.offers?.availability, 'https://schema.org/InStock')
assert.deepEqual(seo.schema.aggregateRating, {
  '@type': 'AggregateRating',
  ratingValue: 4.6,
  reviewCount: 12,
  ratingCount: 12,
  bestRating: 5,
  worstRating: 1,
})
assert.deepEqual(seo.schema.offers?.shippingDetails, {
  '@type': 'OfferShippingDetails',
  shippingRate: { '@type': 'MonetaryAmount', value: 0, currency: 'USD' },
  shippingDestination: { '@type': 'DefinedRegion', addressCountry: 'US' },
  deliveryTime: {
    '@type': 'ShippingDeliveryTime',
    transitTime: {
      '@type': 'QuantitativeValue',
      minValue: 3,
      maxValue: 7,
      unitCode: 'DAY',
    },
  },
})

const groupSeo = buildProductSeoDocument(
  {
    name: 'Variant Product',
    category: 'Carbon Fiber Rims',
    productGroupId: 'product-42',
    variesBy: ['https://schema.org/color'],
    imageUrls: ['/media/variant.jpg'],
    variants: [
      {
        id: 1,
        name: 'Variant Product Red',
        sku: 'RED-001',
        price: 99,
        currency: 'USD',
        availability: 'in_stock',
        localizedPath: '/products/variant-product?variant=1',
      },
      {
        id: 2,
        name: 'Variant Product Blue',
        sku: 'BLUE-001',
        price: 109,
        currency: 'USD',
        availability: 'out_of_stock',
        localizedPath: '/products/variant-product?variant=2',
      },
    ],
  },
  {
    siteOrigin: 'https://example.com',
    localizedPath: '/products/variant-product',
  },
)

assert.equal(groupSeo.schema?.['@type'], 'ProductGroup')
if (groupSeo.schema?.['@type'] !== 'ProductGroup') {
  throw new Error('Expected a ProductGroup schema for multiple variants.')
}
assert.equal(groupSeo.schema.productGroupID, 'product-42')
assert.equal(groupSeo.schema.category, 'Carbon Fiber Rims')
assert.ok(groupSeo.schema.hasVariant.every(variant => variant.category === 'Carbon Fiber Rims'))
assert.equal(groupSeo.schema.hasVariant.length, 2)
assert.deepEqual(groupSeo.schema.image, ['https://example.com/media/variant.jpg'])
assert.deepEqual(groupSeo.schema.hasVariant[0]?.image, ['https://example.com/media/variant.jpg'])
assert.equal(groupSeo.schema.hasVariant[0]?.offers?.url, 'https://example.com/products/variant-product?variant=1')
assert.equal(groupSeo.schema.hasVariant[1]?.offers?.availability, 'https://schema.org/OutOfStock')
assert.equal(groupSeo.schema.hasVariant[0]?.offers?.shippingDetails, undefined)

const incompleteVariantGroupSeo = buildProductSeoDocument(
  {
    name: 'Partially Sellable Variant Product',
    imageUrls: ['/media/partial.jpg'],
    offer: {
      price: 150,
      currency: 'USD',
      availability: 'in_stock',
    },
    variants: [
      {
        id: 1,
        name: 'Complete Variant',
        sku: 'COMPLETE-001',
        price: 99,
        currency: 'USD',
        availability: 'in_stock',
        localizedPath: '/products/partial?variant=1',
      },
      {
        id: 2,
        name: 'Missing Price Variant',
        sku: 'MISSING-PRICE-001',
        price: 0,
        currency: 'USD',
        availability: 'in_stock',
        localizedPath: '/products/partial?variant=2',
      },
    ],
  },
  {
    siteOrigin: 'https://example.com',
    localizedPath: '/products/partial',
  },
)
assert.equal(incompleteVariantGroupSeo.schema?.['@type'], 'Product')
if (incompleteVariantGroupSeo.schema?.['@type'] !== 'Product') {
  throw new Error('Expected fallback Product schema when fewer than two variants have complete Offers.')
}
assert.equal(incompleteVariantGroupSeo.schema.offers?.url, 'https://example.com/products/partial')

assert.equal(
  buildProductSeoDocument(
    { name: 'No Image Product', offer: { price: 10, currency: 'USD', availability: 'in_stock' } },
    { siteOrigin: 'https://example.com', localizedPath: '/products/no-image-product' },
  ).schema,
  null,
)

const hubProperties = buildHubProductLevelSeoProperties({schema_version: 2, series_name: 'Road Disc Hub Series'})
assert.equal(hubProperties.model, undefined)
assert.equal(hubProperties.material, undefined)
assert.deepEqual(hubProperties.additionalProperties.map(value => value.propertyID), ['series-name'])

const hubVariantProperties = buildHubVariantSeoProperties({
 schema_version: 3, sales_unit: 'hubset', model: 'Road Disc Hub Set', riding_uses: ['road', 'gravel'],
  front_hub: { axle_interface_standard_codes: ['front_ta_12x100'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'j_bend', weight_g: 140 },
  rear_hub: { axle_interface_standard_codes: ['rear_ta_12x142'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'straight_pull', drive_interface: 'freehub', freehub_body: 'Shimano HG road', weight_g: 245 },
})
assert.equal(hubVariantProperties.weightGrams, 385)
assert.equal(hubVariantProperties.model, 'Road Disc Hub Set')
assert.ok(hubVariantProperties.additionalProperties.some(value => value.propertyID === 'riding-use' && value.value === 'road'))
assert.ok(hubVariantProperties.additionalProperties.some(value => value.propertyID === 'rear-freehub-body' && value.value === 'Shimano HG road'))

const partiallyDocumentedHubset = {
  schema_version: 3 as const, sales_unit: 'hubset' as const, model: 'Partially documented set', riding_uses: ['road'],
  front_hub: { axle_interface_standard_codes: ['front_ta_12x100'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'j_bend', material: 'Aluminum', weight_g: 140 },
  rear_hub: { axle_interface_standard_codes: ['rear_ta_12x142'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'j_bend', drive_interface: 'freehub', freehub_body: 'HG' },
}
const partialHubsetProperties = buildHubVariantSeoProperties(partiallyDocumentedHubset)
assert.equal(partialHubsetProperties.material, undefined, 'a known front material cannot describe the entire hubset')
assert.equal(partialHubsetProperties.weightGrams, undefined, 'one known net weight cannot become a hubset total')
assert.ok(partialHubsetProperties.additionalProperties.some(value => value.propertyID === 'front-hub-material' && value.value === 'Aluminum'))
assert.equal(buildHubVariantSeoProperties({ ...partiallyDocumentedHubset, rear_hub: { ...partiallyDocumentedHubset.rear_hub, material: 'Aluminum', weight_g: 245 } }).material, 'Aluminum')
assert.equal(buildHubVariantSeoProperties({ ...partiallyDocumentedHubset, rear_hub: { ...partiallyDocumentedHubset.rear_hub, material: 'Steel' } }).material, undefined)

const noOfferSeo = buildProductSeoDocument(
  { name: 'No Offer Product', imageUrls: ['/media/no-offer.jpg'] },
  { siteOrigin: 'https://example.com', localizedPath: '/products/no-offer-product' },
)
assert.equal(noOfferSeo.schema?.['@type'], 'Product')
if (noOfferSeo.schema?.['@type'] !== 'Product') {
  throw new Error('Expected Product schema without an incomplete Offer.')
}
assert.equal(noOfferSeo.schema.offers, undefined)

const noReviewSchema = buildProductSeoDocument(
  {
    name: 'No Review Product',
    imageUrls: ['/media/no-review.jpg'],
    aggregateRating: { ratingValue: 0, reviewCount: 0 },
  },
  {
    siteOrigin: 'https://example.com',
    localizedPath: '/products/no-review-product',
  },
)
assert.equal(noReviewSchema.schema?.['@type'], 'Product')
assert.equal(noReviewSchema.schema?.aggregateRating, undefined)

const dangerousValue = '</script><script>alert(1)</script>'
const script = createSeoJsonLdScript({ name: dangerousValue })
assert.equal(script.type, 'application/ld+json')
assert.ok(script.textContent)
assert.equal(JSON.parse(String(script.textContent)).name, dangerousValue)
assert.equal(String(script.textContent).includes('</script>'), false)

assert.equal(
  buildProductSeoDocument(
    { name: '', imageUrls: ['/media/empty-name.jpg'], offer: { price: 10, currency: 'USD', availability: 'in_stock' } },
    { siteOrigin: 'https://example.com', localizedPath: '/products/empty' },
  ).schema,
  null,
)

console.log('SEO product output checks passed.')

const verifiedFrontAxleCatalogEntry: BicycleAxleInterfaceStandardReference = {
  standard_code: 'front_ta_12x100', display_name: 'Same display name', position: 'front', axle_type: 'thru_axle',
  hub_over_locknut_dimension_mm: 100, dropout_interface_diameter_mm: 12, lifecycle_status: 'active',
}
const frontAxleSalesVariant: ProductVariant = {
  id: 100, price_decimal: '100', availability: 'in_stock',
  hub_variant_specification: { schema_version: 3, sales_unit: 'front_hub', model: 'Front hub model', riding_uses: ['road'], front_hub: { axle_interface_standard_codes: ['front_ta_12x100'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'j_bend' } },
  axle_interface_standards: [verifiedFrontAxleCatalogEntry],
}
const firstSalesVariantAxleProperties = buildSalesVariantAxleInterfaceCatalogSeoProperties(frontAxleSalesVariant)
assert.ok(firstSalesVariantAxleProperties.some(property => property.value === 'front_ta_12x100'))
assert.ok(!firstSalesVariantAxleProperties.some(property => property.value === 'front_ta_15x100'))
const alternateSalesVariantAxleProperties = buildSalesVariantAxleInterfaceCatalogSeoProperties({
  ...frontAxleSalesVariant,
  hub_variant_specification: { schema_version: 3, sales_unit: 'front_hub', model: 'Front hub model', riding_uses: ['road'], front_hub: { ...frontAxleSalesVariant.hub_variant_specification!.front_hub!, axle_interface_standard_codes: ['front_ta_15x100'] } },
  axle_interface_standards: [{ ...verifiedFrontAxleCatalogEntry, standard_code: 'front_ta_15x100', dropout_interface_diameter_mm: 15 }],
})
assert.ok(alternateSalesVariantAxleProperties.some(property => property.value === 'front_ta_15x100'))
assert.ok(!alternateSalesVariantAxleProperties.some(property => property.value === 'front_ta_12x100'))
assert.deepEqual(buildSalesVariantAxleInterfaceCatalogSeoProperties({ ...frontAxleSalesVariant, axle_interface_standards: [{ ...verifiedFrontAxleCatalogEntry, lifecycle_status: 'withdrawn' }] }), [])

const mixedHubGroup = buildProductSeoDocument({
  name: 'Example Hub Series', imageUrls: ['/media/series.jpg'], additionalProperties: hubProperties.additionalProperties,
  variants: [
    {id: 1, name: 'Front', model: 'Front model', mpn: 'FRONT-MPN', gtin: '4006381333931', sku: 'FRONT', price: '100', currency: 'USD', availability: 'in_stock', localizedPath: '/products/hub-series?variant=1', additionalProperties: [{ '@type': 'PropertyValue', propertyID: 'sales-unit', name: 'Sales unit', value: 'front_hub' }]},
    {id: 2, name: 'Rear', model: 'Rear model', mpn: 'REAR-MPN', sku: 'REAR', price: '150', currency: 'USD', availability: 'in_stock', localizedPath: '/products/hub-series?variant=2', additionalProperties: [{ '@type': 'PropertyValue', propertyID: 'sales-unit', name: 'Sales unit', value: 'rear_hub' }]},
    {id: 3, name: 'Set', model: 'Set model', mpn: 'SET-MPN', sku: 'SET', price: '230', currency: 'USD', availability: 'in_stock', localizedPath: '/products/hub-series?variant=3', additionalProperties: hubVariantProperties.additionalProperties},
  ],
}, {siteOrigin: 'https://example.com', localizedPath: '/products/hub-series'})
assert.equal(mixedHubGroup.schema?.['@type'], 'ProductGroup')
if (mixedHubGroup.schema?.['@type'] !== 'ProductGroup') throw new Error('Expected mixed hub ProductGroup')
assert.equal(mixedHubGroup.schema.mpn, undefined)
assert.equal(mixedHubGroup.schema.gtin, undefined)
assert.deepEqual(mixedHubGroup.schema.hasVariant.map(variant => variant.model), ['Front model', 'Rear model', 'Set model'])
assert.deepEqual(mixedHubGroup.schema.hasVariant.map(variant => variant.mpn), ['FRONT-MPN', 'REAR-MPN', 'SET-MPN'])
assert.equal(mixedHubGroup.schema.hasVariant[0]?.gtin, '4006381333931')
assert.equal(mixedHubGroup.schema.hasVariant[1]?.gtin, undefined)
console.log('PASS mixed hub SKU SEO keeps model, identifiers, sales configuration and Offer on each Product')

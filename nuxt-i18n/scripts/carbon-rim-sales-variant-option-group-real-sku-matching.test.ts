import assert from 'node:assert/strict'
import type { CarbonRimProductSpecification, ProductVariant } from '../app/types/productDetail'
import {
  buildCarbonRimSalesVariantOptionGroups,
  CARBON_RIM_NO_DECAL_OPTION_VALUE,
  selectCarbonRimSalesVariantForOption,
} from '../app/utils/productDetail/carbonRimSalesVariantOptionGroups'

const createCarbonRimSalesVariant = (
  id: number,
  title: string,
  spokeHoleCount: number,
  finishCode: string,
  decalName: string,
  availability: ProductVariant['availability'] = 'in_stock',
  drillingPattern = 'uniform',
): ProductVariant => ({
  id,
  sku: `R45-${id}`,
  title,
  price_decimal: '199.00',
  availability,
  carbon_rim_specification: {
    spoke_hole_count: spokeHoleCount,
    drilling_pattern: drillingPattern,
    finish_code: finishCode,
    decal_name: decalName,
  },
})

const productVariants = [
  createCarbonRimSalesVariant(1, '垃圾', 24, 'ud-matte', '黑色水标'),
  createCarbonRimSalesVariant(2, '垃圾', 28, 'ud-gloss', '黑色水标'),
  createCarbonRimSalesVariant(3, '普通版', 28, 'ud-matte', ''),
  createCarbonRimSalesVariant(4, '普通版', 28, 'ud-gloss', '银色水标'),
  createCarbonRimSalesVariant(5, '普通版', 28, 'ud-gloss', '金色水标', 'out_of_stock'),
]

const carbonRimProductSpecification: CarbonRimProductSpecification = {
  finish_options: [
    { value: 'ud-matte', label: 'UD 消光', image_url: '/media/ud-matte.webp' },
    { value: 'ud-gloss', label: 'UD 亮光', image_url: '/media/ud-gloss.webp' },
  ],
  decal_options: [
    { value: '黑色水标', image_url: '/media/decal-black.webp' },
    { value: '银色水标', image_url: '/media/decal-silver.webp' },
    { value: '金色水标', image_url: '/media/decal-gold.webp' },
  ],
  schema_version: 1,
  model: 'R45',
  bead_seat_diameter_mm: 622,
  depth_mm: 45,
  internal_width_mm: 25,
  external_width_mm: 32,
  bead_structure: 'hookless',
  tubeless_ready: false,
  asymmetric_offset_mm: 0,
}

const initialOptionGroups = buildCarbonRimSalesVariantOptionGroups(productVariants, 1, 'zh_cn', carbonRimProductSpecification)
assert.deepEqual(initialOptionGroups.map(group => group.slug), [
  'carbon_rim_sku_name',
  'carbon_rim_spoke_hole_count',
  'carbon_rim_finish_code',
  'carbon_rim_decal_name',
])
assert.ok(initialOptionGroups[0]?.options.some(option => option.label === '垃圾'))
assert.ok(initialOptionGroups[0]?.options.some(option => option.label === '普通版'))
const finishOptions = initialOptionGroups.find(group => group.slug === 'carbon_rim_finish_code')
assert.equal(finishOptions?.presentation, 'image')
assert.equal(finishOptions?.options.find(option => option.value === 'ud-matte')?.swatchUrl, '/media/ud-matte.webp')
const decalOptions = initialOptionGroups.find(group => group.slug === 'carbon_rim_decal_name')
assert.equal(decalOptions?.presentation, 'image')
assert.equal(decalOptions?.options.find(option => option.value === '黑色水标')?.swatchUrl, '/media/decal-black.webp')

const selectedOtherSkuName = selectCarbonRimSalesVariantForOption(
  productVariants,
  1,
  'carbon_rim_sku_name',
  '普通版',
  'zh_cn',
)
assert.equal(selectedOtherSkuName?.id, 3)

const optionsForSelectedSku = buildCarbonRimSalesVariantOptionGroups(productVariants, selectedOtherSkuName?.id || null, 'zh_cn', carbonRimProductSpecification)
const holeCountOptions = optionsForSelectedSku.find(group => group.slug === 'carbon_rim_spoke_hole_count')?.options
assert.equal(holeCountOptions?.find(option => option.value === '28')?.available, true)
assert.equal(holeCountOptions?.find(option => option.value === '24')?.available, false)

const watermarkOptions = optionsForSelectedSku.find(group => group.slug === 'carbon_rim_decal_name')?.options
assert.equal(watermarkOptions?.find(option => option.value === CARBON_RIM_NO_DECAL_OPTION_VALUE)?.selected, true)
assert.equal(watermarkOptions?.find(option => option.value === '银色水标')?.available, false)
const selectedGlossSku = selectCarbonRimSalesVariantForOption(
  productVariants,
  selectedOtherSkuName?.id || null,
  'carbon_rim_finish_code',
  'ud-gloss',
  'zh_cn',
)
assert.equal(selectedGlossSku?.id, 4)
const watermarkOptionsForGlossSku = buildCarbonRimSalesVariantOptionGroups(productVariants, selectedGlossSku?.id || null, 'zh_cn', carbonRimProductSpecification)
  .find(group => group.slug === 'carbon_rim_decal_name')?.options
assert.equal(watermarkOptionsForGlossSku?.find(option => option.value === '银色水标')?.available, true)
assert.equal(watermarkOptionsForGlossSku?.find(option => option.value === '金色水标')?.available, false)
assert.equal(
  selectCarbonRimSalesVariantForOption(
    productVariants,
    selectedGlossSku?.id || null,
    'carbon_rim_decal_name',
    '银色水标',
    'zh_cn',
  )?.id,
  4,
)

const drillingVariants = [
  createCarbonRimSalesVariant(10, '', 28, 'ud-matte', '', 'in_stock', 'uniform'),
  createCarbonRimSalesVariant(11, '', 28, 'ud-matte', '', 'in_stock', '2-to-1'),
].map(variant => ({
  ...variant,
  title: [
    `${variant.carbon_rim_specification?.spoke_hole_count}H`,
    variant.carbon_rim_specification?.drilling_pattern,
    variant.carbon_rim_specification?.finish_code,
  ].join(' / '),
}))
const drillingOptionGroups = buildCarbonRimSalesVariantOptionGroups(drillingVariants, 10, 'zh_cn')
assert.deepEqual(drillingOptionGroups.map(group => group.slug), ['carbon_rim_drilling_pattern'])

console.log('PASS carbon rim option groups keep free-form names, match existing SKUs, expose no-decal choices, and disambiguate drilling only when needed')

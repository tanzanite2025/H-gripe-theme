import assert from 'node:assert/strict'
import { buildHubSalesVariantDisplayLabel } from '../app/utils/productDetail/hubSalesVariantDisplayLabel'
import type { HubVariantSpecification } from '../app/types/productDetail'

const frontConfiguration: NonNullable<HubVariantSpecification['front_hub']> = {
  axle_type: 'thru_axle',
  axle_standard: '12x100 mm',
  axle_spacing_mm: 100,
  brake_interface: 'center_lock',
  spoke_hole_count: 24,
  spoke_hole_distribution: 'uniform',
  spoke_head_style: 'j_bend',
  spoke_hole_diameter_mm: 2.6,
  weight_g: 140,
}

const frontSpecification = (frontHub: NonNullable<HubVariantSpecification['front_hub']>): HubVariantSpecification => ({
  front_hub: frontHub,
})

const label = (specification: HubVariantSpecification, locale = 'en', title = '', sku = 'HUB-SKU') => (
  buildHubSalesVariantDisplayLabel({ specification, locale, title, sku })
)

const defaultEnglishLabel = label(frontSpecification(frontConfiguration))
assert.match(defaultEnglishLabel, /12x100 mm/)
assert.match(defaultEnglishLabel, /Thru axle/)
assert.match(defaultEnglishLabel, /Center Lock/)
assert.match(defaultEnglishLabel, /24H J-bend/)
assert.match(defaultEnglishLabel, /Uniform holes/)
assert.match(defaultEnglishLabel, /2\.6 mm spoke hole/)
assert.match(defaultEnglishLabel, /140 g hub net weight/)

const differentConfigurations: Array<NonNullable<HubVariantSpecification['front_hub']>> = [
  { ...frontConfiguration, axle_type: 'quick_release' },
  { ...frontConfiguration, axle_standard: '15x100 mm' },
  { ...frontConfiguration, axle_spacing_mm: 110 },
  { ...frontConfiguration, brake_interface: '6_bolt' },
  { ...frontConfiguration, spoke_hole_count: 28 },
  { ...frontConfiguration, spoke_hole_distribution: 'paired' },
  { ...frontConfiguration, spoke_head_style: 'straight_pull' },
  { ...frontConfiguration, spoke_hole_diameter_mm: 2.8 },
  { ...frontConfiguration, weight_g: 142 },
]
for (const changedConfiguration of differentConfigurations) {
  assert.notEqual(
    label(frontSpecification(changedConfiguration)),
    defaultEnglishLabel,
    'a supported SKU-defining interface fact must be visible in the variant option label',
  )
}

const hubsetLabel = label({
  front_hub: frontConfiguration,
  rear_hub: {
    axle_type: 'thru_axle',
    axle_standard: '12x142 mm',
    axle_spacing_mm: 142,
    brake_interface: '6_bolt',
    spoke_hole_count: 28,
    spoke_head_style: 'straight_pull',
    drive_interface: 'freehub',
    freehub_body: 'Shimano HG road',
    weight_g: 245,
  },
})
assert.match(hubsetLabel, /Front hub:/)
assert.match(hubsetLabel, /Rear hub:/)
assert.match(hubsetLabel, /Shimano HG road/)
assert.match(hubsetLabel, /245 g hub net weight/)

const rearFreewheelLabel = label({
  rear_hub: {
    axle_type: 'thru_axle',
    axle_standard: '12x142 mm',
    axle_spacing_mm: 142,
    brake_interface: '6_bolt',
    spoke_hole_count: 28,
    spoke_head_style: 'straight_pull',
    drive_interface: 'freewheel',
  },
})
assert.notEqual(rearFreewheelLabel, hubsetLabel)
assert.match(hubsetLabel, /Freehub/)
assert.match(rearFreewheelLabel, /Freewheel/)

const chineseLabel = label(frontSpecification(frontConfiguration), 'zh_cn')
assert.match(chineseLabel, /前花鼓/)
assert.match(chineseLabel, /桶轴/)
assert.match(chineseLabel, /均匀孔位/)

assert.match(label(frontSpecification(frontConfiguration), 'en', 'Road hub', 'HUB-SKU'), /^Road hub - /)
assert.match(label(frontSpecification(frontConfiguration), 'en', '', 'HUB-SKU'), /^Front hub: 12x100 mm/)

console.log('PASS hub SKU selection labels distinguish every mechanical configuration and follow the active locale')

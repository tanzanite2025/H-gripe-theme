import assert from 'node:assert/strict'
import { buildHubSalesVariantDisplayLabel } from '../app/utils/productDetail/hubSalesVariantDisplayLabel'
import type { HubVariantSpecification } from '../app/types/productDetail'

const frontConfiguration: NonNullable<HubVariantSpecification['front_hub']> = {
  axle_interface_standard_codes: ['front_ta_12x100'],
  brake_interface: 'center_lock',
  spoke_hole_count: 24,
  spoke_hole_distribution: 'uniform',
  spoke_head_style: 'j_bend',
  spoke_hole_diameter_mm: 2.6,
  weight_g: 140,
}

const frontSpecification = (frontHub: NonNullable<HubVariantSpecification['front_hub']>): HubVariantSpecification => ({
  schema_version: 3, sales_unit: 'front_hub', model: 'Example Front', riding_uses: ['road'],
  front_hub: frontHub,
})

const label = (specification: HubVariantSpecification, locale = 'en', title = '', sku = 'HUB-SKU') => (
  buildHubSalesVariantDisplayLabel({ specification, locale, title, sku })
)

const defaultEnglishLabel = label(frontSpecification(frontConfiguration))
assert.match(defaultEnglishLabel, /front_ta_12x100/)
assert.match(defaultEnglishLabel, /Center Lock/)
assert.match(defaultEnglishLabel, /24H J-bend/)
assert.match(defaultEnglishLabel, /Uniform holes/)
assert.match(defaultEnglishLabel, /2\.6 mm spoke hole/)
assert.match(defaultEnglishLabel, /140 g hub net weight/)

const differentConfigurations: Array<NonNullable<HubVariantSpecification['front_hub']>> = [
  { ...frontConfiguration, axle_interface_standard_codes: ['front_ta_15x100'] },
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
  schema_version: 3, sales_unit: 'hubset', model: 'Example Set', riding_uses: ['road'],
  front_hub: frontConfiguration,
  rear_hub: {
    axle_interface_standard_codes: ['rear_ta_12x142'],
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
  schema_version: 3, sales_unit: 'rear_hub', model: 'Example Rear', riding_uses: ['road'],
  rear_hub: {
    axle_interface_standard_codes: ['rear_ta_12x142'],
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
assert.match(chineseLabel, /均匀孔位/)

assert.match(label(frontSpecification(frontConfiguration), 'en', 'Road hub', 'HUB-SKU'), /^Road hub - /)
assert.match(label(frontSpecification(frontConfiguration), 'en', '', 'HUB-SKU'), /^Example Front \| Front hub: front_ta_12x100/)

console.log('PASS hub SKU selection labels distinguish every mechanical configuration and follow the active locale')

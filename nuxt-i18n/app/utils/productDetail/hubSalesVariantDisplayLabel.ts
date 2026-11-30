import type { HubVariantPositionConfiguration, HubVariantSpecification } from '~/types/productDetail'

export interface HubSalesVariantDisplayLabelInput {
  specification?: HubVariantSpecification | null
  locale: string
  title?: string | null
  sku?: string | null
}

const text = (value: string | null | undefined): string => String(value || '').trim()

const axleTypeLabel = (value: HubVariantPositionConfiguration['axle_type'], chinese: boolean): string => ({
  quick_release: chinese ? '快拆' : 'Quick release',
  thru_axle: chinese ? '桶轴' : 'Thru axle',
  bolt_on: chinese ? '螺栓固定' : 'Bolt-on',
  other: chinese ? '其他轴型' : 'Other axle type',
})[value]

const brakeInterfaceLabel = (value: HubVariantPositionConfiguration['brake_interface'], chinese: boolean): string => ({
  '6_bolt': chinese ? '6 螺栓碟刹' : '6-bolt disc',
  center_lock: 'Center Lock',
  rim_brake: chinese ? '圈刹' : 'Rim brake',
  no_disc_mount: chinese ? '无碟刹座' : 'No disc mount',
  other: chinese ? '其他刹车接口' : 'Other brake interface',
})[value]

const spokeHeadStyleLabel = (value: HubVariantPositionConfiguration['spoke_head_style'], chinese: boolean): string => ({
  j_bend: 'J-bend',
  straight_pull: chinese ? '直拉' : 'Straight-pull',
  other: chinese ? '其他辐条头型' : 'Other spoke head style',
})[value]

const spokeHoleDistributionLabel = (value: NonNullable<HubVariantPositionConfiguration['spoke_hole_distribution']>, chinese: boolean): string => ({
  uniform: chinese ? '均匀孔位' : 'Uniform holes',
  paired: chinese ? '成对孔位' : 'Paired holes',
  '2-to-1': '2:1',
  g3: 'G3',
  other: chinese ? '其他孔位分布' : 'Other hole distribution',
})[value]

const driveInterfaceLabel = (value: NonNullable<HubVariantPositionConfiguration['drive_interface']>, chinese: boolean): string => ({
  freehub: chinese ? '飞轮塔基' : 'Freehub',
  freewheel: chinese ? '旋飞' : 'Freewheel',
  fixed: chinese ? '死飞' : 'Fixed gear',
  single_speed: chinese ? '单速' : 'Single speed',
  internal_gear: chinese ? '内变速' : 'Internal gear',
  other: chinese ? '其他驱动接口' : 'Other drive interface',
})[value]

const formatPosition = (
  label: string,
  configuration: HubVariantPositionConfiguration,
  rear: boolean,
  chinese: boolean,
): string => {
  const facts = [
    text(configuration.axle_standard),
    axleTypeLabel(configuration.axle_type, chinese),
    `${configuration.axle_spacing_mm} mm OLD`,
    brakeInterfaceLabel(configuration.brake_interface, chinese),
    `${configuration.spoke_hole_count}H ${spokeHeadStyleLabel(configuration.spoke_head_style, chinese)}`,
  ]
  if (configuration.spoke_hole_distribution) facts.push(spokeHoleDistributionLabel(configuration.spoke_hole_distribution, chinese))
  if (configuration.spoke_hole_diameter_mm != null) facts.push(`${configuration.spoke_hole_diameter_mm} mm ${chinese ? '辐条孔径' : 'spoke hole'}`)
  if (configuration.weight_g != null) facts.push(`${configuration.weight_g} g ${chinese ? '花鼓净重' : 'hub net weight'}`)
  if (rear && configuration.drive_interface) {
    facts.push(driveInterfaceLabel(configuration.drive_interface, chinese))
    if (configuration.freehub_body) facts.push(configuration.freehub_body)
  }
  return `${label}: ${facts.join(' · ')}`
}

export function buildHubSalesVariantDisplayLabel(input: HubSalesVariantDisplayLabelInput): string {
  const chinese = input.locale === 'zh_cn'
  const specification = input.specification
  const positions: string[] = []
  if (specification?.front_hub) positions.push(formatPosition(chinese ? '前花鼓' : 'Front hub', specification.front_hub, false, chinese))
  if (specification?.rear_hub) positions.push(formatPosition(chinese ? '后花鼓' : 'Rear hub', specification.rear_hub, true, chinese))

  const configurationLabel = positions.join(' | ')
  const title = text(input.title)
  const sku = text(input.sku)
  const descriptiveTitle = title && title !== sku ? title : ''
  if (descriptiveTitle && configurationLabel) return `${descriptiveTitle} - ${configurationLabel}`
  return configurationLabel || descriptiveTitle || sku || title || 'Option'
}

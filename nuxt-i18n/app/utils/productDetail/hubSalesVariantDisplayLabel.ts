import type { BicycleAxleInterfaceStandardReference, HubVariantPositionConfiguration, HubVariantSpecification } from '~/types/productDetail'

export interface HubSalesVariantDisplayLabelInput {
  specification?: HubVariantSpecification | null
  axleInterfaceStandards?: BicycleAxleInterfaceStandardReference[]
  locale: string
  title?: string | null
  sku?: string | null
}

const text = (value: string | null | undefined): string => String(value || '').trim()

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
  standards: BicycleAxleInterfaceStandardReference[],
): string => {
  const facts = [
    ...configuration.axle_interface_standard_codes.map(code => {
      const standard = standards.find(standard => standard.standard_code === code)
      return standard ? `${standard.display_name} (${standard.dropout_interface_diameter_mm ?? '—'} × ${standard.hub_over_locknut_dimension_mm} mm)` : code
    }),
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
  if (specification?.front_hub) positions.push(formatPosition(chinese ? '前花鼓' : 'Front hub', specification.front_hub, false, chinese, input.axleInterfaceStandards || []))
  if (specification?.rear_hub) positions.push(formatPosition(chinese ? '后花鼓' : 'Rear hub', specification.rear_hub, true, chinese, input.axleInterfaceStandards || []))

  const configurationLabel = [text(specification?.model), ...positions].filter(Boolean).join(' | ')
  const title = text(input.title)
  const sku = text(input.sku)
  const descriptiveTitle = title && title !== sku ? title : ''
  if (descriptiveTitle && configurationLabel) return `${descriptiveTitle} - ${configurationLabel}`
  return configurationLabel || descriptiveTitle || sku || title || 'Option'
}

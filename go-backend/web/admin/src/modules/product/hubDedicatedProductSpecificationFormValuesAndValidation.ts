import { isValidProductRidingUseSelection } from './productRidingUseSelectionValidation'

export type HubSalesUnitFormValue = 'front_hub' | 'rear_hub' | 'hubset'

export interface HubSpokeFlangeGeometryForm {
  left_flange_distance_from_center_mm: number | string | null
  right_flange_distance_from_center_mm: number | string | null
  left_flange_pcd_mm: number | string | null
  right_flange_pcd_mm: number | string | null
}

export interface HubProductPositionFactsForm {
  material: string
  bearing_type: string
  spoke_flange_geometry: HubSpokeFlangeGeometryForm | null
}

export interface HubSpecificationForm {
  sales_unit: HubSalesUnitFormValue
  model: string
  riding_uses: string[]
  front_hub: HubProductPositionFactsForm | null
  rear_hub: HubProductPositionFactsForm | null
}

export interface HubVariantPositionConfigurationForm {
  axle_type: string
  axle_standard: string
  axle_spacing_mm: number | string | null
  brake_interface: string
  spoke_hole_count: number | string | null
  spoke_hole_distribution: string
  spoke_head_style: string
  spoke_hole_diameter_mm: number | string | null
  weight_g: number | string | null
  drive_interface: string
  freehub_body: string
}

export interface HubVariantSpecificationForm {
  front_hub: HubVariantPositionConfigurationForm | null
  rear_hub: HubVariantPositionConfigurationForm | null
}

const needsFrontHub = (salesUnit: HubSalesUnitFormValue): boolean => salesUnit !== 'rear_hub'
const needsRearHub = (salesUnit: HubSalesUnitFormValue): boolean => salesUnit !== 'front_hub'

export const createEmptyHubSpokeFlangeGeometryForm = (): HubSpokeFlangeGeometryForm => ({
  left_flange_distance_from_center_mm: '',
  right_flange_distance_from_center_mm: '',
  left_flange_pcd_mm: '',
  right_flange_pcd_mm: '',
})

export const createEmptyHubProductPositionFactsForm = (): HubProductPositionFactsForm => ({
  material: '',
  bearing_type: '',
  spoke_flange_geometry: null,
})

export const createEmptyHubSpecificationForm = (): HubSpecificationForm => ({
  sales_unit: 'front_hub',
  model: '',
  riding_uses: [],
  front_hub: createEmptyHubProductPositionFactsForm(),
  rear_hub: null,
})

export const createEmptyHubVariantPositionConfigurationForm = (): HubVariantPositionConfigurationForm => ({
  axle_type: '',
  axle_standard: '',
  axle_spacing_mm: '',
  brake_interface: '',
  spoke_hole_count: '',
  spoke_hole_distribution: '',
  spoke_head_style: '',
  spoke_hole_diameter_mm: '',
  weight_g: '',
  drive_interface: '',
  freehub_body: '',
})

export const createEmptyHubVariantSpecificationForm = (salesUnit: HubSalesUnitFormValue): HubVariantSpecificationForm => ({
  front_hub: needsFrontHub(salesUnit) ? createEmptyHubVariantPositionConfigurationForm() : null,
  rear_hub: needsRearHub(salesUnit) ? createEmptyHubVariantPositionConfigurationForm() : null,
})

export const synchronizeHubVariantPositionsForSalesUnit = (
  variants: Array<{ hub_variant_specification?: HubVariantSpecificationForm | null }>,
  salesUnit: HubSalesUnitFormValue,
): void => {
  for (const variant of variants) {
    const previous = variant.hub_variant_specification || createEmptyHubVariantSpecificationForm(salesUnit)
    variant.hub_variant_specification = {
      front_hub: needsFrontHub(salesUnit)
        ? previous.front_hub || createEmptyHubVariantPositionConfigurationForm()
        : null,
      rear_hub: needsRearHub(salesUnit)
        ? previous.rear_hub || createEmptyHubVariantPositionConfigurationForm()
        : null,
    }
  }
}

const optionalText = (value: unknown): string | undefined => {
  const normalized = String(value || '').trim()
  return normalized || undefined
}

const optionalNumber = (value: unknown): number | undefined => {
  if (value == null || String(value).trim() === '') return undefined
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : Number.NaN
}

const normalizeHubProductPositionFactsForSubmission = (facts: HubProductPositionFactsForm | null | undefined) => {
  if (!facts) return undefined
  const result: Record<string, unknown> = {
    material: optionalText(facts.material),
    bearing_type: optionalText(facts.bearing_type),
  }
  const geometry = facts.spoke_flange_geometry
  if (geometry) {
    const geometryValues = {
      left_flange_distance_from_center_mm: optionalNumber(geometry.left_flange_distance_from_center_mm),
      right_flange_distance_from_center_mm: optionalNumber(geometry.right_flange_distance_from_center_mm),
      left_flange_pcd_mm: optionalNumber(geometry.left_flange_pcd_mm),
      right_flange_pcd_mm: optionalNumber(geometry.right_flange_pcd_mm),
    }
    if (Object.values(geometryValues).some(value => value !== undefined)) result.spoke_flange_geometry = geometryValues
  }
  return result
}

export const normalizeHubSpecificationForSubmission = (specification: HubSpecificationForm) => ({
  schema_version: 1,
  sales_unit: specification.sales_unit,
  model: String(specification.model || '').trim(),
  riding_uses: [...specification.riding_uses],
  front_hub: normalizeHubProductPositionFactsForSubmission(specification.front_hub),
  rear_hub: normalizeHubProductPositionFactsForSubmission(specification.rear_hub),
})

const normalizeHubVariantPositionConfigurationForSubmission = (
  configuration: HubVariantPositionConfigurationForm | null | undefined,
  rear: boolean,
) => {
  if (!configuration) return undefined
  const normalized: Record<string, unknown> = {
    axle_type: String(configuration.axle_type || '').trim(),
    axle_standard: String(configuration.axle_standard || '').trim(),
    axle_spacing_mm: optionalNumber(configuration.axle_spacing_mm),
    brake_interface: String(configuration.brake_interface || '').trim(),
    spoke_hole_count: optionalNumber(configuration.spoke_hole_count),
    spoke_head_style: String(configuration.spoke_head_style || '').trim(),
  }
  const distribution = optionalText(configuration.spoke_hole_distribution)
  if (distribution) normalized.spoke_hole_distribution = distribution
  const holeDiameter = optionalNumber(configuration.spoke_hole_diameter_mm)
  if (holeDiameter !== undefined) normalized.spoke_hole_diameter_mm = holeDiameter
  const weight = optionalNumber(configuration.weight_g)
  if (weight !== undefined) normalized.weight_g = weight
  if (rear) {
    normalized.drive_interface = String(configuration.drive_interface || '').trim()
    const freehubBody = optionalText(configuration.freehub_body)
    if (freehubBody) normalized.freehub_body = freehubBody
  }
  return normalized
}

export const normalizeHubVariantSpecificationForSubmission = (
  specification: HubVariantSpecificationForm | null | undefined,
  salesUnit: HubSalesUnitFormValue,
): Record<string, unknown> => {
  const normalized: Record<string, unknown> = {}
  if (needsFrontHub(salesUnit)) normalized.front_hub = normalizeHubVariantPositionConfigurationForSubmission(specification?.front_hub, false)
  if (needsRearHub(salesUnit)) normalized.rear_hub = normalizeHubVariantPositionConfigurationForSubmission(specification?.rear_hub, true)
  return normalized
}

const createHubProductPositionFactsFormFromProduct = (facts: any): HubProductPositionFactsForm => ({
  material: String(facts?.material || ''),
  bearing_type: String(facts?.bearing_type || ''),
  spoke_flange_geometry: facts?.spoke_flange_geometry
    ? {
        left_flange_distance_from_center_mm: facts.spoke_flange_geometry.left_flange_distance_from_center_mm ?? '',
        right_flange_distance_from_center_mm: facts.spoke_flange_geometry.right_flange_distance_from_center_mm ?? '',
        left_flange_pcd_mm: facts.spoke_flange_geometry.left_flange_pcd_mm ?? '',
        right_flange_pcd_mm: facts.spoke_flange_geometry.right_flange_pcd_mm ?? '',
      }
    : null,
})

export const createHubSpecificationFormFromProduct = (value: any): HubSpecificationForm => {
  const salesUnit = ['front_hub', 'rear_hub', 'hubset'].includes(String(value?.sales_unit))
    ? value.sales_unit as HubSalesUnitFormValue
    : 'front_hub'
  return {
    sales_unit: salesUnit,
    model: String(value?.model || ''),
    riding_uses: Array.isArray(value?.riding_uses) ? value.riding_uses.map(String) : [],
    front_hub: needsFrontHub(salesUnit) ? createHubProductPositionFactsFormFromProduct(value?.front_hub) : null,
    rear_hub: needsRearHub(salesUnit) ? createHubProductPositionFactsFormFromProduct(value?.rear_hub) : null,
  }
}

export const createHubVariantSpecificationFormFromProduct = (value: any, salesUnit: HubSalesUnitFormValue): HubVariantSpecificationForm => {
  const createPosition = (configuration: any): HubVariantPositionConfigurationForm => ({
    axle_type: String(configuration?.axle_type || ''),
    axle_standard: String(configuration?.axle_standard || ''),
    axle_spacing_mm: configuration?.axle_spacing_mm ?? '',
    brake_interface: String(configuration?.brake_interface || ''),
    spoke_hole_count: configuration?.spoke_hole_count ?? '',
    spoke_hole_distribution: String(configuration?.spoke_hole_distribution || ''),
    spoke_head_style: String(configuration?.spoke_head_style || ''),
    spoke_hole_diameter_mm: configuration?.spoke_hole_diameter_mm ?? '',
    weight_g: configuration?.weight_g ?? '',
    drive_interface: String(configuration?.drive_interface || ''),
    freehub_body: String(configuration?.freehub_body || ''),
  })
  return {
    front_hub: needsFrontHub(salesUnit) ? createPosition(value?.front_hub) : null,
    rear_hub: needsRearHub(salesUnit) ? createPosition(value?.rear_hub) : null,
  }
}

const byteLength = (value: string): number => new TextEncoder().encode(value).length

const validateOptionalPositiveMeasurement = (value: unknown, label: string, errors: string[], maximum?: number): void => {
  if (value == null || String(value).trim() === '') return
  const parsed = Number(value)
  if (!Number.isFinite(parsed) || parsed <= 0 || (maximum != null && parsed > maximum)) {
    errors.push(`${label}必须是有效的正数${maximum == null ? '' : `，且不能超过 ${maximum}`}`)
  }
}

const validateHubProductPositionFacts = (facts: any, label: string, errors: string[]): void => {
  for (const [key, name] of [['material', '材质'], ['bearing_type', '轴承类型']] as const) {
    if (byteLength(String(facts?.[key] || '').trim()) > 120) errors.push(`${label}${name}不能超过 120 个字节`)
  }
  const geometry = facts?.spoke_flange_geometry
  if (!geometry) return
  const measurementFields: Array<[keyof HubSpokeFlangeGeometryForm, string, number]> = [
    ['left_flange_distance_from_center_mm', '左法兰中心偏距', 100],
    ['right_flange_distance_from_center_mm', '右法兰中心偏距', 100],
    ['left_flange_pcd_mm', '左法兰 PCD', 150],
    ['right_flange_pcd_mm', '右法兰 PCD', 150],
  ]
  const present = measurementFields.filter(([key]) => geometry[key] != null && String(geometry[key]).trim() !== '')
  if (present.length !== 0 && present.length !== measurementFields.length) errors.push(`${label}法兰几何四项尺寸必须成组填写`)
  for (const [key, name, maximum] of measurementFields) {
    validateOptionalPositiveMeasurement(geometry[key], `${label}${name}`, errors, maximum)
  }
}

const validateHubVariantPositionConfiguration = (configuration: any, label: string, rear: boolean, errors: string[]): void => {
  const axleTypes = ['quick_release', 'thru_axle', 'bolt_on', 'other']
  const brakeInterfaces = ['6_bolt', 'center_lock', 'rim_brake', 'no_disc_mount', 'other']
  const spokeHeadStyles = ['j_bend', 'straight_pull', 'other']
  const holeDistributions = ['uniform', 'paired', '2-to-1', 'g3', 'other']
  const driveInterfaces = ['freehub', 'freewheel', 'fixed', 'single_speed', 'internal_gear', 'other']
  if (!configuration) {
    errors.push(`${label}SKU 规格不能为空`)
    return
  }
  if (!axleTypes.includes(String(configuration.axle_type || ''))) errors.push(`${label}请选择轴类型`)
  const axleStandard = String(configuration.axle_standard || '').trim()
  if (!axleStandard || byteLength(axleStandard) > 120) errors.push(`${label}轴标准必填且不能超过 120 个字节`)
  const spacing = Number(configuration.axle_spacing_mm)
  if (!Number.isInteger(spacing) || spacing < 1 || spacing > 250) errors.push(`${label}开档必须是 1–250 mm 的整数`)
  if (!brakeInterfaces.includes(String(configuration.brake_interface || ''))) errors.push(`${label}请选择刹车接口`)
  const holeCount = Number(configuration.spoke_hole_count)
  if (!Number.isInteger(holeCount) || holeCount < 1 || holeCount > 128) errors.push(`${label}辐条孔数必须是 1–128 的整数`)
  if (!spokeHeadStyles.includes(String(configuration.spoke_head_style || ''))) errors.push(`${label}请选择辐条头型`)
  const holeDistribution = String(configuration.spoke_hole_distribution || '')
  if (holeDistribution && !holeDistributions.includes(holeDistribution)) errors.push(`${label}辐条孔位分布选项无效`)
  validateOptionalPositiveMeasurement(configuration.spoke_hole_diameter_mm, `${label}辐条孔径`, errors, 10)
  validateOptionalPositiveMeasurement(configuration.weight_g, `${label}花鼓净重`, errors)

  if (!rear) {
    if (configuration.drive_interface || configuration.freehub_body) errors.push('前花鼓不能填写驱动接口或塔基')
    return
  }
  const driveInterface = String(configuration.drive_interface || '')
  if (!driveInterfaces.includes(driveInterface)) {
    errors.push('后花鼓请选择驱动接口')
  } else if (driveInterface === 'freehub') {
    const freehubBody = String(configuration.freehub_body || '').trim()
    if (!freehubBody || byteLength(freehubBody) > 120) errors.push('后花鼓选择自由轮时必须填写塔基，且不能超过 120 个字节')
  } else if (configuration.freehub_body) {
    errors.push('只有自由轮驱动接口可以填写塔基')
  }
}

export const validateHubDedicatedProductSubmission = (payload: Record<string, any>): Record<string, string> => {
  const errors: string[] = []
  const specification = payload.hub_specification as HubSpecificationForm | undefined
  if (!specification) return { hub_specification: '缺少花鼓产品级规格' }
  if (!['front_hub', 'rear_hub', 'hubset'].includes(String(specification.sales_unit))) errors.push('请选择花鼓销售单位')
  if (!String(specification.model || '').trim() || byteLength(String(specification.model || '').trim()) > 160) errors.push('花鼓型号必填且不能超过 160 个字节')
  if (!isValidProductRidingUseSelection(specification.riding_uses)) errors.push('至少选择一种适用骑行用途，且不能重复')

  const frontRequired = needsFrontHub(specification.sales_unit)
  const rearRequired = needsRearHub(specification.sales_unit)
  if (frontRequired !== Boolean(specification.front_hub)) errors.push('前花鼓规格必须与销售单位一致')
  if (rearRequired !== Boolean(specification.rear_hub)) errors.push('后花鼓规格必须与销售单位一致')
  if (specification.front_hub) validateHubProductPositionFacts(specification.front_hub, '前花鼓', errors)
  if (specification.rear_hub) validateHubProductPositionFacts(specification.rear_hub, '后花鼓', errors)

  const variants = Array.isArray(payload.variants) ? payload.variants : []
  if (variants.length === 0) errors.push('花鼓至少需要一个实际销售 SKU')
  let activeCount = 0
  let defaultCount = 0
  const seenConfigurations = new Set<string>()
  for (const [index, variant] of variants.entries()) {
    const label = `SKU ${index + 1} `
    const active = variant.is_active !== false
    if (active) activeCount += 1
    if (variant.is_default) {
      defaultCount += 1
      if (!active) errors.push(`${label}默认 SKU 必须启用`)
    }
    const configuration = variant.hub_variant_specification
    if (frontRequired !== Boolean(configuration?.front_hub) || rearRequired !== Boolean(configuration?.rear_hub)) {
      errors.push(`${label}前后配置必须与商品销售单位一致`)
    }
    if (configuration?.front_hub) validateHubVariantPositionConfiguration(configuration.front_hub, label + '前花鼓', false, errors)
    if (configuration?.rear_hub) validateHubVariantPositionConfiguration(configuration.rear_hub, label + '后花鼓', true, errors)
    const identity = JSON.stringify({
      front_hub: configuration?.front_hub ? Object.fromEntries(Object.entries(configuration.front_hub).filter(([key]) => key !== 'weight_g')) : null,
      rear_hub: configuration?.rear_hub ? Object.fromEntries(Object.entries(configuration.rear_hub).filter(([key]) => key !== 'weight_g')) : null,
    })
    if (seenConfigurations.has(identity)) errors.push('不同 SKU 不能重复使用相同的花鼓机械配置')
    seenConfigurations.add(identity)
  }
  if (variants.length > 0 && defaultCount !== 1) errors.push('必须且只能设置一个默认花鼓 SKU')
  if (variants.length > 0 && activeCount === 0) errors.push('至少启用一个花鼓 SKU')
  return errors.length ? { hub_specification: errors[0], ...(variants.length ? { variants: errors.find(error => error.startsWith('SKU ')) || errors[0] } : {}) } : {}
}

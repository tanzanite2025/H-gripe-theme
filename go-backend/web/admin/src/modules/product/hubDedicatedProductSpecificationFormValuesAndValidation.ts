import { isValidGS1GlobalTradeItemNumber } from './productRequiredMerchantManufacturerAndOptionalStandardIdentifierValidation'
import { isValidSalesVariantAxleInterfaceStandardCodes } from './salesVariantSharedAxleInterfaceCatalogFormValuesAndValidation'
import { isValidProductRidingUseSelection } from './productRidingUseSelectionValidation'
import { hubBrakeInterfaceFormChoices, hubRearDriveInterfaceFormChoices, hubSpokeHeadStyleFormChoices, hubSpokeHoleDistributionFormChoices } from './hubSalesVariantMechanicalInterfaceFormChoices'

export type HubSalesUnitFormValue = 'front_hub' | 'rear_hub' | 'hubset'

export interface HubSpokeFlangeGeometryForm {
  left_flange_distance_from_center_mm: number | string | null
  right_flange_distance_from_center_mm: number | string | null
  left_flange_pcd_mm: number | string | null
  right_flange_pcd_mm: number | string | null
}

export interface HubVariantPositionFactsForm {
  material: string
  bearing_type: string
  spoke_flange_geometry: HubSpokeFlangeGeometryForm | null
}

export interface HubSpecificationForm { series_name: string }

export interface HubVariantPositionConfigurationForm extends HubVariantPositionFactsForm {
  axle_interface_standard_codes: string[]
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
  sales_unit: HubSalesUnitFormValue | ''
  model: string
  riding_uses: string[]
  front_hub: HubVariantPositionConfigurationForm | null
  rear_hub: HubVariantPositionConfigurationForm | null
}

const needsFrontHub = (salesUnit: HubSalesUnitFormValue | ''): boolean => salesUnit === 'front_hub' || salesUnit === 'hubset'
const needsRearHub = (salesUnit: HubSalesUnitFormValue | ''): boolean => salesUnit === 'rear_hub' || salesUnit === 'hubset'

export const createEmptyHubSpokeFlangeGeometryForm = (): HubSpokeFlangeGeometryForm => ({
  left_flange_distance_from_center_mm: '',
  right_flange_distance_from_center_mm: '',
  left_flange_pcd_mm: '',
  right_flange_pcd_mm: '',
})

export const createEmptyHubVariantPositionFactsForm = (): HubVariantPositionFactsForm => ({
  material: '',
  bearing_type: '',
  spoke_flange_geometry: null,
})

export const createEmptyHubSpecificationForm = (): HubSpecificationForm => ({ series_name: '' })

export const createEmptyHubVariantPositionConfigurationForm = (): HubVariantPositionConfigurationForm => ({
  ...createEmptyHubVariantPositionFactsForm(),
  axle_interface_standard_codes: [],
  brake_interface: '',
  spoke_hole_count: '',
  spoke_hole_distribution: '',
  spoke_head_style: '',
  spoke_hole_diameter_mm: '',
  weight_g: '',
  drive_interface: '',
  freehub_body: '',
})

export const createEmptyHubVariantSpecificationForm = (salesUnit: HubSalesUnitFormValue | '' = ''): HubVariantSpecificationForm => ({
  sales_unit: salesUnit, model: '', riding_uses: [],
  front_hub: needsFrontHub(salesUnit) ? createEmptyHubVariantPositionConfigurationForm() : null,
  rear_hub: needsRearHub(salesUnit) ? createEmptyHubVariantPositionConfigurationForm() : null,
})

export const synchronizeHubVariantPositionsForSalesUnit = (specification: HubVariantSpecificationForm, salesUnit: HubSalesUnitFormValue): void => {
  specification.sales_unit = salesUnit
  if (needsFrontHub(salesUnit) && !specification.front_hub) specification.front_hub = createEmptyHubVariantPositionConfigurationForm()
  if (needsRearHub(salesUnit) && !specification.rear_hub) specification.rear_hub = createEmptyHubVariantPositionConfigurationForm()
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

const normalizeHubVariantPositionFactsForSubmission = (facts: HubVariantPositionFactsForm | null | undefined) => {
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
  schema_version: 2, series_name: String(specification.series_name || '').trim(),
})

const normalizeHubVariantPositionConfigurationForSubmission = (
  configuration: HubVariantPositionConfigurationForm | null | undefined,
  rear: boolean,
) => {
  if (!configuration) return undefined
  const normalized: Record<string, unknown> = {
    ...normalizeHubVariantPositionFactsForSubmission(configuration),
    axle_interface_standard_codes: [...configuration.axle_interface_standard_codes].sort(),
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

export const normalizeHubVariantSpecificationForSubmission = (specification: HubVariantSpecificationForm | null | undefined): Record<string, unknown> => {
  const salesUnit = specification?.sales_unit || ''
  const normalized: Record<string, unknown> = {schema_version: 3, sales_unit: salesUnit, model: String(specification?.model || '').trim(), riding_uses: [...(specification?.riding_uses || [])]}
  if (needsFrontHub(salesUnit)) normalized.front_hub = normalizeHubVariantPositionConfigurationForSubmission(specification?.front_hub, false)
  if (needsRearHub(salesUnit)) normalized.rear_hub = normalizeHubVariantPositionConfigurationForSubmission(specification?.rear_hub, true)
  return normalized
}

const createHubVariantPositionFactsFormFromProduct = (facts: any): HubVariantPositionFactsForm => ({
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
  if (value?.schema_version !== 2) throw new Error('花鼓商品资料版本不匹配，请先完成数据库和服务升级')
  return {series_name: String(value.series_name || '')}
}

export const createHubVariantSpecificationFormFromProduct = (value: any): HubVariantSpecificationForm => {
  if (value?.schema_version !== 3) throw new Error('花鼓 SKU 资料版本不匹配，请先完成数据库和服务升级')
  const salesUnit = value.sales_unit as HubSalesUnitFormValue
  const createPosition = (configuration: any): HubVariantPositionConfigurationForm => ({
    ...createHubVariantPositionFactsFormFromProduct(configuration),
    axle_interface_standard_codes: [...(configuration?.axle_interface_standard_codes || [])],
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
    sales_unit: salesUnit, model: String(value.model || ''), riding_uses: [...(value.riding_uses || [])],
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

const validateHubVariantPositionFacts = (facts: any, label: string, errors: string[]): void => {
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
  if (!configuration) {
    errors.push(`${label}SKU 规格不能为空`)
    return
  }
  validateHubVariantPositionFacts(configuration, label, errors)
  if (!isValidSalesVariantAxleInterfaceStandardCodes(configuration.axle_interface_standard_codes)) errors.push(`${label}${rear ? '后花鼓' : '前花鼓'}请选择不重复的开档规格`)
  if (!hubBrakeInterfaceFormChoices.some(choice => choice.value === configuration.brake_interface)) errors.push(`${label}请选择刹车接口`)
  const holeCount = Number(configuration.spoke_hole_count)
  if (!Number.isInteger(holeCount) || holeCount < 1 || holeCount > 128) errors.push(`${label}辐条孔数必须是 1–128 的整数`)
  if (!hubSpokeHeadStyleFormChoices.some(choice => choice.value === configuration.spoke_head_style)) errors.push(`${label}请选择辐条头型`)
  const holeDistribution = String(configuration.spoke_hole_distribution || '')
  if (holeDistribution && !hubSpokeHoleDistributionFormChoices.some(choice => choice.value === holeDistribution)) errors.push(`${label}辐条孔位分布选项无效`)
  validateOptionalPositiveMeasurement(configuration.spoke_hole_diameter_mm, `${label}辐条孔径`, errors, 10)
  validateOptionalPositiveMeasurement(configuration.weight_g, `${label}花鼓净重`, errors)

  if (!rear) {
    if (configuration.drive_interface || configuration.freehub_body) errors.push('前花鼓不能填写驱动接口或塔基')
    return
  }
  const driveInterface = String(configuration.drive_interface || '')
  if (!hubRearDriveInterfaceFormChoices.some(choice => choice.value === driveInterface)) {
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
  if (!String(specification.series_name || '').trim() || byteLength(String(specification.series_name || '').trim()) > 160) errors.push('系列 / 共用型号必填且不能超过 160 个字节')

  const variants = Array.isArray(payload.variants) ? payload.variants : []
  const productIsInactive = payload.status === 'inactive'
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
      if (!active && !productIsInactive) errors.push(`${label}默认 SKU 必须启用`)
    }
    const configuration = variant.hub_variant_specification
    const unit = configuration?.sales_unit
    if (!['front_hub', 'rear_hub', 'hubset'].includes(String(unit || ''))) errors.push(`${label}请选择销售配置`)
    if (!String(configuration?.model || '').trim() || byteLength(String(configuration?.model || '').trim()) > 160) errors.push(`${label}型号必填且不能超过 160 个字节`)
    if (!isValidProductRidingUseSelection(configuration?.riding_uses)) errors.push(`${label}至少选择一种适用骑行用途，且不能重复`)
    if (needsFrontHub(unit) !== Boolean(configuration?.front_hub) || needsRearHub(unit) !== Boolean(configuration?.rear_hub)) errors.push(`${label}前后配置必须与本行销售配置一致`)
    for (const field of ['manufacturer_product_identifier', 'standard_product_identifier']) {
      if (Array.from(String(variant[field] || '').trim()).length > 70) errors.push(`${label}识别码不能超过 70 个字符`)
    }
    const gtin = String(variant.standard_product_identifier || '').trim()
    if (gtin && !isValidGS1GlobalTradeItemNumber(gtin)) errors.push(`${label}GTIN 校验位或格式无效`)
    if (configuration?.front_hub) validateHubVariantPositionConfiguration(configuration.front_hub, label + '前花鼓', false, errors)
    if (configuration?.rear_hub) validateHubVariantPositionConfiguration(configuration.rear_hub, label + '后花鼓', true, errors)
    const identity = JSON.stringify({
      sales_unit: unit,
      front_hub: configuration?.front_hub ? Object.fromEntries(Object.entries(configuration.front_hub).filter(([key]) => key !== 'weight_g')) : null,
      rear_hub: configuration?.rear_hub ? Object.fromEntries(Object.entries(configuration.rear_hub).filter(([key]) => key !== 'weight_g')) : null,
    })
    if (seenConfigurations.has(identity)) errors.push('不同 SKU 不能重复使用相同的花鼓机械配置')
    seenConfigurations.add(identity)
  }
  if (variants.length > 0 && defaultCount !== 1) errors.push('必须且只能设置一个默认花鼓 SKU')
  if (!productIsInactive && variants.length > 0 && activeCount === 0) errors.push('至少启用一个花鼓 SKU')
  return errors.length ? { hub_specification: errors[0], ...(variants.length ? { variants: errors.find(error => error.startsWith('SKU ')) || errors[0] } : {}) } : {}
}

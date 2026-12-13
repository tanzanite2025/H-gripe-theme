import { validateWheelsetSalesVariantAxleInterfaceSelections } from './salesVariantSharedAxleInterfaceCatalogFormValuesAndValidation'
import { isValidProductRidingUseSelection } from './productRidingUseSelectionValidation'

export interface WheelsetProductWheelSpecificationForm {
  wheel_size: string
  spoke_hole_count: number | string | null
  left_side_lacing_pattern: string
  right_side_lacing_pattern: string
  bead_seat_diameter_mm: number | string | null
  rim_material: string
  hub_material: string
  spoke_material: string
  brake_interface: string
  rim_profile: string
  tire_system: string
  rim_depth_mm: number | string | null
  rim_internal_width_mm: number | string | null
  rim_external_width_mm: number | string | null
  freehub_body: string
  spoke_type: string
  weight_g: number | string | null
  max_tire_pressure_bar: number | string | null
}

export const WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES = [
  'pawl',
  'ratchet_ring',
  'sprag_clutch',
  'other',
] as const

export type WheelsetRearHubDriveMechanism = typeof WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES[number]

export interface WheelsetSpecificationForm {
  schema_version: 5
  riding_uses: string[]
  front_wheel: WheelsetProductWheelSpecificationForm
  rear_wheel: WheelsetProductWheelSpecificationForm
  rear_hub_drive_mechanism: WheelsetRearHubDriveMechanism | ''
  net_weight_g: number | string | null
  max_system_weight_kg: number | string | null
  certifications: string
}

const createEmptyWheelSpecificationForm = (): WheelsetProductWheelSpecificationForm => ({
  wheel_size: '',
  spoke_hole_count: '',
  left_side_lacing_pattern: '',
  right_side_lacing_pattern: '',
  bead_seat_diameter_mm: '',
  rim_material: '',
  hub_material: '',
  spoke_material: '',
  brake_interface: '',
  rim_profile: '',
  tire_system: '',
  rim_depth_mm: '',
  rim_internal_width_mm: '',
  rim_external_width_mm: '',
  freehub_body: '',
  spoke_type: '',
  weight_g: '',
  max_tire_pressure_bar: '',
})

export const createEmptyWheelsetSpecificationForm = (): WheelsetSpecificationForm => ({
  schema_version: 5,
  riding_uses: [],
  front_wheel: createEmptyWheelSpecificationForm(),
  rear_wheel: createEmptyWheelSpecificationForm(),
  rear_hub_drive_mechanism: '',
  net_weight_g: '',
  max_system_weight_kg: '',
  certifications: '',
})

const optionalText = (value: string | null | undefined): string | undefined => {
  const normalized = String(value || '').trim()
  return normalized || undefined
}

const optionalNumber = (value: number | string | null | undefined): number | undefined => {
  if (value == null || String(value).trim() === '') return undefined
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : Number.NaN
}

const splitList = (value: unknown): string[] => (Array.isArray(value) ? value.map(String) : String(value || '').split(/[,;\uFF0C\uFF1B]/))
  .map(item => item.trim())
  .filter(Boolean)

const normalizeWheelsetWheelSpecificationForSubmission = (specification: WheelsetProductWheelSpecificationForm) => {
  return {
    wheel_size: String(specification.wheel_size || '').trim(),
    spoke_hole_count: optionalNumber(specification.spoke_hole_count),
    left_side_lacing_pattern: String(specification.left_side_lacing_pattern || '').trim(),
    right_side_lacing_pattern: String(specification.right_side_lacing_pattern || '').trim(),
    bead_seat_diameter_mm: optionalNumber(specification.bead_seat_diameter_mm),
    rim_material: optionalText(specification.rim_material),
    hub_material: optionalText(specification.hub_material),
    spoke_material: optionalText(specification.spoke_material),
    brake_interface: optionalText(specification.brake_interface),
    rim_profile: optionalText(specification.rim_profile),
    tire_system: optionalText(specification.tire_system),
    rim_depth_mm: optionalNumber(specification.rim_depth_mm),
    rim_internal_width_mm: optionalNumber(specification.rim_internal_width_mm),
    rim_external_width_mm: optionalNumber(specification.rim_external_width_mm),
    freehub_body: optionalText(specification.freehub_body),
    spoke_type: optionalText(specification.spoke_type),
    weight_g: optionalNumber(specification.weight_g),
    max_tire_pressure_bar: optionalNumber(specification.max_tire_pressure_bar),
  }
}

export const normalizeWheelsetSpecificationForSubmission = (specification: WheelsetSpecificationForm) => ({
  schema_version: 5,
  riding_uses: [...specification.riding_uses],
  front_wheel: normalizeWheelsetWheelSpecificationForSubmission(specification.front_wheel),
  rear_wheel: normalizeWheelsetWheelSpecificationForSubmission(specification.rear_wheel),
  ...(specification.rear_hub_drive_mechanism
    ? { rear_hub_drive_mechanism: specification.rear_hub_drive_mechanism }
    : {}),
  net_weight_g: optionalNumber(specification.net_weight_g),
  max_system_weight_kg: optionalNumber(specification.max_system_weight_kg),
  certifications: splitList(specification.certifications),
})

const formTextFromList = (value: unknown): string => Array.isArray(value) ? value.join(', ') : ''

const wheelSpecificationFormFromProduct = (value: Record<string, any> | undefined): WheelsetProductWheelSpecificationForm => ({
  ...createEmptyWheelSpecificationForm(),
  ...(value || {}),
  spoke_hole_count: value?.spoke_hole_count ?? '',
})

export const createWheelsetSpecificationFormFromProduct = (value: Record<string, any> | null | undefined): WheelsetSpecificationForm => {
  if (value?.schema_version !== 5) throw new Error('轮组产品规格版本不匹配，请先完成数据库和服务升级')
  const rearHubDriveMechanism = String(value.rear_hub_drive_mechanism || '')
  return {
    schema_version: 5,
    riding_uses: Array.isArray(value.riding_uses) ? value.riding_uses.map(String) : [],
    front_wheel: wheelSpecificationFormFromProduct(value.front_wheel),
    rear_wheel: wheelSpecificationFormFromProduct(value.rear_wheel),
    rear_hub_drive_mechanism: WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES.includes(rearHubDriveMechanism as WheelsetRearHubDriveMechanism)
      ? rearHubDriveMechanism as WheelsetRearHubDriveMechanism
      : '',
    net_weight_g: value.net_weight_g ?? '',
    max_system_weight_kg: value.max_system_weight_kg ?? '',
    certifications: formTextFromList(value.certifications),
  }
}

const validateTextList = (value: string, fieldLabel: string, maximumBytes: number, errors: string[]): string[] => {
  const items = splitList(value)
  if (items.some(item => new TextEncoder().encode(item).length > maximumBytes)) errors.push(`${fieldLabel}单项不能超过 ${maximumBytes} 个字节`)
  if (new Set(items.map(item => item.toLowerCase())).size !== items.length) errors.push(`${fieldLabel}不能重复`)
  return items
}

const validateOptionalPositiveNumber = (value: number | string | null, fieldLabel: string, errors: string[]): void => {
  if (value == null || String(value).trim() === '') return
  const parsed = Number(value)
  if (!Number.isFinite(parsed) || parsed <= 0) errors.push(`${fieldLabel}填写时必须是大于 0 的有限数值`)
}

const validateWheelsetWheel = (
  position: 'front_wheel' | 'rear_wheel',
  specification: WheelsetProductWheelSpecificationForm,
  errors: string[],
): void => {
  const positionLabel = position === 'front_wheel' ? '前轮' : '后轮'
  if (!String(specification.wheel_size || '').trim()) errors.push(`${positionLabel}必须填写轮径`)
  if (new TextEncoder().encode(String(specification.wheel_size || '').trim()).length > 32) errors.push(`${positionLabel}轮径不能超过 32 个字节`)

  const spokeHoleCount = Number(specification.spoke_hole_count)
  if (!Number.isInteger(spokeHoleCount) || spokeHoleCount < 1 || spokeHoleCount > 128) errors.push(`${positionLabel}辐条孔数必须是 1 到 128 之间的整数`)

  for (const [key, sideLabel] of [
    ['left_side_lacing_pattern', '左侧'],
    ['right_side_lacing_pattern', '右侧'],
  ] as const) {
    const pattern = String(specification[key] || '').trim()
    if (!pattern) errors.push(`${positionLabel}必须填写${sideLabel}辐条编法`)
    if (new TextEncoder().encode(pattern).length > 64) errors.push(`${positionLabel}${sideLabel}辐条编法不能超过 64 个字节`)
  }

  const optionalMeasurements: Array<[keyof WheelsetProductWheelSpecificationForm, string]> = [
    ['bead_seat_diameter_mm', `${positionLabel}BSD`],
    ['rim_depth_mm', `${positionLabel}框高`],
    ['rim_internal_width_mm', `${positionLabel}内宽`],
    ['rim_external_width_mm', `${positionLabel}外宽`],
    ['weight_g', `${positionLabel}重量`],
    ['max_tire_pressure_bar', `${positionLabel}最大胎压`],
  ]
  for (const [key, label] of optionalMeasurements) validateOptionalPositiveNumber(specification[key], label, errors)

  const internalWidth = optionalNumber(specification.rim_internal_width_mm)
  const externalWidth = optionalNumber(specification.rim_external_width_mm)
  if (internalWidth != null && externalWidth != null && Number.isFinite(internalWidth) && Number.isFinite(externalWidth) && externalWidth <= internalWidth) {
    errors.push(`${positionLabel}外宽必须大于内宽`)
  }

  const optionalTextLimits: Array<[keyof WheelsetProductWheelSpecificationForm, string, number]> = [
    ['rim_material', `${positionLabel}车圈材质`, 120],
    ['hub_material', `${positionLabel}花鼓材质`, 120],
    ['spoke_material', `${positionLabel}辐条材质`, 120],
    ['brake_interface', `${positionLabel}制动接口`, 80],
    ['rim_profile', `${positionLabel}胎圈结构`, 80],
    ['tire_system', `${positionLabel}轮胎系统`, 80],
    ['freehub_body', `${positionLabel}塔基`, 120],
    ['spoke_type', `${positionLabel}辐条类型`, 120],
  ]
  for (const [key, label, maximumBytes] of optionalTextLimits) {
    const value = String(specification[key] || '').trim()
    if (new TextEncoder().encode(value).length > maximumBytes) errors.push(`${label}不能超过 ${maximumBytes} 个字节`)
  }
}

export const validateWheelsetDedicatedProductSubmission = (payload: Record<string, any>): Record<string, string> => {
  const errors: string[] = []
  const specification = payload.wheelset_specification as WheelsetSpecificationForm | undefined
  if (!specification) return { wheelset_specification: '缺少 WHEELSET 产品级规格' }

  if (!isValidProductRidingUseSelection(specification.riding_uses)) errors.push('至少选择一种适用骑行场景，且不能重复')
  if (specification.rear_hub_drive_mechanism && !WHEELSET_REAR_HUB_DRIVE_MECHANISM_VALUES.includes(specification.rear_hub_drive_mechanism)) {
    errors.push('后花鼓驱动啮合结构不是支持的选项')
  }
  validateWheelsetWheel('front_wheel', specification.front_wheel || createEmptyWheelSpecificationForm(), errors)
  validateWheelsetWheel('rear_wheel', specification.rear_wheel || createEmptyWheelSpecificationForm(), errors)
  validateOptionalPositiveNumber(specification.net_weight_g, '整组净重', errors)
  validateOptionalPositiveNumber(specification.max_system_weight_kg, '最大系统重量', errors)
  validateTextList(specification.certifications, '认证', 160, errors)

  if (errors.length) return { wheelset_specification: errors[0] }
  const variantError = Array.isArray(payload.variants) ? validateWheelsetSalesVariantAxleInterfaceSelections(payload.variants) : ''
  return variantError ? { variants: variantError } : {}
}

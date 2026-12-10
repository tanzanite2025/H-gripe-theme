export interface SpokeNippleProductSpecificationForm {
  model_name: string
  manufacturer_part_number: string
  manufacturer_family: string
  material: string
  thread_standard: string
  compatible_spoke_gauges: string
  length_options_mm: string
  rim_nipple_position: '' | 'internal' | 'external'
  anti_loosening_method: '' | 'none' | 'mechanical_self_locking' | 'thread_locking_treatment' | 'manufacturer_specific'
  head_type: string
  rim_side_drive_interface: '' | 'external_hex' | 'double_square'
  rim_side_tool_size_mm: number | string | null
  head_diameter_mm: number | string | null
  coating: string
  color_options: string
  manufacturer_options: string
  manufacturer_description: string
  manufacturer_claims: string
  source_urls: string
}

export const createEmptySpokeNippleProductSpecificationForm = (): SpokeNippleProductSpecificationForm => ({
  model_name: '',
  manufacturer_part_number: '',
  manufacturer_family: '',
  material: '',
  thread_standard: '',
  compatible_spoke_gauges: '',
  length_options_mm: '',
  rim_nipple_position: '',
  anti_loosening_method: '',
  head_type: '',
  rim_side_drive_interface: '',
  rim_side_tool_size_mm: '',
  head_diameter_mm: '',
  coating: '',
  color_options: '',
  manufacturer_options: '',
  manufacturer_description: '',
  manufacturer_claims: '',
  source_urls: '',
})

const optionalText = (value: unknown): string | undefined => {
  const normalized = String(value ?? '').trim()
  return normalized || undefined
}

const optionalNumber = (value: number | string | null | undefined): number | undefined => {
  if (value == null || String(value).trim() === '') return undefined
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : Number.NaN
}

const splitSpokeNippleList = (value: unknown): string[] => (
  (Array.isArray(value) ? value.map(String) : String(value || '').split(/[,;，；\n]/))
    .map(item => item.trim())
    .filter(Boolean)
)

const splitSpokeNippleLengths = (value: unknown): number[] => (
  splitSpokeNippleList(value).map(item => {
    const parsed = Number(item)
    return Number.isFinite(parsed) ? parsed : Number.NaN
  })
)

export const normalizeSpokeNippleProductSpecificationForSubmission = (specification: SpokeNippleProductSpecificationForm) => ({
  schema_version: 3,
  model_name: String(specification.model_name || '').trim(),
  manufacturer_part_number: optionalText(specification.manufacturer_part_number),
  manufacturer_family: optionalText(specification.manufacturer_family),
  material: optionalText(specification.material),
  thread_standard: optionalText(specification.thread_standard),
  compatible_spoke_gauges: splitSpokeNippleList(specification.compatible_spoke_gauges),
  length_options_mm: splitSpokeNippleLengths(specification.length_options_mm),
  rim_nipple_position: specification.rim_nipple_position || undefined,
  anti_loosening_method: specification.anti_loosening_method || undefined,
  head_type: optionalText(specification.head_type),
  rim_side_drive_interface: specification.rim_side_drive_interface || undefined,
  rim_side_tool_size_mm: optionalNumber(specification.rim_side_tool_size_mm),
  head_diameter_mm: optionalNumber(specification.head_diameter_mm),
  coating: optionalText(specification.coating),
  color_options: splitSpokeNippleList(specification.color_options),
  manufacturer_options: splitSpokeNippleList(specification.manufacturer_options),
  manufacturer_description: optionalText(specification.manufacturer_description),
  manufacturer_claims: splitSpokeNippleList(specification.manufacturer_claims),
  source_urls: splitSpokeNippleList(specification.source_urls),
})

const byteLength = (value: unknown): number => new TextEncoder().encode(String(value || '')).length

export const validateSpokeNippleDedicatedProductSubmission = (payload: Record<string, any>): Record<string, string> => {
  const errors: Record<string, string> = {}
  const specification = payload.spoke_nipple_specification as ReturnType<typeof normalizeSpokeNippleProductSpecificationForSubmission> | undefined
  if (!specification || specification.schema_version !== 3) return { spoke_nipple_specification: '辐条帽规格版本无效' }
  if (!specification.model_name || byteLength(specification.model_name) > 120) {
    errors.spoke_nipple_specification = '型号名称为必填项且不能超过 120 个字节'
  }
  if (specification.rim_nipple_position !== undefined && !['internal', 'external'].includes(specification.rim_nipple_position)) {
    errors.spoke_nipple_specification = '轮圈适配方式只能选择内置式或外置式'
  }
  if (specification.anti_loosening_method !== undefined && ![
    'none',
    'mechanical_self_locking',
    'thread_locking_treatment',
    'manufacturer_specific',
  ].includes(specification.anti_loosening_method)) {
    errors.spoke_nipple_specification = '防松方式选项无效'
  }
  if (specification.rim_side_drive_interface !== undefined && !['external_hex', 'double_square'].includes(specification.rim_side_drive_interface)) {
    errors.spoke_nipple_specification = '辐条帽驱动接口选项无效'
  }
  if (specification.rim_side_tool_size_mm !== undefined && (!Number.isFinite(specification.rim_side_tool_size_mm) || specification.rim_side_tool_size_mm <= 0)) {
    errors.spoke_nipple_specification = '配套工具尺寸必须是正数'
  }
  for (const [field, maximum] of [
    ['manufacturer_part_number', 120],
    ['manufacturer_family', 120],
    ['material', 160],
    ['thread_standard', 120],
    ['head_type', 120],
    ['coating', 120],
    ['manufacturer_description', 4000],
  ] as const) {
    if (byteLength(specification[field]) > maximum) errors.spoke_nipple_specification = `${field} 不能超过 ${maximum} 个字节`
  }
  if (specification.head_diameter_mm !== undefined && (!Number.isFinite(specification.head_diameter_mm) || specification.head_diameter_mm <= 0)) {
    errors.spoke_nipple_specification = '帽头直径填写时必须为正数'
  }
  for (const [field, values, maximum] of [
    ['compatible_spoke_gauges', specification.compatible_spoke_gauges, 80],
    ['color_options', specification.color_options, 120],
    ['manufacturer_options', specification.manufacturer_options, 240],
    ['manufacturer_claims', specification.manufacturer_claims, 500],
    ['source_urls', specification.source_urls, 1000],
  ] as const) {
    const seen = new Set<string>()
    for (const value of values) {
      const normalized = value.toLowerCase()
      if (!value || byteLength(value) > maximum) errors.spoke_nipple_specification = `${field} 单项不能为空且不能超过 ${maximum} 个字节`
      if (seen.has(normalized)) errors.spoke_nipple_specification = `${field} 不能重复`
      seen.add(normalized)
    }
  }
  const seenLengths = new Set<number>()
  for (const length of specification.length_options_mm) {
    if (!Number.isFinite(length) || length <= 0) errors.spoke_nipple_specification = '长度选项必须是正数'
    if (seenLengths.has(length)) errors.spoke_nipple_specification = '长度选项不能重复'
    seenLengths.add(length)
  }
  for (const source of specification.source_urls) {
    try {
      const parsed = new URL(source)
      if (!['http:', 'https:'].includes(parsed.protocol) || !parsed.hostname) errors.spoke_nipple_specification = '来源必须使用 HTTP 或 HTTPS URL'
    } catch {
      errors.spoke_nipple_specification = '来源必须是完整的 HTTP 或 HTTPS URL'
    }
  }
  return errors
}

export const createSpokeNippleProductSpecificationFormFromProduct = (value: Record<string, any> | null | undefined): SpokeNippleProductSpecificationForm => {
  const specification = value || {}
  const listText = (values: unknown): string => Array.isArray(values) ? values.join(', ') : ''
  return {
    ...createEmptySpokeNippleProductSpecificationForm(),
    ...specification,
    compatible_spoke_gauges: listText(specification.compatible_spoke_gauges),
    length_options_mm: listText(specification.length_options_mm),
    rim_nipple_position: specification.rim_nipple_position || '',
    anti_loosening_method: specification.anti_loosening_method || '',
    rim_side_drive_interface: specification.rim_side_drive_interface || '',
    rim_side_tool_size_mm: specification.rim_side_tool_size_mm ?? '',
    color_options: listText(specification.color_options),
    manufacturer_options: listText(specification.manufacturer_options),
    manufacturer_claims: listText(specification.manufacturer_claims),
    source_urls: listText(specification.source_urls),
  }
}

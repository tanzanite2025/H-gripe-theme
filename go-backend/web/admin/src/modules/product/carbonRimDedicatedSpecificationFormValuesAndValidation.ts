import { carbonRimWheelSizeChoices } from './carbonRimWheelSizeFormChoices'
import { isValidProductRidingUseSelection } from './productRidingUseSelectionValidation'

export interface CarbonRimSpecificationForm {
	finish_options: CarbonRimSelectableOptionForm[]
	decal_options: CarbonRimSelectableOptionForm[]
  wheel_size: string
  material: string
  material_details: string
  riding_uses: string[]
  schema_version: number
  model: string
  bead_seat_diameter_mm: number | string
  depth_mm: number | string
  internal_width_mm: number | string
  external_width_mm: number | string
  bead_structure: string
  tubeless_ready: boolean | null
  max_tire_pressure_psi: number | string | null
  rim_tape_required: boolean | null
  valve_hole_diameter_mm: number | string | null
  asymmetric_offset_mm: number | string | null
  technical_notes: string
}

export interface CarbonRimSelectableOptionForm {
	value: string
	label: string
	image_url: string
  image_media_asset_id: number | string | null
}

export interface CarbonRimVariantSpecificationForm {
  spoke_hole_count: number | string
  drilling_pattern: string
  finish_code: string
  decal_name: string
  erd_mm: number | string | null
  erd_measurement_notes: string
	weight_tolerance_grams: number | string
}

export const createEmptyCarbonRimSpecificationForm = (): CarbonRimSpecificationForm => ({
	finish_options: [], decal_options: [],
  wheel_size: '', material: 'carbon_fiber', material_details: '', riding_uses: [],
  schema_version: 1, model: '', bead_seat_diameter_mm: '', depth_mm: '',
  internal_width_mm: '', external_width_mm: '', bead_structure: '',
  tubeless_ready: null, max_tire_pressure_psi: null, rim_tape_required: null, valve_hole_diameter_mm: null,
  asymmetric_offset_mm: null, technical_notes: '',
})

export const createEmptyCarbonRimVariantSpecificationForm = (): CarbonRimVariantSpecificationForm => ({
  spoke_hole_count: '', drilling_pattern: '', finish_code: '', decal_name: '', erd_mm: null,
  erd_measurement_notes: '', weight_tolerance_grams: '',
})

export const createCarbonRimSpecificationFormFromProduct = (specification?: Partial<CarbonRimSpecificationForm> | null): CarbonRimSpecificationForm => {
  const form = { ...createEmptyCarbonRimSpecificationForm(), ...(specification || {}) }
  form.finish_options = normalizeCarbonRimSelectableOptions(form.finish_options)
  form.decal_options = normalizeCarbonRimSelectableOptions(form.decal_options)
  for (const field of ['bead_seat_diameter_mm', 'depth_mm', 'internal_width_mm', 'external_width_mm'] as const) {
    if (Number(form[field]) === 0) form[field] = ''
  }
  return form
}

const normalizeCarbonRimSelectableOptions = (options: unknown): CarbonRimSelectableOptionForm[] => (
  Array.isArray(options)
    ? options.map((option) => ({
      value: String(option?.value || '').trim(),
      label: String(option?.label || '').trim(),
      image_url: String(option?.image_url || '').trim(),
      image_media_asset_id: option?.image_media_asset_id || null,
    }))
    : []
)

export const includeExistingCarbonRimVariantValuesInOptionCatalog = (
  specification: CarbonRimSpecificationForm,
  variants: Array<{ carbon_rim_specification?: Partial<CarbonRimVariantSpecificationForm> | null }>,
): CarbonRimSpecificationForm => {
  const finishOptionsByValue = new Set(specification.finish_options.map(option => option.value))
  const decalOptionsByValue = new Set(specification.decal_options.map(option => option.value))

  for (const variant of variants) {
    const finishCode = String(variant.carbon_rim_specification?.finish_code || '').trim()
    if (finishCode && !finishOptionsByValue.has(finishCode)) {
      specification.finish_options.push({ value: finishCode, label: '', image_url: '', image_media_asset_id: null })
      finishOptionsByValue.add(finishCode)
    }

    const decalName = String(variant.carbon_rim_specification?.decal_name || '').trim()
    if (decalName && !decalOptionsByValue.has(decalName)) {
      specification.decal_options.push({ value: decalName, label: '', image_url: '', image_media_asset_id: null })
      decalOptionsByValue.add(decalName)
    }
  }

  return specification
}

export const createCarbonRimVariantSpecificationFormFromProduct = (specification?: Partial<CarbonRimVariantSpecificationForm> | null): CarbonRimVariantSpecificationForm => {
  const form = { ...createEmptyCarbonRimVariantSpecificationForm(), ...(specification || {}) }
  if (Number(form.spoke_hole_count) === 0) form.spoke_hole_count = ''
  return form
}

export const normalizeCarbonRimSpecificationForSubmission = (spec: CarbonRimSpecificationForm) => ({
  // These optional additions may be absent in previously saved version-1 documents.
  ...spec,
  finish_options: normalizeCarbonRimSelectableOptions(spec.finish_options),
  decal_options: normalizeCarbonRimSelectableOptions(spec.decal_options),
  model: spec.model.trim(), bead_seat_diameter_mm: Number(spec.bead_seat_diameter_mm),
  material_details: (spec.material_details || '').trim(), riding_uses: [...(spec.riding_uses || [])],
  depth_mm: Number(spec.depth_mm), internal_width_mm: Number(spec.internal_width_mm),
  external_width_mm: Number(spec.external_width_mm),
  asymmetric_offset_mm: spec.asymmetric_offset_mm === '' || spec.asymmetric_offset_mm == null ? null : Number(spec.asymmetric_offset_mm),
  max_tire_pressure_psi: spec.max_tire_pressure_psi === '' || spec.max_tire_pressure_psi == null ? null : Number(spec.max_tire_pressure_psi),
  valve_hole_diameter_mm: spec.valve_hole_diameter_mm === '' || spec.valve_hole_diameter_mm == null ? null : Number(spec.valve_hole_diameter_mm),
})

export const normalizeCarbonRimVariantSpecificationForSubmission = (spec: CarbonRimVariantSpecificationForm) => ({
  ...spec, spoke_hole_count: Number(spec.spoke_hole_count), finish_code: spec.finish_code.trim(), decal_name: spec.decal_name.trim(),
  weight_tolerance_grams: Number(spec.weight_tolerance_grams || 0),
  erd_mm: spec.erd_mm === '' || spec.erd_mm == null ? null : Number(spec.erd_mm),
})

export const validateCarbonRimDedicatedProductSubmission = (payload: any): Record<string, string> => {
  const errors: Record<string, string> = {}
  const spec = payload.carbon_rim_specification
  const isDraft = payload.status === 'inactive'
  if (!spec?.model?.trim()) errors.carbon_rim_specification = '请填写车圈型号'
  else if (spec.schema_version !== 1 || new TextEncoder().encode(spec.model).length > 120) errors.carbon_rim_specification = '规格版本必须为 1，型号长度不能超过 120 字节'
  else if (!isDraft && ['bead_seat_diameter_mm', 'depth_mm', 'internal_width_mm', 'external_width_mm'].some(key => !Number.isFinite(spec[key]) || spec[key] <= 0)) errors.carbon_rim_specification = 'BSD、框高、内宽和外宽必须为正数'
  else if (isDraft && ['bead_seat_diameter_mm', 'depth_mm', 'internal_width_mm', 'external_width_mm'].some(key => spec[key] !== 0 && (!Number.isFinite(spec[key]) || spec[key] < 0))) errors.carbon_rim_specification = 'BSD、框高、内宽和外宽填写时必须为正数'
  else if (spec.external_width_mm > 0 && spec.internal_width_mm > 0 && spec.external_width_mm <= spec.internal_width_mm) errors.carbon_rim_specification = '外宽必须大于内宽'
  else if (spec.depth_mm > 0 && spec.bead_seat_diameter_mm > 0 && spec.depth_mm >= spec.bead_seat_diameter_mm / 2) errors.carbon_rim_specification = '框高必须小于胎圈座半径'
  else if (!isDraft && (spec.asymmetric_offset_mm == null || !Number.isFinite(spec.asymmetric_offset_mm) || spec.asymmetric_offset_mm < 0 || spec.asymmetric_offset_mm >= spec.external_width_mm / 2)) errors.carbon_rim_specification = '请确认偏心量，且确保其非负并小于外宽的一半'
  else if (spec.asymmetric_offset_mm != null && (!Number.isFinite(spec.asymmetric_offset_mm) || spec.asymmetric_offset_mm < 0 || (spec.external_width_mm > 0 && spec.asymmetric_offset_mm >= spec.external_width_mm / 2))) errors.carbon_rim_specification = '偏心量必须为非负数，且小于外宽的一半'
  else if (spec.max_tire_pressure_psi != null && (!Number.isFinite(spec.max_tire_pressure_psi) || spec.max_tire_pressure_psi <= 0)) errors.carbon_rim_specification = '最大胎压填写时必须为正数'
  else if (spec.valve_hole_diameter_mm != null && (!Number.isFinite(spec.valve_hole_diameter_mm) || spec.valve_hole_diameter_mm <= 0)) errors.carbon_rim_specification = '气嘴孔直径填写时必须为正数'
  else if (new TextEncoder().encode(spec.technical_notes || '').length > 4000) errors.carbon_rim_specification = '技术说明不能超过 4000 字节'
  else if (!isDraft && (!['hooked', 'hookless'].includes(spec.bead_structure) || typeof spec.tubeless_ready !== 'boolean')) errors.carbon_rim_specification = '请选择胎圈结构，并明确是否支持真空胎'
  else if (isDraft && spec.bead_structure && !['hooked', 'hookless'].includes(spec.bead_structure)) errors.carbon_rim_specification = '胎圈结构请选择有钩或无钩'
  else if (spec.wheel_size && spec.bead_seat_diameter_mm > 0 && !carbonRimWheelSizeChoices.some(choice => choice.value === spec.wheel_size && choice.beadSeatDiameterMM === spec.bead_seat_diameter_mm)) errors.carbon_rim_specification = '请选择标称轮径，并填写与之对应的 BSD（例如 700C 和 29 英寸均为 622 mm）'
  else if (!isDraft && !spec.wheel_size) errors.carbon_rim_specification = '请选择标称轮径'
  else if (spec.material && spec.material !== 'carbon_fiber') errors.carbon_rim_specification = '碳纤维车圈的材质必须为碳纤维'
  else if (!isDraft && spec.material !== 'carbon_fiber') errors.carbon_rim_specification = '碳纤维车圈的材质必须为碳纤维'
  else if (new TextEncoder().encode(spec.material_details || '').length > 500) errors.carbon_rim_specification = '材质牌号与铺层说明不能超过 500 字节'
  else if (spec.riding_uses?.length > 0 && !isValidProductRidingUseSelection(spec.riding_uses)) errors.carbon_rim_specification = '骑行场景不能重复或选择已停用的选项'
  else if (!isDraft && !isValidProductRidingUseSelection(spec.riding_uses)) errors.carbon_rim_specification = '请至少选择一种实际适用的骑行场景，不要重复选择'

  const validateSelectableOptions = (options: CarbonRimSelectableOptionForm[], field: string, isFinish: boolean): void => {
    if (options.length > 32) errors.carbon_rim_specification = `${field}最多设置 32 个选项`
    const values = new Set<string>()
    for (const option of options) {
      if (!option.value) errors.carbon_rim_specification = `${field}的选项值不能为空`
      else if (values.has(option.value)) errors.carbon_rim_specification = `${field}的选项值不能重复`
      else if (isFinish && (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(option.value) || option.value.length > 80)) errors.carbon_rim_specification = '涂装标识使用小写字母、数字和短横线，最多 80 个字符'
      else if (!isFinish && new TextEncoder().encode(option.value).length > 120) errors.carbon_rim_specification = '水标/LOGO 选项值不能超过 120 字节'
      else if (new TextEncoder().encode(option.label).length > 240) errors.carbon_rim_specification = `${field}的显示名称不能超过 240 字节`
      else if (option.image_url.length > 2048) errors.carbon_rim_specification = `${field}的图片地址不能超过 2048 个字符`
      values.add(option.value)
    }
  }
  validateSelectableOptions(spec.finish_options, '涂装选项', true)
  validateSelectableOptions(spec.decal_options, '水标/LOGO 选项', false)

  if (!isDraft && spec.finish_options.length === 0) {
    errors.carbon_rim_specification = '商品启用前请维护带图片的涂装选项'
  }
  if (!isDraft && payload.variants.some((variant: any) => String(variant.carbon_rim_specification?.decal_name || '').trim()) && spec.decal_options.length === 0) {
    errors.carbon_rim_specification = '商品启用前请为 SKU 中的水标/LOGO 维护带图片的选项'
  }
  if (!isDraft && [...spec.finish_options, ...spec.decal_options].some(option => !option.image_url.trim())) {
    errors.carbon_rim_specification = '商品启用前请为每个涂装和水标/LOGO 选项选择图片'
  }

  const configurations = new Set<string>()
  const skuCodes = new Set<string>()
  for (const [index, variant] of payload.variants.entries()) {
    const values = variant.carbon_rim_specification
    const prefix = `第 ${index + 1} 行 SKU：`
    if (!values) errors.variants = prefix + '请填写车圈 SKU 规格'
    else if (!isDraft && (!Number.isInteger(values.spoke_hole_count) || values.spoke_hole_count < 1 || values.spoke_hole_count > 128)) errors.variants = prefix + '请填写有效孔数'
    else if (isDraft && values.spoke_hole_count !== 0 && (!Number.isInteger(values.spoke_hole_count) || values.spoke_hole_count < 1 || values.spoke_hole_count > 128)) errors.variants = prefix + '孔数填写时必须是 1 到 128 之间的整数'
    else if (!isDraft && !['uniform', 'paired', '2-to-1', 'g3'].includes(values.drilling_pattern)) errors.variants = prefix + '请选择辐条孔位布局'
    else if (isDraft && values.drilling_pattern && !['uniform', 'paired', '2-to-1', 'g3'].includes(values.drilling_pattern)) errors.variants = prefix + '请选择有效的辐条孔位布局'
    else if (!isDraft && !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(values.finish_code)) errors.variants = prefix + '涂装标识最多 80 个字符，使用小写字母、数字和短横线，例如 matte-black'
    else if (isDraft && values.finish_code && (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(values.finish_code) || values.finish_code.length > 80)) errors.variants = prefix + '涂装标识最多 80 个字符，使用小写字母、数字和短横线'
    else if (new TextEncoder().encode(values.decal_name || '').length > 120) errors.variants = prefix + '水标/LOGO 名称不能超过 120 字节'
    else if (!isDraft && (!Number.isInteger(variant.weight_grams) || variant.weight_grams <= 0)) errors.variants = prefix + '请填写该 SKU 重量（克）'
    else if (isDraft && (Number(values.weight_tolerance_grams) < 0 || Number(variant.weight_grams) < 0)) errors.variants = prefix + '重量、公差和履约重量不能为负数'
    else if (values.weight_tolerance_grams !== '' && (!Number.isFinite(Number(values.weight_tolerance_grams)) || Number(values.weight_tolerance_grams) < 0)) errors.variants = prefix + '重量公差填写时必须为非负数'
    else if (values.erd_mm != null && (!Number.isFinite(values.erd_mm) || values.erd_mm <= 0 || !values.erd_measurement_notes.trim())) errors.variants = prefix + '填写 ERD 时需同时填写测量约定'
    else if (new TextEncoder().encode(values.erd_measurement_notes || '').length > 1000) errors.variants = prefix + 'ERD 测量约定不能超过 1000 字节'
    if (!Number.isSafeInteger(variant.price_minor) || variant.price_minor < 0 || (!isDraft && variant.price_minor === 0) || !Number.isSafeInteger(variant.stock) || variant.stock < 0) errors.variants = prefix + '价格必须有效，库存必须为非负整数'
    const configurationLabel = [
      Number(values?.spoke_hole_count) > 0 ? `${Number(values.spoke_hole_count)}H` : '',
      String(values?.drilling_pattern || '').trim(),
      String(values?.finish_code || '').trim(),
      String(values?.decal_name || '').trim(),
    ].filter(Boolean).join(' / ')
    const configurationTitle = String(variant.title || '').trim() || configurationLabel
    const configurationKey = JSON.stringify([configurationTitle, configurationLabel])
    const skuCode = String(variant.sku || '').trim().toLowerCase()
    const configurationIsDuplicate = configurations.has(configurationKey)
    if (configurationIsDuplicate) errors.variants = prefix + 'SKU 名称、孔数、钻孔形式、涂装和水标组合重复'
    configurations.add(configurationKey)
    if (skuCode && skuCodes.has(skuCode) && !configurationIsDuplicate) errors.variants = prefix + 'SKU 编码重复'
    if (skuCode) skuCodes.add(skuCode)
  }
  return errors
}

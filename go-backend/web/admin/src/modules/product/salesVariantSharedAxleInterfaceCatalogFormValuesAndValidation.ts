export interface WheelsetSalesVariantAxleInterfaceForm {
  front_wheel: { axle_interface_standard_codes: string[] }
  rear_wheel: { axle_interface_standard_codes: string[] }
}

export const isValidSalesVariantAxleInterfaceStandardCodes = (codes: unknown): codes is string[] =>
  Array.isArray(codes) && codes.length > 0 && codes.length <= 32
  && codes.every(code => typeof code === 'string' && /^[a-z0-9][a-z0-9_-]{1,79}$/.test(code))
  && new Set(codes).size === codes.length

export const createWheelsetSalesVariantAxleInterfaceForm = (value?: Partial<WheelsetSalesVariantAxleInterfaceForm> | null): WheelsetSalesVariantAxleInterfaceForm => ({
  front_wheel: { axle_interface_standard_codes: [...(value?.front_wheel?.axle_interface_standard_codes || [])] },
  rear_wheel: { axle_interface_standard_codes: [...(value?.rear_wheel?.axle_interface_standard_codes || [])] },
})

export const normalizeWheelsetSalesVariantAxleInterfaceForSubmission = (value: WheelsetSalesVariantAxleInterfaceForm) => ({
  schema_version: 2,
  front_wheel: { axle_interface_standard_codes: [...value.front_wheel.axle_interface_standard_codes].sort() },
  rear_wheel: { axle_interface_standard_codes: [...value.rear_wheel.axle_interface_standard_codes].sort() },
})

export const validateWheelsetSalesVariantAxleInterfaceSelections = (variants: Array<{ wheelset_variant_specification?: WheelsetSalesVariantAxleInterfaceForm }>): string => {
  if (variants.length === 0) return '至少建立一个包含前后轴接口标准的销售项'
  for (const [index, variant] of variants.entries()) {
    for (const position of ['front_wheel', 'rear_wheel'] as const) {
      if (!isValidSalesVariantAxleInterfaceStandardCodes(variant.wheelset_variant_specification?.[position]?.axle_interface_standard_codes)) {
        return `第 ${index + 1} 个销售项的${position === 'front_wheel' ? '前轮' : '后轮'}请选择不重复的轴接口标准`
      }
    }
  }
  return ''
}

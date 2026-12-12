import { describe, expect, it } from 'vitest'
import {
  createEmptyWheelsetSpecificationForm,
  createWheelsetSpecificationFormFromProduct,
  normalizeWheelsetSpecificationForSubmission,
  validateWheelsetDedicatedProductSubmission,
} from './wheelsetDedicatedProductSpecificationFormValuesAndValidation'

describe('WHEELSET dedicated product specification form values', () => {
  it('keeps front and rear product facts independent and omits empty optional fields', () => {
    const form = createEmptyWheelsetSpecificationForm()
    form.front_wheel.wheel_size = '700C'
    form.front_wheel.spoke_hole_count = '24'
    form.front_wheel.left_side_lacing_pattern = '2x'
    form.front_wheel.right_side_lacing_pattern = '3x'
    form.rear_wheel.wheel_size = '650B'
    form.rear_wheel.spoke_hole_count = '28'
    form.rear_wheel.left_side_lacing_pattern = '3x'
    form.rear_wheel.right_side_lacing_pattern = '3x'

    expect(normalizeWheelsetSpecificationForSubmission(form)).toEqual({
      schema_version: 4,
      riding_uses: [],
      front_wheel: {
        wheel_size: '700C',
        spoke_hole_count: 24,
        left_side_lacing_pattern: '2x',
        right_side_lacing_pattern: '3x',
      },
      rear_wheel: {
        wheel_size: '650B',
        spoke_hole_count: 28,
        left_side_lacing_pattern: '3x',
        right_side_lacing_pattern: '3x',
      },
      certifications: [],
    })
  })

  it('hydrates component materials and preserves entered optional measurements', () => {
    const form = createWheelsetSpecificationFormFromProduct({
      riding_uses: ['gravel', 'touring-bikepacking'],
      schema_version: 4,
      front_wheel: { wheel_size: '700C', spoke_hole_count: 24, left_side_lacing_pattern: '2x', right_side_lacing_pattern: '3x', rim_depth_mm: 45, rim_material: 'carbon fiber', hub_material: 'aluminum', spoke_material: 'stainless steel' },
      rear_wheel: { wheel_size: '650B', spoke_hole_count: 28, left_side_lacing_pattern: '3x', right_side_lacing_pattern: '3x' },
      max_system_weight_kg: 120,
      certifications: ['ENVE tested', 'UCI approved'],
    })

    expect(form.front_wheel.spoke_hole_count).toBe(24)
    expect(form.riding_uses).toEqual(['gravel', 'touring-bikepacking'])
    expect(form.rear_wheel.spoke_hole_count).toBe(28)
    expect(normalizeWheelsetSpecificationForSubmission(form).front_wheel).toMatchObject({ rim_depth_mm: 45, rim_material: 'carbon fiber', hub_material: 'aluminum', spoke_material: 'stainless steel' })
    expect(normalizeWheelsetSpecificationForSubmission(form).max_system_weight_kg).toBe(120)
    expect(normalizeWheelsetSpecificationForSubmission(form).certifications).toEqual(['ENVE tested', 'UCI approved'])
  })

  it('requires both wheels sizes, spoke hole counts, and each side lacing pattern', () => {
    const payload = { wheelset_specification: normalizeWheelsetSpecificationForSubmission(createEmptyWheelsetSpecificationForm()) }
    expect(validateWheelsetDedicatedProductSubmission(payload).wheelset_specification).toContain('适用骑行场景')

    const form = createEmptyWheelsetSpecificationForm()
    form.riding_uses = ['road']
    expect(validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification).toContain('前轮必须填写轮径')

    form.riding_uses = ['gravel', 'touring-bikepacking']
    form.front_wheel.wheel_size = '700C'
    form.front_wheel.spoke_hole_count = '24'
    form.front_wheel.left_side_lacing_pattern = '2x'
    form.front_wheel.right_side_lacing_pattern = '2x'
    form.rear_wheel.wheel_size = '700C'
    form.rear_wheel.spoke_hole_count = '28'
    form.rear_wheel.left_side_lacing_pattern = '3x'
    form.rear_wheel.right_side_lacing_pattern = '3x'
    expect(validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) })).toEqual({})
  })

  it('rejects invalid spoke hole counts and impossible width relationships', () => {
    const form = createEmptyWheelsetSpecificationForm()
    form.riding_uses = ['road']
    form.front_wheel.wheel_size = '700C'
    form.front_wheel.spoke_hole_count = '24.5'
    form.front_wheel.left_side_lacing_pattern = '2x'
    form.front_wheel.right_side_lacing_pattern = '2x'
    form.rear_wheel.wheel_size = '700C'
    form.rear_wheel.spoke_hole_count = '28'
    form.rear_wheel.left_side_lacing_pattern = '3x'
    form.rear_wheel.right_side_lacing_pattern = '3x'

    const invalidSpokeHoleCountError = validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification
    expect(invalidSpokeHoleCountError).toContain('辐条孔数必须是 1 到 128 之间的整数')

    form.front_wheel.spoke_hole_count = '24'
    form.rear_wheel.spoke_hole_count = '0'
    const invalidCountError = validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification
    expect(invalidCountError).toContain('孔数必须是 1 到 128 之间的整数')

    form.rear_wheel.spoke_hole_count = '28'
    form.front_wheel.rim_internal_width_mm = 25
    form.front_wheel.rim_external_width_mm = 20
    const invalidWidthError = validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification
    expect(invalidWidthError).toContain('外宽必须大于内宽')
  })

  it('requires registered, distinct riding use choices', () => {
    const form = createEmptyWheelsetSpecificationForm()
    form.riding_uses = ['road', 'road']
    expect(validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification).toContain('适用骑行场景')

    form.riding_uses = ['not-a-riding-use']
    expect(validateWheelsetDedicatedProductSubmission({ wheelset_specification: normalizeWheelsetSpecificationForSubmission(form) }).wheelset_specification).toContain('适用骑行场景')
  })
})

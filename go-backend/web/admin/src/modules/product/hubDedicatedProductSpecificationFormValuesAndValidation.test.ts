import { describe, expect, it } from 'vitest'
import { createEmptyHubSpecificationForm, createEmptyHubVariantSpecificationForm, normalizeHubSpecificationForSubmission, normalizeHubVariantSpecificationForSubmission, synchronizeHubVariantPositionsForSalesUnit, validateHubDedicatedProductSubmission, createHubVariantSpecificationFormFromProduct } from './hubDedicatedProductSpecificationFormValuesAndValidation'
import type { HubSalesUnitFormValue } from './hubDedicatedProductSpecificationFormValuesAndValidation'

function createValidIndependentHubSalesVariantForTest(unit: HubSalesUnitFormValue) {
  const specification = createEmptyHubVariantSpecificationForm(unit)
  specification.model = 'Verified example model'
  specification.riding_uses = ['road', 'gravel']
  for (const [position, configuration] of Object.entries({front: specification.front_hub, rear: specification.rear_hub})) {
    if (!configuration) continue
    Object.assign(configuration, {axle_interface_standard_codes: [position === 'front' ? 'front_ta_12x100' : 'rear_ta_12x142'], brake_interface: 'center_lock', spoke_hole_count: 24, spoke_head_style: 'j_bend', material: 'Aluminum'})
    if (position === 'rear') Object.assign(configuration, {drive_interface: 'freehub', freehub_body: 'HG'})
  }
  return specification
}

function createValidHubMixedSalesVariantPayloadForTest() {
  const series = createEmptyHubSpecificationForm()
  series.series_name = 'Example Series'
  return {hub_specification: normalizeHubSpecificationForSubmission(series), variants: (['front_hub', 'rear_hub', 'hubset'] as const).map((unit, index) => ({sku: `EXAMPLE-${index}`, is_active: true, is_default: index === 0, manufacturer_product_identifier: '', standard_product_identifier: '', hub_variant_specification: normalizeHubVariantSpecificationForSubmission(createValidIndependentHubSalesVariantForTest(unit))}))}
}

describe('independent hub sales variant configuration', () => {
  it('keeps only series facts on the product and accepts mixed front rear and hubset rows', () => {
    const payload = createValidHubMixedSalesVariantPayloadForTest()
    expect(payload.hub_specification).toEqual({schema_version: 2, series_name: 'Example Series'})
    expect(validateHubDedicatedProductSubmission(payload)).toEqual({})
    expect(payload.variants.map(row => row.hub_variant_specification.sales_unit)).toEqual(['front_hub', 'rear_hub', 'hubset'])
    expect(payload.variants[0].hub_variant_specification).not.toHaveProperty('rear_hub')
    expect(payload.variants[1].hub_variant_specification).not.toHaveProperty('front_hub')
    expect(payload.variants[2].hub_variant_specification).toHaveProperty('front_hub.material', 'Aluminum')
  })

  it('allows saving an inactive product when every sales SKU is disabled', () => {
    const activeProductPayload = createValidHubMixedSalesVariantPayloadForTest()
    const inactiveProductPayload = {
      ...activeProductPayload,
      status: 'inactive',
      variants: activeProductPayload.variants.map(row => ({ ...row, is_active: false })),
    }

    expect(validateHubDedicatedProductSubmission(inactiveProductPayload)).toEqual({})

    const activeProductWithDisabledVariants = {
      ...inactiveProductPayload,
      status: 'active',
    }
    expect(validateHubDedicatedProductSubmission(activeProductWithDisabledVariants).variants).toContain('默认 SKU 必须启用')
  })

  it('requires an explicit choice for every new SKU and keeps row state independent', () => {
    const first = createEmptyHubVariantSpecificationForm()
    const second = createEmptyHubVariantSpecificationForm()
    expect(first.sales_unit).toBe('')
    expect(first.front_hub).toBeNull()
    synchronizeHubVariantPositionsForSalesUnit(first, 'front_hub')
    first.front_hub!.axle_interface_standard_codes = ['front_ta_12x100']
    synchronizeHubVariantPositionsForSalesUnit(first, 'rear_hub')
    expect(normalizeHubVariantSpecificationForSubmission(first)).not.toHaveProperty('front_hub')
    synchronizeHubVariantPositionsForSalesUnit(first, 'hubset')
    expect(first.front_hub!.axle_interface_standard_codes).toEqual(['front_ta_12x100'])
    expect(second.sales_unit).toBe('')
    expect(second.front_hub).toBeNull()
    const payload = createValidHubMixedSalesVariantPayloadForTest()
    payload.variants[0].hub_variant_specification = normalizeHubVariantSpecificationForSubmission(second)
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('请选择销售配置')
  })

  it('checks each row own positions and rear drive fields', () => {
    const payload = createValidHubMixedSalesVariantPayloadForTest()
    payload.variants[0].hub_variant_specification.sales_unit = 'hubset'
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('本行销售配置')
    const rear = createValidIndependentHubSalesVariantForTest('rear_hub')
    rear.rear_hub!.freehub_body = ''
    payload.variants[0].hub_variant_specification = normalizeHubVariantSpecificationForSubmission(rear)
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('必须填写塔基')
  })

  it('validates geometry and GTIN on the specific SKU', () => {
    const payload = createValidHubMixedSalesVariantPayloadForTest()
    payload.variants[1].standard_product_identifier = '4006381333932'
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('GTIN')
    payload.variants[1].standard_product_identifier = '4006381333931'
    const front = createValidIndependentHubSalesVariantForTest('front_hub')
    front.front_hub!.spoke_flange_geometry = {left_flange_distance_from_center_mm: 32, right_flange_distance_from_center_mm: '', left_flange_pcd_mm: '', right_flange_pcd_mm: ''}
    payload.variants[0].hub_variant_specification = normalizeHubVariantSpecificationForSubmission(front)
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('四项尺寸必须成组填写')
  })

  it('reads version 3 without consulting a product sales unit and refuses stale data', () => {
    const normalized = normalizeHubVariantSpecificationForSubmission(createValidIndependentHubSalesVariantForTest('rear_hub'))
    const form = createHubVariantSpecificationFormFromProduct(normalized)
    expect(form.sales_unit).toBe('rear_hub')
    expect(form.rear_hub!.freehub_body).toBe('HG')
    expect(() => createHubVariantSpecificationFormFromProduct({schema_version: 2})).toThrow('版本不匹配')
  })
})

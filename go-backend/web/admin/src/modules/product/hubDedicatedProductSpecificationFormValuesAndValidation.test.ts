import { describe, expect, it } from 'vitest'
import {
  createEmptyHubSpecificationForm,
  createEmptyHubVariantSpecificationForm,
  normalizeHubSpecificationForSubmission,
  normalizeHubVariantSpecificationForSubmission,
  synchronizeHubVariantPositionsForSalesUnit,
  validateHubDedicatedProductSubmission,
} from './hubDedicatedProductSpecificationFormValuesAndValidation'

const validHubSubmission = () => {
  const specification = createEmptyHubSpecificationForm()
  specification.model = 'Dynamo H1'
  specification.riding_uses = ['road', 'gravel']
  specification.front_hub!.material = 'Aluminum'
  const sku = createEmptyHubVariantSpecificationForm('front_hub')
  Object.assign(sku.front_hub!, {
    axle_type: 'thru_axle',
    axle_standard: '12x100 mm',
    axle_spacing_mm: 100,
    brake_interface: 'center_lock',
    spoke_hole_count: 24,
    spoke_head_style: 'j_bend',
  })
  return {
    hub_specification: normalizeHubSpecificationForSubmission(specification),
    variants: [{
      sku: 'DYNAMO-H1-24H',
      is_active: true,
      is_default: true,
      hub_variant_specification: normalizeHubVariantSpecificationForSubmission(sku, specification.sales_unit),
    }],
  }
}

describe('hub dedicated product specification form', () => {
  it('normalizes product-level and SKU-level facts without mixing them', () => {
    const payload = validHubSubmission()
    expect(payload.hub_specification).toMatchObject({
      schema_version: 1,
      sales_unit: 'front_hub',
      riding_uses: ['road', 'gravel'],
      front_hub: { material: 'Aluminum' },
    })
    expect(payload.variants[0].hub_variant_specification).toMatchObject({
      front_hub: { axle_standard: '12x100 mm', axle_spacing_mm: 100, brake_interface: 'center_lock' },
    })
    expect(payload.variants[0].hub_variant_specification).not.toHaveProperty('rear_hub')
    expect(validateHubDedicatedProductSubmission(payload)).toEqual({})
  })

  it('requires the chosen sales-unit positions and a complete SKU configuration', () => {
    const payload = validHubSubmission()
    payload.hub_specification.sales_unit = 'hubset'
    payload.hub_specification.rear_hub = { material: '', bearing_type: '', spoke_flange_geometry: null }
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('前后配置必须与商品销售单位一致')
    payload.variants[0].hub_variant_specification.front_hub = null
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('前后配置必须与商品销售单位一致')
  })

  it('requires the freehub body only for freehub drive and validates flange geometry as a group', () => {
    const payload = validHubSubmission()
    payload.hub_specification.sales_unit = 'rear_hub'
    payload.hub_specification.front_hub = undefined
    payload.hub_specification.rear_hub = { material: '', bearing_type: '', spoke_flange_geometry: null }
    const frontConfiguration = payload.variants[0].hub_variant_specification.front_hub as Record<string, unknown>
    const rearConfiguration = {
      ...frontConfiguration,
      drive_interface: 'freehub',
      freehub_body: '',
    }
    payload.variants[0].hub_variant_specification = { front_hub: undefined, rear_hub: rearConfiguration }
    expect(validateHubDedicatedProductSubmission(payload).variants).toContain('必须填写塔基')

    payload.hub_specification.rear_hub.spoke_flange_geometry = {
      left_flange_distance_from_center_mm: 32,
      right_flange_distance_from_center_mm: '',
      left_flange_pcd_mm: '',
      right_flange_pcd_mm: '',
    }
    expect(validateHubDedicatedProductSubmission(payload).hub_specification).toContain('四项尺寸必须成组填写')
  })

  it('preserves matching position facts when the selected sales unit changes', () => {
    const variants = [{ hub_variant_specification: createEmptyHubVariantSpecificationForm('front_hub') }]
    variants[0].hub_variant_specification.front_hub!.axle_standard = '12x100 mm'
    synchronizeHubVariantPositionsForSalesUnit(variants, 'hubset')
    expect(variants[0].hub_variant_specification.front_hub?.axle_standard).toBe('12x100 mm')
    expect(variants[0].hub_variant_specification.rear_hub).not.toBeNull()
    synchronizeHubVariantPositionsForSalesUnit(variants, 'rear_hub')
    expect(variants[0].hub_variant_specification.front_hub).toBeNull()
  })
})

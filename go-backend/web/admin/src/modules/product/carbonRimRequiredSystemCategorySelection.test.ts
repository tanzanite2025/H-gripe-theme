import { describe, expect, it } from 'vitest'
import type { ProductCategoryRecord } from '@/api/productCategories'
import { requireCarbonRimSystemCategory, buildCarbonRimRequiredSystemCategoryDisplayPath } from './carbonRimRequiredSystemCategorySelection'

const createSystemCategoryRecords = (): ProductCategoryRecord[] => [
  { id: 317, parent_id: null, name: '组件与配件', slug: 'wheel-components', description: '', depth: 1, sort_order: 0, is_enabled: true, children: [] },
  { id: 620, parent_id: null, name: '旗舰产品', slug: 'wheelset', description: '', depth: 1, sort_order: 0, is_enabled: true, children: [] },
  { id: 975, parent_id: 620, name: '碳纤维车圈', slug: 'carbon-rim', description: '', depth: 2, sort_order: 30, is_enabled: true, children: [] },
]

describe('required carbon rim system category', () => {
  it('selects actual IDs by slug regardless of display language or order', () => {
    expect(requireCarbonRimSystemCategory(createSystemCategoryRecords().reverse()).id).toBe(975)
  })

  it.each(['missing', 'disabled', 'wrong-parent', 'disabled-parent', 'wrong-depth', 'name-only'])('rejects %s configuration', (scenario) => {
    const records = createSystemCategoryRecords()
    if (scenario === 'missing') records.pop()
    if (scenario === 'disabled') records[2]!.is_enabled = false
    if (scenario === 'wrong-parent') records[2]!.parent_id = 999
    if (scenario === 'disabled-parent') { records[2]!.parent_id = records[0]!.id; records[0]!.is_enabled = false }
    if (scenario === 'wrong-depth') records[2]!.depth = 3
    if (scenario === 'name-only') { records[2]!.slug = 'manually-created'; records[2]!.name = 'Carbon Rim' }
    expect(() => requireCarbonRimSystemCategory(records)).toThrow()
  })

  it('uses editable category names from the same records that determine the binding', () => {
    const records = createSystemCategoryRecords()
    expect(buildCarbonRimRequiredSystemCategoryDisplayPath(records)).toBe('旗舰产品 → 碳纤维车圈')
    records[2]!.name = 'Carbon Fiber Rims'
    expect(buildCarbonRimRequiredSystemCategoryDisplayPath(records)).toBe('旗舰产品 → Carbon Fiber Rims')
  })

  it('allows the dedicated carbon rim category to move under another enabled parent', () => {
    const records = createSystemCategoryRecords()
    records[2]!.parent_id = records[0]!.id

    expect(requireCarbonRimSystemCategory(records).id).toBe(975)
    expect(buildCarbonRimRequiredSystemCategoryDisplayPath(records)).toBe('组件与配件 → 碳纤维车圈')
  })
})

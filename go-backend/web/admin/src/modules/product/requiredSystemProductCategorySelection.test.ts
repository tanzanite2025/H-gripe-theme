import { describe, expect, it } from 'vitest'
import type { ProductCategoryRecord } from '@/api/productCategories'
import {
  buildEnabledSystemProductCategoryDisplayPath,
  requireEnabledSystemProductCategory,
} from './requiredSystemProductCategorySelection'

const createEditableSystemProductCategoryTree = (): ProductCategoryRecord[] => [
  { id: 317, parent_id: null, name: '组件与配件', slug: 'wheel-components', description: '', depth: 1, sort_order: 0, is_enabled: true, children: [] },
  { id: 620, parent_id: null, name: '旗舰产品', slug: 'wheelset', description: '', depth: 1, sort_order: 0, is_enabled: true, children: [] },
  { id: 975, parent_id: 620, name: '碳纤维车圈', slug: 'carbon-rim', description: '', depth: 2, sort_order: 30, is_enabled: true, children: [] },
]

describe('required system product category selection', () => {
  it('resolves reserved categories by slug and current tree position', () => {
    const categories = createEditableSystemProductCategoryTree().reverse()

    expect(requireEnabledSystemProductCategory(categories, 'carbon-rim', '碳圈').id).toBe(975)
    expect(buildEnabledSystemProductCategoryDisplayPath(categories, 'carbon-rim', '碳圈'))
      .toBe('旗舰产品 → 碳纤维车圈')
  })

  it('updates its display path after the category moves to another valid parent', () => {
    const categories = createEditableSystemProductCategoryTree()
    const carbonRim = categories.find(category => category.slug === 'carbon-rim')!
    carbonRim.parent_id = 317

    expect(buildEnabledSystemProductCategoryDisplayPath(categories, 'carbon-rim', '碳圈'))
      .toBe('组件与配件 → 碳纤维车圈')
  })

  it('builds a path through any valid number of category levels', () => {
    const categories = createEditableSystemProductCategoryTree()
    categories.push({
      id: 700,
      parent_id: 317,
      name: '轮圈',
      slug: 'rims',
      description: '',
      depth: 2,
      sort_order: 0,
      is_enabled: true,
      children: [],
    })
    const carbonRim = categories.find(category => category.slug === 'carbon-rim')!
    carbonRim.parent_id = 700
    carbonRim.depth = 3

    expect(buildEnabledSystemProductCategoryDisplayPath(categories, 'carbon-rim', '碳圈'))
      .toBe('组件与配件 → 轮圈 → 碳纤维车圈')
  })

  it.each(['missing-parent', 'disabled-parent', 'wrong-depth', 'cycle', 'root-depth'])('rejects an invalid %s path', scenario => {
    const categories = createEditableSystemProductCategoryTree()
    const carbonRim = categories.find(category => category.slug === 'carbon-rim')!
    if (scenario === 'missing-parent') carbonRim.parent_id = 999
    if (scenario === 'disabled-parent') categories[1]!.is_enabled = false
    if (scenario === 'wrong-depth') carbonRim.depth = 3
    if (scenario === 'cycle') categories[1]!.parent_id = carbonRim.id
    if (scenario === 'root-depth') categories[1]!.depth = 2

    expect(() => requireEnabledSystemProductCategory(categories, 'carbon-rim', '碳圈')).toThrow()
  })
})

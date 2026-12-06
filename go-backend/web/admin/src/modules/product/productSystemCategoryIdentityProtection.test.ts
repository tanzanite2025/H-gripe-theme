import { describe, expect, it } from 'vitest'
import { isProtectedSystemProductCategory } from './productSystemCategoryIdentityProtection'

describe('system product category identity and parent protection', () => {
  it.each(['wheelset', 'wheel-components', 'tire', 'spokes', 'spoke-repair-kits', 'carbon-rim'])('protects the %s identity', (slug) => {
    expect(isProtectedSystemProductCategory(slug)).toBe(true)
  })

  it('leaves custom category identity unprotected', () => {
    expect(isProtectedSystemProductCategory('custom')).toBe(false)
  })
})

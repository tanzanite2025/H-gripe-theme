import { carbonRimSystemCategorySlug } from './carbonRimRequiredSystemCategorySelection'
import { carbonSpokesSystemCategorySlug } from './carbonSpokesRequiredSystemCategorySelection'

export const isProtectedSystemProductCategory = (slug: string): boolean => (
  [
    'wheelset',
    'wheel-components',
    'tire',
    'spokes',
    'spoke-nipples',
    carbonSpokesSystemCategorySlug,
    'spoke-repair-kits',
    'hub',
    carbonRimSystemCategorySlug,
  ].includes(slug)
)

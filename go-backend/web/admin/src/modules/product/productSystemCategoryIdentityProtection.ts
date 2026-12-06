import { carbonRimSystemCategorySlug } from './carbonRimRequiredSystemCategorySelection'

export const isProtectedSystemProductCategory = (slug: string): boolean => (
  ['wheelset', 'wheel-components', 'tire', 'spokes', 'spoke-repair-kits', carbonRimSystemCategorySlug].includes(slug)
)

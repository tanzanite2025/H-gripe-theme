import type { PrimaryMegaNavId } from '~/utils/primaryMegaNav'

export const SITE_HEADER_WARM_MEGA_NAV_EVENT = 'site-header:warm-mega-nav'
export const SITE_HEADER_TOGGLE_MEGA_NAV_EVENT = 'site-header:toggle-mega-nav'

export type SiteHeaderMegaNavigationEventDetail = {
  sectionId: PrimaryMegaNavId
}

const primaryMegaNavSectionIds: readonly PrimaryMegaNavId[] = [
  'products',
  'technology',
  'resources',
  'support',
  'company',
  'tools',
  'guides',
]

export const isPrimaryMegaNavSectionId = (value: unknown): value is PrimaryMegaNavId => (
  typeof value === 'string' && primaryMegaNavSectionIds.includes(value as PrimaryMegaNavId)
)

const dispatchSiteHeaderMegaNavigationEvent = (
  eventName: string,
  sectionId: PrimaryMegaNavId,
) => {
  if (!import.meta.client || typeof window === 'undefined') return

  window.dispatchEvent(new CustomEvent<SiteHeaderMegaNavigationEventDetail>(eventName, {
    detail: { sectionId },
  }))
}

export const dispatchSiteHeaderMegaNavigationWarmEvent = (sectionId: PrimaryMegaNavId) => {
  dispatchSiteHeaderMegaNavigationEvent(SITE_HEADER_WARM_MEGA_NAV_EVENT, sectionId)
}

export const dispatchSiteHeaderMegaNavigationToggleEvent = (sectionId: PrimaryMegaNavId) => {
  dispatchSiteHeaderMegaNavigationEvent(SITE_HEADER_TOGGLE_MEGA_NAV_EVENT, sectionId)
}

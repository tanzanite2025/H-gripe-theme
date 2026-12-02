import type { AdminNavigationItem } from '@/lib/adminNavigation'
import type { useAdminI18n } from '@/i18n'

type Translate = ReturnType<typeof useAdminI18n>['t']

export const buildFitmentCatalogTabs = (t: Translate): AdminNavigationItem[] => [
  {
    id: 'fitment-frame-entries',
    path: '/fitment-catalog/frame-entries',
    routeName: 'FitmentFrameEntries',
    label: t('fitmentCatalog.frame.title'),
  },
  {
    id: 'fitment-fork-entries',
    path: '/fitment-catalog/fork-entries',
    routeName: 'FitmentForkEntries',
    label: t('fitmentCatalog.fork.title'),
  },
  {
    id: 'bicycle-axle-interface-standards',
    path: '/fitment-catalog/axle-interface-standards',
    routeName: 'AxleInterfaceStandards',
    label: t('fitmentCatalog.axleStandards.title'),
  },
]

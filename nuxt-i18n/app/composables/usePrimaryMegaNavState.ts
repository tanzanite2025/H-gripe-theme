import { computed } from 'vue'
import { useState } from '#imports'
import type { PrimaryMegaNavId } from '~/utils/primaryMegaNav'

const PRIMARY_MEGA_NAV_STATE_KEY = 'storefront-primary-mega-nav-active-section'

export const usePrimaryMegaNavState = () => {
  const activePrimaryMegaNavSectionId = useState<PrimaryMegaNavId | null>(
    PRIMARY_MEGA_NAV_STATE_KEY,
    () => null,
  )

  const isPrimaryMegaNavSectionActive = (sectionId: PrimaryMegaNavId) => computed(() => (
    activePrimaryMegaNavSectionId.value === sectionId
  ))

  return {
    activePrimaryMegaNavSectionId,
    isPrimaryMegaNavSectionActive,
  }
}

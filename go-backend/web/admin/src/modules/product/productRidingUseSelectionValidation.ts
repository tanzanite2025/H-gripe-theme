import type { ProductRidingUseKey } from './productRidingUseFormChoices'
import { isRegisteredProductRidingUse } from './productRidingUseCatalog'

export const isValidProductRidingUseSelection = (ridingUses: unknown): ridingUses is ProductRidingUseKey[] => {
  if (!Array.isArray(ridingUses) || ridingUses.length === 0) return false
  if (!ridingUses.every(isRegisteredProductRidingUse)) return false
  return new Set(ridingUses).size === ridingUses.length
}

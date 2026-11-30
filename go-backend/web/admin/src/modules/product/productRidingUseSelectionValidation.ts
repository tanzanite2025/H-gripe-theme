import { productRidingUseFormChoices, type ProductRidingUseKey } from './productRidingUseFormChoices'

export const isValidProductRidingUseSelection = (ridingUses: unknown): ridingUses is ProductRidingUseKey[] => {
  if (!Array.isArray(ridingUses) || ridingUses.length === 0) return false
  if (!ridingUses.every(value => typeof value === 'string' && productRidingUseFormChoices.some(choice => choice.value === value))) return false
  return new Set(ridingUses).size === ridingUses.length
}

import { ref } from 'vue'
import { productRidingUseApi, type ProductRidingUseRecord } from '@/api/productRidingUses'
import { productRidingUseFormChoices } from './productRidingUseFormChoices'

export interface ProductRidingUseFormChoice {
  value: string
  label: string
  isEnabled: boolean
}

const choices = ref<ProductRidingUseFormChoice[]>(productRidingUseFormChoices.map(choice => ({
  value: choice.value,
  label: choice.label,
  isEnabled: true,
})))
let loaded = false
let loading: Promise<void> | undefined

const mapProductRidingUseToFormChoice = (item: ProductRidingUseRecord): ProductRidingUseFormChoice => ({
  value: item.code,
  label: item.name_zh,
  isEnabled: item.is_enabled,
})

export const isRegisteredProductRidingUse = (value: unknown): value is string => (
  typeof value === 'string' && choices.value.some((choice) => choice.value === value)
)

export const refreshProductRidingUseChoices = async (): Promise<void> => {
  if (loading) return loading
  loading = productRidingUseApi.list(true)
    .then((items) => {
      choices.value = items.map(mapProductRidingUseToFormChoice)
      loaded = true
    })
    .finally(() => {
      loading = undefined
    })
  return loading
}

export const useProductRidingUseCatalog = () => {
  if (!loaded && !loading) void refreshProductRidingUseChoices().catch(() => undefined)
  return { choices }
}

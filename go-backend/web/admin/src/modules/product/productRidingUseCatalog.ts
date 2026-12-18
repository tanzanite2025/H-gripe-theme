import { computed, ref } from 'vue'
import { productRidingUseApi, type ProductRidingUseRecord } from '@/api/productRidingUses'
import { useAdminI18n } from '@/i18n'
import { productRidingUseFormChoices } from './productRidingUseFormChoices'

export interface ProductRidingUseFormChoice {
  value: string
  nameZh: string
  nameEn: string
  isEnabled: boolean
}

const choices = ref<ProductRidingUseFormChoice[]>(productRidingUseFormChoices.map(choice => ({
  value: choice.value,
  nameZh: choice.nameZh,
  nameEn: choice.nameEn,
  isEnabled: true,
})))
let loaded = false
let loading: Promise<void> | undefined

const mapProductRidingUseToFormChoice = (item: ProductRidingUseRecord): ProductRidingUseFormChoice => ({
  value: item.code,
  nameZh: item.name_zh,
  nameEn: item.name_en,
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
  const { locale } = useAdminI18n()
  if (!loaded && !loading) void refreshProductRidingUseChoices().catch(() => undefined)
  const localizedChoices = computed(() => choices.value.map(choice => ({
    ...choice,
    label: locale.value === 'en-US' ? choice.nameEn : choice.nameZh,
  })))
  return { choices: localizedChoices }
}

import { computed, reactive } from 'vue'
import productCategoryApi from '@/api/productCategories'
import { getProductEditorProductTypeFormAdapter } from '@/modules/product/productEditorProductTypeFormAdapterRegistry'

export function useProductEditorRequiredSystemCategories() {
  const systemCategoryDisplayPaths = reactive<Record<string, string>>({})
  const carbonRimSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.carbon_rim || '')
  const carbonSpokeSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.carbon_spoke || '')
  const bicycleTireSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.bicycle_tire || '')
  const wheelsetSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.wheelset || '')
  const spokesSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.spoke || '')
  const spokeNipplesSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.spoke_nipple || '')
  const hubSystemCategoryDisplayPath = computed(() => systemCategoryDisplayPaths.hub || '')

  const loadSystemProductCategories = async () => (await productCategoryApi.list({ include_disabled: true })).flat

  const loadRequiredProductSystemCategory = async (productType: string) => {
    const adapter = getProductEditorProductTypeFormAdapter(productType)
    if (!adapter?.resolveRequiredSystemCategory) return null
    const categories = await loadSystemProductCategories()
    const { category, displayPath } = adapter.resolveRequiredSystemCategory(categories)
    systemCategoryDisplayPaths[productType] = displayPath
    return category
  }

  const getProductSystemCategoryDisplayPath = (productType: string): string => (
    systemCategoryDisplayPaths[productType] || ''
  )

  return {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    loadRequiredProductSystemCategory,
    getProductSystemCategoryDisplayPath,
  }
}

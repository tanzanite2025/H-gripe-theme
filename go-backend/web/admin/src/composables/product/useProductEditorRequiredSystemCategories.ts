import { ref } from 'vue'
import productCategoryApi from '@/api/productCategories'
import { resolveCarbonSpokesRequiredSystemCategory } from '@/modules/product/carbonSpokesRequiredSystemCategorySelection'
import { buildCarbonRimRequiredSystemCategoryDisplayPath, requireCarbonRimSystemCategory } from '@/modules/product/carbonRimRequiredSystemCategorySelection'
import { buildBicycleTireSystemCategoryDisplayPath, requireBicycleTireSystemCategory } from '@/modules/product/bicycleTireRequiredSystemCategorySelection'
import { buildWheelsetSystemCategoryDisplayPath, requireWheelsetSystemCategory } from '@/modules/product/wheelsetRequiredSystemCategorySelection'
import { buildSpokesSystemCategoryDisplayPath, requireSpokesSystemCategory } from '@/modules/product/spokesRequiredSystemCategorySelection'
import { buildSpokeNipplesSystemCategoryDisplayPath, requireSpokeNipplesSystemCategory } from '@/modules/product/spokeNipplesRequiredSystemCategorySelection'
import { buildHubSystemCategoryDisplayPath, requireHubSystemCategory } from '@/modules/product/hubRequiredSystemCategorySelection'

export function useProductEditorRequiredSystemCategories() {
  const carbonRimSystemCategoryDisplayPath = ref('')
  const carbonSpokeSystemCategoryDisplayPath = ref('')
  const bicycleTireSystemCategoryDisplayPath = ref('')
  const wheelsetSystemCategoryDisplayPath = ref('')
  const spokesSystemCategoryDisplayPath = ref('')
  const spokeNipplesSystemCategoryDisplayPath = ref('')
  const hubSystemCategoryDisplayPath = ref('')

  const loadSystemProductCategories = async () => (await productCategoryApi.list({ include_disabled: true })).flat

  const loadRequiredCarbonSpokeSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const { category, displayPath } = resolveCarbonSpokesRequiredSystemCategory(categories)
    carbonSpokeSystemCategoryDisplayPath.value = displayPath
    return category
  }

  const loadRequiredCarbonRimSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireCarbonRimSystemCategory(categories)
    carbonRimSystemCategoryDisplayPath.value = buildCarbonRimRequiredSystemCategoryDisplayPath(categories)
    return category
  }

  const loadRequiredBicycleTireSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireBicycleTireSystemCategory(categories)
    bicycleTireSystemCategoryDisplayPath.value = buildBicycleTireSystemCategoryDisplayPath(categories)
    return category
  }

  const loadRequiredWheelsetSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireWheelsetSystemCategory(categories)
    wheelsetSystemCategoryDisplayPath.value = buildWheelsetSystemCategoryDisplayPath(categories)
    return category
  }

  const loadRequiredSpokesSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireSpokesSystemCategory(categories)
    spokesSystemCategoryDisplayPath.value = buildSpokesSystemCategoryDisplayPath(categories)
    return category
  }

  const loadRequiredSpokeNipplesSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireSpokeNipplesSystemCategory(categories)
    spokeNipplesSystemCategoryDisplayPath.value = buildSpokeNipplesSystemCategoryDisplayPath(categories)
    return category
  }

  const loadRequiredHubSystemCategory = async () => {
    const categories = await loadSystemProductCategories()
    const category = requireHubSystemCategory(categories)
    hubSystemCategoryDisplayPath.value = buildHubSystemCategoryDisplayPath(categories)
    return category
  }

  return {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    loadRequiredCarbonSpokeSystemCategory,
    loadRequiredCarbonRimSystemCategory,
    loadRequiredBicycleTireSystemCategory,
    loadRequiredWheelsetSystemCategory,
    loadRequiredSpokesSystemCategory,
    loadRequiredSpokeNipplesSystemCategory,
    loadRequiredHubSystemCategory,
  }
}

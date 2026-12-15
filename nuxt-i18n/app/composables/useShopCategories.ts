import { computed } from 'vue'
import { useProductCategories } from '~/composables/useProductCategories'

export interface ShopCategory {
  id: number
  slug: string
  name: string
  image?: string
  count?: number
  isProductSpecificationTemplate?: boolean
}

export type ShopCategorySource = 'api' | 'empty' | 'error'

export const useShopCategories = () => {
  const {
    categories: productCategories,
    loading,
    loaded,
    error,
    loadCategories: loadProductCategories,
  } = useProductCategories()

  const categories = computed<ShopCategory[]>(() => productCategories.value.map(category => ({
    id: category.id,
    slug: category.slug,
    name: category.name,
    ...(category.imageUrl ? { image: category.imageUrl } : {}),
  })))

  const source = computed<ShopCategorySource>(() => {
    if (error.value) return 'error'
    if (!loaded.value) return 'empty'
    return categories.value.length ? 'api' : 'empty'
  })

  const loadCategories = async (): Promise<ShopCategory[]> => {
    await loadProductCategories()
    return categories.value
  }

  const fetchCategories = async (): Promise<ShopCategory[]> => loadCategories()

  return {
    categories,
    loading,
    error,
    source,
    fetchCategories,
    loadCategories,
  }
}

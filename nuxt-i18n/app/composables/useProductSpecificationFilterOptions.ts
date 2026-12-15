import { computed, reactive, ref, watch, type Ref } from 'vue'
import { useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { useFitmentCatalogApi } from '~/composables/fitment-catalog/useFitmentCatalogApi'

export interface ProductSpecificationFilterOption {
  slug: string
  name: string
  fieldType: string
  unit: string
  options: string[]
  values: string[]
}

export interface ProductWheelSizeFilterOption {
  key: string
  label: string
  values: string[]
}

export interface ProductRidingUseFilterOption {
  code: string
  label: string
}

export interface ProductSpecificationFilterOptions {
  specifications: ProductSpecificationFilterOption[]
  ridingUses: ProductRidingUseFilterOption[]
  wheelSizeOptions: ProductWheelSizeFilterOption[]
}

const wheelSizeSpecificationSlugs = ['wheel_size', 'front_wheel_size', 'rear_wheel_size']

export const isWheelSizeSpecificationFilterSlug = (slug: string): boolean => (
  wheelSizeSpecificationSlugs.includes(slug)
)

export const getSelectableWheelSizeSpecificationGroups = (
  filterOptions: ProductSpecificationFilterOptions | null,
): ProductSpecificationFilterOption[] => {
  if (!filterOptions) return []

  return wheelSizeSpecificationSlugs.flatMap((slug) => {
    const specification = filterOptions.specifications.find(item => item.slug === slug)
    return specification ? [specification] : []
  })
}

export const normalizeWheelSizeFilterAttributes = (
  attributes: Record<string, string[]>,
  wheelSizeOptions: ProductWheelSizeFilterOption[],
) => {
  const normalizedAttributes = { ...attributes }
  const supportedWheelSizeValues = new Set(wheelSizeOptions.flatMap(option => (
    option.values.map(value => value.trim().toLowerCase())
  )))

  for (const slug of wheelSizeSpecificationSlugs) {
    const requestedValues = normalizedAttributes[slug] || []
    const supportedValues = wheelSizeOptions.length
      ? requestedValues.filter(value => supportedWheelSizeValues.has(value.trim().toLowerCase()))
      : requestedValues
    if (supportedValues.length) normalizedAttributes[slug] = supportedValues
    else delete normalizedAttributes[slug]
  }

  if (normalizedAttributes.front_wheel_size?.length || normalizedAttributes.rear_wheel_size?.length) {
    delete normalizedAttributes.wheel_size
  }

  return normalizedAttributes
}

interface ProductSpecificationFilterOptionsResponse {
  specifications?: unknown
  riding_uses?: unknown
  wheel_size_options?: unknown
}

interface ProductWheelSizeFilterOptionResponse {
  key?: unknown
  label?: unknown
  values?: unknown
}

const PRODUCT_SPECIFICATION_FILTER_OPTIONS_CACHE_TTL_MS = 60_000
const productSpecificationFilterOptionsByLocaleAndCategory = reactive(new Map<
  string,
  { options: ProductSpecificationFilterOptions; loadedAt: number }
>())
const normalizeStringList = (value: unknown): string[] => {
  if (!Array.isArray(value)) return []

  return Array.from(new Set(value
    .map(item => String(item ?? '').trim())
    .filter(Boolean)))
}

const normalizeSpecificationFilterOptions = (
  value: unknown,
): ProductSpecificationFilterOptions => {
  const response = value && typeof value === 'object'
    ? value as ProductSpecificationFilterOptionsResponse
    : {}
  const specifications = Array.isArray(response.specifications)
    ? response.specifications
      .map((item: any): ProductSpecificationFilterOption | null => {
        const slug = String(item?.slug || '').trim()
        if (!slug) return null

        return {
          slug,
          name: String(item?.name || slug).trim(),
          fieldType: String(item?.field_type || '').trim(),
          unit: String(item?.unit || '').trim(),
          options: normalizeStringList(item?.options),
          values: normalizeStringList(item?.values),
        }
      })
      .filter((item): item is ProductSpecificationFilterOption => Boolean(item))
    : []
  const ridingUses = Array.isArray(response.riding_uses)
    ? response.riding_uses
      .map((item: any): ProductRidingUseFilterOption | null => {
        const code = String(item?.code || '').trim()
        const label = String(item?.label || '').trim()
        return code && label ? { code, label } : null
      })
      .filter((item): item is ProductRidingUseFilterOption => Boolean(item))
    : []
  const wheelSizeOptions = Array.isArray(response.wheel_size_options)
    ? response.wheel_size_options
      .map((item: ProductWheelSizeFilterOptionResponse): ProductWheelSizeFilterOption | null => {
        const key = String(item?.key || '').trim()
        const label = String(item?.label || '').trim()
        const values = normalizeStringList(item?.values)
        return key && label && values.length ? { key, label, values } : null
      })
      .filter((item): item is ProductWheelSizeFilterOption => Boolean(item))
    : []

  return {
    specifications,
    ridingUses,
    wheelSizeOptions,
  }
}

const extractProductSpecificationFilterOptions = (
  payload: unknown,
): ProductSpecificationFilterOptions => {
  let current: any = payload
  for (let depth = 0; depth < 4; depth += 1) {
    if (!current || typeof current !== 'object') break
    if ('specifications' in current || 'riding_uses' in current || 'wheel_size_options' in current) {
      return normalizeSpecificationFilterOptions(current)
    }
    current = current.data
  }

  return normalizeSpecificationFilterOptions(null)
}

export const useProductSpecificationFilterOptions = (selectedCategorySlug: Readonly<Ref<string>>) => {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const { fetchAxleInterfaceStandards } = useFitmentCatalogApi()
  const loading = ref(false)
  const error = ref<string | null>(null)
  const normalizedLocale = computed(() => String(locale.value || 'en').trim() || 'en')
  const cacheKey = computed(() => selectedCategorySlug.value && JSON.stringify([normalizedLocale.value, selectedCategorySlug.value]))
  const options = computed(() => productSpecificationFilterOptionsByLocaleAndCategory.get(cacheKey.value)?.options ?? null)
  const requestsByLocaleAndCategory = new Map<string, Promise<ProductSpecificationFilterOptions>>()
  let requestSequence = 0

  watch(cacheKey, () => {
    requestSequence += 1
    loading.value = false
    error.value = null
  }, { flush: 'sync' })

  const load = async (forceReload = false) => {
    const categorySlugForRequest = selectedCategorySlug.value
    if (!categorySlugForRequest) return null

    const cacheKeyForRequest = cacheKey.value
    const requestId = ++requestSequence
    const cachedOptions = productSpecificationFilterOptionsByLocaleAndCategory.get(cacheKeyForRequest)
    if (!forceReload && cachedOptions && Date.now() - cachedOptions.loadedAt < PRODUCT_SPECIFICATION_FILTER_OPTIONS_CACHE_TTL_MS) {
      loading.value = false
      error.value = null
      return cachedOptions.options
    }

    loading.value = true
    error.value = null
    let optionsRequest = requestsByLocaleAndCategory.get(cacheKeyForRequest)
    if (!optionsRequest) {
      optionsRequest = request<unknown>(
        '/products/specification-filter-options',
        {
          query: { product_category: categorySlugForRequest },
          headers: { 'Accept-Language': normalizedLocale.value },
        },
        'Failed to load product filters',
      ).then(async (payload) => {
        const options = extractProductSpecificationFilterOptions(payload)
        if (categorySlugForRequest === 'tire' && !options.wheelSizeOptions.length) {
          const sharedDefinitions = extractProductSpecificationFilterOptions(await request<unknown>(
            '/products/specification-filter-options',
            { headers: { 'Accept-Language': normalizedLocale.value } },
            'Failed to load wheel size definitions',
          ))
          options.wheelSizeOptions = sharedDefinitions.wheelSizeOptions
          options.ridingUses = sharedDefinitions.ridingUses
          if (!options.specifications.some(specification => specification.slug === 'wheel_size')) {
            options.specifications.push(...sharedDefinitions.specifications.filter(specification => specification.slug === 'wheel_size'))
          }
        }
        const axleFilters = options.specifications.filter(({ slug }) => slug === 'front_axle' || slug === 'rear_axle')
        if (!axleFilters.length) return options

        const catalog = await fetchAxleInterfaceStandards({ page: 1, page_size: 20 }).catch(() => null)
        for (const filter of axleFilters) {
          const codes = catalog?.data.standards
            .filter(standard => filter.slug === standard.position + '_axle')
            .map(standard => standard.standard_code) ?? []
          filter.values = Array.from(new Set([...filter.values, ...codes]))
        }
        return options
      }).finally(() => {
        requestsByLocaleAndCategory.delete(cacheKeyForRequest)
      })
      requestsByLocaleAndCategory.set(cacheKeyForRequest, optionsRequest)
    }

    try {
      const result = await optionsRequest
      if (requestId !== requestSequence) return null
      productSpecificationFilterOptionsByLocaleAndCategory.set(cacheKeyForRequest, {
        options: result,
        loadedAt: Date.now(),
      })
      return result
    } catch (cause: any) {
      if (requestId !== requestSequence) return null
      error.value = String(cause?.message || '').trim() || 'Failed to load product filters.'
      return null
    } finally {
      if (requestId === requestSequence) loading.value = false
    }
  }

  return { options, loading, error, load }
}

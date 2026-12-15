import { useRuntimeConfig } from '#imports'
import { useI18n } from 'vue-i18n'
import { useApiRequest } from '~/composables/useApiRequest'
import type { CartItem } from '~~/types/cart'
import {
  createStorefrontMediaContext,
  normalizeStorefrontMediaUrl,
  type StorefrontMediaContext,
} from '~/utils/storefrontMedia'
import { majorToMinor } from '~/utils/money'
import { buildProductPath } from '~/utils/seo/urls'
import { isProductCategoryVisibleInStorefront, useProductCategories } from '~/composables/useProductCategories'

export type ShopProductFulfillmentMode = 'stock' | 'made_to_order'
export type ShopProductAvailability = 'in_stock' | 'made_to_order' | 'out_of_stock'

export interface ShopProductReviewSummary {
  productId: number
  totalReviews: number
  averageRating: number
  rating5Count: number
  rating4Count: number
  rating3Count: number
  rating2Count: number
  rating1Count: number
}

export interface ShopProduct {
  id: number
  productId: number
  productType?: string
  defaultVariantId: number | null
  title: string
  description?: string
  slug: string
  url: string
  sku?: string
  thumbnail?: string
  imageVariants?: ShopProductImageVariants
  priceNumber: number
  priceLabel: string
  currency: string
  weightGrams?: number
  displayPriceNumber: number
  displayPriceCurrency: string
  displayPriceLabel: string
  displayPrices: ShopProductDisplayPrice[]
  prices: {
    regular: number
  }
  fulfillmentMode: ShopProductFulfillmentMode
  availability: ShopProductAvailability
  productCategoryId?: number
  productCategorySlug?: string
  wheelsetSpecification?: import('~/types/productDetail').WheelsetProductSpecification
  spokeRepairKitModelCount?: number
  brand?: ShopProductBrand | null
  productSpecificationTemplate?: ShopProductSpecificationTemplate | null
  reviewSummary?: ShopProductReviewSummary | null
  variants: ShopProductVariant[]
}

export interface ShopProductImageVariant {
  url: string
  width?: number
  height?: number
  mimeType?: string
}

export type ShopProductImageVariants = Record<string, ShopProductImageVariant>

export interface ShopProductBrand {
  id?: number
  name: string
  slug: string
  logoUrl?: string
  websiteUrl?: string
}

export interface ShopProductDisplayPrice {
  amount: number
  currency: string
  rate?: number
  source?: string
  converted?: boolean
  fallback_reason?: string
}

export interface ShopProductSpecificationTemplate {
  id?: number
  name: string
  slug: string
  specDefinitions: ShopProductSpecDefinition[]
}

export interface ShopProductSpecDefinition {
  id?: number
  name: string
  slug: string
  group?: string
  fieldType?: string
  unit?: string
  role?: 'attribute' | 'variant' | 'custom_option' | string
  isFilterable?: boolean
  sortOrder?: number
}

export interface ShopProductVariant {
  manufacturer_product_identifier?: string
  standard_product_identifier?: string
  carbon_rim_specification?: import('~/types/productDetail').CarbonRimVariantSpecification
  wheelset_variant_specification?: import('~/types/productDetail').WheelsetVariantSpecification
  axle_interface_standards?: import('~/types/productDetail').BicycleAxleInterfaceStandardReference[]
  hub_variant_specification?: import('~/types/productDetail').HubVariantSpecification
  hub_riding_use_labels?: string[]
  id: number
  sku?: string
  title: string
  optionValues: Record<string, string>
  thumbnail?: string
  image?: string
  priceNumber: number
  currency: string
  price_decimal?: string
  displayPrices: ShopProductDisplayPrice[]
  availability: ShopProductAvailability
  weightGrams?: number
  isDefault: boolean
}

export interface ShopProductsResult {
  items: ShopProduct[]
  raw: unknown
  page?: number
  pageSize?: number
  total?: number
  hasMore?: boolean
  quickBuyFilters?: import('~/utils/quickBuy/types').QuickBuySpecFilter[]
}

export type ShopProductQueryParams = Record<string, string | number | boolean | undefined>
export type ShopProductRequestOptions = Pick<RequestInit, 'signal'>

export interface ShopProductCartOptions {
  variantId?: number | null
  priceMinor?: number
  sku?: string
  currency?: string
  title?: string
  thumbnail?: string
  weightGrams?: number | null
  fulfillmentMode?: ShopProductFulfillmentMode
  selectedOptions?: Array<{ group_slug: string; value_keys: string[] }>
}

const toFiniteNumber = (value: unknown, fallback = 0) => {
  if (value === null || value === undefined || value === '') {
    return fallback
  }
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : fallback
}

const toOptionalNumber = (value: unknown) => {
  if (value === null || value === undefined || value === '') {
    return null
  }
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : null
}

const toOptionalPositiveNumber = (value: unknown) => {
  const numberValue = toOptionalNumber(value)
  return numberValue && numberValue > 0 ? numberValue : null
}

const normalizeCurrencyCode = (value: unknown) => {
  const code = String(value || '').trim().toUpperCase()
  return /^[A-Z]{3}$/.test(code) ? code : ''
}

const formatPriceLabel = (amount: number, currency = 'USD') => {
  if (amount <= 0) return ''
  const normalizedCurrency = normalizeCurrencyCode(currency) || 'USD'
  try {
    return new Intl.NumberFormat('en-US', { style: 'currency', currency: normalizedCurrency }).format(amount)
  } catch {
    return `${normalizedCurrency} ${amount}`
  }
}

const normalizeWeightGrams = (value: unknown) => {
  const weight = toOptionalPositiveNumber(value)
  return weight ? Math.round(weight) : undefined
}

const normalizeAvailability = (value: unknown): ShopProductAvailability => {
  if (value === 'made_to_order') return 'made_to_order'
  return value === 'out_of_stock' ? 'out_of_stock' : 'in_stock'
}

const normalizeFulfillmentMode = (value: unknown): ShopProductFulfillmentMode => {
  return value === 'made_to_order' ? 'made_to_order' : 'stock'
}

const productDetailPathPattern = /(?:^|\/)(?:[a-z]{2}(?:[_-][a-z]{2})?\/)?products\/([^/?#]+)$/i

const extractProductDetailSlug = (value: unknown): string => {
  const raw = String(value || '').trim()
  if (!raw) return ''

  let candidate = raw
  if (/^https?:\/\//i.test(candidate)) {
    try {
      candidate = new URL(candidate).pathname
    } catch {
      return ''
    }
  }

  const path = (candidate.split(/[?#]/, 1)[0] || '').replace(/\/+$/, '')
  const match = path.match(productDetailPathPattern)
  if (!match?.[1]) return ''

  let slug = match[1]
  try {
    slug = decodeURIComponent(slug)
  } catch {
    // Keep the raw slug when it is already decoded or malformed.
  }
  return String(slug || '').trim()
}

const normalizeReviewSummary = (value: any, fallbackProductId: number): ShopProductReviewSummary | null => {
  if (!value || typeof value !== 'object') return null

  return {
    productId: toFiniteNumber(value.product_id, fallbackProductId),
    totalReviews: Math.max(0, Math.floor(toFiniteNumber(value.total_reviews))),
    averageRating: Math.min(5, Math.max(0, toFiniteNumber(value.average_rating))),
    rating5Count: Math.max(0, Math.floor(toFiniteNumber(value.rating_5_count))),
    rating4Count: Math.max(0, Math.floor(toFiniteNumber(value.rating_4_count))),
    rating3Count: Math.max(0, Math.floor(toFiniteNumber(value.rating_3_count))),
    rating2Count: Math.max(0, Math.floor(toFiniteNumber(value.rating_2_count))),
    rating1Count: Math.max(0, Math.floor(toFiniteNumber(value.rating_1_count))),
  }
}

const normalizeDisplayPrice = (value: any, fallbackAmount: number, fallbackCurrency: string): ShopProductDisplayPrice => {
  const amount = toFiniteNumber(value?.amount_decimal, fallbackAmount)
  const currency = normalizeCurrencyCode(value?.currency) || fallbackCurrency
  return {
    amount,
    currency,
    rate: toFiniteNumber(value?.rate, 1),
    source: value?.source ? String(value.source) : undefined,
    converted: Boolean(value?.converted),
    fallback_reason: value?.fallback_reason ? String(value.fallback_reason) : undefined,
  }
}

const normalizeDisplayPrices = (value: any, fallbackCurrency: string): ShopProductDisplayPrice[] => {
  const list = Array.isArray(value) ? value : []
  const seen = new Set<string>()
  return list
    .map((item: any) => normalizeDisplayPrice(item, 0, fallbackCurrency))
    .filter(item => item.amount > 0 && normalizeCurrencyCode(item.currency))
    .filter((item) => {
      if (seen.has(item.currency)) return false
      seen.add(item.currency)
      return true
    })
}

const parseOptionValues = (value: unknown): Record<string, string> => {
  if (!value) return {}
  if (typeof value === 'object' && !Array.isArray(value)) {
    return Object.entries(value as Record<string, unknown>).reduce<Record<string, string>>((acc, [key, raw]) => {
      const stringValue = String(raw ?? '').trim()
      if (key && stringValue) {
        acc[key] = stringValue
      }
      return acc
    }, {})
  }
  if (typeof value !== 'string') return {}
  try {
    const parsed = JSON.parse(value)
    return parseOptionValues(parsed)
  } catch {
    return {}
  }
}

const normalizeSpecDefinitions = (item: any): ShopProductSpecDefinition[] => {
  const definitions: any[] = Array.isArray(item?.product_specification_template?.spec_definitions)
    ? item.product_specification_template.spec_definitions
    : []

  return definitions
    .map((definition: any): ShopProductSpecDefinition | null => {
      const id = toOptionalPositiveNumber(definition?.id)
      const slug = String(definition?.slug || '').trim()
      const name = String(definition?.name || slug || '').trim()
      if (!slug || !name) return null

      return {
        ...(id ? { id } : {}),
        name,
        slug,
        group: definition?.group ? String(definition.group) : undefined,
        fieldType: definition?.field_type ? String(definition.field_type) : undefined,
        unit: definition?.unit ? String(definition.unit) : undefined,
        role: definition?.role ? String(definition.role) : undefined,
        isFilterable: Boolean(definition?.is_filterable),
        sortOrder: toFiniteNumber(definition?.sort_order),
      }
    })
    .filter((definition): definition is ShopProductSpecDefinition => Boolean(definition))
}

const normalizeProductSpecificationTemplate = (item: any): ShopProductSpecificationTemplate | null => {
  if (!item?.product_specification_template) return null
  const id = toOptionalPositiveNumber(item.product_specification_template.id)
  const slug = String(item.product_specification_template.slug || '').trim()
  const name = String(item.product_specification_template.name || slug || '').trim()
  if (!slug || !name) return null

  return {
    ...(id ? { id } : {}),
    name,
    slug,
    specDefinitions: normalizeSpecDefinitions(item),
  }
}

const normalizeImageVariants = (
  value: any,
  mediaContext: StorefrontMediaContext,
): ShopProductImageVariants => {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {}

  return Object.entries(value).reduce<ShopProductImageVariants>((result, [preset, raw]) => {
    if (!preset || !raw || typeof raw !== 'object') return result
    const item = raw as Record<string, unknown>
    const url = normalizeStorefrontMediaUrl(item.url, mediaContext)
    if (!url) return result
    result[preset] = {
      url,
      width: toOptionalPositiveNumber(item.width) || undefined,
      height: toOptionalPositiveNumber(item.height) || undefined,
      mimeType: item.mime_type ? String(item.mime_type) : undefined,
    }
    return result
  }, {})
}

const pickPreferredImageMedia = (items: any[]) => (
  items.find((item: any) => item?.is_primary || item?.role === 'primary') || items[0] || null
)

const normalizeVariantMediaFields = (
  value: any,
  mediaContext: StorefrontMediaContext,
): Pick<ShopProductVariant, 'thumbnail' | 'image'> => {
  const imageVariants = normalizeImageVariants(value?.image_variants, mediaContext)
  const image = normalizeStorefrontMediaUrl(
    value?.image ||
      value?.image_url ||
      value?.featured_image ||
      imageVariants.card?.url ||
      imageVariants.large?.url ||
      value?.url,
    mediaContext,
  ) || undefined
  const thumbnail = normalizeStorefrontMediaUrl(
    value?.thumbnail ||
      value?.thumbnail_url ||
      imageVariants.thumbnail?.url ||
      imageVariants.card?.url ||
      image,
    mediaContext,
  ) || undefined

  return {
    ...(thumbnail ? { thumbnail } : {}),
    ...(image ? { image } : {}),
  }
}

const variantOptionValueIds = (
  variant: ShopProductVariant,
  rawOptionValues: any[],
): Set<number> => {
  const ids = new Set<number>()
  rawOptionValues.forEach((optionValue: any) => {
    const id = toOptionalPositiveNumber(optionValue?.id)
    const specSlug = String(optionValue?.spec_slug || '').trim()
    const valueKey = String(optionValue?.value_key || '').trim()
    if (!id || !specSlug || !valueKey) return
    if (variant.optionValues[specSlug] !== valueKey) return
    ids.add(id)
  })
  return ids
}

const attachVariantMedia = (
  variants: ShopProductVariant[],
  imageMedia: any[],
  rawOptionValues: any[],
  mediaContext: StorefrontMediaContext,
): ShopProductVariant[] => variants.map((variant) => {
  const exactVariantMedia = imageMedia.filter((item: any) => (
    Number(item?.variant_id || 0) === Number(variant.id)
  ))
  const optionValueIds = variantOptionValueIds(variant, rawOptionValues)
  const optionMedia = optionValueIds.size
    ? imageMedia.filter((item: any) => optionValueIds.has(Number(item?.variant_option_value_id || 0)))
    : []
  const scopedMedia = pickPreferredImageMedia(exactVariantMedia) || pickPreferredImageMedia(optionMedia)
  if (!scopedMedia) return variant

  const media = normalizeVariantMediaFields(scopedMedia, mediaContext)
  if (!media.thumbnail && !media.image) return variant

  return {
    ...variant,
    ...(variant.thumbnail ? {} : media.thumbnail ? { thumbnail: media.thumbnail } : {}),
    ...(variant.image ? {} : media.image ? { image: media.image } : {}),
  }
})

export const resolveShopProductImage = (
  product: Pick<ShopProduct, 'thumbnail' | 'imageVariants'>,
  preset: 'thumbnail' | 'card' | 'large' = 'card',
): string => {
  const variants = product.imageVariants || {}
  return variants[preset]?.url || variants.card?.url || variants.thumbnail?.url || variants.large?.url || product.thumbnail || ''
}

const normalizeVariant = (
  variant: any,
  fallbackCurrency = 'USD',
  mediaContext: StorefrontMediaContext = { knownOrigins: new Set<string>() },
): ShopProductVariant | null => {
  const id = toFiniteNumber(variant?.id)
  const sku = String(variant?.sku || '').trim()
  if (!id) return null

  const regular = toFiniteNumber(variant?.price_decimal)
  const priceNumber = regular
  const variantCurrency = normalizeCurrencyCode(variant?.currency) || normalizeCurrencyCode(fallbackCurrency) || 'USD'
  const displayPrices = normalizeDisplayPrices(variant?.display_prices, variantCurrency)
  const optionValues = parseOptionValues(variant?.option_values)
  const title = String(variant?.title || Object.values(optionValues).join(' / ') || sku || `Option ${id}`).trim()
  const weightGrams = toOptionalPositiveNumber(variant?.weight_grams)
  const media = normalizeVariantMediaFields(variant, mediaContext)

  return {
    manufacturer_product_identifier: String(variant?.manufacturer_product_identifier || '').trim() || undefined,
    standard_product_identifier: String(variant?.standard_product_identifier || '').trim() || undefined,
    ...(variant?.carbon_rim_specification && typeof variant.carbon_rim_specification === 'object'
      ? { carbon_rim_specification: variant.carbon_rim_specification }
      : {}),
    id,
    ...(variant?.hub_variant_specification && typeof variant.hub_variant_specification === 'object'
      ? { hub_variant_specification: variant.hub_variant_specification }
      : {}),
    ...(Array.isArray(variant?.hub_riding_use_labels) ? { hub_riding_use_labels: variant.hub_riding_use_labels } : {}),
    ...(variant?.wheelset_variant_specification ? { wheelset_variant_specification: variant.wheelset_variant_specification } : {}),
    ...(Array.isArray(variant?.axle_interface_standards) ? { axle_interface_standards: variant.axle_interface_standards } : {}),
    ...(sku ? { sku } : {}),
    title,
    optionValues,
    ...media,
    priceNumber,
    currency: variantCurrency,
    price_decimal: String(variant?.price_decimal ?? ''),
    displayPrices,
    availability: normalizeAvailability(variant?.availability),
    ...(weightGrams ? { weightGrams } : {}),
    isDefault: Boolean(variant?.is_default),
  }
}

export const normalizeShopProduct = (
  item: any,
  fallbackCurrency = 'USD',
  mediaContext: StorefrontMediaContext = { knownOrigins: new Set<string>() },
): ShopProduct => {
  const id = toFiniteNumber(item?.id)
  const variants = Array.isArray(item?.variants)
    ? item.variants.map((variant: any) => normalizeVariant(variant, fallbackCurrency, mediaContext)).filter(Boolean) as ShopProductVariant[]
    : []
  const defaultVariant = variants.find((variant) => variant.isDefault) || variants[0] || null
  const regular = toFiniteNumber(
    item?.prices?.regular,
    toFiniteNumber(defaultVariant?.price_decimal, toFiniteNumber(item?.price_decimal))
  )
  const priceNumber = regular > 0 ? regular : 0
  const productCurrency = normalizeCurrencyCode(defaultVariant?.currency || item?.currency) || normalizeCurrencyCode(fallbackCurrency) || 'USD'
  const displayPrice = normalizeDisplayPrice(item?.display_price, priceNumber, productCurrency)
  const displayPrices = normalizeDisplayPrices(item?.display_prices, productCurrency)
  const weightGrams = normalizeWeightGrams(item?.weight_grams ?? defaultVariant?.weightGrams)
  const slug = String(
    item?.slug ||
      extractProductDetailSlug(item?.url) ||
      extractProductDetailSlug(item?.preview_url) ||
      ''
  ).trim()
  const media = Array.isArray(item?.media) ? item.media : []
  const imageMedia = media.filter((mediaItem: any) => {
    return mediaItem?.media_type === 'image' && mediaItem?.url && mediaItem?.is_visible !== false
  })
  const primaryMediaImage =
    imageMedia.find((mediaItem: any) => mediaItem?.is_primary || mediaItem?.role === 'primary') ||
    imageMedia[0]
  const imageVariants = normalizeImageVariants(primaryMediaImage?.image_variants, mediaContext)
  const variantsWithMedia = attachVariantMedia(
    variants,
    imageMedia,
    Array.isArray(item?.variant_option_values) ? item.variant_option_values : [],
    mediaContext,
  )
  const thumbnail = normalizeStorefrontMediaUrl(
    item?.thumbnail ||
      item?.featured_image ||
      imageVariants.thumbnail?.url ||
      primaryMediaImage?.thumbnail_url ||
      imageVariants.card?.url ||
      primaryMediaImage?.url,
    mediaContext,
  ) || undefined
  const productPath = buildProductPath(slug)
  const url = ['hub', 'wheelset'].includes(String(item?.product_type)) && defaultVariant?.id ? `${productPath}?variant=${defaultVariant.id}` : productPath
  const fulfillmentMode = normalizeFulfillmentMode(item?.fulfillment_mode)
  const productCategoryId = toOptionalPositiveNumber(item?.product_category_id ?? item?.product_category?.id)
  const productCategorySlug = String(
    item?.product_category?.slug || item?.category?.slug || item?.product_category_slug || '',
  ).trim().toLowerCase() || undefined
  const spokeRepairKitModelCount = Array.isArray(item?.spoke_repair_kit_models)
    ? item.spoke_repair_kit_models.length
    : 0
  return {
    id,
    productId: id,
    productType: String(item?.product_type || '').trim().toLowerCase() || undefined,
    defaultVariantId: toOptionalPositiveNumber(item?.default_variant_id ?? defaultVariant?.id),
    title: String(item?.title || item?.name || ''),
    description: item?.excerpt || item?.short_description || item?.description || undefined,
    slug,
    url,
    sku: defaultVariant?.sku || item?.sku || undefined,
    thumbnail,
    imageVariants: Object.keys(imageVariants).length ? imageVariants : undefined,
    priceNumber,
    priceLabel: formatPriceLabel(displayPrice.amount, displayPrice.currency),
    currency: productCurrency,
    ...(weightGrams ? { weightGrams } : {}),
    displayPriceNumber: displayPrice.amount,
    displayPriceCurrency: displayPrice.currency,
    displayPriceLabel: formatPriceLabel(displayPrice.amount, displayPrice.currency),
    displayPrices,
    prices: {
      regular,
    },
    fulfillmentMode,
    availability: normalizeAvailability(item?.availability),
    ...(productCategoryId ? { productCategoryId } : {}),
    ...(productCategorySlug ? { productCategorySlug } : {}),
    ...(item?.wheelset_specification && typeof item.wheelset_specification === 'object'
      ? { wheelsetSpecification: item.wheelset_specification }
      : {}),
    ...(spokeRepairKitModelCount > 0 ? { spokeRepairKitModelCount } : {}),
    brand: item?.brand?.name
      ? {
          id: toOptionalPositiveNumber(item.brand.id) || undefined,
          name: String(item.brand.name),
          slug: String(item.brand.slug || ''),
          logoUrl: normalizeStorefrontMediaUrl(item.brand.logo_url, mediaContext) || undefined,
          websiteUrl: item.brand.website_url ? String(item.brand.website_url) : undefined,
        }
      : null,
    productSpecificationTemplate: normalizeProductSpecificationTemplate(item),
    reviewSummary: normalizeReviewSummary(item?.review_summary, id),
    variants: variantsWithMedia,
  }
}

export const isSpokeRepairKitShopProduct = (
  product: Pick<ShopProduct, 'productCategorySlug' | 'spokeRepairKitModelCount'> | null | undefined,
): boolean => {
  if (!product) return false
  return product.productCategorySlug === 'spoke-repair-kits'
    || Number(product.spokeRepairKitModelCount || 0) > 0
}

const extractProductItems = (response: any): any[] => {
  if (Array.isArray(response?.items)) return response.items
  if (Array.isArray(response?.data)) return response.data
  if (Array.isArray(response)) return response
  return []
}

const extractPagination = (response: any, fallbackPageSize: number): Pick<ShopProductsResult, 'page' | 'pageSize' | 'total' | 'hasMore'> => ({
  page: toFiniteNumber(response?.page, 1),
  pageSize: toFiniteNumber(response?.page_size, fallbackPageSize),
  total: toFiniteNumber(response?.total, 0),
  hasMore: Boolean(response?.has_more),
})

export function useShopProducts() {
  const config = useRuntimeConfig()
  const mediaContext = createStorefrontMediaContext(config)
  const { locale } = useI18n()
  const { displayCurrency, countryCode, baseCurrency } = useStorefrontContext()
  const { baseURL, request } = useApiRequest()
  const {
    categories: visibleProductCategories,
    loadCategories,
  } = useProductCategories()

  const filterProductsByVisibleCategories = async (products: ShopProduct[]): Promise<ShopProduct[]> => {
    await loadCategories()

    return products.filter(product => isProductCategoryVisibleInStorefront(
      visibleProductCategories.value,
      product.productCategoryId,
      product.productCategorySlug,
    ))
  }

  const productRequestHeaders = () => {
    const currentLocale = String(locale.value || '').trim()
    const headers: Record<string, string> = {}
    if (currentLocale) headers['Accept-Language'] = currentLocale
    if (displayCurrency.value) headers['X-Display-Currency'] = displayCurrency.value
    if (countryCode.value && countryCode.value !== 'ZZ') headers['X-Market-Country'] = countryCode.value
    return Object.keys(headers).length ? headers : undefined
  }

  // Legacy search source kept for existing shop and customer-service flows.
  // Recommendation baseline data must use fetchPublicShopProducts instead.
  const fetchShopProducts = async (
    params: ShopProductQueryParams,
    options: ShopProductRequestOptions = {},
  ): Promise<ShopProductsResult> => {
    const response = await request<any>('/customer-service/products', {
      params,
      headers: productRequestHeaders(),
      signal: options.signal,
    }, 'Failed to load shop products')
    const normalizedItems = extractProductItems(response).map((item: any) => (
      normalizeShopProduct(item, baseCurrency.value, mediaContext)
    ))
    const items = await filterProductsByVisibleCategories(normalizedItems)

    return {
      items,
      raw: response,
      ...extractPagination(response, toFiniteNumber(params.per_page ?? params.page_size, 12)),
    }
  }

  const fetchPublicShopProducts = async (
    params: ShopProductQueryParams,
    options: ShopProductRequestOptions = {},
  ): Promise<ShopProductsResult> => {
    const requestParams: ShopProductQueryParams = {
      status: 'active',
      page_size: 12,
      country: countryCode.value !== 'ZZ' ? countryCode.value : undefined,
      ...params,
      currency: displayCurrency.value,
    }
    if (requestParams.price_min_minor !== undefined || requestParams.price_max_minor !== undefined) {
      requestParams.price_currency = displayCurrency.value
    }

    const response = await request<any>('/products', {
      headers: productRequestHeaders(),
      params: requestParams,
      signal: options.signal,
    }, 'Failed to load public shop products')
    const normalizedItems = extractProductItems(response).map((item: any) => (
      normalizeShopProduct(item, baseCurrency.value, mediaContext)
    ))
    const items = await filterProductsByVisibleCategories(normalizedItems)

    return {
      items,
      raw: response,
      ...extractPagination(response, toFiniteNumber(params.page_size ?? params.per_page, 12)),
    }
  }

  const toCartItem = (
    product: ShopProduct,
    options: ShopProductCartOptions = {}
  ): Omit<CartItem, 'quantity'> => {
    const variantId =
      options.variantId === undefined ? product.defaultVariantId : options.variantId
    const selectedVariant = variantId
      ? product.variants.find(variant => Number(variant.id) === Number(variantId)) || null
      : product.variants.find(variant => variant.isDefault) || product.variants[0] || null
    const currency = normalizeCurrencyCode(options.currency || selectedVariant?.currency || product.currency) || baseCurrency.value || 'USD'
    const priceMinor = options.priceMinor ?? majorToMinor(
      product.priceNumber,
      currency,
    )
    const variantThumbnail = selectedVariant?.thumbnail || selectedVariant?.image
    const thumbnail = normalizeStorefrontMediaUrl(
      options.thumbnail ?? variantThumbnail ?? product.thumbnail,
      mediaContext,
    ) || undefined
    const title = options.title ?? product.title
    const sku = options.sku ?? selectedVariant?.sku ?? product.sku
    const weightGrams = options.weightGrams ?? selectedVariant?.weightGrams ?? null
    const fulfillmentMode = options.fulfillmentMode ?? product.fulfillmentMode

    return {
      id: variantId || product.id,
      product_id: product.productId,
      variant_id: variantId,
      title,
      name: title,
      slug: product.slug,
      sku: sku || undefined,
      price_minor: priceMinor,
      currency,
      image: thumbnail,
      thumbnail,
      weight_grams: weightGrams || undefined,
		fulfillment_mode: fulfillmentMode,
		selected_options: options.selectedOptions || [],
    }
  }

  return {
    baseURL,
    fetchPublicShopProducts,
    fetchShopProducts,
    toCartItem,
  }
}

import { computed, type Ref } from 'vue'
import {
  useHead,
  useLocalePath,
  useRoute,
  useRequestURL,
  useRuntimeConfig,
} from '#imports'
import type {
  GoProduct,
  ProductBreadcrumbItem,
  ProductMediaImage,
  ProductAvailability,
  ProductVariant,
  SpecDefinition,
} from '~/types/productDetail'
import {
  displayPriceSnapshotForCurrency,
  normalizeProductCurrencyCode,
  validProductDisplayPrice,
} from '~/utils/productDetail'
import { createSeoJsonLdScript } from '~/utils/seo/jsonLd'
import { buildCarbonRimSalesVariantEngineeringProperties } from '~/utils/seo/carbonRimSalesVariantEngineeringProperties'
import { buildWheelsetProductLevelSeoProperties } from '~/utils/seo/wheelsetProductLevelSeoProperties'
import { buildSpokesProductLevelSeoIdentifiers, buildSpokesProductLevelSeoProperties } from '~/utils/seo/spokesProductLevelSeoProperties'
import { buildCarbonSpokeProductLevelSeoProperties } from '~/utils/seo/carbonSpokeProductLevelSeoProperties'
import { buildSpokeNippleProductLevelSeoProperties } from '~/utils/seo/spokeNippleProductLevelSeoProperties'
import { buildSalesVariantAxleInterfaceCatalogSeoProperties } from '~/utils/seo/salesVariantAxleInterfaceCatalogSeoProperties'
import { buildHubProductLevelSeoProperties, buildHubVariantSeoProperties } from '~/utils/seo/hubProductLevelSeoProperties'
import {
  buildProductPath,
  toAbsoluteSeoUrl,
} from '~/utils/seo/urls'
import {
  buildProductSeoDocument,
  resolveProductMetaDescription,
  resolveProductMetaTitle,
} from '~/utils/seo/product'
import {
  type StorefrontSeoAlternateLinkEntry,
  useStorefrontSeoRouteOverride,
} from '~/composables/seo/useStorefrontSeoLinks'
import localeRegistry from '~/i18n/locales.manifest'

export interface ProductDetailSeoOptions {
  product: Ref<GoProduct | null | undefined>
  slug: Ref<string>
  productImages: Ref<ProductMediaImage[]>
  activeVariants: Ref<ProductVariant[]>
  selectedVariant: Ref<ProductVariant | null>
  selectedAvailability: Ref<ProductAvailability>
  currentDisplayPrice: Ref<{ amount: number; currency: string }>
  variantOptionDefinitions: Ref<SpecDefinition[]>
  variantLabel: (variant: ProductVariant) => string
  displayCurrency: Ref<string>
  breadcrumbItems: Ref<ProductBreadcrumbItem[]>
}

const storefrontLocaleCodes = new Set(
  localeRegistry.map((locale) => String(locale.code || '').trim()).filter(Boolean),
)

const normalizeBreadcrumbPath = (value: unknown) => {
  const raw = String(value || '').trim()
  if (!raw || !raw.startsWith('/') || /[?#]/.test(raw)) return ''
  if (raw === '/') return '/'
  return `/${raw.replace(/^\/+|\/+$/g, '')}`
}

const stripBreadcrumbLocale = (path: string) => {
  const normalized = normalizeBreadcrumbPath(path)
  if (!normalized || normalized === '/') return normalized

  const segments = normalized.split('/').filter(Boolean)
  const firstSegment = segments[0] || ''
  if (firstSegment && storefrontLocaleCodes.has(firstSegment)) {
    const remainder = segments.slice(1)
    return remainder.length ? `/${remainder.join('/')}` : '/'
  }
  return normalized
}

const isValidBreadcrumbItemPath = (type: string, path: string) => {
  const barePath = stripBreadcrumbLocale(path)
  if (!barePath) return false

  const segments = barePath.split('/').filter(Boolean)
  switch (type) {
    case 'home':
      return barePath === '/'
    case 'shop':
      return barePath === '/shop'
    case 'category':
      return segments.length >= 2 && segments[0] === 'shop'
    case 'product':
      return segments.length === 2 && segments[0] === 'products'
    default:
      return false
  }
}

export function useProductDetailSeo(options: ProductDetailSeoOptions) {
  const config = useRuntimeConfig()
  const requestUrl = useRequestURL()
  const route = useRoute()
  const localePath = useLocalePath()
  const siteOrigin = computed(() => {
    const value = (config.public as { siteUrl?: string }).siteUrl
    if (value && value.trim().length) {
      return value.replace(/\/$/, '')
    }
    return requestUrl.origin.replace(/\/$/, '')
  })

  const seoMediaOrigins = [
    ...(import.meta.server
      ? [
          String((config as { apiInternalOrigin?: string }).apiInternalOrigin || ''),
          String((config as { imageInternalOrigin?: string }).imageInternalOrigin || ''),
        ]
      : []),
  ]

  const localizedProductPath = computed(() => localePath(
    buildProductPath(options.product.value?.slug || options.slug.value),
  ))

  const localizedProductSeoRoutes = computed<StorefrontSeoAlternateLinkEntry[] | null>(() => {
    if (!options.product.value || !Array.isArray(options.product.value.localized_routes)) {
      return null
    }

    const routes = options.product.value.localized_routes
      .map((entry) => {
        const code = String(entry?.locale || '').trim()
        const translatedSlug = String(entry?.slug || '').trim()
        if (!code || !translatedSlug) return null
        return {
          code,
          path: localePath(buildProductPath(translatedSlug), code as any),
        }
      })
      .filter((entry): entry is StorefrontSeoAlternateLinkEntry => Boolean(entry))

    return routes.length ? routes : null
  })

  useStorefrontSeoRouteOverride(localizedProductSeoRoutes)

  const rootCanonicalUrl = computed(() => toAbsoluteSeoUrl(
    siteOrigin.value,
    localizedProductPath.value,
  ))

  // Variant selections are addressable via ?variant= and must not emit a
  // canonical link to the unselected product URL, otherwise search engines
  // collapse every variant into one duplicate document.
  const canonicalUrl = computed(() => {
    const variantID = options.selectedVariant.value?.id
    const requestedVariant = typeof route.query.variant === 'string' ? route.query.variant.trim() : ''
    const path = variantID && requestedVariant === String(variantID)
      ? `${localizedProductPath.value}?variant=${encodeURIComponent(String(variantID))}`
      : localizedProductPath.value
    return toAbsoluteSeoUrl(siteOrigin.value, path)
  })

  const metaTitle = computed(() => resolveProductMetaTitle(
    options.product.value?.meta_title,
    options.product.value?.name,
  ))

  const metaDescription = computed(() => resolveProductMetaDescription({
    metaDescription: options.product.value?.meta_description,
    shortDescription: options.product.value?.short_description,
    description: options.product.value?.description,
  }))

  const productSeoDocument = computed(() => {
    const product = options.product.value
    if (!product) return null

    const variantSeoPath = (variantId: number) => (
      `${localizedProductPath.value}?variant=${encodeURIComponent(String(variantId))}`
    )
    const variantSeoPrice = (variant: ProductVariant) => {
      const displayPrice = validProductDisplayPrice(variant.display_price)
        || displayPriceSnapshotForCurrency(variant.display_prices, options.displayCurrency.value)
      return {
        amount: displayPrice?.amount_decimal ?? String(variant.price_decimal ?? ''),
        currency: displayPrice?.currency
          || normalizeProductCurrencyCode(variant.currency || product.currency)
          || 'USD',
      }
    }

    const singleSalesVariant = options.activeVariants.value.length === 1 ? options.activeVariants.value[0] : null
    const singleSalesVariantAxleProperties = singleSalesVariant ? buildSalesVariantAxleInterfaceCatalogSeoProperties(singleSalesVariant) : []
    const productShippingDetails = product.shipping_details
    const seoVariants = options.activeVariants.value.map((variant) => {
      const price = variantSeoPrice(variant)
      const hubVariantSeoProperties = product.product_type === 'hub'
        ? buildHubVariantSeoProperties(variant.hub_variant_specification)
        : null
      return {
        additionalProperties: product.product_type === 'carbon_rim'
          ? buildCarbonRimSalesVariantEngineeringProperties(variant.carbon_rim_specification)
          : [...(hubVariantSeoProperties?.additionalProperties || []), ...buildSalesVariantAxleInterfaceCatalogSeoProperties(variant)],
        weightGrams: product.product_type === 'carbon_rim'
          ? variant.carbon_rim_specification?.net_weight_grams
          : hubVariantSeoProperties?.weightGrams,
        model: hubVariantSeoProperties?.model,
        material: hubVariantSeoProperties?.material,
        mpn: product.product_type === 'hub' ? variant.manufacturer_product_identifier : undefined,
        gtin: product.product_type === 'hub' ? variant.standard_product_identifier : undefined,
        id: variant.id,
        name: options.variantLabel(variant),
        sku: variant.sku,
        price: price.amount,
        currency: price.currency,
        availability: variant.availability,
        localizedPath: variantSeoPath(variant.id),
        imageUrls: options.productImages.value.map((image) => image.url),
        shippingDetails: options.activeVariants.value.length === 1 && productShippingDetails
          ? {
              country: productShippingDetails.country,
              amount: productShippingDetails.amount,
              currency: productShippingDetails.currency,
              freeShipping: productShippingDetails.free_shipping,
              etaMinDays: productShippingDetails.eta_min_days,
              etaMaxDays: productShippingDetails.eta_max_days,
            }
          : null,
      }
    })
    const wheelsetSeoProperties = product.product_type === 'wheelset'
      ? buildWheelsetProductLevelSeoProperties(product.wheelset_specification)
      : null
    const spokesSeoProperties = product.product_type === 'spoke'
      ? buildSpokesProductLevelSeoProperties(product.spoke_specification)
      : null
    const spokesSeoIdentifiers = product.product_type === 'spoke'
      ? buildSpokesProductLevelSeoIdentifiers(product.mpn, product.gtin)
      : null
    const carbonSpokeSeoProperties = product.product_type === 'carbon_spoke'
      ? buildCarbonSpokeProductLevelSeoProperties(product.carbon_spoke_specification)
      : undefined
    const spokeNippleSeoProperties = product.product_type === 'spoke_nipple'
      ? buildSpokeNippleProductLevelSeoProperties(product.spoke_nipple_specification)
      : null
    const hubSeoProperties = product.product_type === 'hub'
      ? buildHubProductLevelSeoProperties(product.hub_specification)
      : null
    // Ordinary products omit the empty product_type in the public JSON
    // response, so both '' and undefined mean the generic product path.
    const genericSchema = !product.product_type ? product.generic_product_schema : undefined

    return buildProductSeoDocument(
      {
        size: product.product_type === 'carbon_rim'
          ? product.spec_values?.find(value => value.definition?.slug === 'wheel_size' && value.definition?.is_visible !== false)?.value
          : genericSchema?.size,
        material: carbonSpokeSeoProperties?.material ?? (product.product_type === 'carbon_rim'
          ? product.spec_values?.find(value => value.definition?.slug === 'material' && value.definition?.is_visible !== false)?.value
          : product.product_type === 'spoke' ? spokesSeoProperties?.material : product.product_type === 'spoke_nipple' ? spokeNippleSeoProperties?.material : product.product_type === 'wheelset' ? wheelsetSeoProperties?.material : product.product_type === 'hub' ? buildHubVariantSeoProperties(singleSalesVariant?.hub_variant_specification).material : genericSchema?.material),
        model: carbonSpokeSeoProperties?.model ?? (product.product_type === 'spoke' ? spokesSeoProperties?.model : product.product_type === 'spoke_nipple' ? spokeNippleSeoProperties?.model : product.product_type === 'hub' ? buildHubVariantSeoProperties(singleSalesVariant?.hub_variant_specification).model : genericSchema?.model),
        color: product.product_type === 'spoke' ? spokesSeoProperties?.color : product.product_type === 'spoke_nipple' ? spokeNippleSeoProperties?.color : genericSchema?.color,
        weightGrams: (product.product_type === 'carbon_rim'
          ? options.selectedVariant.value?.carbon_rim_specification?.net_weight_grams
          : product.product_type === 'wheelset' ? wheelsetSeoProperties?.weightGrams : product.product_type === 'hub' ? buildHubVariantSeoProperties(options.selectedVariant.value?.hub_variant_specification).weightGrams : genericSchema?.weight_g) ?? undefined,
        additionalProperties: carbonSpokeSeoProperties?.additionalProperties ?? (product.product_type === 'wheelset'
          ? [...(wheelsetSeoProperties?.additionalProperties || []), ...singleSalesVariantAxleProperties]
          : product.product_type === 'spoke'
            ? spokesSeoProperties?.additionalProperties
            : product.product_type === 'spoke_nipple'
              ? spokeNippleSeoProperties?.additionalProperties
            : product.product_type === 'hub'
              ? [...(hubSeoProperties?.additionalProperties || []), ...(singleSalesVariant ? buildHubVariantSeoProperties(singleSalesVariant.hub_variant_specification).additionalProperties : []), ...singleSalesVariantAxleProperties]
              : product.product_type === 'carbon_rim' ? [...(product.spec_values || [])
          .filter(value => value.definition?.is_visible !== false && value.definition?.slug && value.value != null && value.value !== '')
          .map(value => ({ '@type': 'PropertyValue' as const, propertyID: value.definition!.slug, name: value.definition!.name, value: String(value.value), ...(value.definition!.unit ? { unitText: value.definition!.unit } : {}) })),
          ...(options.activeVariants.value.length === 1 ? buildCarbonRimSalesVariantEngineeringProperties(options.selectedVariant.value?.carbon_rim_specification) : []),
        ] : undefined),
        name: product.name,
        mpn: product.product_type === 'hub' ? singleSalesVariant?.manufacturer_product_identifier : ['wheelset', 'spoke_nipple', 'carbon_spoke'].includes(product.product_type || '') ? product.mpn : spokesSeoIdentifiers?.mpn,
        gtin: product.product_type === 'hub' ? singleSalesVariant?.standard_product_identifier : ['wheelset', 'spoke_nipple', 'carbon_spoke'].includes(product.product_type || '') ? product.gtin : spokesSeoIdentifiers?.gtin,
        category: product.product_category?.name,
        brand: product.brand?.name,
        metaTitle: product.meta_title,
        metaDescription: product.meta_description,
        shortDescription: product.short_description,
        description: product.description,
        sku: product.product_type === 'wheelset' ? singleSalesVariant?.sku : product.sku,
        imageUrls: [
          product.thumbnail,
          ...options.productImages.value.map((image) => image.url),
        ],
        offer: {
          price: String(options.currentDisplayPrice.value.amount),
          currency: options.currentDisplayPrice.value.currency,
          availability: options.selectedAvailability.value,
          sku: product.product_type === 'wheelset' ? singleSalesVariant?.sku : options.selectedVariant.value?.sku || product.sku,
        },
        aggregateRating: product.review_summary
          ? {
              ratingValue: product.review_summary.average_rating,
              reviewCount: product.review_summary.total_reviews,
            }
          : null,
        shippingDetails: product.shipping_details
          ? {
              country: product.shipping_details.country,
              amount: product.shipping_details.amount,
              currency: product.shipping_details.currency,
              freeShipping: product.shipping_details.free_shipping,
              etaMinDays: product.shipping_details.eta_min_days,
              etaMaxDays: product.shipping_details.eta_max_days,
            }
          : null,
        productGroupId: `product-${product.id}`,
        variesBy: product.product_type === 'wheelset' || product.product_type === 'hub'
          ? undefined
          : product.product_type === 'carbon_rim' ? ['spoke_hole_count', 'drilling_pattern', 'finish_code'] : options.variantOptionDefinitions.value.map((definition) => (
            `https://schema.org/${String(definition.slug || '').trim()}`
          )),
        variants: seoVariants,
      },
      {
        siteOrigin: siteOrigin.value,
        localizedPath: localizedProductPath.value,
        mediaOrigins: seoMediaOrigins,
      },
    )
  })

  const breadcrumbJsonLd = computed(() => {
    const itemListElement = options.breadcrumbItems.value
      .map((item, index) => {
        const name = String(item.name || '').trim()
        const path = normalizeBreadcrumbPath(item.path)
        const type = String(item.type || '').trim().toLowerCase()
        if (!name || !path || !isValidBreadcrumbItemPath(type, path)) return null

        const absolutePath = toAbsoluteSeoUrl(siteOrigin.value, path)
        if (!/^https?:\/\//i.test(absolutePath)) return null
        return {
          '@type': 'ListItem',
          position: index + 1,
          name,
          item: absolutePath,
          type,
        }
      })
      .filter((item): item is {
        '@type': string
        position: number
        name: string
        item: string
        type: string
      } => Boolean(item))

    const categoryCount = itemListElement.filter((item) => item.type === 'category').length
    const finalProductItem = itemListElement[itemListElement.length - 1]
    if (
      itemListElement.length < 2
      || itemListElement[0]?.type !== 'home'
      || itemListElement[1]?.type !== 'shop'
      || itemListElement[itemListElement.length - 1]?.type !== 'product'
      || categoryCount < 1
      || finalProductItem?.item !== rootCanonicalUrl.value
    ) {
      return null
    }

    return {
      '@context': 'https://schema.org',
      '@type': 'BreadcrumbList',
      itemListElement: itemListElement.map(({ type: _type, ...item }) => item),
    }
  })

  useHead(() => {
    const seo = productSeoDocument.value
    const seoTitle = seo?.title || metaTitle.value
    const seoDescription = seo?.description || metaDescription.value
    const seoCanonicalUrl = canonicalUrl.value || seo?.canonicalUrl || rootCanonicalUrl.value
    const metaEntries = [
      { name: 'description', content: seoDescription },
      { property: 'og:title', content: seoTitle },
      { property: 'og:description', content: seoDescription },
      { property: 'og:type', content: 'product' },
      { property: 'og:url', content: seoCanonicalUrl },
      { name: 'twitter:card', content: 'summary_large_image' },
      { name: 'twitter:title', content: seoTitle },
      { name: 'twitter:description', content: seoDescription },
    ]

    const seoImage = seo?.images[0] || ''
    if (seoImage) {
      metaEntries.push({ property: 'og:image', content: seoImage })
      metaEntries.push({ name: 'twitter:image', content: seoImage })
    }

    const seoOffer = seo?.schema?.['@type'] === 'Product'
      ? seo.schema.offers
      : options.selectedVariant.value
        ? {
            price: String(options.currentDisplayPrice.value.amount),
            priceCurrency: options.currentDisplayPrice.value.currency,
          }
        : seo?.schema?.['@type'] === 'ProductGroup'
          ? seo.schema.hasVariant.find((variant) => variant.offers)?.offers
          : null
    if (seoOffer) {
      metaEntries.push({
        property: 'product:price:amount',
        content: String(seoOffer.price),
      })
      metaEntries.push({
        property: 'product:price:currency',
        content: seoOffer.priceCurrency,
      })
    }

    const jsonLdScripts = [
      seo?.schema ? createSeoJsonLdScript(seo.schema) : null,
      breadcrumbJsonLd.value
        ? createSeoJsonLdScript(breadcrumbJsonLd.value)
        : null,
    ].filter((script): script is NonNullable<typeof script> => Boolean(script))

    return {
      title: seoTitle,
      meta: metaEntries.filter((entry) => Object.values(entry).every((value) => {
        if (typeof value !== 'string') return true
        return value.trim().length > 0
      })),
      script: jsonLdScripts,
    }
  })

  return {
    localizedProductPath,
    canonicalUrl,
    productSeoDocument,
    metaTitle,
    metaDescription,
  }
}

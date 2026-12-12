import type {
	CarbonRimProductSpecification,
	CarbonRimSelectableOption,
  CarbonRimVariantSpecification,
  ProductVariant,
  ProductVariantOptionGroup,
} from '~/types/productDetail'
import { isSimplifiedChineseStorefrontLocale } from '~/utils/storefrontLocales'

export const CARBON_RIM_NO_DECAL_OPTION_VALUE = '__no_decal__'

type CarbonRimSalesVariantOptionDimension = {
  slug: string
  name: string
  valueForVariant: (variant: ProductVariant) => string
  labelForValue: (value: string, locale: string) => string
  swatchURLForValue?: (value: string) => string
  showsImages?: boolean
}

const carbonRimVariantSpecification = (
  variant: ProductVariant,
): CarbonRimVariantSpecification | undefined => variant.carbon_rim_specification

export const buildCarbonRimSalesConfigurationLabel = (
  specification?: CarbonRimVariantSpecification,
): string => {
  if (!specification) return ''
  return [
    Number(specification.spoke_hole_count) > 0 ? `${specification.spoke_hole_count}H` : '',
    String(specification.drilling_pattern || '').trim(),
    String(specification.finish_code || '').trim(),
    String(specification.decal_name || '').trim(),
  ].filter(Boolean).join(' / ')
}

const carbonRimSkuNameForSelection = (variant: ProductVariant): string => (
  String(variant.title || '').trim()
  || buildCarbonRimSalesConfigurationLabel(carbonRimVariantSpecification(variant))
)

export const isCarbonRimSalesVariantSkuNameCustom = (variant: ProductVariant): boolean => {
  const skuName = String(variant.title || '').trim()
  return Boolean(skuName)
    && skuName !== buildCarbonRimSalesConfigurationLabel(carbonRimVariantSpecification(variant))
}

export const buildCarbonRimSalesVariantDisplayName = (variant: ProductVariant): string => {
  const configurationLabel = buildCarbonRimSalesConfigurationLabel(carbonRimVariantSpecification(variant))
  const skuName = String(variant.title || '').trim()
  if (!skuName) return configurationLabel || variant.sku || 'Option'
  if (!configurationLabel || skuName === configurationLabel) return skuName
  return `${skuName} · ${configurationLabel}`
}

const carbonRimOptionDimensions = (
  variants: ProductVariant[],
  locale: string,
  productSpecification?: CarbonRimProductSpecification,
): CarbonRimSalesVariantOptionDimension[] => {
  const isChinese = isSimplifiedChineseStorefrontLocale(locale)
  const dimensions: CarbonRimSalesVariantOptionDimension[] = []
  const skuNames = new Set(variants.map(carbonRimSkuNameForSelection).filter(Boolean))
  const hasCustomerEnteredSkuName = variants.some(isCarbonRimSalesVariantSkuNameCustom)

  if (hasCustomerEnteredSkuName && skuNames.size > 1) {
    dimensions.push({
      slug: 'carbon_rim_sku_name',
      name: isChinese ? 'SKU 名称' : 'SKU name',
      valueForVariant: carbonRimSkuNameForSelection,
      labelForValue: value => value,
    })
  }

  const spokeHoleCounts = new Set(variants
    .map(variant => Number(carbonRimVariantSpecification(variant)?.spoke_hole_count || 0))
    .filter(count => count > 0)
    .map(String))
  if (spokeHoleCounts.size > 1) {
    dimensions.push({
      slug: 'carbon_rim_spoke_hole_count',
      name: isChinese ? '孔数' : 'Spoke hole count',
      valueForVariant: variant => String(carbonRimVariantSpecification(variant)?.spoke_hole_count || ''),
      labelForValue: value => isChinese ? `${value} 孔` : `${value}H`,
    })
  }

  const drillingPatterns = new Set(variants
    .map(variant => String(carbonRimVariantSpecification(variant)?.drilling_pattern || '').trim())
    .filter(Boolean))
  const drillingPatternDimension: CarbonRimSalesVariantOptionDimension | null = drillingPatterns.size > 1
    ? {
      slug: 'carbon_rim_drilling_pattern',
      name: isChinese ? '辐条孔位布局' : 'Drilling pattern',
      valueForVariant: variant => String(carbonRimVariantSpecification(variant)?.drilling_pattern || '').trim(),
      labelForValue: (value) => {
        if (!isChinese) return value
        if (value === 'uniform') return '均匀孔位（1:1）'
        if (value === 'paired') return '成对孔位'
        if (value === '2-to-1') return '2:1 孔位'
        if (value === 'g3') return 'G3 孔位'
        return value
      },
    }
    : null

  const finishes = new Set(variants
    .map(variant => String(carbonRimVariantSpecification(variant)?.finish_code || '').trim())
    .filter(Boolean))
  if (finishes.size > 1) {
    const finishOptionsByValue = carbonRimOptionDefinitionsByValue(productSpecification?.finish_options)
    dimensions.push({
      slug: 'carbon_rim_finish_code',
      name: isChinese ? '涂装/表面处理' : 'Finish',
      valueForVariant: variant => String(carbonRimVariantSpecification(variant)?.finish_code || '').trim(),
      labelForValue: value => finishOptionsByValue.get(value)?.label?.trim()
        || buildCarbonRimFinishDisplayLabel(value, locale),
      swatchURLForValue: value => finishOptionsByValue.get(value)?.image_url?.trim() || '',
      showsImages: [...finishes].some(value => Boolean(finishOptionsByValue.get(value)?.image_url?.trim())),
    })
  }

  const decalNames = new Set(variants.map((variant) => (
    String(carbonRimVariantSpecification(variant)?.decal_name || '').trim()
    || CARBON_RIM_NO_DECAL_OPTION_VALUE
  )))
  if (decalNames.size > 1) {
    const decalOptionsByValue = carbonRimOptionDefinitionsByValue(productSpecification?.decal_options)
    dimensions.push({
      slug: 'carbon_rim_decal_name',
      name: isChinese ? '水标/LOGO' : 'Decal / logo',
      valueForVariant: variant => String(carbonRimVariantSpecification(variant)?.decal_name || '').trim()
        || CARBON_RIM_NO_DECAL_OPTION_VALUE,
      labelForValue: (value) => value === CARBON_RIM_NO_DECAL_OPTION_VALUE
        ? (isChinese ? '无水标' : 'No decal')
        : decalOptionsByValue.get(value)?.label?.trim() || value,
      swatchURLForValue: value => decalOptionsByValue.get(value)?.image_url?.trim() || '',
      showsImages: [...decalNames].some(value => Boolean(decalOptionsByValue.get(value)?.image_url?.trim())),
    })
  }

  const visibleOptionCombinations = new Set(variants.map(variant => (
    JSON.stringify(dimensions.map(dimension => dimension.valueForVariant(variant)))
  )))
  if (drillingPatternDimension && visibleOptionCombinations.size < variants.length) {
    dimensions.push(drillingPatternDimension)
  }

  return dimensions
}

const carbonRimVariantIsPurchasable = (variant: ProductVariant): boolean => (
  variant.availability === 'in_stock' || variant.availability === 'made_to_order'
)

const carbonRimOptionDefinitionsByValue = (
  options: CarbonRimSelectableOption[] | undefined,
): Map<string, CarbonRimSelectableOption> => new Map(
  (options || [])
    .map(option => [String(option.value || '').trim(), option] as const)
    .filter(([value]) => Boolean(value)),
)

export const buildCarbonRimFinishDisplayLabel = (value: string, locale: string): string => {
  const words = value.split('-').filter(Boolean)
  if (isSimplifiedChineseStorefrontLocale(locale)) {
    const chineseFinishWords: Record<string, string> = {
      ud: 'UD',
      matte: '哑光',
      gloss: '亮光',
      glossy: '亮光',
      black: '黑色',
      white: '白色',
      silver: '银色',
      gray: '灰色',
      grey: '灰色',
    }
    return words.map(word => chineseFinishWords[word] || word).join(' ')
  }
  return words.map(word => word.toLowerCase() === 'ud'
    ? 'UD'
    : `${word.charAt(0).toUpperCase()}${word.slice(1)}`).join(' ')
}

export const buildCarbonRimSalesVariantOptionGroups = (
  variants: ProductVariant[],
  selectedVariantId: number | null,
  locale: string,
  productSpecification?: CarbonRimProductSpecification,
): ProductVariantOptionGroup[] => {
  const activeVariants = variants.filter(variant => variant.is_active !== false)
  if (activeVariants.length < 2) return []

  const dimensions = carbonRimOptionDimensions(activeVariants, locale, productSpecification)
  const selectedVariant = activeVariants.find(variant => variant.id === selectedVariantId)
  if (!selectedVariant || !dimensions.length) return []

  return dimensions.map((dimension, dimensionIndex) => {
    const values = [...new Set(activeVariants
      .map(dimension.valueForVariant)
      .filter(Boolean))]

    return {
      slug: dimension.slug,
      name: dimension.name,
      presentation: dimension.showsImages ? 'image' : 'text',
      options: values.map((value) => {
        const matchesEarlierSelections = (variant: ProductVariant): boolean => (
          dimensions.slice(0, dimensionIndex).every(earlierDimension => (
            earlierDimension.valueForVariant(variant)
              === earlierDimension.valueForVariant(selectedVariant)
          ))
        )
        const canSelectValue = activeVariants.some((variant) => (
          matchesEarlierSelections(variant)
          && dimension.valueForVariant(variant) === value
          && carbonRimVariantIsPurchasable(variant)
        ))

        return {
          value,
          label: dimension.labelForValue(value, locale),
          colorHex: '',
          swatchUrl: dimension.swatchURLForValue?.(value) || '',
          selected: dimension.valueForVariant(selectedVariant) === value,
          available: canSelectValue,
        }
      }),
    }
  })
}

export const selectCarbonRimSalesVariantForOption = (
  variants: ProductVariant[],
  selectedVariantId: number | null,
  optionSlug: string,
  optionValue: string,
  locale: string,
): ProductVariant | null => {
  const activeVariants = variants.filter(variant => variant.is_active !== false)
  const selectedVariant = activeVariants.find(variant => variant.id === selectedVariantId)
  if (!selectedVariant) return null

  const dimensions = carbonRimOptionDimensions(activeVariants, locale)
  const optionIndex = dimensions.findIndex(dimension => dimension.slug === optionSlug)
  if (optionIndex < 0) return null

  const chosenDimension = dimensions[optionIndex]
  if (!chosenDimension) return null
  const matchingVariants = activeVariants.filter((variant) => (
    dimensions.slice(0, optionIndex).every(dimension => (
      dimension.valueForVariant(variant) === dimension.valueForVariant(selectedVariant)
    ))
    && chosenDimension.valueForVariant(variant) === optionValue
  ))

  return matchingVariants.find(carbonRimVariantIsPurchasable)
    || matchingVariants[0]
    || null
}

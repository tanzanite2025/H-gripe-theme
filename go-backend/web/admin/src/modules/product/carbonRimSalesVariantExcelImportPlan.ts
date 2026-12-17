import type { CarbonRimSalesVariantExcelImportRow } from '@/api/carbonRimSalesVariantExcelImport'
import type { CarbonRimDedicatedProductVariantForm } from './carbonRimDedicatedProductEditorTypes'
import type { CarbonRimSelectableOptionForm } from './carbonRimDedicatedSpecificationFormValuesAndValidation'

export interface CarbonRimSalesVariantExcelImportPlanRow {
  source: CarbonRimSalesVariantExcelImportRow
  existingIndex: number
  operation: '新增' | '更新'
  errors: string[]
}

export interface CarbonRimSalesVariantExcelImportPlan {
  rows: CarbonRimSalesVariantExcelImportPlanRow[]
  mergedVariants: CarbonRimDedicatedProductVariantForm[]
  finishOptions: CarbonRimSelectableOptionForm[]
  decalOptions: CarbonRimSelectableOptionForm[]
  addedCount: number
  updatedCount: number
  errors: string[]
  warnings: string[]
}

export interface CarbonRimSalesVariantExcelImportPlanInput {
  rows: CarbonRimSalesVariantExcelImportRow[]
  fileErrors: string[]
  variants: CarbonRimDedicatedProductVariantForm[]
  productCurrency: string
  productStatus: string
  canAddVariants: boolean
  finishOptions: CarbonRimSelectableOptionForm[]
  decalOptions: CarbonRimSelectableOptionForm[]
}

export const buildCarbonRimSalesVariantExcelImportPlan = (
  input: CarbonRimSalesVariantExcelImportPlanInput,
): CarbonRimSalesVariantExcelImportPlan => {
  const finishOptions = input.finishOptions.map(option => ({ ...option }))
  const decalOptions = input.decalOptions.map(option => ({ ...option }))
  const currentVariantIndexesBySKU = new Map<string, number>()
  const duplicateCurrentSKUs = new Set<string>()

  input.variants.forEach((variant, index) => {
    const sku = normalizeCarbonRimExcelSKU(variant.sku)
    if (!sku) return
    if (currentVariantIndexesBySKU.has(sku)) duplicateCurrentSKUs.add(sku)
    currentVariantIndexesBySKU.set(sku, index)
  })

  const rows = input.rows.map((source): CarbonRimSalesVariantExcelImportPlanRow => {
    const skuKey = normalizeCarbonRimExcelSKU(source.sku)
    const existingIndex = currentVariantIndexesBySKU.get(skuKey) ?? -1
    const errors = [...source.errors]
    const priceInMinorUnits = Number(source.price) * (10 ** minorUnitsForCurrency(input.productCurrency))
    if (!Number.isSafeInteger(Math.round(priceInMinorUnits)) || Math.abs(priceInMinorUnits - Math.round(priceInMinorUnits)) > 0.000001) {
      errors.push('价格超过当前币种可保存的金额范围或小数位')
    }
    if (input.productStatus !== 'inactive' && Number(source.price) <= 0) {
      errors.push('已启用商品的 SKU 价格必须大于 0')
    }
    if (input.productStatus !== 'inactive' && source.weight_grams <= 0) {
      errors.push('已启用商品的 SKU 重量必须大于 0 克')
    }
    if (source.is_default && !source.is_active) {
      errors.push('默认 SKU 必须同时启用')
    }
    if (existingIndex >= 0 && Number(input.variants[existingIndex]?.id || 0) > 0) {
      const currentHoleCount = Number(input.variants[existingIndex]?.carbon_rim_specification?.spoke_hole_count || 0)
      if (currentHoleCount !== source.spoke_hole_count) {
        errors.push(`已保存 SKU 的孔数固定为 ${currentHoleCount}，导入文件中的 ${source.spoke_hole_count} 孔不能应用`)
      }
      if (duplicateCurrentSKUs.has(skuKey)) errors.push(`当前表单中已有重复的 SKU 编码 ${source.sku}`)
    } else if (existingIndex < 0 && !input.canAddVariants) {
      errors.push('语言副本不能新增 SKU，请到原语言商品中添加')
    }
    return { source, existingIndex, operation: existingIndex >= 0 ? '更新' : '新增', errors }
  })

  const mergedVariants = input.variants.map(cloneCarbonRimVariantForm)
  const canReplaceEmptyPlaceholder = mergedVariants.length === 1 && isEmptyCarbonRimVariantPlaceholder(mergedVariants[0])
  if (canReplaceEmptyPlaceholder) mergedVariants.splice(0, 1)

  const selectedDefaultSKU = input.rows.find(row => row.is_default)?.sku.trim().toLocaleLowerCase('en-US') || ''
  mergedVariants.forEach((variant) => {
    variant.is_default = normalizeCarbonRimExcelSKU(variant.sku) === selectedDefaultSKU
  })

  const addedSKUValues = new Set<string>()
  const finishOptionValues = new Set(finishOptions.map(option => option.value))
  const decalOptionValues = new Set(decalOptions.map(option => option.value))
  const missingFinishImageWarnings = new Set<string>()
  const missingDecalImageWarnings = new Set<string>()
  const warnings: string[] = []
  let addedCount = 0
  let updatedCount = 0

  for (const row of rows) {
    if (row.errors.length) continue
    const source = row.source
    const skuKey = normalizeCarbonRimExcelSKU(source.sku)
    const carbonRimSpecification = {
      spoke_hole_count: source.spoke_hole_count,
      drilling_pattern: source.drilling_pattern,
      finish_code: source.finish_code,
      decal_name: source.decal_name,
      weight_tolerance_grams: source.weight_tolerance_grams,
      erd_mm: source.erd_mm === '' ? null : source.erd_mm,
      erd_measurement_notes: source.erd_measurement_notes,
    }
    const existingVariant = row.existingIndex >= 0 ? input.variants[row.existingIndex] : undefined
    const rowValues: CarbonRimDedicatedProductVariantForm = {
      ...(existingVariant ? cloneCarbonRimVariantForm(existingVariant) : {}),
      id: existingVariant?.id || null,
      sku: source.sku.trim(),
      title: source.title.trim(),
      currency: input.productCurrency,
      price: source.price.trim(),
      stock: source.stock,
      weight_grams: source.weight_grams,
      is_default: source.is_default,
      is_active: source.is_active,
      sort_order: existingVariant ? Number(existingVariant.sort_order || row.existingIndex * 10) : mergedVariants.length * 10,
      shipping_template_ids: existingVariant ? [...(existingVariant.shipping_template_ids || [])] : [],
      carbon_rim_specification: carbonRimSpecification,
    }

    if (existingVariant) {
      mergedVariants[row.existingIndex] = rowValues
      updatedCount++
    } else {
      if (addedSKUValues.has(skuKey)) continue
      addedSKUValues.add(skuKey)
      mergedVariants.push(rowValues)
      addedCount++
      warnings.push(`新增 SKU ${source.sku} 尚未配置线路计费模板`)
    }

    const existingFinishOption = finishOptions.find(option => option.value === source.finish_code)
    if (!finishOptionValues.has(source.finish_code)) {
      finishOptions.push({ value: source.finish_code, label: '', image_url: '', image_media_asset_id: null })
      finishOptionValues.add(source.finish_code)
    }
    if ((!existingFinishOption || !existingFinishOption.image_url.trim()) && !missingFinishImageWarnings.has(source.finish_code)) {
      warnings.push(`涂装“${source.finish_code}”需要关联图片`)
      missingFinishImageWarnings.add(source.finish_code)
    }

    const existingDecalOption = source.decal_name
      ? decalOptions.find(option => option.value === source.decal_name)
      : undefined
    if (source.decal_name && !decalOptionValues.has(source.decal_name)) {
      decalOptions.push({ value: source.decal_name, label: '', image_url: '', image_media_asset_id: null })
      decalOptionValues.add(source.decal_name)
    }
    if (source.decal_name && (!existingDecalOption || !existingDecalOption.image_url.trim()) && !missingDecalImageWarnings.has(source.decal_name)) {
      warnings.push(`水标/LOGO“${source.decal_name}”需要关联图片`)
      missingDecalImageWarnings.add(source.decal_name)
    }
  }

  const errors = [...input.fileErrors]
  for (const row of rows) {
    for (const message of row.errors) errors.push(`Excel 第 ${row.source.row_number} 行：${message}`)
  }

  const importedRowBySKU = new Map(rows.map(row => [normalizeCarbonRimExcelSKU(row.source.sku), row]))
  const seenConfigurations = new Map<string, number>()
  mergedVariants.forEach((variant, index) => {
    const specification = variant.carbon_rim_specification
    const holeCount = Number(specification?.spoke_hole_count || 0)
    const pattern = String(specification?.drilling_pattern || '').trim()
    const finish = String(specification?.finish_code || '').trim()
    const decal = String(specification?.decal_name || '').trim()
    const configurationLabel = [holeCount > 0 ? `${holeCount}H` : '', pattern, finish, decal].filter(Boolean).join(' / ')
    const title = String(variant.title || '').trim() || configurationLabel
    const configurationKey = JSON.stringify([title, configurationLabel])
    const previousIndex = seenConfigurations.get(configurationKey)
    if (previousIndex !== undefined) {
      const importedRow = importedRowBySKU.get(normalizeCarbonRimExcelSKU(variant.sku))
      if (importedRow) {
        const message = `SKU 名称、孔数、孔位布局、涂装和水标组合与第 ${previousIndex + 1} 个当前 SKU 重复`
        if (!importedRow.errors.includes(message)) {
          importedRow.errors.push(message)
          errors.push(`Excel 第 ${importedRow.source.row_number} 行：${message}`)
        }
      } else {
        errors.push(`当前 SKU 第 ${index + 1} 行与第 ${previousIndex + 1} 行的实际销售组合重复`)
      }
    } else {
      seenConfigurations.set(configurationKey, index)
    }
  })

  if (mergedVariants.filter(variant => variant.is_default).length !== 1) {
    errors.push('应用结果中必须且只能有一个默认 SKU')
  }
  if (!mergedVariants.some(variant => variant.is_active !== false)) {
    errors.push('应用结果中至少需要一个启用的 SKU')
  }

  return {
    rows,
    mergedVariants,
    finishOptions,
    decalOptions,
    addedCount,
    updatedCount,
    errors: [...new Set(errors)],
    warnings: [...new Set(warnings)],
  }
}

function normalizeCarbonRimExcelSKU(value?: string): string {
  return String(value || '').trim().toLocaleLowerCase('en-US')
}

function cloneCarbonRimVariantForm(variant: CarbonRimDedicatedProductVariantForm): CarbonRimDedicatedProductVariantForm {
  return {
    ...variant,
    shipping_template_ids: [...(variant.shipping_template_ids || [])],
    carbon_rim_specification: variant.carbon_rim_specification
      ? { ...variant.carbon_rim_specification }
      : undefined,
  }
}

function isEmptyCarbonRimVariantPlaceholder(variant?: CarbonRimDedicatedProductVariantForm): boolean {
  if (!variant || variant.id || String(variant.sku || '').trim() || String(variant.title || '').trim()) return false
  const specification = variant.carbon_rim_specification
  return !Number(specification?.spoke_hole_count || 0)
    && !String(specification?.drilling_pattern || '').trim()
    && !String(specification?.finish_code || '').trim()
    && !String(specification?.decal_name || '').trim()
    && Number(variant.stock || 0) === 0
    && Number(variant.weight_grams || 0) === 0
    && Number(variant.price || 0) === 0
}

function minorUnitsForCurrency(currency: string): number {
  try {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: String(currency || 'USD').toUpperCase(),
    }).resolvedOptions().maximumFractionDigits
  } catch {
    return 2
  }
}

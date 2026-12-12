import axios from '@/utils/axios'
import {
  readApiBody,
  requireApiArray,
  requireApiNumberField,
  requireApiObject,
  requireApiObjectField,
  unwrapApiPayload,
} from '@/utils/apiResponse'

const carbonRimSalesVariantExcelTemplatePath = '/api/admin/products/carbon-rim-sales-variant-template'

export interface CarbonRimSalesVariantExcelImportRow {
  row_number: number
  sku: string
  title: string
  price: string
  stock: number
  weight_grams: number
  is_default: boolean
  is_active: boolean
  spoke_hole_count: number
  drilling_pattern: string
  finish_code: string
  decal_name: string
  weight_tolerance_grams: string
  erd_mm: string
  erd_measurement_notes: string
  errors: string[]
}

export interface CarbonRimSalesVariantExcelImportPreview {
  rows: CarbonRimSalesVariantExcelImportRow[]
  errors: string[]
  maximum_rows: number
}

const requireCarbonRimSalesVariantExcelTemplateBlob = (value: unknown): Blob => {
  if (!(value instanceof Blob) || value.size === 0) {
    throw new Error('车圈 SKU 模板接口没有返回有效的 Excel 文件')
  }
  return value
}

export const carbonRimSalesVariantExcelImportApi = {
  async downloadTemplate(): Promise<Blob> {
    const response = await axios.get(carbonRimSalesVariantExcelTemplatePath, {
      responseType: 'blob',
      suppressGlobalErrorToast: true,
    })
    return requireCarbonRimSalesVariantExcelTemplateBlob(readApiBody(response, carbonRimSalesVariantExcelTemplatePath))
  },

  async previewFile(file: File): Promise<CarbonRimSalesVariantExcelImportPreview> {
    const path = `${carbonRimSalesVariantExcelTemplatePath}/preview`
    const formData = new FormData()
    formData.append('file', file)
    const payload = requireApiObject(unwrapApiPayload(await axios.post(path, formData, { suppressGlobalErrorToast: true }), path), path)
    const preview = requireApiObjectField<CarbonRimSalesVariantExcelImportPreview>(payload, 'preview', path)
    requireApiArray(preview.rows, path, 'field "preview.rows"')
    requireApiArray(preview.errors, path, 'field "preview.errors"')
    requireApiNumberField(preview, 'maximum_rows', path)
    return preview
  },
}

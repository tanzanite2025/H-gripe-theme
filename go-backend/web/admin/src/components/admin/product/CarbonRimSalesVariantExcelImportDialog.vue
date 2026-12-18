<template>
  <div>
    <Button type="button" variant="outline" size="sm" :disabled="engineeringFactsLocked" @click="dialogOpen = true">
      <FileSpreadsheet class="size-3.5" />
      {{ t('productManagement.editor.carbonRimExcel.openButton') }}
    </Button>

    <Dialog v-model:open="dialogOpen">
      <DialogContent size="xl" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
        <DialogHeader>
        <DialogTitle>{{ t('productManagement.editor.carbonRimExcel.title') }}</DialogTitle>
          <DialogDescription>
            {{ t('productManagement.editor.carbonRimExcel.description') }}
          </DialogDescription>
        </DialogHeader>

        <div class="grid gap-3 rounded-lg border bg-muted/20 p-4 sm:grid-cols-2">
          <div>
            <h3 class="font-semibold">{{ t('productManagement.editor.carbonRimExcel.downloadTitle') }}</h3>
            <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
              {{ t('productManagement.editor.carbonRimExcel.downloadDescription') }}
            </p>
            <Button type="button" variant="outline" class="mt-3" :disabled="downloadingTemplate" @click="downloadTemplate">
              <LoaderCircle v-if="downloadingTemplate" class="size-3.5 animate-spin" />
              <Download v-else class="size-3.5" />
              {{ t('productManagement.editor.carbonRimExcel.downloadButton') }}
            </Button>
          </div>
          <div>
            <h3 class="font-semibold">{{ t('productManagement.editor.carbonRimExcel.chooseFileTitle') }}</h3>
            <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
              {{ t('productManagement.editor.carbonRimExcel.chooseFileDescription', { maximumRows }) }}
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <Button type="button" variant="outline" :disabled="previewing" @click="openFilePicker">
                <Upload v-if="!previewing" class="size-3.5" />
                <LoaderCircle v-else class="size-3.5 animate-spin" />
                {{ selectedFile?.name || t('productManagement.editor.carbonRimExcel.chooseFile') }}
              </Button>
              <Button v-if="selectedFile" type="button" :disabled="previewing" @click="previewSelectedFile">
                {{ previewing ? t('productManagement.editor.carbonRimExcel.parsing') : t('productManagement.editor.carbonRimExcel.parsePreview') }}
              </Button>
            </div>
            <input
              ref="fileInput"
              type="file"
              accept=".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
              class="sr-only"
              :disabled="previewing"
              @change="selectExcelFile"
            />
          </div>
        </div>

        <div class="space-y-2 text-[14px] leading-5 text-muted-foreground">
          <p>{{ t('productManagement.editor.carbonRimExcel.instructionDefaultsAndPatterns') }}</p>
          <p>{{ t('productManagement.editor.carbonRimExcel.instructionOptionsAndSavedSkus') }}</p>
          <p v-if="!canAddVariants" class="font-medium text-amber-700">{{ t('productManagement.editor.carbonRimExcel.translationCopyRestriction') }}</p>
        </div>

        <p v-if="previewError" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">{{ previewError }}</p>

        <section v-if="preview" class="space-y-3" :aria-label="t('productManagement.editor.carbonRimExcel.previewLabel')">
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm">
            <span>{{ t('productManagement.editor.carbonRimExcel.previewSummary', { rows: preview.rows.length, added: importPlan.addedCount, updated: importPlan.updatedCount }) }}</span>
            <span v-if="importPlan.warnings.length" class="text-amber-700">{{ t('productManagement.editor.carbonRimExcel.warningCount', { count: importPlan.warnings.length }) }}</span>
            <span v-else-if="importPlan.errors.length === 0" class="font-medium text-emerald-700">{{ t('productManagement.editor.carbonRimExcel.validationPassed') }}</span>
          </div>

          <ul v-if="importPlan.errors.length" class="space-y-1 rounded-lg border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive">
            <li v-for="(error, index) in importPlan.errors" :key="`${index}-${error}`">{{ translateCarbonRimExcelImportMessage(error) }}</li>
          </ul>

          <ul v-if="importPlan.warnings.length" class="space-y-1 rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-sm text-amber-800">
            <li v-for="warning in importPlan.warnings" :key="warning">{{ translateCarbonRimExcelImportMessage(warning) }}</li>
          </ul>

          <div class="max-h-[38dvh] overflow-auto rounded-lg border">
            <table class="w-full min-w-[1040px] text-left text-[14px]">
              <thead class="sticky top-0 bg-muted text-xs">
                <tr>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimExcel.columns.row') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimExcel.columns.operation') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.sku') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.skuName') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.default') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.enabled') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimVariantSpecification.spokeHoleCount') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimVariantSpecification.drillingPattern') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimExcel.columns.finish') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimVariantSpecification.decal') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.price') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.variantTable.stock') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimExcel.columns.weight') }}</th>
                  <th class="p-2">{{ t('productManagement.editor.carbonRimExcel.columns.validation') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in importPlan.rows" :key="row.source.row_number" class="border-t align-top">
                  <td class="whitespace-nowrap p-2 tabular-nums">{{ row.source.row_number }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.operation === '新增' ? t('productManagement.editor.carbonRimExcel.createOperation') : t('productManagement.editor.carbonRimExcel.updateOperation') }}</td>
                  <td class="p-2 font-mono">{{ row.source.sku }}</td>
                  <td class="p-2">{{ row.source.title || '—' }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.source.is_default ? t('productManagement.editor.carbonRimSpecification.yes') : t('productManagement.editor.carbonRimSpecification.no') }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.source.is_active ? t('productManagement.editor.carbonRimSpecification.yes') : t('productManagement.editor.carbonRimSpecification.no') }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.spoke_hole_count }}</td>
                  <td class="p-2">{{ row.source.drilling_pattern }}</td>
                  <td class="p-2">{{ row.source.finish_code }}</td>
                  <td class="p-2">{{ row.source.decal_name || t('productManagement.editor.carbonRimOption.noDecal') }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.price }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.stock }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.weight_grams }} g</td>
                  <td class="min-w-64 p-2">
                    <ul v-if="row.errors.length" class="space-y-1 text-destructive">
                      <li v-for="error in row.errors" :key="error">{{ translateCarbonRimExcelImportMessage(error) }}</li>
                    </ul>
                    <span v-else class="text-emerald-700">{{ t('productManagement.editor.carbonRimExcel.rowPassed') }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" @click="dialogOpen = false">{{ t('productManagement.editor.carbonRimExcel.close') }}</Button>
          <Button type="button" :disabled="!preview || importPlan.errors.length > 0 || previewing || engineeringFactsLocked" @click="applyImportToEditor">
            {{ t('productManagement.editor.carbonRimExcel.applyToForm') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Download, FileSpreadsheet, LoaderCircle, Upload } from '@lucide/vue'
import { toast } from 'vue-sonner'
import {
  carbonRimSalesVariantExcelImportApi,
  type CarbonRimSalesVariantExcelImportPreview,
} from '@/api/carbonRimSalesVariantExcelImport'
import { buildCarbonRimSalesVariantExcelImportPlan } from '@/modules/product/carbonRimSalesVariantExcelImportPlan'
import type { CarbonRimDedicatedProductVariantForm } from '@/modules/product/carbonRimDedicatedProductEditorTypes'
import type { CarbonRimSelectableOptionForm } from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { useAdminI18n } from '@/i18n'

const props = withDefaults(defineProps<{
  productCurrency: string
  productStatus: string
  canAddVariants?: boolean
  variants: CarbonRimDedicatedProductVariantForm[]
  finishOptions: CarbonRimSelectableOptionForm[]
  decalOptions: CarbonRimSelectableOptionForm[]
  engineeringFactsLocked?: boolean
}>(), {
  canAddVariants: true,
  engineeringFactsLocked: false,
})
const { t } = useAdminI18n()

const emit = defineEmits<{
  (event: 'apply', payload: {
    variants: CarbonRimDedicatedProductVariantForm[]
    finishOptions: CarbonRimSelectableOptionForm[]
    decalOptions: CarbonRimSelectableOptionForm[]
  }): void
}>()

const dialogOpen = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const selectedFile = ref<File | null>(null)
const preview = ref<CarbonRimSalesVariantExcelImportPreview | null>(null)
const previewError = ref('')
const previewing = ref(false)
const downloadingTemplate = ref(false)
const maximumRows = computed(() => preview.value?.maximum_rows || 5000)

const importPlan = computed(() => buildCarbonRimSalesVariantExcelImportPlan({
  rows: preview.value?.rows || [],
  fileErrors: preview.value?.errors || [],
  variants: props.variants,
  productCurrency: props.productCurrency,
  productStatus: props.productStatus,
  canAddVariants: props.canAddVariants,
  finishOptions: props.finishOptions,
  decalOptions: props.decalOptions,
}))

const translateCarbonRimExcelImportMessage = (message: string): string => {
  const rowError = message.match(/^Excel 第 (\d+) 行：(.+)$/)
  if (rowError) {
    return t('productManagement.editor.carbonRimExcel.errors.rowError', {
      row: rowError[1],
      message: translateCarbonRimExcelImportMessage(rowError[2]),
    })
  }

  const translatedErrorKey = resolveCarbonRimExcelImportErrorKey(message)
  if (translatedErrorKey) return t(`productManagement.editor.carbonRimExcel.errors.${translatedErrorKey}`)

  const holeCountError = message.match(/^已保存 SKU 的孔数固定为 (\d+)，导入文件中的 (\d+) 孔不能应用$/)
  if (holeCountError) {
    return t('productManagement.editor.carbonRimExcel.errors.savedHoleCount', {
      current: holeCountError[1],
      imported: holeCountError[2],
    })
  }

  const duplicateSkuError = message.match(/^当前表单中已有重复的 SKU 编码 (.+)$/)
  if (duplicateSkuError) {
    return t('productManagement.editor.carbonRimExcel.errors.duplicateSku', { sku: duplicateSkuError[1] })
  }

  const repeatedFileSkuError = message.match(/^SKU 与第 (\d+) 行重复$/)
  if (repeatedFileSkuError) {
    return t('productManagement.editor.carbonRimExcel.errors.repeatedFileSku', { row: repeatedFileSkuError[1] })
  }

  const duplicateConfigurationError = message.match(/^SKU 名称、孔数、孔位布局、涂装和水标组合与第 (\d+) 个当前 SKU 重复$/)
  if (duplicateConfigurationError) {
    return t('productManagement.editor.carbonRimExcel.errors.duplicateConfiguration', { number: duplicateConfigurationError[1] })
  }

  const duplicateCurrentConfigurationError = message.match(/^当前 SKU 第 (\d+) 行与第 (\d+) 行的实际销售组合重复$/)
  if (duplicateCurrentConfigurationError) {
    return t('productManagement.editor.carbonRimExcel.errors.duplicateCurrentConfiguration', {
      current: duplicateCurrentConfigurationError[1],
      previous: duplicateCurrentConfigurationError[2],
    })
  }

  const addedSkuWarning = message.match(/^新增 SKU (.+) 尚未配置线路计费模板$/)
  if (addedSkuWarning) {
    return t('productManagement.editor.carbonRimExcel.warnings.missingShippingTemplate', { sku: addedSkuWarning[1] })
  }

  const finishImageWarning = message.match(/^涂装“(.+)”需要关联图片$/)
  if (finishImageWarning) {
    return t('productManagement.editor.carbonRimExcel.warnings.finishImage', { finish: finishImageWarning[1] })
  }

  const decalImageWarning = message.match(/^水标\/LOGO“(.+)”需要关联图片$/)
  if (decalImageWarning) {
    return t('productManagement.editor.carbonRimExcel.warnings.decalImage', { decal: decalImageWarning[1] })
  }

  const fieldError = message.match(/^([^：]+)：(.+)$/)
  if (fieldError) {
    return translateCarbonRimExcelFieldError(fieldError[1], fieldError[2])
  }

  const headerError = message.match(/^第 (\d+) 列表头应为“(.+)”，请使用原始模板$/)
  if (headerError) {
    return t('productManagement.editor.carbonRimExcel.errors.headerMismatch', {
      column: headerError[1],
      header: translateCarbonRimExcelHeader(headerError[2]),
    })
  }

  return message
}

const resolveCarbonRimExcelImportErrorKey = (message: string): string => {
  const exactErrors: Record<string, string> = {
    '价格超过当前币种可保存的金额范围或小数位': 'priceOutOfRange',
    '已启用商品的 SKU 价格必须大于 0': 'activePriceRequired',
    '已启用商品的 SKU 重量必须大于 0 克': 'activeWeightRequired',
    '默认 SKU 必须同时启用': 'defaultMustBeActive',
    '语言副本不能新增 SKU，请到原语言商品中添加': 'translationCopyCannotAdd',
    '应用结果中必须且只能有一个默认 SKU': 'singleDefaultRequired',
    '应用结果中至少需要一个启用的 SKU': 'atLeastOneActive',
    '模板之外的列包含数据，请检查文件列数': 'extraColumns',
    '默认SKU 列必须且只能有一行填写“是”': 'singleDefaultRequired',
    '表头列数不正确，请使用车圈 SKU 模板，不要删除、增加或调换列': 'headerCount',
    'Excel file contains no SKU rows': 'noSkuRows',
    'cannot open Excel workbook': 'invalidWorkbook',
    '车圈 SKU Excel 模板生成失败': 'templateGenerationFailed',
    '车圈 SKU 模板接口没有返回有效的 Excel 文件': 'invalidTemplateResponse',
    'Excel 上传请求超过 11 MB': 'requestTooLarge',
    '请选择车圈 SKU Excel 文件': 'fileRequired',
    '只支持 .xlsx 格式的车圈 SKU 模板': 'xlsxOnly',
    'Excel 文件必须大于 0 且不超过 10 MB': 'fileSizeLimit',
    '无法读取 Excel 文件': 'invalidWorkbook',
  }
  if (exactErrors[message]) return exactErrors[message]
  if (message.startsWith('cannot open Excel workbook:')) return 'invalidWorkbook'
  if (message.startsWith('Excel file contains more than ')) return 'tooManyRows'
  if (message.startsWith('row ') && message.endsWith(' is outside the supported template range')) return 'rowOutsideRange'
  if (message.startsWith('cannot read worksheet ')) return 'cannotReadWorksheet'
  if (message.startsWith('worksheet ') && message.endsWith(' is empty')) return 'emptyWorksheet'
  return ''
}

const translateCarbonRimExcelFieldError = (field: string, detail: string): string => {
  const fieldKeys: Record<string, string> = {
    'SKU': 'sku', 'SKU名称': 'skuName', '价格': 'price', '库存': 'inventory', '车圈重量': 'rimWeight',
    '默认SKU': 'defaultSku', '启用': 'enabled', '孔数': 'spokeHoleCount', '孔位布局': 'drillingPattern',
    '涂装代码': 'finishCode', '水标/LOGO名称': 'decalName', '重量公差': 'weightTolerance',
    'ERD': 'erd', 'ERD测量约定': 'erdMeasurementNotes',
  }
  const detailKeys: Record<string, string> = {
    '不能为空': 'required',
    '不能超过 120 个字符': 'skuLength',
    '不能超过 160 个字符': 'skuNameLength',
    '必须为 1 到 128 之间的整数': 'holeCountRange',
    '只接受 uniform、paired、2-to-1 或 g3': 'drillingPatternValue',
    '使用小写字母、数字和短横线，最多 80 个字符': 'finishCodeFormat',
    '不能超过 120 字节': 'decalLength',
    '填写时必须大于 0': 'erdPositive',
    '填写 ERD 时必填': 'erdNotesRequired',
    '不能超过 1000 字节': 'erdNotesLength',
    '必须为非负整数': 'nonNegativeInteger',
    '请选择是或否': 'chooseYesOrNo',
    '只接受是或否': 'yesOrNoValue',
    '必须为非负数': 'nonNegativeNumber',
  }
  const fieldKey = fieldKeys[field]
  const detailKey = detailKeys[detail]
  if (!fieldKey || !detailKey) return `${field}：${detail}`
  return t('productManagement.editor.carbonRimExcel.errors.fieldError', {
    field: t(`productManagement.editor.carbonRimExcel.fields.${fieldKey}`),
    message: t(`productManagement.editor.carbonRimExcel.errors.${detailKey}`),
  })
}

const translateCarbonRimExcelHeader = (header: string): string => {
  const headers: Record<string, string> = {
    'SKU': 'sku', 'SKU名称': 'skuName', '价格': 'price', '库存': 'inventory', '车圈重量(g)': 'rimWeight',
    '默认SKU': 'defaultSku', '启用': 'enabled', '孔数': 'spokeHoleCount', '孔位布局': 'drillingPattern',
    '涂装代码': 'finishCode', '水标/LOGO名称': 'decalName', '重量公差(g)': 'weightTolerance',
    'ERD(mm)': 'erd', 'ERD测量约定': 'erdMeasurementNotes',
  }
  const key = headers[header]
  return key ? t(`productManagement.editor.carbonRimExcel.fields.${key}`) : header
}

async function downloadTemplate(): Promise<void> {
  downloadingTemplate.value = true
  try {
    const blob = await carbonRimSalesVariantExcelImportApi.downloadTemplate()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'carbon-rim-sales-sku-template.xlsx'
    link.click()
    window.setTimeout(() => URL.revokeObjectURL(url), 0)
  } catch (error) {
    const message = await readErrorMessage(error, t('productManagement.editor.carbonRimExcel.templateDownloadFailed'))
    toast.error(translateCarbonRimExcelImportMessage(message))
  } finally {
    downloadingTemplate.value = false
  }
}

function openFilePicker(): void {
  fileInput.value?.click()
}

function selectExcelFile(event: Event): void {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] || null
  input.value = ''
  selectedFile.value = file
  preview.value = null
  previewError.value = ''
}

async function previewSelectedFile(): Promise<void> {
  if (!selectedFile.value) return
  previewing.value = true
  preview.value = null
  previewError.value = ''
  try {
    preview.value = await carbonRimSalesVariantExcelImportApi.previewFile(selectedFile.value)
  } catch (error) {
    const message = await readErrorMessage(error, t('productManagement.editor.carbonRimExcel.previewFailed'))
    previewError.value = translateCarbonRimExcelImportMessage(message)
  } finally {
    previewing.value = false
  }
}

function applyImportToEditor(): void {
  if (!preview.value || importPlan.value.errors.length > 0) return
  emit('apply', {
    variants: importPlan.value.mergedVariants,
    finishOptions: importPlan.value.finishOptions,
    decalOptions: importPlan.value.decalOptions,
  })
  toast.success(t('productManagement.editor.carbonRimExcel.appliedToast', {
    added: importPlan.value.addedCount,
    updated: importPlan.value.updatedCount,
  }))
  dialogOpen.value = false
}

async function readErrorMessage(error: unknown, fallback: string): Promise<string> {
  const responseError = (error as { response?: { data?: { error?: unknown } } })?.response?.data?.error
  return typeof responseError === 'string' && responseError.trim()
    ? responseError
    : await readBlobErrorMessage(error) || readSpecificErrorMessage(error) || fallback
}

async function readBlobErrorMessage(error: unknown): Promise<string> {
  const responseData = (error as { response?: { data?: unknown } })?.response?.data
  if (!(responseData instanceof Blob)) return ''
  try {
    const payload = JSON.parse(await responseData.text()) as { error?: unknown; message?: unknown }
    if (typeof payload.error === 'string' && payload.error.trim()) return payload.error
    if (typeof payload.message === 'string' && payload.message.trim()) return payload.message
  } catch {
    return ''
  }
  return ''
}

function readSpecificErrorMessage(error: unknown): string {
  const message = error instanceof Error ? error.message.trim() : ''
  return message && !/^request failed with status code \d+$/i.test(message) ? message : ''
}
</script>

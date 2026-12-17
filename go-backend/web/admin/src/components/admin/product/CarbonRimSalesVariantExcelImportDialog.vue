<template>
  <div>
    <Button type="button" variant="outline" size="sm" :disabled="engineeringFactsLocked" @click="dialogOpen = true">
      <FileSpreadsheet class="size-3.5" />
      Excel 导入 SKU
    </Button>

    <Dialog v-model:open="dialogOpen">
      <DialogContent size="xl" class="max-h-[90dvh] overflow-y-auto" @open-auto-focus.prevent>
        <DialogHeader>
          <DialogTitle>车圈 SKU Excel 导入</DialogTitle>
          <DialogDescription>
            每行对应一条真实 SKU。导入只更新当前编辑表单，核对后仍需保存商品。
          </DialogDescription>
        </DialogHeader>

        <div class="grid gap-3 rounded-lg border bg-muted/20 p-4 sm:grid-cols-2">
          <div>
            <h3 class="font-semibold">下载专用模板</h3>
            <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
              模板包含字段说明和下拉值。线路模板、SKU 图片和成本不在文件中。
            </p>
            <Button type="button" variant="outline" class="mt-3" :disabled="downloadingTemplate" @click="downloadTemplate">
              <LoaderCircle v-if="downloadingTemplate" class="size-3.5 animate-spin" />
              <Download v-else class="size-3.5" />
              下载 Excel 模板
            </Button>
          </div>
          <div>
            <h3 class="font-semibold">选择并预览文件</h3>
            <p class="mt-1 text-[14px] leading-5 text-muted-foreground">
              最多 {{ maximumRows }} 行、10 MB。重复 SKU 会按编码更新，文件中未列出的现有 SKU 会保留。
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <Button type="button" variant="outline" :disabled="previewing" @click="openFilePicker">
                <Upload v-if="!previewing" class="size-3.5" />
                <LoaderCircle v-else class="size-3.5 animate-spin" />
                {{ selectedFile?.name || '选择 .xlsx 文件' }}
              </Button>
              <Button v-if="selectedFile" type="button" :disabled="previewing" @click="previewSelectedFile">
                {{ previewing ? '正在解析' : '解析并预览' }}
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
          <p>每个文件必须且只能指定一个默认 SKU。孔位布局使用 uniform、paired、2-to-1 或 g3。</p>
          <p>已保存 SKU 的孔数不能修改。导入的新涂装或水标会加入选项目录，保存启用商品前还需在选项弹窗为它们关联图片。</p>
          <p v-if="!canAddVariants" class="font-medium text-amber-700">当前是语言副本，只能更新已有 SKU，不能通过导入新增 SKU。</p>
        </div>

        <p v-if="previewError" role="alert" class="rounded-lg border border-destructive/40 p-3 text-sm text-destructive">{{ previewError }}</p>

        <section v-if="preview" class="space-y-3" aria-label="Excel 导入预览">
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm">
            <span>共 {{ preview.rows.length }} 行，新增 {{ importPlan.addedCount }}，更新 {{ importPlan.updatedCount }}</span>
            <span v-if="importPlan.warnings.length" class="text-amber-700">有 {{ importPlan.warnings.length }} 项导入后需补充</span>
            <span v-else-if="importPlan.errors.length === 0" class="font-medium text-emerald-700">校验通过</span>
          </div>

          <ul v-if="importPlan.errors.length" class="space-y-1 rounded-lg border border-destructive/40 bg-destructive/5 p-3 text-sm text-destructive">
            <li v-for="(error, index) in importPlan.errors" :key="`${index}-${error}`">{{ error }}</li>
          </ul>

          <ul v-if="importPlan.warnings.length" class="space-y-1 rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-sm text-amber-800">
            <li v-for="warning in importPlan.warnings" :key="warning">{{ warning }}</li>
          </ul>

          <div class="max-h-[38dvh] overflow-auto rounded-lg border">
            <table class="w-full min-w-[1040px] text-left text-[14px]">
              <thead class="sticky top-0 bg-muted text-xs">
                <tr>
                  <th class="p-2">Excel 行</th>
                  <th class="p-2">处理</th>
                  <th class="p-2">SKU</th>
                  <th class="p-2">SKU 名称</th>
                  <th class="p-2">默认</th>
                  <th class="p-2">启用</th>
                  <th class="p-2">孔数</th>
                  <th class="p-2">孔位布局</th>
                  <th class="p-2">涂装</th>
                  <th class="p-2">水标/LOGO</th>
                  <th class="p-2">价格</th>
                  <th class="p-2">库存</th>
                  <th class="p-2">重量</th>
                  <th class="p-2">校验</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in importPlan.rows" :key="row.source.row_number" class="border-t align-top">
                  <td class="whitespace-nowrap p-2 tabular-nums">{{ row.source.row_number }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.operation }}</td>
                  <td class="p-2 font-mono">{{ row.source.sku }}</td>
                  <td class="p-2">{{ row.source.title || '—' }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.source.is_default ? '是' : '否' }}</td>
                  <td class="whitespace-nowrap p-2">{{ row.source.is_active ? '是' : '否' }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.spoke_hole_count }}</td>
                  <td class="p-2">{{ row.source.drilling_pattern }}</td>
                  <td class="p-2">{{ row.source.finish_code }}</td>
                  <td class="p-2">{{ row.source.decal_name || '无水标' }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.price }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.stock }}</td>
                  <td class="p-2 tabular-nums">{{ row.source.weight_grams }} g</td>
                  <td class="min-w-64 p-2">
                    <ul v-if="row.errors.length" class="space-y-1 text-destructive">
                      <li v-for="error in row.errors" :key="error">{{ error }}</li>
                    </ul>
                    <span v-else class="text-emerald-700">通过</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <DialogFooter>
          <Button type="button" variant="outline" @click="dialogOpen = false">关闭</Button>
          <Button type="button" :disabled="!preview || importPlan.errors.length > 0 || previewing || engineeringFactsLocked" @click="applyImportToEditor">
            应用到当前表单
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
    toast.error(await readErrorMessage(error, '车圈 SKU 模板下载失败'))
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
    previewError.value = await readErrorMessage(error, 'Excel 解析失败，请检查文件和表头后重试')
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
  toast.success('已将 ' + importPlan.value.addedCount + ' 条新 SKU 和 ' + importPlan.value.updatedCount + ' 条更新填入表单')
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

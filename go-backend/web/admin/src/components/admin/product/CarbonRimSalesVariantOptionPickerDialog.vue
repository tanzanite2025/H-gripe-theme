<template>
  <div class="min-w-0">
    <Button
      type="button"
      variant="outline"
      class="h-10 w-full justify-between gap-2 px-3 text-left"
      :disabled="disabled"
      :aria-label="`${optionTitle}，${selectedOptionLabel || '点击选择'}`"
      @click="dialogOpen = true"
    >
      <span class="flex min-w-0 items-center gap-2">
        <img
          v-if="selectedOption?.image_url"
          :src="selectedOption.image_url"
          :alt="selectedOptionLabel"
          class="size-8 shrink-0 rounded border object-cover"
        />
        <span v-else class="flex size-8 shrink-0 items-center justify-center rounded border bg-muted text-[14px] text-muted-foreground">
          <ImageIcon class="size-4" />
        </span>
        <span class="truncate">{{ selectedOptionLabel || (kind === 'decal' && !currentValue ? '无水标' : '点击选择') }}</span>
      </span>
      <span class="shrink-0 text-[14px] font-medium text-primary">选择 / 编辑</span>
    </Button>

    <Dialog v-model:open="dialogOpen">
      <DialogContent size="lg" class="max-h-[88dvh] overflow-y-auto" @open-auto-focus.prevent>
        <DialogHeader>
          <DialogTitle>{{ optionTitle }}</DialogTitle>
          <DialogDescription>
            选择已有图片选项，或在此新增、编辑选项名称和图片。商品启用前每个选项都需要有图。
          </DialogDescription>
        </DialogHeader>

        <div v-if="kind === 'decal'" class="rounded-lg border bg-muted/20 p-3">
          <Button type="button" variant="outline" class="w-full justify-start" :disabled="disabled || isUploadingOptionImage" @click="selectOption('')">
            无水标
            <span v-if="!currentValue" class="ml-auto text-[14px] text-primary">当前选择</span>
          </Button>
        </div>

        <div v-if="options.length" class="grid gap-3 sm:grid-cols-2">
          <article
            v-for="(option, index) in options"
            :key="`${option.value}-${index}`"
            class="min-w-0 rounded-xl border bg-background p-3"
            :class="option.value === currentValue ? 'border-primary ring-1 ring-primary/30' : 'border-border'"
          >
            <button
              type="button"
              class="flex w-full min-w-0 items-center gap-3 text-left"
              :disabled="disabled || isUploadingOptionImage"
              :aria-pressed="option.value === currentValue"
              @click="selectOption(option.value)"
            >
              <img v-if="option.image_url" :src="option.image_url" :alt="optionLabel(option)" class="size-14 shrink-0 rounded-lg border object-cover" />
              <span v-else class="flex size-14 shrink-0 items-center justify-center rounded-lg border bg-amber-500/10 text-[14px] font-semibold text-amber-700">需选图</span>
              <span class="min-w-0 flex-1">
                <span class="block break-words font-semibold">{{ optionLabel(option) }}</span>
                <span class="mt-0.5 block break-all text-[14px] text-muted-foreground">{{ option.value }}</span>
              </span>
              <Check v-if="option.value === currentValue" class="size-4 shrink-0 text-primary" aria-hidden="true" />
            </button>
            <div class="mt-3 flex justify-end gap-2 border-t pt-2">
              <Button type="button" variant="ghost" size="sm" :disabled="disabled || isUploadingOptionImage" @click="beginEditOption(index)">
                <Pencil class="size-3.5" />
                编辑
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                :disabled="disabled || isUploadingOptionImage || isOptionUsed(option.value)"
                :title="isOptionUsed(option.value) ? '此选项仍被 SKU 使用，先为这些 SKU 选择其他选项' : '删除选项'"
                @click="removeOption(index)"
              >
                <Trash2 class="size-3.5" />
                删除
              </Button>
            </div>
          </article>
        </div>
        <p v-else class="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
          还没有{{ optionTitle }}。点击下方按钮新增选项和图片。
        </p>

        <Button v-if="editingOptionIndex === null" type="button" variant="outline" class="w-full" :disabled="disabled || isUploadingOptionImage" @click="beginAddOption">
          <Plus class="size-3.5" />
          新增{{ optionTitle }}
        </Button>

        <section v-if="editingOptionIndex !== null" class="space-y-3 rounded-xl border bg-muted/10 p-4" aria-label="编辑选项">
          <h3 class="font-semibold">{{ editingOptionIndex < 0 ? `新增${optionTitle}` : `编辑${optionTitle}` }}</h3>
          <AdminFormField :label="kind === 'finish' ? '涂装代码' : '水标名称'" required>
            <Input
              v-model="optionDraft.value"
              :disabled="editingValueIsInUse"
              :maxlength="kind === 'finish' ? 80 : 120"
              :placeholder="kind === 'finish' ? '例如 ud-matte' : '例如 诺贝尔黑'"
            />
            <p v-if="editingValueIsInUse" class="mt-1 text-[14px] leading-5 text-muted-foreground">
              该值已被 SKU 使用。可编辑显示名称和图片；需要更换代码时请先新增选项并调整 SKU。
            </p>
          </AdminFormField>
          <AdminFormField label="前台显示名称">
            <Input v-model="optionDraft.label" maxlength="240" placeholder="可留空，前台按涂装代码或水标名称显示" />
          </AdminFormField>
          <div class="space-y-1">
            <span class="text-sm font-semibold leading-5 text-foreground">选项图片</span>
            <div class="flex flex-wrap items-center gap-2">
              <img v-if="optionDraft.image_url" :src="optionDraft.image_url" :alt="optionDraft.label || optionDraft.value" class="size-14 rounded-lg border object-cover" />
              <span v-else class="flex size-14 items-center justify-center rounded-lg border bg-amber-500/10 text-[14px] font-semibold text-amber-700">需选图</span>
              <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="openOptionImageUploadPicker">
                <LoaderCircle v-if="isUploadingOptionImage" class="size-3.5 animate-spin" />
                <ImagePlus v-else class="size-3.5" />
                {{ isUploadingOptionImage ? '正在上传' : '本地上传图片' }}
              </Button>
              <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="imagePickerOpen = true">从媒体库选择</Button>
              <Button v-if="optionDraft.image_url" type="button" variant="ghost" :disabled="disabled || isUploadingOptionImage" @click="clearOptionDraftImage">清除图片</Button>
            </div>
            <UploadSpecHint code="product_variant_swatch" />
            <input
              ref="optionImageUploadInput"
              type="file"
              class="sr-only"
              :accept="uploadSpecAccept('product_variant_swatch')"
              :disabled="disabled || isUploadingOptionImage"
              @change="uploadOptionImageFromLocalFile"
            />
          </div>
          <p v-if="editorError" role="alert" class="text-[14px] font-medium text-destructive">{{ editorError }}</p>
          <div class="flex justify-end gap-2">
            <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="cancelEditing">取消</Button>
            <Button type="button" :disabled="disabled || isUploadingOptionImage" @click="saveOption">保存选项</Button>
          </div>
        </section>
      </DialogContent>
    </Dialog>

    <MediaAssetPickerDialog
      v-model:open="imagePickerOpen"
      media-type="image"
      :selected-urls="options.map(option => option.image_url).filter(Boolean)"
      @select="applySelectedImage"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { Check, Image as ImageIcon, ImagePlus, LoaderCircle, Pencil, Plus, Trash2 } from '@lucide/vue'
import { toast } from 'vue-sonner'
import mediaApi from '@/api/media'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import MediaAssetPickerDialog from '@/components/admin/media/MediaAssetPickerDialog.vue'
import UploadSpecHint from '@/components/admin/UploadSpecHint.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { uploadSpecAccept, validateUploadFile } from '@/lib/uploadSpecs'
import type { MediaAsset } from '@/api/media'
import type {
  CarbonRimSelectableOptionForm,
  CarbonRimVariantSpecificationForm,
} from '@/modules/product/carbonRimDedicatedSpecificationFormValuesAndValidation'

type CarbonRimOptionKind = 'finish' | 'decal'

interface CarbonRimVariantOptionReference {
  carbon_rim_specification?: Partial<CarbonRimVariantSpecificationForm> | null
}

interface MediaAssetSelection {
  url: string
  asset: MediaAsset
}

const carbonRimOptionImageMaximumSizeBytes = 2 * 1024 * 1024
const carbonRimOptionImageMaximumDimension = 2048
const carbonRimOptionImageAllowedMimeTypes = ['image/jpeg', 'image/png', 'image/webp']

const props = withDefaults(defineProps<{
  kind: CarbonRimOptionKind
  options: CarbonRimSelectableOptionForm[]
  currentValue: string
  variants?: CarbonRimVariantOptionReference[]
  draft?: boolean
  disabled?: boolean
}>(), {
  variants: () => [],
  draft: false,
  disabled: false,
})

const emit = defineEmits<{
  (event: 'select', value: string): void
}>()

const dialogOpen = ref(false)
const imagePickerOpen = ref(false)
const optionImageUploadInput = ref<HTMLInputElement | null>(null)
const isUploadingOptionImage = ref(false)
const editingOptionIndex = ref<number | null>(null)
const editorError = ref('')
const optionDraft = reactive<CarbonRimSelectableOptionForm>(emptyOption())

const optionTitle = computed(() => props.kind === 'finish' ? '涂装/表面处理' : '水标/LOGO')
const selectedOption = computed(() => props.options.find(option => option.value === props.currentValue))
const selectedOptionLabel = computed(() => selectedOption.value ? optionLabel(selectedOption.value) : '')
const editingOptionValue = computed(() => editingOptionIndex.value !== null && editingOptionIndex.value >= 0
  ? props.options[editingOptionIndex.value]?.value || ''
  : '')
const editingValueIsInUse = computed(() => Boolean(editingOptionValue.value) && isOptionUsed(editingOptionValue.value))

function emptyOption(): CarbonRimSelectableOptionForm {
  return { value: '', label: '', image_url: '', image_media_asset_id: null }
}

function optionLabel(option: CarbonRimSelectableOptionForm): string {
  return option.label.trim() || option.value
}

function isOptionUsed(value: string): boolean {
  return props.variants.some((variant) => (
    props.kind === 'finish'
      ? variant.carbon_rim_specification?.finish_code === value
      : variant.carbon_rim_specification?.decal_name === value
  ))
}

function selectOption(value: string): void {
  if (props.disabled || isUploadingOptionImage.value) return
  emit('select', value)
  cancelEditing()
  dialogOpen.value = false
}

function beginAddOption(): void {
  Object.assign(optionDraft, emptyOption())
  editingOptionIndex.value = -1
  editorError.value = ''
}

function beginEditOption(index: number): void {
  const option = props.options[index]
  if (!option) return
  Object.assign(optionDraft, option)
  editingOptionIndex.value = index
  editorError.value = ''
}

function cancelEditing(): void {
  editingOptionIndex.value = null
  editorError.value = ''
}

function removeOption(index: number): void {
  const option = props.options[index]
  if (!option || isOptionUsed(option.value)) return
  props.options.splice(index, 1)
}

function applySelectedImage(selection: MediaAssetSelection): void {
  if (selection.asset.media_type !== 'image' || !selection.asset.id || !selection.url) return
  const validationError = validateSelectedOptionImage(selection.asset)
  if (validationError) {
    editorError.value = validationError
    imagePickerOpen.value = false
    return
  }
  optionDraft.image_url = selection.url
  optionDraft.image_media_asset_id = selection.asset.id
  editorError.value = ''
  imagePickerOpen.value = false
}

function validateSelectedOptionImage(asset: MediaAsset): string {
  if (!carbonRimOptionImageAllowedMimeTypes.includes(String(asset.mime_type || '').toLowerCase())) {
    return '媒体库图片仅支持 JPG、PNG 或 WebP，请本地上传符合规范的图片'
  }

  const fileSize = Number(asset.size || 0)
  if (!Number.isSafeInteger(fileSize) || fileSize <= 0) {
    return '媒体库未记录图片文件大小，请本地上传图片'
  }
  if (fileSize > carbonRimOptionImageMaximumSizeBytes) {
    return '选项图片不能超过 2 MB，请本地上传符合规范的图片'
  }

  const width = Number(asset.width || 0)
  const height = Number(asset.height || 0)
  if (!Number.isSafeInteger(width) || !Number.isSafeInteger(height) || width <= 0 || height <= 0) {
    return '媒体库未记录图片尺寸，请本地上传图片'
  }
  if (width !== height) return '选项图片必须是 1:1 正方形，请本地上传符合规范的图片'
  if (width > carbonRimOptionImageMaximumDimension || height > carbonRimOptionImageMaximumDimension) {
    return '选项图片宽高不能超过 2048 px，请本地上传符合规范的图片'
  }

  return ''
}

function clearOptionDraftImage(): void {
  optionDraft.image_url = ''
  optionDraft.image_media_asset_id = null
}

function openOptionImageUploadPicker(): void {
  if (props.disabled || isUploadingOptionImage.value) return
  optionImageUploadInput.value?.click()
}

async function uploadOptionImageFromLocalFile(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || isUploadingOptionImage.value) return

  isUploadingOptionImage.value = true
  editorError.value = ''
  try {
    const validation = await validateUploadFile(file, 'product_variant_swatch')
    if (!validation.ok) {
      editorError.value = validation.error || '选项图片不符合上传规范'
      return
    }
    if (validation.warning) toast.warning(validation.warning)

    const formData = new FormData()
    formData.append('file', file)
    formData.append('media_type', 'image')
    formData.append('image_purpose', 'product_variant_swatch')
    const asset = await mediaApi.uploadAsset(formData, 'catalog')
    const imageUrl = String(asset.url || asset.access_url || '').trim()
    if (!asset.id || !imageUrl) {
      editorError.value = '图片已上传，但没有返回有效的图片地址或素材编号'
      return
    }

    optionDraft.image_url = imageUrl
    optionDraft.image_media_asset_id = asset.id
    toast.success('图片已上传并关联到当前选项，请保存选项')
  } catch (error) {
    console.error('Failed to upload carbon rim option image:', error)
    const responseError = (error as { response?: { data?: { error?: unknown } } })?.response?.data?.error
    editorError.value = typeof responseError === 'string' && responseError.trim()
      ? responseError
      : '选项图片上传失败，请重试'
  } finally {
    isUploadingOptionImage.value = false
  }
}

function validateOptionDraft(): string {
  const value = optionDraft.value.trim()
  if (!value) return `请填写${props.kind === 'finish' ? '涂装代码' : '水标名称'}`
  if (props.kind === 'finish' && (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(value) || value.length > 80)) {
    return '涂装代码使用小写字母、数字和短横线，最多 80 个字符'
  }
  if (props.kind === 'decal' && new TextEncoder().encode(value).length > 120) {
    return '水标名称不能超过 120 字节'
  }
  if (new TextEncoder().encode(optionDraft.label).length > 240) return '前台显示名称不能超过 240 字节'
  if (props.options.some((option, index) => option.value === value && index !== editingOptionIndex.value)) {
    return '这个选项值已经存在'
  }
  if (!props.draft && !optionDraft.image_url.trim()) return '商品启用前必须为选项选择图片'
  return ''
}

function saveOption(): void {
  const error = validateOptionDraft()
  if (error) {
    editorError.value = error
    return
  }

  const savedOption = {
    value: optionDraft.value.trim(),
    label: optionDraft.label.trim(),
    image_url: optionDraft.image_url.trim(),
    image_media_asset_id: optionDraft.image_media_asset_id,
  }
  const savedIndex = editingOptionIndex.value
  if (savedIndex === -1) {
    props.options.push(savedOption)
    emit('select', savedOption.value)
    editingOptionIndex.value = null
    dialogOpen.value = false
  } else if (savedIndex !== null) {
    const previousValue = props.options[savedIndex]?.value || ''
    const isCurrentOption = props.currentValue === previousValue
    props.options.splice(savedIndex, 1, savedOption)
    if (isCurrentOption) emit('select', savedOption.value)
    editingOptionIndex.value = null
  }
  editorError.value = ''
}
</script>

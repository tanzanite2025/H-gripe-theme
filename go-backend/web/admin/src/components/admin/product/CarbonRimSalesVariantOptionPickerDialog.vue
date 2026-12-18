<template>
  <div class="min-w-0">
    <Button
      type="button"
      variant="outline"
      class="h-10 w-full justify-between gap-2 px-3 text-left"
      :disabled="disabled"
      :aria-label="t('productManagement.editor.carbonRimOption.ariaLabel', { title: optionTitle, selection: selectedOptionLabel || t('productManagement.editor.carbonRimOption.choose') })"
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
        <span class="truncate">{{ selectedOptionLabel || (kind === 'decal' && !currentValue ? t('productManagement.editor.carbonRimOption.noDecal') : t('productManagement.editor.carbonRimOption.choose')) }}</span>
      </span>
      <span class="shrink-0 text-[14px] font-medium text-primary">{{ t('productManagement.editor.carbonRimOption.chooseOrEdit') }}</span>
    </Button>

    <Dialog v-model:open="dialogOpen">
      <DialogContent size="lg" class="max-h-[88dvh] overflow-y-auto" @open-auto-focus.prevent>
        <DialogHeader>
          <DialogTitle>{{ optionTitle }}</DialogTitle>
          <DialogDescription>
            {{ t('productManagement.editor.carbonRimOption.description') }}
          </DialogDescription>
        </DialogHeader>

        <div v-if="kind === 'decal'" class="rounded-lg border bg-muted/20 p-3">
          <Button type="button" variant="outline" class="w-full justify-start" :disabled="disabled || isUploadingOptionImage" @click="selectOption('')">
            {{ t('productManagement.editor.carbonRimOption.noDecal') }}
            <span v-if="!currentValue" class="ml-auto text-[14px] text-primary">{{ t('productManagement.editor.carbonRimOption.current') }}</span>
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
              <span v-else class="flex size-14 shrink-0 items-center justify-center rounded-lg border bg-amber-500/10 text-[14px] font-semibold text-amber-700">{{ t('productManagement.editor.carbonRimOption.imageRequired') }}</span>
              <span class="min-w-0 flex-1">
                <span class="block break-words font-semibold">{{ optionLabel(option) }}</span>
                <span class="mt-0.5 block break-all text-[14px] text-muted-foreground">{{ option.value }}</span>
              </span>
              <Check v-if="option.value === currentValue" class="size-4 shrink-0 text-primary" aria-hidden="true" />
            </button>
            <div class="mt-3 flex justify-end gap-2 border-t pt-2">
              <Button type="button" variant="ghost" size="sm" :disabled="disabled || isUploadingOptionImage" @click="beginEditOption(index)">
                <Pencil class="size-3.5" />
                {{ t('productManagement.editor.carbonRimOption.edit') }}
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                :disabled="disabled || isUploadingOptionImage || isOptionUsed(option.value)"
                :title="isOptionUsed(option.value) ? t('productManagement.editor.carbonRimOption.inUse') : t('productManagement.editor.carbonRimOption.delete')"
                @click="removeOption(index)"
              >
                <Trash2 class="size-3.5" />
                {{ t('productManagement.editor.carbonRimOption.delete') }}
              </Button>
            </div>
          </article>
        </div>
        <p v-else class="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
          {{ t('productManagement.editor.carbonRimOption.empty', { title: optionTitle }) }}
        </p>

        <Button v-if="editingOptionIndex === null" type="button" variant="outline" class="w-full" :disabled="disabled || isUploadingOptionImage" @click="beginAddOption">
          <Plus class="size-3.5" />
          {{ t('productManagement.editor.carbonRimOption.add', { title: optionTitle }) }}
        </Button>

        <section v-if="editingOptionIndex !== null" class="space-y-3 rounded-xl border bg-muted/10 p-4" :aria-label="t('productManagement.editor.carbonRimOption.editSection')">
          <h3 class="font-semibold">{{ editingOptionIndex < 0 ? t('productManagement.editor.carbonRimOption.add', { title: optionTitle }) : t('productManagement.editor.carbonRimOption.editTitle', { title: optionTitle }) }}</h3>
          <AdminFormField :label="kind === 'finish' ? t('productManagement.editor.carbonRimOption.finishCode') : t('productManagement.editor.carbonRimOption.decalName')" required>
            <Input
              v-model="optionDraft.value"
              :disabled="editingValueIsInUse"
              :maxlength="kind === 'finish' ? 80 : 120"
              :placeholder="kind === 'finish' ? t('productManagement.editor.carbonRimOption.finishPlaceholder') : t('productManagement.editor.carbonRimOption.decalPlaceholder')"
            />
            <p v-if="editingValueIsInUse" class="mt-1 text-[14px] leading-5 text-muted-foreground">
              {{ t('productManagement.editor.carbonRimOption.inUseHelp') }}
            </p>
          </AdminFormField>
          <AdminFormField :label="t('productManagement.editor.carbonRimOption.displayName')">
            <Input v-model="optionDraft.label" maxlength="240" :placeholder="t('productManagement.editor.carbonRimOption.displayNamePlaceholder')" />
          </AdminFormField>
          <div class="space-y-1">
            <span class="text-sm font-semibold leading-5 text-foreground">{{ t('productManagement.editor.carbonRimOption.image') }}</span>
            <div class="flex flex-wrap items-center gap-2">
              <img v-if="optionDraft.image_url" :src="optionDraft.image_url" :alt="optionDraft.label || optionDraft.value" class="size-14 rounded-lg border object-cover" />
              <span v-else class="flex size-14 items-center justify-center rounded-lg border bg-amber-500/10 text-[14px] font-semibold text-amber-700">{{ t('productManagement.editor.carbonRimOption.imageRequired') }}</span>
              <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="openOptionImageUploadPicker">
                <LoaderCircle v-if="isUploadingOptionImage" class="size-3.5 animate-spin" />
                <ImagePlus v-else class="size-3.5" />
                {{ isUploadingOptionImage ? t('productManagement.editor.carbonRimOption.uploading') : t('productManagement.editor.carbonRimOption.uploadLocal') }}
              </Button>
              <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="imagePickerOpen = true">{{ t('productManagement.editor.carbonRimOption.chooseFromLibrary') }}</Button>
              <Button v-if="optionDraft.image_url" type="button" variant="ghost" :disabled="disabled || isUploadingOptionImage" @click="clearOptionDraftImage">{{ t('productManagement.editor.carbonRimOption.clearImage') }}</Button>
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
            <Button type="button" variant="outline" :disabled="disabled || isUploadingOptionImage" @click="cancelEditing">{{ t('productManagement.editor.carbonRimOption.cancel') }}</Button>
            <Button type="button" :disabled="disabled || isUploadingOptionImage" @click="saveOption">{{ t('productManagement.editor.carbonRimOption.save') }}</Button>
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
import { useAdminI18n } from '@/i18n'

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
const { t } = useAdminI18n()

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

const optionTitle = computed(() => props.kind === 'finish' ? t('productManagement.editor.carbonRimOption.finishTitle') : t('productManagement.editor.carbonRimOption.decalTitle'))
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
    return t('productManagement.editor.carbonRimOption.errors.mediaType')
  }

  const fileSize = Number(asset.size || 0)
  if (!Number.isSafeInteger(fileSize) || fileSize <= 0) {
    return t('productManagement.editor.carbonRimOption.errors.fileSizeMissing')
  }
  if (fileSize > carbonRimOptionImageMaximumSizeBytes) {
    return t('productManagement.editor.carbonRimOption.errors.fileTooLarge')
  }

  const width = Number(asset.width || 0)
  const height = Number(asset.height || 0)
  if (!Number.isSafeInteger(width) || !Number.isSafeInteger(height) || width <= 0 || height <= 0) {
    return t('productManagement.editor.carbonRimOption.errors.dimensionsMissing')
  }
  if (width !== height) return t('productManagement.editor.carbonRimOption.errors.square')
  if (width > carbonRimOptionImageMaximumDimension || height > carbonRimOptionImageMaximumDimension) {
    return t('productManagement.editor.carbonRimOption.errors.dimensionsTooLarge')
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
      editorError.value = translateCarbonRimOptionUploadError(validation.error || '')
      return
    }
    if (validation.warning) toast.warning(t('productManagement.editor.carbonRimOption.imageBelowRecommended'))

    const formData = new FormData()
    formData.append('file', file)
    formData.append('media_type', 'image')
    formData.append('image_purpose', 'product_variant_swatch')
    const asset = await mediaApi.uploadAsset(formData, 'catalog')
    const imageUrl = String(asset.url || asset.access_url || '').trim()
    if (!asset.id || !imageUrl) {
      editorError.value = t('productManagement.editor.carbonRimOption.errors.uploadResponseMissing')
      return
    }

    optionDraft.image_url = imageUrl
    optionDraft.image_media_asset_id = asset.id
    toast.success(t('productManagement.editor.carbonRimOption.uploaded'))
  } catch (error) {
    console.error('Failed to upload carbon rim option image:', error)
    const responseError = (error as { response?: { data?: { error?: unknown } } })?.response?.data?.error
    editorError.value = typeof responseError === 'string' && responseError.trim()
      ? responseError
      : t('productManagement.editor.carbonRimOption.errors.uploadFailed')
  } finally {
    isUploadingOptionImage.value = false
  }
}

function translateCarbonRimOptionUploadError(message: string): string {
  const formatError = message.match(/^SKU 色板图片仅支持 (.+) 格式$/)
  if (formatError) {
    return t('productManagement.editor.carbonRimOption.errors.unsupportedFormats', { formats: formatError[1].replace(/\./g, '').toUpperCase() })
  }

  const sizeError = message.match(/^SKU 色板图片单张不能超过 (.+)$/)
  if (sizeError) {
    return t('productManagement.editor.carbonRimOption.errors.fileTooLarge', { size: sizeError[1] })
  }

  const dimensionsError = message.match(/^SKU 色板图片必须保持 (.+) 比例，当前为 (.+)$/)
  if (dimensionsError) {
    return t('productManagement.editor.carbonRimOption.errors.aspectRatio', {
      ratio: dimensionsError[1],
      dimensions: dimensionsError[2],
    })
  }

  const dimensionLimitError = message.match(/^SKU 色板图片(宽度|高度)不能超过 (\d+) px$/)
  if (dimensionLimitError) {
    return t('productManagement.editor.carbonRimOption.errors.dimensionLimit', {
      axis: dimensionLimitError[1] === '宽度'
        ? t('productManagement.editor.carbonRimOption.errors.width')
        : t('productManagement.editor.carbonRimOption.errors.height'),
      limit: dimensionLimitError[2],
    })
  }

  const pixelLimitError = message.match(/^SKU 色板图片像素总数不能超过 (.+) px$/)
  if (pixelLimitError) {
    return t('productManagement.editor.carbonRimOption.errors.pixelLimit', { limit: pixelLimitError[1] })
  }

  if (message === '无法读取图片尺寸') return t('productManagement.editor.carbonRimOption.errors.dimensionsUnreadable')
  return t('productManagement.editor.carbonRimOption.errors.invalidUpload')
}

function validateOptionDraft(): string {
  const value = optionDraft.value.trim()
  if (!value) return t('productManagement.editor.carbonRimOption.errors.valueRequired', {
    field: props.kind === 'finish'
      ? t('productManagement.editor.carbonRimOption.finishCode')
      : t('productManagement.editor.carbonRimOption.decalName'),
  })
  if (props.kind === 'finish' && (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(value) || value.length > 80)) {
    return t('productManagement.editor.carbonRimOption.errors.finishCode')
  }
  if (props.kind === 'decal' && new TextEncoder().encode(value).length > 120) {
    return t('productManagement.editor.carbonRimOption.errors.decalLength')
  }
  if (new TextEncoder().encode(optionDraft.label).length > 240) return t('productManagement.editor.carbonRimOption.errors.labelLength')
  if (props.options.some((option, index) => option.value === value && index !== editingOptionIndex.value)) {
    return t('productManagement.editor.carbonRimOption.errors.duplicate')
  }
  if (!props.draft && !optionDraft.image_url.trim()) return t('productManagement.editor.carbonRimOption.errors.imageRequired')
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

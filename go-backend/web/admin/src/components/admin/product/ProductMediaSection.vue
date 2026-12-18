<template>
  <AdminFormSection :title="t('productManagement.editor.media.title')" :description="t('productManagement.editor.media.description')">
    <div class="space-y-4">
      <div class="grid gap-3 md:grid-cols-2">
        <button
          type="button"
          class="flex min-h-24 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/20 px-4 py-5 text-center transition hover:border-primary/60 hover:bg-primary/5 disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="uploading"
          @click="chooseUpload('image')"
        >
          <ImageIcon class="size-5 text-muted-foreground" />
          <span class="text-sm font-medium">{{ t('productManagement.editor.media.uploadImage') }}</span>
          <span class="text-[14px] text-muted-foreground">{{ t('productManagement.editor.media.uploadImageHint') }}</span>
          <UploadSpecHint
            code="product_image"
            :compact-hint-text="t('productManagement.editor.media.uploadImageCompactHint')"
            :full-hint-text="t('productManagement.editor.media.uploadImageFullHint')"
          />
        </button>

        <button
          type="button"
          class="flex min-h-24 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/20 px-4 py-5 text-center transition hover:border-primary/60 hover:bg-primary/5 disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="uploading"
          @click="chooseUpload('video')"
        >
          <Video class="size-5 text-muted-foreground" />
          <span class="text-sm font-medium">{{ t('productManagement.editor.media.uploadVideo') }}</span>
          <span class="text-[14px] text-muted-foreground">{{ t('productManagement.editor.media.uploadVideoHint') }}</span>
        </button>
      </div>

      <input
        ref="imageInput"
        class="sr-only"
        type="file"
        :accept="uploadSpecAccept('product_image')"
        multiple
        :disabled="uploading"
        @change="emit('upload', $event, 'image')"
      />
      <input
        ref="videoInput"
        class="sr-only"
        type="file"
        accept="video/mp4,video/quicktime,video/webm"
        multiple
        :disabled="uploading"
        @change="emit('upload', $event, 'video')"
      />

      <div class="flex flex-wrap gap-2">
        <Button type="button" variant="outline" size="sm" @click="openOwnedProductImagePicker()">
          <Plus class="size-3.5" />
          {{ t('productManagement.editor.media.chooseLibraryImage') }}
        </Button>
        <Button type="button" variant="outline" size="sm" @click="emit('add-url', 'video')">
          <Plus class="size-3.5" />
          {{ t('productManagement.editor.media.addVideoUrl') }}
        </Button>
        <span v-if="uploading" class="inline-flex items-center gap-1.5 text-[14px] text-muted-foreground">
          <LoaderCircle class="size-3.5 animate-spin" />
          {{ t('productManagement.editor.media.uploading') }}
        </span>
      </div>

      <p v-if="error" class="text-[14px] font-medium text-destructive">{{ error }}</p>

      <div v-if="mediaItems.length" class="grid gap-3 lg:grid-cols-2">
        <div
          v-for="(mediaItem, index) in mediaItems"
          :key="mediaItem.local_key || mediaItem.id || `${mediaItem.media_type}-${index}`"
          class="min-w-0 rounded-xl border bg-background/80 p-3"
        >
          <div class="grid gap-3 md:grid-cols-[9rem_minmax(0,1fr)]">
            <div class="relative aspect-square overflow-hidden rounded-lg border bg-muted/40">
              <img
                v-if="mediaItem.media_type === 'image' && mediaItem.url"
                :src="mediaItem.url"
                :alt="mediaItem.alt || mediaItem.title || t('productManagement.thumbnail.imageAlt')"
                class="h-full w-full object-contain"
              />
              <video
                v-else-if="mediaItem.media_type === 'video' && mediaItem.url"
                :src="mediaItem.url"
                :poster="mediaItem.poster_url || mediaItem.thumbnail_url"
                class="h-full w-full bg-slate-950 object-contain"
                controls
                preload="metadata"
              />
              <div v-else class="flex h-full w-full items-center justify-center text-muted-foreground">
                <ImageIcon v-if="mediaItem.media_type === 'image'" class="size-7" />
                <Video v-else class="size-7" />
              </div>
              <span class="absolute left-2 top-2 rounded-full bg-background/90 px-2 py-0.5 text-[14px] font-medium shadow-sm">
                {{ mediaTypeLabel(mediaItem.media_type) }}
              </span>
              <span
                v-if="mediaItem.is_primary"
                class="absolute right-2 top-2 rounded-full bg-amber-500 px-2 py-0.5 text-[14px] font-bold text-white shadow-sm"
              >
                {{ t('productManagement.editor.media.primaryImage') }}
              </span>
            </div>

            <div class="min-w-0 space-y-3">
              <div class="grid gap-3 sm:grid-cols-2">
                <AdminFormField :label="mediaItem.media_type === 'video' ? t('productManagement.editor.media.mediaType') : t('productManagement.editor.media.imagePosition')">
                  <Select v-if="mediaItem.media_type === 'image'" v-model="mediaItem.role">
                    <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        v-for="option in mediaRoleOptions(mediaItem.media_type)"
                        :key="option.value"
                        :value="option.value"
                      >
                        {{ option.label }}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                  <div
                    v-else
                    class="flex h-9 items-center rounded-md border bg-muted/30 px-3 text-sm font-medium text-muted-foreground"
                  >
                    {{ t('productManagement.editor.media.productVideo') }}
                  </div>
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.media.sortOrder')">
                  <Input v-model.number="mediaItem.sort_order" type="number" min="0" />
                </AdminFormField>
              </div>

              <AdminFormField :label="t('productManagement.editor.media.scope')">
                <Select :model-value="mediaScopeValue(mediaItem)" @update:model-value="setMediaScope(mediaItem, $event)">
                  <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__product__">{{ t('productManagement.editor.media.productScope') }}</SelectItem>
                    <SelectItem v-for="variant in persistedVariants" :key="`variant-${variant.id}`" :value="`variant:${variant.id}`">
                      SKU：{{ variant.sku || variant.title || variant.id }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <p class="mt-1 text-[14px] leading-4 text-muted-foreground">
                  {{ t('productManagement.editor.media.variantScopeNote') }}
                </p>
              </AdminFormField>

              <AdminFormField :label="t('productManagement.editor.media.mediaUrl')" required>
                <Input v-model="mediaItem.url" :readonly="mediaItem.media_type === 'image'" :placeholder="mediaItem.media_type === 'image' ? t('productManagement.editor.media.imageUrlAutofill') : t('productManagement.editor.media.videoUrl')" @input="emit('clear-error')" />
              </AdminFormField>

              <div class="grid gap-3 sm:grid-cols-2">
                <AdminFormField :label="t('productManagement.editor.media.mediaItemTitle')">
                  <Input v-model="mediaItem.title" :placeholder="t('productManagement.editor.media.internalTitlePlaceholder')" />
                </AdminFormField>
                <AdminFormField :label="t('productManagement.editor.media.altText')">
                  <Input v-model="mediaItem.alt" :placeholder="t('productManagement.editor.media.altPlaceholder')" />
                </AdminFormField>
              </div>

              <AdminFormField v-if="mediaItem.media_type === 'video'" :label="t('productManagement.editor.media.videoCover')">
                <div class="flex gap-2">
                  <Input :model-value="mediaItem.poster_url" readonly :placeholder="t('productManagement.editor.media.chooseVideoCover')" />
                  <Button type="button" variant="outline" @click="openOwnedProductImagePicker(index)">{{ t('productManagement.editor.media.chooseImage') }}</Button>
                </div>
              </AdminFormField>

              <div class="flex flex-wrap justify-between gap-2">
                <div class="flex flex-wrap gap-2">
                  <Button
                    v-if="mediaItem.media_type === 'image'"
                    type="button"
                    variant="outline"
                    size="sm"
                    @click="emit('set-primary', index)"
                  >
                    <Star class="size-3.5" />
                    {{ t('productManagement.editor.media.setPrimary') }}
                  </Button>
                  <Button type="button" variant="outline" size="sm" :disabled="index === 0" @click="emit('move', index, -1)">
                    {{ t('productManagement.editor.media.moveUp') }}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    :disabled="index === mediaItems.length - 1"
                    @click="emit('move', index, 1)"
                  >
                    {{ t('productManagement.editor.media.moveDown') }}
                  </Button>
                </div>
                <Button type="button" variant="destructive" size="sm" @click="emit('remove', index)">
                  <Trash2 class="size-3.5" />
                  {{ t('productManagement.editor.media.delete') }}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="rounded-xl border bg-muted/20 px-4 py-6 text-center text-sm text-muted-foreground">
        {{ t('productManagement.editor.media.empty') }}
      </div>
    </div>
    <MediaAssetPickerDialog
      v-model:open="ownedProductImagePickerOpen"
      media-type="image"
      :selected-urls="mediaItems.filter(item => item.media_type === 'image').map(item => item.url)"
      @select="applyOwnedProductImageSelection"
    />
  </AdminFormSection>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ImageIcon, LoaderCircle, Plus, Star, Trash2, Video } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import UploadSpecHint from '@/components/admin/UploadSpecHint.vue'
import MediaAssetPickerDialog from '@/components/admin/media/MediaAssetPickerDialog.vue'
import type { MediaAsset } from '@/api/media'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { uploadSpecAccept } from '@/lib/uploadSpecs'
import {
  createProductMediaItem,
  normalizeProductMediaOrder,
} from '@/lib/productMedia'
import type { ProductMediaForm, ProductMediaType, ProductVariantForm } from '@/modules/product/productEditorTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

const props = withDefaults(defineProps<{
  mediaItems?: ProductMediaForm[]
  variants?: ProductVariantForm[]
  uploading?: boolean
  error?: string
}>(), {
  mediaItems: () => [],
  variants: () => [],
  uploading: false,
  error: '',
})

const imageInput = ref<HTMLInputElement | null>(null)
const videoInput = ref<HTMLInputElement | null>(null)
const ownedProductImagePickerOpen = ref(false)
const productVideoPosterTargetIndex = ref<number | null>(null)

const mediaTypeLabel = (type: string): string => t(
  type === 'video' ? 'productManagement.editor.media.mediaTypeVideo' : 'productManagement.editor.media.mediaTypeImage',
)
const mediaRoleOptions = (type: ProductMediaType): Array<{ value: string; label: string }> => type === 'video'
  ? [{ value: 'video', label: t('productManagement.editor.media.productVideo') }]
  : [
      { value: 'primary', label: t('productManagement.editor.media.primaryImage') },
      { value: 'gallery', label: t('productManagement.editor.media.galleryImage') },
    ]

const openOwnedProductImagePicker = (posterTargetIndex: number | null = null): void => {
  productVideoPosterTargetIndex.value = posterTargetIndex
  ownedProductImagePickerOpen.value = true
}

const applyOwnedProductImageSelection = (selection: { url: string; asset: MediaAsset }): void => {
  if (selection.asset.media_type !== 'image' || !selection.asset.id || !selection.url) return
  const posterTargetIndex = productVideoPosterTargetIndex.value
  if (posterTargetIndex !== null) {
    const target = props.mediaItems[posterTargetIndex]
    if (target?.media_type === 'video') target.poster_url = selection.url
  } else {
    const hasPrimaryImage = props.mediaItems.some(item => item.media_type === 'image' && item.is_primary)
    props.mediaItems.push(createProductMediaItem({
      media_asset_id: selection.asset.id,
      media_type: 'image',
      url: selection.url,
      alt: selection.asset.alt || '',
      title: selection.asset.original_filename || selection.asset.filename || '',
      is_primary: !hasPrimaryImage,
    }, props.mediaItems.length * 10))
    normalizeProductMediaOrder(props.mediaItems)
  }
  ownedProductImagePickerOpen.value = false
  emit('clear-error')
}

const emit = defineEmits<{
  (event: 'upload', value: Event, mediaType: ProductMediaType): void
  (event: 'add-url', mediaType: ProductMediaType): void
  (event: 'clear-error'): void
  (event: 'set-primary', index: number): void
  (event: 'move', index: number, direction: -1 | 1): void
  (event: 'remove', index: number): void
}>()

const persistedVariants = computed(() => props.variants.filter((item) => Number(item?.id || 0) > 0))
const mediaScopeValue = (item: ProductMediaForm): string => {
  if (item?.variant_id) return `variant:${item.variant_id}`
  return '__product__'
}
const setMediaScope = (item: ProductMediaForm, value: unknown): void => {
  const raw = String(value || '')
  item.variant_id = raw.startsWith('variant:') ? Number(raw.slice(8)) : null
}

const chooseUpload = (type: ProductMediaType): void => {
  if (type === 'image') {
    imageInput.value?.click()
    return
  }
  videoInput.value?.click()
}
</script>


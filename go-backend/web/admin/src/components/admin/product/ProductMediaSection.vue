<template>
  <AdminFormSection title="商品媒体" description="商品图片请上传或从本站媒体库选择；详情内容中的图片或视频请放在详细描述里。">
    <div class="space-y-4">
      <div class="grid gap-3 md:grid-cols-2">
        <button
          type="button"
          class="flex min-h-24 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/20 px-4 py-5 text-center transition hover:border-primary/60 hover:bg-primary/5 disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="uploading"
          @click="chooseUpload('image')"
        >
          <ImageIcon class="size-5 text-muted-foreground" />
          <span class="text-sm font-medium">上传商品图片</span>
          <span class="text-[14px] text-muted-foreground">主图或图库图片，按排序展示在商品页媒体区</span>
          <UploadSpecHint code="product_image" />
        </button>

        <button
          type="button"
          class="flex min-h-24 flex-col items-center justify-center gap-2 rounded-xl border border-dashed bg-muted/20 px-4 py-5 text-center transition hover:border-primary/60 hover:bg-primary/5 disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="uploading"
          @click="chooseUpload('video')"
        >
          <Video class="size-5 text-muted-foreground" />
          <span class="text-sm font-medium">上传商品视频</span>
          <span class="text-[14px] text-muted-foreground">支持 MP4 / MOV / WEBM，视频可配置封面图</span>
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
          从媒体库选择图片
        </Button>
        <Button type="button" variant="outline" size="sm" @click="emit('add-url', 'video')">
          <Plus class="size-3.5" />
          添加视频 URL
        </Button>
        <span v-if="uploading" class="inline-flex items-center gap-1.5 text-[14px] text-muted-foreground">
          <LoaderCircle class="size-3.5 animate-spin" />
          媒体上传中…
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
                :alt="mediaItem.alt || mediaItem.title || '商品图片'"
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
                {{ getProductMediaTypeLabel(mediaItem.media_type) }}
              </span>
              <span
                v-if="mediaItem.is_primary"
                class="absolute right-2 top-2 rounded-full bg-amber-500 px-2 py-0.5 text-[14px] font-bold text-white shadow-sm"
              >
                主图
              </span>
            </div>

            <div class="min-w-0 space-y-3">
              <div class="grid gap-3 sm:grid-cols-2">
                <AdminFormField :label="mediaItem.media_type === 'video' ? '媒体类型' : '图片位置'">
                  <Select v-if="mediaItem.media_type === 'image'" v-model="mediaItem.role">
                    <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem
                        v-for="option in getProductMediaRoleOptions(mediaItem.media_type)"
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
                    商品视频
                  </div>
                </AdminFormField>
                <AdminFormField label="排序">
                  <Input v-model.number="mediaItem.sort_order" type="number" min="0" />
                </AdminFormField>
              </div>

              <AdminFormField label="关联范围">
                <Select :model-value="mediaScopeValue(mediaItem)" @update:model-value="setMediaScope(mediaItem, $event)">
                  <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__product__">商品公共媒体</SelectItem>
                    <SelectItem v-for="variant in persistedVariants" :key="`variant-${variant.id}`" :value="`variant:${variant.id}`">
                      SKU：{{ variant.sku || variant.title || variant.id }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <p class="mt-1 text-[14px] leading-4 text-muted-foreground">
                  可把同一组图片绑定到某个 SKU；其他图片保持为商品公共媒体。
                </p>
              </AdminFormField>

              <AdminFormField label="媒体地址" required>
                <Input v-model="mediaItem.url" :readonly="mediaItem.media_type === 'image'" :placeholder="mediaItem.media_type === 'image' ? '上传或选择图片后自动填写' : '视频地址'" @input="emit('clear-error')" />
              </AdminFormField>

              <div class="grid gap-3 sm:grid-cols-2">
                <AdminFormField label="标题">
                  <Input v-model="mediaItem.title" placeholder="内部识别标题" />
                </AdminFormField>
                <AdminFormField label="Alt 文案">
                  <Input v-model="mediaItem.alt" placeholder="图片替代文本 / 视频说明" />
                </AdminFormField>
              </div>

              <AdminFormField v-if="mediaItem.media_type === 'video'" label="视频封面">
                <div class="flex gap-2">
                  <Input :model-value="mediaItem.poster_url" readonly placeholder="从本站媒体库选择封面图片" />
                  <Button type="button" variant="outline" @click="openOwnedProductImagePicker(index)">选择图片</Button>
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
                    设为主图
                  </Button>
                  <Button type="button" variant="outline" size="sm" :disabled="index === 0" @click="emit('move', index, -1)">
                    上移
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    :disabled="index === mediaItems.length - 1"
                    @click="emit('move', index, 1)"
                  >
                    下移
                  </Button>
                </div>
                <Button type="button" variant="destructive" size="sm" @click="emit('remove', index)">
                  <Trash2 class="size-3.5" />
                  删除
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="rounded-xl border bg-muted/20 px-4 py-6 text-center text-sm text-muted-foreground">
        暂未添加商品媒体。新商品上线前建议至少上传一张商品主图。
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
  getProductMediaRoleOptions,
  getProductMediaTypeLabel,
  createProductMediaItem,
  normalizeProductMediaOrder,
} from '@/lib/productMedia'
import type { ProductMediaForm, ProductMediaType, ProductVariantForm } from '@/modules/product/productEditorTypes'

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


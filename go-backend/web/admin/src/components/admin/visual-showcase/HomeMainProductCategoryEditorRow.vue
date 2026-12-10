<template>
  <div class="space-y-3 rounded-xl border border-border/80 bg-background p-3 sm:p-4">
    <div class="grid gap-3 sm:grid-cols-[7rem_minmax(0,1fr)] sm:gap-4">
      <div class="aspect-square overflow-hidden rounded-lg bg-muted">
        <img
          v-if="item.image_url"
          :src="item.image_url"
          :alt="item.alt_text"
          class="size-full object-contain"
        />
        <div v-else class="flex size-full flex-col items-center justify-center gap-1 text-xs text-muted-foreground">
          <ImagePlus class="size-5 opacity-60" />
          <span>未选择商品</span>
        </div>
      </div>

      <div class="grid min-w-0 gap-3 md:grid-cols-2">
        <AdminFormField label="精选标题" required>
          <Input
            :model-value="item.title"
            :disabled="!canEdit"
            @update:model-value="updateText('title', $event)"
          />
        </AdminFormField>

        <AdminFormField label="ALT 文本" required>
          <Input
            :model-value="item.alt_text"
            :disabled="!canEdit"
            @update:model-value="updateText('alt_text', $event)"
          />
        </AdminFormField>

        <AdminFormField label="分类和产品" required class="md:col-span-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            class="w-full justify-start"
            :disabled="!canEdit"
            @click="targetPickerOpen = true"
          >
            <PackageSearch class="size-3.5" />
            <span class="min-w-0 flex-1 truncate text-left">
              {{ targetSelectionSummary || '选择分类和产品' }}
            </span>
          </Button>
        </AdminFormField>

        <AdminFormField label="说明" class="md:col-span-2">
          <Textarea
            :model-value="item.caption"
            class="min-h-16"
            :disabled="!canEdit"
            @update:model-value="updateText('caption', $event)"
          />
        </AdminFormField>
      </div>
    </div>

    <div class="flex justify-end border-t border-border/60 pt-3">
      <Button
        type="button"
        size="sm"
        :disabled="!canEdit || saving"
        @click="emit('save-and-publish', { index, item })"
      >
        <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
        <Save v-else class="size-3.5" />
        {{ saving ? '发布中' : '保存并发布此入口' }}
      </Button>
    </div>

    <HomeMainProductCategoryTargetPickerDialog
      v-model:open="targetPickerOpen"
      :initial-target-url="item.target_url"
      :product-locale="productLocale"
      @apply="updateTargetUrl"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ImagePlus, LoaderCircle, PackageSearch, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import HomeMainProductCategoryTargetPickerDialog from '@/components/admin/visual-showcase/HomeMainProductCategoryTargetPickerDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { VisualShowcaseAdministrationItemFormState } from '@/modules/visual-showcase/visualShowcaseTypes'

const props = withDefaults(defineProps<{
  item: VisualShowcaseAdministrationItemFormState
  index: number
  productLocale?: string
  canEdit?: boolean
  saving?: boolean
}>(), {
  canEdit: false,
  productLocale: 'en',
  saving: false,
})

const emit = defineEmits<{
  (event: 'update:item', value: VisualShowcaseAdministrationItemFormState): void
  (event: 'save-and-publish', value: { index: number; item: VisualShowcaseAdministrationItemFormState }): void
}>()

const targetPickerOpen = ref(false)

const targetSelectionSummary = computed(() => {
  if (!props.item.target_url) return ''
  try {
    const target = new URL(props.item.target_url, window.location.origin)
    const productID = target.searchParams.get('product_id') || ''
    const categoryPath = decodeURIComponent(target.pathname.replace(/^\/shop\//, '')).replace(/\/+$/, '').replace(/\//g, ' › ')
    return productID && categoryPath ? `${categoryPath} · 产品 #${productID}` : ''
  } catch {
    return ''
  }
})

const patchItem = (patch: Partial<VisualShowcaseAdministrationItemFormState>): void => {
  emit('update:item', { ...props.item, ...patch })
}

const updateText = (
  key: 'title' | 'caption' | 'alt_text',
  value: string | number,
): void => {
  patchItem({ [key]: String(value ?? '') })
}

const updateTargetUrl = (selection: {
  targetUrl: string
  imageUrl: string
  altText: string
  title: string
  caption: string
}): void => {
  patchItem({
    target_url: selection.targetUrl,
    image_url: selection.imageUrl,
    thumbnail_url: selection.imageUrl,
    storage_key: '',
    width: 1,
    height: 1,
    title: selection.title,
    caption: selection.caption,
    alt_text: selection.altText,
  })
}
</script>


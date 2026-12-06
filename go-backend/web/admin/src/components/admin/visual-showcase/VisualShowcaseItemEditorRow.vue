<template>
  <div class="grid gap-3 rounded-xl border border-border/80 bg-background p-3 lg:grid-cols-[9rem_minmax(0,1fr)] lg:items-start">
    <div class="min-w-0 space-y-2">
      <div class="aspect-square overflow-hidden rounded-lg bg-muted">
        <img
          v-if="item.image_url"
          :src="item.image_url"
          :alt="item.alt_text"
          class="size-full object-cover"
        />
        <div v-else class="flex size-full items-center justify-center text-muted-foreground">
          <ImagePlus class="size-6 opacity-50" />
        </div>
      </div>
      <div class="flex items-center justify-between gap-2">
        <Badge variant="outline">#{{ index + 1 }}</Badge>
      </div>
      <div class="space-y-1.5">
        <Button
          type="button"
          variant="outline"
          size="sm"
          class="w-full justify-center"
          :disabled="!canEdit || busy || uploading"
          title="上传或替换图片"
          @click="fileInput?.click()"
        >
          <LoaderCircle v-if="uploading" class="size-4 animate-spin" />
          <ImagePlus v-else class="size-3.5" />
          上传图片
        </Button>
        <input
          ref="fileInput"
          type="file"
          class="hidden"
          :accept="uploadSpecAccept('visual_showcase_home_hero')"
          :disabled="!canEdit || busy || uploading"
          @change="handleUploadFile"
        />
        <Button
          v-if="canEdit"
          type="button"
          size="sm"
          class="w-full justify-center"
          :disabled="busy || uploading || saving"
          title="保存当前展示图配置"
          @click="emit('save-card-configuration')"
        >
          <LoaderCircle v-if="saving" class="size-3.5 animate-spin" />
          <Save v-else class="size-3.5" />
          {{ saving ? '保存中' : '保存' }}
        </Button>
      </div>
      <p class="truncate text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">
        {{ item.storage_key || '未上传到专用目录' }}
      </p>
    </div>

    <div class="grid min-w-0 gap-3 md:grid-cols-2">
      <AdminFormField label="标题" required class="md:col-span-2">
        <Input
          :model-value="item.title"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('title', $event)"
        />
      </AdminFormField>
      <AdminFormField label="ALT 文本" required class="md:col-span-2">
        <Input
          :model-value="item.alt_text"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('alt_text', $event)"
        />
      </AdminFormField>
      <AdminFormField label="备注" class="md:col-span-2">
        <Textarea
          :model-value="item.caption"
          class="min-h-16"
          :disabled="!canEdit || busy"
          @update:model-value="updateText('caption', $event)"
        />
      </AdminFormField>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { ImagePlus, LoaderCircle, Save } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { uploadSpecAccept, validateUploadFile } from '@/lib/uploadSpecs'
import type {
  VisualShowcaseAdministrationItemFormState,
  VisualShowcaseAdministrationUploadRequest,
} from '@/modules/visual-showcase/visualShowcaseTypes'

const props = withDefaults(defineProps<{
  item: VisualShowcaseAdministrationItemFormState
  index: number
  canEdit?: boolean
  uploading?: boolean
  saving?: boolean
  busy?: boolean
}>(), {
  canEdit: false,
  uploading: false,
  saving: false,
  busy: false,
})

const emit = defineEmits<{
  (event: 'update:item', value: VisualShowcaseAdministrationItemFormState): void
  (event: 'upload-image', value: VisualShowcaseAdministrationUploadRequest): void
  (event: 'save-card-configuration'): void
}>()

const fileInput = ref<HTMLInputElement | null>(null)

const patchItem = (patch: Partial<VisualShowcaseAdministrationItemFormState>): void => {
  emit('update:item', { ...props.item, ...patch })
}

const updateText = (
  key: 'title' | 'caption' | 'alt_text',
  value: string | number,
): void => {
  patchItem({ [key]: String(value ?? '') })
}

const handleUploadFile = async (event: Event): Promise<void> => {
  const input = event.target instanceof HTMLInputElement ? event.target : null
  const file = input?.files?.[0] || null
  if (input) input.value = ''
  if (!file) return
  const validation = await validateUploadFile(file, 'visual_showcase_home_hero')
  if (!validation.ok) {
    toast.error(validation.error || '首页首屏视觉图片必须是 600×600 px')
    return
  }
  if (validation.warning) toast.warning(validation.warning)
  emit('upload-image', { index: props.index, file })
}
</script>

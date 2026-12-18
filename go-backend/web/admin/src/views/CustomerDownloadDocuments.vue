<template>
  <div class="flex min-h-full flex-col gap-4">
    <AdminPageHeader title="客户资料下载" description="上传、编辑并发布客户可以从前台下载的 PDF 资料。">
      <template #actions>
        <Button v-if="canEdit" :disabled="uploading" @click="fileInput?.click()">
          {{ uploading ? '上传中' : '上传 PDF' }}
        </Button>
        <input ref="fileInput" class="hidden" type="file" accept="application/pdf,.pdf" @change="uploadPDF" />
      </template>
    </AdminPageHeader>

    <p class="rounded-lg border bg-muted/30 px-4 py-3 text-sm text-muted-foreground">
      只有状态为“启用”且可见性为“公开”的文件会出现在前台 `/resources/downloads`。上传后请补充标题和说明，再按需停用。
    </p>

    <section class="overflow-hidden rounded-xl border bg-card">
      <div v-if="loading" class="px-4 py-12 text-center text-sm text-muted-foreground">正在加载 PDF 资料</div>
      <div v-else-if="documents.length === 0" class="px-4 py-12 text-center text-sm text-muted-foreground">暂无客户下载资料</div>
      <div v-else class="divide-y">
        <article v-for="document in documents" :key="document.id" class="grid gap-3 px-4 py-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_auto] lg:items-end">
          <label class="space-y-1">
            <span class="text-[14px] font-bold text-muted-foreground">标题</span>
            <Input v-model="drafts[document.id].title" :disabled="!canEdit || savingID === document.id" />
            <span class="block truncate text-[14px] text-muted-foreground">{{ document.filename || document.original_filename }}</span>
          </label>
          <label class="space-y-1">
            <span class="text-[14px] font-bold text-muted-foreground">说明</span>
            <Input v-model="drafts[document.id].description" :disabled="!canEdit || savingID === document.id" placeholder="给客户的简短说明" />
          </label>
          <div class="grid grid-cols-2 gap-2">
            <label class="space-y-1">
              <span class="text-[14px] font-bold text-muted-foreground">分类</span>
              <Input v-model="drafts[document.id].category" :disabled="!canEdit || savingID === document.id" placeholder="general" />
            </label>
            <label class="space-y-1">
              <span class="text-[14px] font-bold text-muted-foreground">语言</span>
              <StorefrontLocaleSelect v-model="drafts[document.id].locale" :language-options="languageOptions" :disabled="!canEdit || savingID === document.id" />
            </label>
            <label class="space-y-1">
              <span class="text-[14px] font-bold text-muted-foreground">版本</span>
              <Input v-model="drafts[document.id].version" :disabled="!canEdit || savingID === document.id" placeholder="V1.0" />
            </label>
            <label class="space-y-1">
              <span class="text-[14px] font-bold text-muted-foreground">排序</span>
              <Input v-model.number="drafts[document.id].sort_order" type="number" :disabled="!canEdit || savingID === document.id" />
            </label>
          </div>
          <div class="flex flex-wrap items-center justify-end gap-2">
            <select v-model="drafts[document.id].status" class="h-10 rounded-lg border bg-background px-3 text-sm" :disabled="!canEdit || savingID === document.id">
              <option value="active">启用</option>
              <option value="archived">停用</option>
            </select>
            <Button v-if="canEdit" size="sm" :disabled="savingID === document.id" @click="saveDocument(document)">{{ savingID === document.id ? '保存中' : '保存' }}</Button>
            <a class="text-sm font-semibold text-primary underline" :href="adminFileURL(document)" target="_blank" rel="noreferrer">预览</a>
          </div>
        </article>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import mediaApi, { type CustomerDownloadDocument } from '@/api/media'
import { adminMediaAssetFileURL } from '@/lib/mediaPresentation'
import { useAuthStore } from '@/stores/auth'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'

const documents = ref<CustomerDownloadDocument[]>([])
const drafts = reactive<Record<string, { title: string; description: string; category: string; locale: string; version: string; sort_order: number; status: string }>>({})
const loading = ref(false)
const uploading = ref(false)
const savingID = ref<string | number | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const authStore = useAuthStore()
const canEdit = authStore.hasPermission('content:create') || authStore.hasPermission('content:edit')
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions

const hydrateDraft = (document: CustomerDownloadDocument) => {
  drafts[String(document.id)] = {
    title: document.title,
    description: document.description,
    category: document.category,
    locale: document.locale,
    version: document.version,
    sort_order: document.sort_order,
    status: document.status,
  }
}

const loadDocuments = async (): Promise<void> => {
  loading.value = true
  try {
    const result = await mediaApi.listCustomerDownloadDocuments({ page: 1, page_size: 100 })
    documents.value = result.documents
    documents.value.forEach(hydrateDraft)
  } catch {
    toast.error('客户下载资料加载失败')
  } finally {
    loading.value = false
  }
}

const uploadPDF = async (event: Event): Promise<void> => {
  const input = event.target instanceof HTMLInputElement ? event.target : null
  const file = input?.files?.[0]
  if (input) input.value = ''
  if (!file) return
  uploading.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    form.append('title', file.name.replace(/\.pdf$/i, ''))
    form.append('category', 'general')
    form.append('locale', 'en')
    await mediaApi.uploadCustomerDownloadDocument(form)
    toast.success('PDF 已上传，请补充资料说明')
    await loadDocuments()
  } catch {
    toast.error('PDF 上传失败')
  } finally {
    uploading.value = false
  }
}

const saveDocument = async (document: CustomerDownloadDocument): Promise<void> => {
  const draft = drafts[String(document.id)]
  if (!draft) return
  savingID.value = document.id
  try {
    await mediaApi.updateCustomerDownloadDocument(document.id, { title: draft.title.trim(), description: draft.description.trim(), category: draft.category.trim(), locale: draft.locale.trim(), version: draft.version.trim(), sort_order: draft.sort_order, status: draft.status })
    toast.success('客户下载资料已保存')
    await loadDocuments()
  } catch {
    toast.error('客户下载资料保存失败')
  } finally {
    savingID.value = null
  }
}

const adminFileURL = (document: CustomerDownloadDocument): string => adminMediaAssetFileURL({ id: document.media_asset_id } as Parameters<typeof adminMediaAssetFileURL>[0])

onMounted(() => { void loadDocuments() })
</script>

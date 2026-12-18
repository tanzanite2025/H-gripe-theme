<template>
  <main class="customer-downloads-page">
    <header class="customer-downloads-page__header">
      <p class="customer-downloads-page__eyebrow">Resources</p>
      <h1>{{ t('footer.links.downloads') }}</h1>
      <p>{{ pageCopy.description }}</p>
    </header>

    <div class="customer-downloads-page__toolbar">
      <label>
        <span>{{ pageCopy.searchLabel }}</span>
        <input v-model="searchQuery" type="search" :placeholder="pageCopy.searchPlaceholder" @keyup.enter="loadDownloads" />
      </label>
      <button type="button" :disabled="loading" @click="loadDownloads">{{ pageCopy.searchAction }}</button>
    </div>

    <div v-if="loading" class="customer-downloads-page__state">{{ pageCopy.loading }}</div>
    <div v-else-if="errorMessage" class="customer-downloads-page__state customer-downloads-page__state--error" role="alert">{{ errorMessage }}</div>
    <div v-else-if="downloads.length === 0" class="customer-downloads-page__state">{{ pageCopy.empty }}</div>
    <section v-else class="customer-downloads-page__grid" :aria-label="pageCopy.listLabel">
      <article v-for="document in downloads" :key="document.id" class="customer-downloads-page__card">
        <div class="customer-downloads-page__card-icon" aria-hidden="true">PDF</div>
        <div class="customer-downloads-page__card-content">
          <h2>{{ document.title }}</h2>
          <p v-if="document.description">{{ document.description }}</p>
          <dl>
            <div><dt>{{ pageCopy.category }}</dt><dd>{{ document.category }}</dd></div>
            <div><dt>{{ pageCopy.locale }}</dt><dd>{{ document.locale }}</dd></div>
            <div v-if="document.version"><dt>{{ pageCopy.version }}</dt><dd>{{ document.version }}</dd></div>
            <div><dt>{{ pageCopy.updated }}</dt><dd>{{ formatDate(document.updated_at) }}</dd></div>
            <div><dt>{{ pageCopy.size }}</dt><dd>{{ formatSize(document.size) }}</dd></div>
          </dl>
          <div class="customer-downloads-page__actions">
            <a :href="document.file_url" target="_blank" rel="noreferrer">{{ pageCopy.preview }}</a>
            <a :href="`${document.file_url}?download=1`" download>{{ pageCopy.download }}</a>
          </div>
        </div>
      </article>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { definePageMeta, useHead, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'

interface CustomerDownloadItem {
  id: number
  title: string
  description?: string
  category: string
  locale: string
  filename: string
  version?: string
  size: number
  updated_at: string
  file_url: string
}

interface CustomerDownloadResponse {
  data?: { downloads?: CustomerDownloadItem[] }
  pagination?: { page?: number; total_pages?: number }
}

definePageMeta({
  layout: 'products',
  footerLabelKey: 'footer.links.downloads',
  footerLabelFallback: 'Downloads',
})

const { locale, t } = useI18n()
const { request } = useApiRequest()
const searchQuery = ref('')
const downloads = ref<CustomerDownloadItem[]>([])
const loading = ref(false)
const errorMessage = ref('')

const pageCopy = computed(() => locale.value === 'zh_cn' ? {
  description: '查找产品手册、规格资料、安装说明和其他公开 PDF 文件。', searchLabel: '搜索资料', searchPlaceholder: '输入资料名称或文件名', searchAction: '搜索', loading: '正在加载资料', empty: '暂无可下载资料', listLabel: '可下载资料列表', category: '分类', locale: '语言', version: '版本', updated: '更新日期', size: '文件大小', preview: '预览', download: '下载',
} : {
  description: 'Find product manuals, specifications, installation guides, and other public PDF documents.', searchLabel: 'Search documents', searchPlaceholder: 'Search by title or filename', searchAction: 'Search', loading: 'Loading documents', empty: 'No downloadable documents are available.', listLabel: 'Downloadable documents', category: 'Category', locale: 'Language', version: 'Version', updated: 'Updated', size: 'File size', preview: 'Preview', download: 'Download',
})

const loadDownloads = async (): Promise<void> => {
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await request<CustomerDownloadResponse>('/resources/downloads', { params: { query: searchQuery.value || undefined, page: 1, page_size: 100 } }, 'Unable to load downloads')
    downloads.value = result.data?.downloads || []
  } catch {
    downloads.value = []
    errorMessage.value = locale.value === 'zh_cn' ? '资料加载失败，请稍后重试。' : 'The documents could not be loaded. Please try again later.'
  } finally {
    loading.value = false
  }
}

const formatSize = (size: number): string => {
  if (!Number.isFinite(size) || size <= 0) return '—'
  if (size < 1024 * 1024) return `${Math.ceil(size / 1024)} KB`
  return `${(size / (1024 * 1024)).toFixed(1)} MB`
}

const formatDate = (value: string): string => {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(getStorefrontLocaleLanguageTag(locale.value, 'en-US'), { year: 'numeric', month: 'short', day: 'numeric' }).format(date)
}

watch(locale, () => { void loadDownloads() }, { immediate: true })

useHead(() => ({ title: t('footer.links.downloads'), meta: [{ name: 'description', content: pageCopy.value.description }] }))
</script>

<style scoped>
.customer-downloads-page { max-width: 1120px; margin: 0 auto; padding: 2rem 1rem 4rem; color: var(--tz-text-primary); }
.customer-downloads-page__header { max-width: 720px; }
.customer-downloads-page__eyebrow { margin: 0 0 .5rem; color: var(--tz-action-primary); font-size: .78rem; font-weight: 800; letter-spacing: .12em; text-transform: uppercase; }
.customer-downloads-page h1 { margin: 0; font-size: clamp(2rem, 4vw, 3.25rem); line-height: 1.05; }
.customer-downloads-page__header > p:last-child { margin: 1rem 0 0; color: var(--tz-text-secondary); line-height: 1.7; }
.customer-downloads-page__toolbar { display: flex; align-items: end; gap: .75rem; margin: 2rem 0; }
.customer-downloads-page__toolbar label { display: grid; gap: .4rem; flex: 1; font-size: .82rem; font-weight: 700; }
.customer-downloads-page__toolbar input { min-height: 2.75rem; border: 1px solid var(--tz-border-strong); border-radius: .7rem; background: var(--tz-surface-card); padding: 0 .85rem; color: inherit; }
.customer-downloads-page__toolbar button, .customer-downloads-page__actions a { border: 0; border-radius: .7rem; background: var(--tz-action-primary); padding: .78rem 1rem; color: white; font-weight: 700; text-decoration: none; }
.customer-downloads-page__toolbar button:disabled { opacity: .55; }
.customer-downloads-page__state { border: 1px dashed var(--tz-border-strong); border-radius: 1rem; padding: 3rem 1rem; text-align: center; color: var(--tz-text-secondary); }
.customer-downloads-page__state--error { color: #b42318; }
.customer-downloads-page__grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 1rem; }
.customer-downloads-page__card { display: flex; gap: 1rem; border: 1px solid var(--tz-border-strong); border-radius: 1rem; background: var(--tz-surface-card); padding: 1rem; box-shadow: 0 14px 30px -24px rgb(15 23 42 / .35); }
.customer-downloads-page__card-icon { display: grid; place-items: center; width: 3.25rem; height: 3.25rem; flex: 0 0 auto; border-radius: .8rem; background: rgb(185 28 28 / .1); color: #b91c1c; font-size: .72rem; font-weight: 900; }
.customer-downloads-page__card-content { min-width: 0; flex: 1; }
.customer-downloads-page__card h2 { margin: 0; font-size: 1.05rem; }
.customer-downloads-page__card-content > p { margin: .45rem 0 0; color: var(--tz-text-secondary); font-size: .9rem; line-height: 1.55; }
.customer-downloads-page dl { display: grid; gap: .35rem; margin: .8rem 0; color: var(--tz-text-secondary); font-size: .78rem; }
.customer-downloads-page dl div { display: flex; justify-content: space-between; gap: .75rem; }
.customer-downloads-page dt { font-weight: 700; }
.customer-downloads-page dd { margin: 0; text-align: right; }
.customer-downloads-page__actions { display: flex; flex-wrap: wrap; gap: .5rem; }
.customer-downloads-page__actions a:first-child { background: transparent; color: var(--tz-action-primary); box-shadow: inset 0 0 0 1px var(--tz-action-primary); }
@media (max-width: 640px) { .customer-downloads-page__toolbar { align-items: stretch; flex-direction: column; } }
</style>

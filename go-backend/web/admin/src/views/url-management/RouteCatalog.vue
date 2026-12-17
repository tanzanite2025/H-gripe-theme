<template>
 <div class="space-y-4">
    <AdminPageHeader
      :title="pageMeta.title"
      :description="pageMeta.description"
    >
      <template #actions>
        <Button variant="outline" title="重新读取当前台账和最近检查结果" :disabled="loading || statsLoading" @click="refreshAll">
 <RefreshCw :class="['size-4', loading || statsLoading ? 'animate-spin': '']" />
          刷新
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStorefrontLanguageDisplayCard
      :model-value="filters.locale"
      :language-options="languageOptions"
      :disabled="loading || statsLoading"
      :loading="loading || statsLoading"
      aria-label="URL 路由台账语言"
      @update:model-value="selectLocale"
    />

    <AdminStatsGrid :items="statItems" />

    <StorefrontRouteCatalogFilterPanel
      :filters="filters"
      :stats="stats"
      :pagination-total="pagination.total"
      :locale-label="selectedLocaleLabel"
      :mode="mode"
      :loading="loading"
 @apply="applyFilters"
      @reset="resetFilters"
    />

    <StorefrontRouteCatalogTable
      :items="items"
      :pagination="pagination"
      :loading="loading"
      @open-detail="openDetail"
      @update-page="updatePage"
      @update-page-size="updatePageSize"
    />

    <StorefrontRouteCatalogDetailDialog
      v-model:open="detailOpen"
      :selected-entry="selectedEntry"
      :history-items="historyItems"
      :history-pagination="historyPagination"
      :latest-history-item="latestHistoryItem"
      :detail-loading="detailLoading"
      :history-loading="historyLoading"
      :can-edit="canEdit"
      @update-history-page="updateHistoryPage"
      @update-history-page-size="updateHistoryPageSize"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  CircleCheck,
  Eye,
  RefreshCw,
  Search,
  TriangleAlert,
} from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import StorefrontRouteCatalogDetailDialog from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogDetailDialog.vue'
import StorefrontRouteCatalogFilterPanel from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogFilterPanel.vue'
import StorefrontRouteCatalogTable from '@/components/admin/url-management/route-catalog/StorefrontRouteCatalogTable.vue'
import { Button } from '@/components/ui/button'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { type RouteCatalogMode, useStorefrontRouteCatalog } from '@/composables/url-management/useStorefrontRouteCatalog'
import { storefrontURLIssuesApi } from '@/modules/url-management/urlIssues'
import { useAuthStore } from '@/stores/auth'
import { useURLOperationStore } from '@/stores/urlOperation'

const props = withDefaults(defineProps<{
  mode?: RouteCatalogMode
}>(), {
  mode: 'catalog',
})

const authStore = useAuthStore()
const router = useRouter()
const urlOperationStore = useURLOperationStore()
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const canEdit = authStore.hasPermission('url:edit')
const checking = computed(() => urlOperationStore.running)
const queueingUncheckedRoutes = ref(false)

const {
  stats,
  mode,
  items,
  loading,
  statsLoading,
  detailLoading,
  historyLoading,
  detailOpen,
  selectedEntry,
  historyItems,
  filters,
  pagination,
  historyPagination,
  latestHistoryItem,
  applyPreset,
  refreshAll,
  applyFilters,
  resetFilters,
  updatePage,
  updatePageSize,
  openDetail,
  updateHistoryPage,
  updateHistoryPageSize,
} = useStorefrontRouteCatalog(canEdit)

const pageMeta = computed(() => ({
  catalog: {
    title: 'URL 管理 / 路由台账',
    description: '查看 AI 工具最近一次写入的路由检查结果',
  },
  canonical: {
    title: 'URL 管理 / Canonical 与冲突',
    description: '检查 Canonical 不一致与同路径来源冲突',
  },
}[props.mode]))

const statItems = computed(() => props.mode === 'canonical'
  ? [
      { key: 'total', label: '冲突 URL', value: stats.value.total, icon: Eye, tone: 'blue' },
      { key: 'canonical', label: 'Canonical 不一致', value: stats.value.canonical_mismatch, icon: TriangleAlert, tone: stats.value.canonical_mismatch ? 'amber' : 'gray' },
      { key: 'duplicate', label: '路径重复', value: stats.value.duplicate, icon: Eye, tone: stats.value.duplicate ? 'amber' : 'gray' },
      { key: 'checked', label: '已检查', value: stats.value.checked, icon: CircleCheck, tone: 'green' },
      { key: 'unchecked', label: '未检查', value: stats.value.unchecked, icon: RefreshCw, tone: stats.value.unchecked ? 'amber' : 'gray' },
    ]
  : [
      { key: 'total', label: 'URL 总量', value: stats.value.total, icon: Eye, tone: 'blue' },
      { key: 'healthy', label: '正常可用', value: stats.value.ok, icon: CircleCheck, tone: 'green' },
      { key: 'attention', label: '待优化路由', value: stats.value.needs_attention, icon: TriangleAlert, tone: stats.value.needs_attention ? 'amber' : 'gray' },
      { key: 'not-found', label: '404', value: stats.value.not_found, icon: Search, tone: stats.value.not_found ? 'coral' : 'gray' },
      {
        key: 'unchecked',
        label: '未检查',
        value: stats.value.unchecked,
        icon: RefreshCw,
        tone: stats.value.unchecked ? 'amber' : 'gray',
        onClick: showUncheckedRoutes,
        disabled: queueingUncheckedRoutes.value || checking.value,
        actionLabel: canEdit ? '加入问题队列' : '筛选未检查路由',
      },
      { key: 'duplicate', label: '路径重复', value: stats.value.duplicate, icon: Eye, tone: stats.value.duplicate ? 'amber' : 'gray' },
    ])
const selectedLocaleLabel = computed(() => supportedLanguages.localeName(filters.locale))

const showUncheckedRoutes = async (): Promise<void> => {
  if (props.mode !== 'catalog') return
  if (!canEdit) {
    filters.check_status = 'unchecked'
    pagination.page = 1
    applyFilters()
    return
  }
  if (!filters.locale || queueingUncheckedRoutes.value || checking.value) return

  queueingUncheckedRoutes.value = true
  try {
    const queuedCount = await storefrontURLIssuesApi.queueUnchecked(filters.locale)
    const scopeLabel = filters.locale === 'all' ? '全部语言' : '当前语言'
    toast.success(queuedCount
      ? `已将${scopeLabel} ${queuedCount} 条未检查 URL 放入问题队列`
      : `${scopeLabel}没有尚未检查的 URL`)
    await router.push({ name: 'URLIssues' })
  } catch (error) {
    console.error('Failed to queue unchecked storefront routes:', error)
    toast.error('未检查 URL 加入问题队列失败')
  } finally {
    queueingUncheckedRoutes.value = false
  }
}

const selectLocale = (locale: string | number): void => {
  const nextLocale = String(locale)
  if (!nextLocale || nextLocale === filters.locale) return
  filters.locale = nextLocale
  pagination.page = 1
  void refreshAll()
}

watch(
  () => props.mode,
  (mode, previousMode) => {
    applyPreset(mode, Boolean(previousMode))
  },
  { immediate: true },
)

onMounted(async () => {
  await supportedLanguages.fetchLanguages()
  if (!filters.locale && supportedLanguages.defaultLocale.value) {
    filters.locale = supportedLanguages.defaultLocale.value
  }
  await refreshAll()
})
</script>

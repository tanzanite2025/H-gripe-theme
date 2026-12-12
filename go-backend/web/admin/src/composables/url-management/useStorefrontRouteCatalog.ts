import { computed, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { storefrontRouteCatalogApi } from '@/modules/url-management/routeCatalog'
import type { SEOResourcePagination } from '@/modules/seo/types'
import type {
  StorefrontRouteCatalogEntry,
  StorefrontRouteCatalogListParams,
  StorefrontRouteCatalogStats,
  StorefrontRouteCheckResult,
} from '@/modules/url-management/routeCatalogTypes'
import { defaultStorefrontRouteCatalogStats } from '@/modules/url-management/routeCatalogStatsDefaults'

export type RouteCatalogMode = 'catalog' | 'canonical'

export interface StorefrontRouteCatalogFilters {
  search: string
  locale: string
  source_type: string
  entry_status: string
  check_status: string
  searchable: string
  search_profile_status: string
  includeAliases: boolean
}

const defaultPagination = (pageSize: number): SEOResourcePagination => ({
  page: 1,
  page_size: pageSize,
  total: 0,
  total_pages: 0,
})

export function useStorefrontRouteCatalog(canEdit: boolean) {
  const stats = ref<StorefrontRouteCatalogStats>(defaultStorefrontRouteCatalogStats())
  const items = ref<StorefrontRouteCatalogEntry[]>([])
  const loading = ref(false)
  const statsLoading = ref(false)
  const syncing = ref(false)
  const detailLoading = ref(false)
  const historyLoading = ref(false)
  const detailOpen = ref(false)
  const selectedEntry = ref<StorefrontRouteCatalogEntry | null>(null)
  const historyItems = ref<StorefrontRouteCheckResult[]>([])

  const filters = reactive<StorefrontRouteCatalogFilters>({
    search: '',
    // The view resolves the default from the supported-language registry;
    // keeping this empty avoids silently scoping operations to Chinese.
    locale: '',
    source_type: 'all',
    entry_status: 'all',
    check_status: 'all',
    searchable: 'all',
    search_profile_status: 'all',
    includeAliases: false,
  })
  const mode = ref<RouteCatalogMode>('catalog')

  const pagination = reactive<SEOResourcePagination>(defaultPagination(50))
  const historyPagination = reactive<SEOResourcePagination>(defaultPagination(10))
  const latestHistoryItem = computed(() => historyItems.value[0] || null)
  let loadRequestSequence = 0
  let statsRequestSequence = 0

  const listParams = (): StorefrontRouteCatalogListParams => ({
    page: pagination.page,
    page_size: pagination.page_size,
    ...(filters.search.trim() ? { search: filters.search.trim() } : {}),
    ...(filters.locale && filters.locale !== 'all' ? { locale: filters.locale } : {}),
    ...(filters.source_type !== 'all' && !(mode.value === 'canonical' && filters.source_type === 'alias')
      ? { source_type: filters.source_type }
      : {}),
    ...(filters.entry_status !== 'all' && !(mode.value === 'canonical' && filters.entry_status === 'alias')
      ? { entry_status: filters.entry_status }
      : {}),
    ...(filters.check_status !== 'all' ? { check_status: filters.check_status } : {}),
    ...(filters.entry_status === 'stale' ? { include_stale_when_checking: true } : {}),
    ...(filters.searchable !== 'all' ? { searchable: filters.searchable } : {}),
    ...(filters.search_profile_status !== 'all' ? { search_profile_status: filters.search_profile_status } : {}),
    ...(mode.value === 'canonical' ? { problem_scope: 'canonical' as const } : {}),
    include_aliases: filters.includeAliases,
  })

  const loadStats = async (silent = false): Promise<void> => {
    const requestSequence = ++statsRequestSequence
    statsLoading.value = true
    try {
      const locale = filters.locale !== 'all' ? filters.locale : undefined
      const nextStats = await storefrontRouteCatalogApi.stats(locale, mode.value === 'canonical' ? 'canonical' : undefined)
      if (requestSequence === statsRequestSequence) {
        stats.value = {
          ...defaultStorefrontRouteCatalogStats(),
          ...nextStats,
        }
      }
    } catch (error) {
      console.error('Failed to load storefront route catalog stats:', error)
      if (!silent) toast.error('URL 台账统计加载失败')
    } finally {
      if (requestSequence === statsRequestSequence) statsLoading.value = false
    }
  }

  const load = async (silent = false): Promise<void> => {
    const requestSequence = ++loadRequestSequence
    loading.value = true
    try {
      const response = await storefrontRouteCatalogApi.list(listParams())
      if (requestSequence === loadRequestSequence) {
        items.value = response.items
        Object.assign(pagination, response.pagination)
      }
    } catch (error) {
      console.error('Failed to load storefront route catalog:', error)
      if (!silent) toast.error('URL 台账加载失败')
    } finally {
      if (requestSequence === loadRequestSequence) loading.value = false
    }
  }

  const refreshAll = async (): Promise<void> => {
    await Promise.all([loadStats(), load()])
  }

  const refreshCatalogList = async (): Promise<void> => {
    await load()
  }

  const applyFilters = (): void => {
    pagination.page = 1
    void load()
  }

  const resetFilters = (): void => {
    filters.search = ''
    filters.source_type = 'all'
    filters.entry_status = 'all'
    filters.check_status = 'all'
    filters.searchable = 'all'
    filters.search_profile_status = 'all'
    filters.includeAliases = false
    applyPreset(mode.value, false)
    pagination.page = 1
    void load()
  }

  const applyPreset = (nextMode: RouteCatalogMode, reload = true): void => {
    mode.value = nextMode
    filters.entry_status = 'all'
    filters.check_status = 'all'
    if (nextMode === 'canonical' && filters.source_type === 'alias') {
      filters.source_type = 'all'
    }
    // Canonical conflicts are defined on canonical/duplicate entries; alias
    // rows are intentionally excluded so an alias status cannot create an
    // impossible `entry_status=alias AND problem_scope=canonical` query.
    filters.includeAliases = false
    pagination.page = 1
    if (reload) void refreshAll()
  }

  const updatePage = (page: number): void => {
    pagination.page = page
    void load()
  }

  const updatePageSize = (pageSize: number): void => {
    pagination.page_size = pageSize
    pagination.page = 1
    void load()
  }

  const syncCatalog = async (): Promise<void> => {
    if (!canEdit || syncing.value) return

    syncing.value = true
    try {
      const summary = await storefrontRouteCatalogApi.sync()
      pagination.page = 1
      await refreshAll()
      toast.success(`URL 台账已同步：${summary.entries || 0} 条，重复 ${summary.duplicates || 0} 条`)
    } catch (error) {
      console.error('Failed to sync storefront route catalog:', error)
      toast.error('URL 台账同步失败，请检查站点清单')
    } finally {
      syncing.value = false
    }
  }

  const loadDetail = async (id: number): Promise<void> => {
    detailLoading.value = true
    historyLoading.value = true
    try {
      const [entry, history] = await Promise.all([
        storefrontRouteCatalogApi.get(id),
        storefrontRouteCatalogApi.history(id, {
          page: historyPagination.page,
          page_size: historyPagination.page_size,
        }),
      ])
      selectedEntry.value = entry
      historyItems.value = history.items
      Object.assign(historyPagination, history.pagination)
    } catch (error) {
      console.error('Failed to load storefront route detail:', error)
      toast.error('URL 详情加载失败')
    } finally {
      detailLoading.value = false
      historyLoading.value = false
    }
  }

  const openDetail = async (item: StorefrontRouteCatalogEntry): Promise<void> => {
    selectedEntry.value = item
    detailOpen.value = true
    historyPagination.page = 1
    await loadDetail(item.id)
  }

  const updateHistoryPage = (page: number): void => {
    if (!selectedEntry.value) return
    historyPagination.page = page
    void loadDetail(selectedEntry.value.id)
  }

  const updateHistoryPageSize = (pageSize: number): void => {
    if (!selectedEntry.value) return
    historyPagination.page_size = pageSize
    historyPagination.page = 1
    void loadDetail(selectedEntry.value.id)
  }

  return {
    mode,
    stats,
    items,
    loading,
    statsLoading,
    syncing,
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
    refreshCatalogList,
    applyFilters,
    resetFilters,
    updatePage,
    updatePageSize,
    syncCatalog,
    openDetail,
    updateHistoryPage,
    updateHistoryPageSize,
  }
}

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { storefrontRouteCatalogApi } from '@/modules/url-management/routeCatalog'
import { defaultStorefrontRouteCatalogStats } from '@/modules/url-management/routeCatalogStatsDefaults'
import { useStorefrontRouteCatalog } from './useStorefrontRouteCatalog'

vi.mock('@/modules/url-management/routeCatalog', () => ({ storefrontRouteCatalogApi: { stats: vi.fn(), list: vi.fn(), sync: vi.fn() } }))
vi.mock('vue-sonner', () => ({ toast: { error: vi.fn(), success: vi.fn() } }))

beforeEach(() => {
  vi.resetAllMocks()
  vi.mocked(storefrontRouteCatalogApi.sync).mockResolvedValue({
    entries: 10,
    duplicates: 0,
    manifest_version: 'test',
    static_entries: 10,
    product_entries: 0,
    blog_entries: 0,
    alias_entries: 0,
  })
  vi.mocked(storefrontRouteCatalogApi.stats).mockResolvedValue(defaultStorefrontRouteCatalogStats())
  vi.mocked(storefrontRouteCatalogApi.list).mockResolvedValue({
    items: [], pagination: { page: 1, page_size: 50, total: 0, total_pages: 0 },
  })
})

describe('synchronizing the URL catalog', () => {
  it('refreshes catalog data after synchronizing the current storefront manifest', async () => {
    const scope = effectScope()
    const catalog = scope.run(() => useStorefrontRouteCatalog(true))!
    catalog.applyPreset('canonical', false)
    Object.assign(catalog.filters, { locale: 'zh_cn', search: 'old error', check_status: 'not_found' })
    catalog.pagination.page = 4
    await catalog.syncCatalog()
    expect(storefrontRouteCatalogApi.sync).toHaveBeenCalledExactlyOnceWith()
    expect(catalog.pagination.page).toBe(1)
    expect(storefrontRouteCatalogApi.stats).toHaveBeenCalled()
    expect(storefrontRouteCatalogApi.list).toHaveBeenCalled()
    expect(catalog.syncing.value).toBe(false)
    scope.stop()
  })

  it('releases the sync state after a failed sync so the user can retry', async () => {
    const scope = effectScope()
    const catalog = scope.run(() => useStorefrontRouteCatalog(true))!
    vi.mocked(storefrontRouteCatalogApi.sync).mockRejectedValueOnce(new Error('manifest unavailable'))
    await catalog.syncCatalog()
    expect(catalog.syncing.value).toBe(false)
    await catalog.syncCatalog()
    expect(storefrontRouteCatalogApi.sync).toHaveBeenCalledTimes(2)
    scope.stop()
  })

  it('requires edit access before synchronizing', async () => {
    const scope = effectScope()
    const readOnlyCatalog = scope.run(() => useStorefrontRouteCatalog(false))!
    await readOnlyCatalog.syncCatalog()
    const editableCatalog = scope.run(() => useStorefrontRouteCatalog(true))!
    await editableCatalog.syncCatalog()
    expect(storefrontRouteCatalogApi.sync).toHaveBeenCalledOnce()
    scope.stop()
  })
})

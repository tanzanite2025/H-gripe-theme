<template>
 <div class="space-y-4">
    <AdminPageHeader
      title="URL 管理 / 同步与检查"
      description="选择语言并复制检查指令，由已连接 MCP 工具的 AI 完成检查和结果回写"
    >
      <template #actions>
        <Button variant="outline" :disabled="!filters.locale || !canEdit" @click="copyAICheckInstructions">
          <Copy class="size-4" />
          复制检查指令
        </Button>
        <Button variant="outline" :disabled="loading || statsLoading" @click="refreshAll">
          <RefreshCw :class="['size-4', loading || statsLoading ? 'animate-spin': '']" />
          刷新已保存结果
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStorefrontLanguageDisplayCard
      :model-value="filters.locale"
      :language-options="languageOptions"
      :disabled="loading || statsLoading"
      :loading="loading"
      aria-label="URL 同步与检查语言"
      @update:model-value="selectLocale"
    />

    <section class="space-y-2 rounded-2xl border border-dashed border-border/80 bg-card px-4 py-3 text-[14px]">
      <p class="font-bold text-foreground">
        检查步骤
      </p>
      <p class="leading-relaxed text-muted-foreground">
        选择语言，复制指令并发送给已连接此工具的 AI。AI 会同步当前路由清单，检查该语言全部可检查路径，等待任务完成并确认结果已写回台账。任务仍在运行时，AI 会使用返回的任务 ID 继续查询。
      </p>
      <p class="text-muted-foreground">
        MCP 传输 <code class="font-mono text-foreground">Streamable HTTP</code>
        · 接口 <code class="font-mono text-foreground">{{ mcpEndpoint }}</code>
        · 工具 <code class="font-mono text-foreground">check_storefront_route_catalog</code>
        · 所需权限 <code class="font-mono text-foreground">url:view + url:edit</code>
      </p>
      <p class="leading-relaxed text-muted-foreground">
        首次使用时，在 MCP 客户端配置接口地址和后台认证请求头。请求需携带 <code class="font-mono">admin_auth_token</code>、<code class="font-mono">admin_csrf_token</code> Cookie，并将 CSRF 值放入 <code class="font-mono">X-CSRF-Token</code> 请求头；复制的指令不包含凭据。
      </p>
    </section>

    <AdminStatsGrid :items="statItems" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { CircleCheck, Copy, RefreshCw, TriangleAlert } from '@lucide/vue'
import { toast } from 'vue-sonner'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatsGrid from '@/components/admin/AdminStatsGrid.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import { Button } from '@/components/ui/button'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { useStorefrontRouteCatalog } from '@/composables/url-management/useStorefrontRouteCatalog'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const canEdit = authStore.hasPermission('url:view') && authStore.hasPermission('url:edit')
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const {
  stats,
  loading,
  statsLoading,
  filters,
  pagination,
  refreshAll,
} = useStorefrontRouteCatalog(canEdit)

const selectedLocaleLabel = computed(() => supportedLanguages.localeName(filters.locale))
const mcpEndpoint = computed(() => `${window.location.origin}/api/admin/urls/mcp`)

const copyAICheckInstructions = async (): Promise<void> => {
  if (!filters.locale || !canEdit) return

  const instructions = [
    '请调用 URL 路由检查 MCP 工具，完成检查、核对结果回写并输出诊断结论。',
    '',
    `检查语言：${selectedLocaleLabel.value}（${filters.locale}）`,
    `MCP 接口：${mcpEndpoint.value}`,
    '工具名称：check_storefront_route_catalog',
    '',
    '如果 MCP 客户端尚未配置此接口，先使用页面列出的 Streamable HTTP 地址和认证请求头完成连接配置。认证 Cookie 只放在 MCP 客户端配置中，不要粘贴到对话里。',
    '首次调用工具时传入 locale 和 wait_seconds=5。若返回 status 为 queued 或 running，记录 task_id，并重复调用同一工具，传入相同 locale、task_id 和 wait_seconds=30，直到 status 为 completed 或 failed。',
    '只有 status=completed、checked=eligible、remaining=0 且 results_verified=true 时，才报告完整完成。返回检查计数、结果分类、异常路径；如有 verification_error，也说明错误和当前进度。',
    '对每条异常路径，结合 route_key、source_type、source_key 和 path 搜索对应的路由清单、页面组件和后端检查逻辑，说明根因及证据文件位置。只检查并汇报，不修改代码或配置。',
    '',
    '工具涉及代码入口：',
    'go-backend/internal/api/admin/urlmanagement/storefront_route_catalog_mcp_check_tool_handler.go',
    'go-backend/internal/api/admin/urlmanagement/routes_handler.go',
    'go-backend/internal/service/storefront_route_catalog_tasks.go',
    'go-backend/internal/service/storefront_route_catalog_checker.go',
    'go-backend/internal/repository/storefront_route_catalog_repository.go',
    '',
    '检查器覆盖 HTTP 状态、重定向、别名目标、Canonical、响应时间和请求错误。业务交互和页面文案需要结合对应页面代码另行分析。',
  ].join('\n')

  try {
    await navigator.clipboard.writeText(instructions)
    toast.success('AI 路由检查指令已复制')
  } catch (error) {
    console.error('Failed to copy URL route catalog AI instructions:', error)
    toast.error('复制失败，请检查浏览器剪贴板权限')
  }
}

const selectLocale = (locale: string | number): void => {
  const nextLocale = String(locale)
  if (!nextLocale || nextLocale === filters.locale) return
  filters.locale = nextLocale
  pagination.page = 1
  void refreshAll()
}

const statItems = computed(() => [
  { key: 'checked', label: '已检查', value: stats.value.checked, icon: CircleCheck, tone: 'green' },
  { key: 'unchecked', label: '未检查', value: stats.value.unchecked, icon: RefreshCw, tone: stats.value.unchecked ? 'amber' : 'gray' },
  { key: 'attention', label: '当前异常路由', value: stats.value.needs_attention, icon: TriangleAlert, tone: stats.value.needs_attention ? 'coral' : 'gray' },
])

onMounted(() => {
  void (async () => {
    await supportedLanguages.fetchLanguages()
    if (!filters.locale && supportedLanguages.defaultLocale.value) {
      filters.locale = supportedLanguages.defaultLocale.value
    }
    await refreshAll()
  })()
})
</script>

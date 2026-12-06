<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="服务中心 / 服务总览"
      description="显示当前环境中检测到的服务连接状态。"
    >
      <template #actions>
        <select
          v-model="environmentFilter"
          class="h-9 border bg-background px-3 text-sm"
          aria-label="筛选服务环境"
          :disabled="loading"
          @change="changeEnvironment"
        >
          <option value="">全部环境</option>
          <option v-for="option in opsEnvironmentOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <Button size="icon" variant="outline" title="刷新服务状态" :disabled="loading" @click="loadOverview">
          <RefreshCw :class="['size-4', loading ? 'animate-spin' : '']" />
        </Button>
      </template>
    </AdminPageHeader>

    <section class="flex flex-wrap items-center justify-between gap-2 border border-dashed border-border/80 bg-muted/20 px-4 py-3">
      <p class="text-sm font-medium">当前环境：{{ currentEnvironmentLabel }}</p>
      <p v-if="generatedLabel && !loading" class="text-[14px] text-muted-foreground">更新于 {{ generatedLabel }}</p>
    </section>

    <section class="space-y-3">
      <h2 class="text-base font-black">服务连接</h2>

      <div v-if="loading" class="border border-dashed p-6 text-center text-[14px] text-muted-foreground" aria-live="polite">
        正在读取服务状态…
      </div>

      <div v-else-if="loadError" class="border border-dashed border-destructive/40 p-6 text-center text-[14px] text-destructive" role="alert">
        {{ loadError }}
      </div>

      <div v-else-if="connectedProviders.length === 0" class="flex flex-col items-center gap-3 border border-dashed p-8 text-center">
        <p class="text-[14px] text-muted-foreground">{{ emptyStateMessage }}</p>
        <Button variant="outline" size="sm" @click="navigateTo('/services/connectors')">
          配置连接
          <ChevronRight class="size-4" />
        </Button>
      </div>

      <div v-else class="grid gap-3 sm:grid-cols-2">
        <button
          v-for="provider in connectedProviders"
          :key="provider.id"
          type="button"
          class="group flex items-center justify-between gap-3 border bg-card p-4 text-left transition-colors"
          :class="provider.route ? 'hover:border-primary/60 hover:bg-muted/20' : 'cursor-default opacity-80'"
          :disabled="!provider.route"
          @click="openProvider(provider)"
        >
          <span class="flex min-w-0 items-center gap-3">
            <span class="flex size-10 shrink-0 items-center justify-center border bg-muted/40">
              <component :is="providerIcon(provider.id)" class="size-5" />
            </span>
            <span class="truncate text-sm font-black">{{ provider.label }}</span>
          </span>
          <span class="flex shrink-0 items-center gap-2">
            <AdminStatusBadge :tone="providerTone(provider.status)">
              {{ statusLabel(provider.status) }}
            </AdminStatusBadge>
            <ChevronRight v-if="provider.route" class="size-4 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
          </span>
        </button>
      </div>
    </section>

    <details v-if="networkItems.length" class="border bg-card">
      <summary class="flex cursor-pointer items-center justify-between gap-3 px-4 py-3 text-sm font-black">
        <span>网络记录</span>
        <span class="text-[14px] font-normal text-muted-foreground">{{ networkItems.length }} 项</span>
      </summary>
      <div class="divide-y border-t border-dashed">
        <button
          v-for="item in networkItems"
          :key="item.key"
          type="button"
          class="flex w-full items-start justify-between gap-3 px-4 py-3 text-left hover:bg-muted/20"
          @click="openNetworkItem(item)"
        >
          <span class="min-w-0">
            <span class="block truncate text-sm font-bold">{{ item.name }}</span>
            <span class="mt-1 block truncate font-mono text-[14px] text-muted-foreground">{{ networkTargetLabel(item) }}</span>
            <span class="mt-1 block truncate text-[14px] text-muted-foreground">
              {{ networkKindLabel(item.kind) }} · {{ networkScopeLabel(item.scope) }} · {{ networkOwnerLabel(item) }} · {{ networkManagerLabel(item.managed_by) }}
            </span>
          </span>
          <AdminStatusBadge class="shrink-0" :tone="networkStateTone(item)">
            {{ networkStateLabel(item) }}
          </AdminStatusBadge>
        </button>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronRight, Cloud, GitBranch, RefreshCw, Server } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import servicesApi, {
  type ServiceCenterOverview,
  type ServiceCenterProvider,
} from '@/api/services'
import type { OpsEnvironment, OpsNetworkSummaryItem } from '@/api/ops'
import {
  environmentLabel,
  opsEnvironmentOptions,
  readOpsEnvironmentQuery,
  withOpsEnvironmentQuery,
} from '@/lib/opsEnvironment'

type ServiceCenterConnectionStatusCard = Pick<ServiceCenterProvider, 'id' | 'label' | 'route' | 'status'>

const router = useRouter()
const route = useRoute()
const loading = ref(false)
const loadError = ref('')
const serviceOverview = ref<ServiceCenterOverview | null>(null)
const environmentFilter = ref<OpsEnvironment | ''>(readOpsEnvironmentQuery(route.query.environment))
const networkItems = computed<OpsNetworkSummaryItem[]>(() => serviceOverview.value?.network?.items || [])

const connectedProviders = computed<ServiceCenterConnectionStatusCard[]>(() => {
  const providers = serviceOverview.value?.providers || []
  const connected = providers.filter((provider) => provider.connection_count > 0)
  const githubProviders = connected.filter((provider) => provider.id === 'github' || provider.id === 'ghcr')
  const entries: ServiceCenterConnectionStatusCard[] = connected
    .filter((provider) => provider.id !== 'github' && provider.id !== 'ghcr')
    .map(({ id, label, route, status }) => ({ id, label, route, status }))

  if (githubProviders.length > 0) {
    let status = githubProviders[0].status
    if (githubProviders.some((provider) => provider.status === 'attention')) {
      status = 'attention'
    } else if (githubProviders.some((provider) => provider.status === 'pending')) {
      status = 'pending'
    } else if (githubProviders.some((provider) => provider.status === 'active')) {
      status = 'active'
    }

    entries.push({
      id: 'github',
      label: githubProviders.map((provider) => provider.label).join(' / '),
      route: '/services/github',
      status,
    })
  }

  return entries
})
const currentEnvironmentLabel = computed(() => (
  environmentFilter.value
    ? environmentLabel(serviceOverview.value?.environment || environmentFilter.value)
    : '全部环境'
))
const emptyStateMessage = computed(() => (
  environmentFilter.value
    ? `${currentEnvironmentLabel.value}环境暂无已配置的服务连接`
    : '全部环境暂无已配置的服务连接'
))
const generatedLabel = computed(() => (
  serviceOverview.value?.generated_at ? formatDate(serviceOverview.value.generated_at) : ''
))

const loadOverview = async (): Promise<void> => {
  loading.value = true
  loadError.value = ''
  try {
    serviceOverview.value = await servicesApi.getOverview(environmentFilter.value || undefined)
  } catch (error: any) {
    serviceOverview.value = null
    loadError.value = error?.response?.data?.message || error?.response?.data?.error || '服务状态读取失败，请刷新重试。'
  } finally {
    loading.value = false
  }
}

const changeEnvironment = (): void => {
  void router.replace({ query: withOpsEnvironmentQuery(route.query, environmentFilter.value) })
  void loadOverview()
}

const navigateTo = (path: string, extraQuery: Record<string, string> = {}): void => {
  const query: Record<string, string> = { ...extraQuery }
  if (path !== '/ops/vps' && environmentFilter.value) query.environment = environmentFilter.value
  void router.push({ path, query })
}

const openProvider = (provider: ServiceCenterConnectionStatusCard): void => {
  if (provider.route) navigateTo(provider.route)
}

const openNetworkItem = (item: OpsNetworkSummaryItem): void => {
  if (item.managed_by === 'cloudflare') {
    navigateTo('/services/cloudflare', { tab: 'zones' })
    return
  }
  if (item.vps_binding_id || item.owner_kind === 'vps') {
    navigateTo('/ops/vps')
    return
  }
  if (item.domain_binding_id || item.owner_kind === 'domain') {
    navigateTo('/ops/domains')
    return
  }
  navigateTo('/ops/vps')
}

const networkKindLabel = (value: string): string => ({
  rule: '声明规则',
  domain_dns: 'DNS / 边缘派生',
}[value] || value || '网络记录')

const networkScopeLabel = (value: string): string => ({
  os_firewall: '主机防火墙',
  gateway: '共享网关',
  edge: '边缘代理',
  dns: 'DNS',
  origin: '源站',
}[value] || value || '未分类')

const networkManagerLabel = (value: string): string => ({
  cloudflare: 'Cloudflare',
  hostinger: 'Hostinger',
  os_firewall: '主机防火墙',
  manual: '手动登记',
  other: '其他',
}[value] || value || '未指定')

const networkOwnerLabel = (item: OpsNetworkSummaryItem): string => (
  item.owner_name
  || item.vps_name
  || item.project_name
  || item.domain_name
  || item.connector_name
  || ({
    vps: 'VPS',
    project: '项目',
    domain: '域名',
    connector: '服务连接',
    manual: '手动登记',
  }[item.owner_kind] || '未指定')
)

const networkTargetLabel = (item: OpsNetworkSummaryItem): string => {
  const protocol = item.protocol ? item.protocol.toUpperCase() : ''
  if (item.ports) return [protocol, item.ports].filter(Boolean).join(' ')
  if (item.target) return item.target
  return networkScopeLabel(item.scope)
}

const networkStateLabel = (item: OpsNetworkSummaryItem): string => {
  if (item.observed_state === 'error' || item.effective_state === 'error') return '检查异常'
  if (item.observed_state === 'drifted' || item.effective_state === 'drifted') return '发现漂移'
  if (item.observed_state === 'unknown' || item.effective_state === 'unknown') return '待验证'
  if (item.observed_state === 'closed' || item.effective_state === 'closed') return '已关闭'
  if (item.observed_state === 'restricted' || item.effective_state === 'restricted') return '受限'
  return item.kind === 'domain_dns' ? '已登记' : '已确认'
}

const networkStateTone = (item: OpsNetworkSummaryItem): AdminStatusTone => {
  if (item.observed_state === 'error' || item.effective_state === 'error') return 'coral'
  if (item.observed_state === 'drifted' || item.effective_state === 'drifted') return 'amber'
  if (item.observed_state === 'unknown' || item.effective_state === 'unknown') return 'amber'
  if (item.observed_state === 'closed' || item.effective_state === 'closed') return 'gray'
  return 'green'
}

const providerIcon = (provider: string) => ({
  cloudflare: Cloud,
  hostinger: Server,
  github: GitBranch,
}[provider] || Cloud)

const statusLabel = (status: ServiceCenterProvider['status']): string => ({
  active: '已连接',
  attention: '需要处理',
  pending: '待验证',
  not_connected: '未连接',
  not_configured: '未接入',
}[status] || status)

const providerTone = (status: ServiceCenterProvider['status']): AdminStatusTone => (
  status === 'active' ? 'green' : status === 'attention' ? 'coral' : status === 'pending' ? 'amber' : 'gray'
)

const formatDate = (value: string): string => new Date(value).toLocaleString('zh-CN')

watch(() => route.query.environment, (value) => {
  const nextEnvironment = readOpsEnvironmentQuery(value)
  if (nextEnvironment === environmentFilter.value) return
  environmentFilter.value = nextEnvironment
  void loadOverview()
})

onMounted(() => {
  void loadOverview()
})
</script>

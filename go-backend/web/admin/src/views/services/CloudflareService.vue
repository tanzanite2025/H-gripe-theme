<template>
 <div class="space-y-4">
    <AdminPageHeader title="服务中心 / Cloudflare" description="查看 Cloudflare 授权、Zone/DNS、代理/TLS 与 Cache Rules 的实际状态">
      <template #actions>
        <select
          v-model="environmentFilter"
 class="h-9 border bg-background px-3 text-sm"
          aria-label="筛选 Cloudflare 环境"
          :disabled="loading || Boolean(oauthPending)"
          @change="changeEnvironment"
        >
          <option value="">全部环境</option>
          <option v-for="option in opsConnectorEnvironmentOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </select>
        <Button size="icon" variant="outline" title="刷新 Cloudflare 状态" :disabled="loading" @click="loadCloudflare">
 <RefreshCw :class="['size-4', loading ? 'animate-spin': '']" />
        </Button>
        <Button
          v-if="canManage"
          :disabled="Boolean(oauthPending)"
          :title="connections.some((connection) => connection.credential_configured) ? '重新授权 Cloudflare' : '连接 Cloudflare'"
          @click="startOAuth()"
        >
 <LoaderCircle v-if="oauthPending" class="size-4 animate-spin" />
 <KeyRound v-else class="size-4" />
          {{ connections.some((connection) => connection.credential_configured) ? '重新授权' : '连接 Cloudflare' }}
        </Button>
      </template>
    </AdminPageHeader>

    <section aria-labelledby="cloudflare-configuration-guidance" class="space-y-3 border bg-card p-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 id="cloudflare-configuration-guidance" class="text-sm font-black">Cloudflare 配置建议与快捷入口</h2>
          <p class="mt-1 text-[14px] text-muted-foreground">下方是生产配置建议。请在 Cloudflare 控制台查看实际设置。</p>
        </div>
        <select
          v-if="!loading && zones.length"
          v-model="selectedCloudflareDashboardZoneKey"
          aria-label="选择快捷入口对应的 Cloudflare Zone"
          class="h-9 max-w-full border bg-background px-3 text-sm"
        >
          <option v-for="zone in zones" :key="zoneKey(zone)" :value="zoneKey(zone)">
            {{ zone.name }} · {{ environmentLabel(zone.environment) }} · {{ zone.connector_name }}
          </option>
        </select>
      </div>
      <p v-if="!selectedCloudflareDashboardZone?.account_id" class="text-[14px] text-muted-foreground">
        打开控制台后，请选择对应的 Cloudflare 账户或站点。
      </p>
      <ul class="divide-y border-t">
        <li
          v-for="setting in cloudflareRecommendedSettings"
          :key="setting.label"
          class="flex flex-wrap items-center justify-between gap-2 py-3 last:pb-0"
        >
          <div class="min-w-0 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-sm font-bold">{{ setting.label }}</p>
              <AdminStatusBadge :tone="setting.tone">{{ setting.recommendation }}</AdminStatusBadge>
            </div>
            <p class="text-[14px] text-muted-foreground">{{ setting.description }}</p>
          </div>
          <Button
            as="a"
            size="sm"
            variant="outline"
            :href="setting.href"
            :aria-label="`${setting.linkLabel} · ${setting.label}（新标签页）`"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ setting.linkLabel }}
            <ExternalLink aria-hidden="true" class="size-3.5" />
          </Button>
        </li>
      </ul>
    </section>

    <section v-if="loading" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
      正在读取 Cloudflare 授权和线上配置…
    </section>

    <section v-else-if="loadError" class="border border-dashed p-8 text-center text-sm text-rose-700">
      {{ loadError }}
    </section>

    <section v-else-if="!hasLiveCloudflareAccess" class="space-y-3 border bg-card p-4">
      <div>
        <h2 class="text-sm font-black">{{ connections.length ? 'Cloudflare 尚未完成授权' : '尚未连接 Cloudflare' }}</h2>
        <p class="mt-1 text-[14px] text-muted-foreground">授权并成功读取后，这里才会显示 Cloudflare 实际返回的 Zone、DNS、代理 / TLS 和 Cache Rules。</p>
      </div>
      <div v-if="connections.length" class="divide-y border-t border-dashed">
        <article v-for="connection in connections" :key="connection.id" class="py-3 first:pt-3 last:pb-0">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-sm font-bold">{{ connection.name }}</p>
              <p class="mt-1 text-[14px] text-muted-foreground">{{ environmentLabel(connection.environment) }}</p>
            </div>
            <AdminStatusBadge :tone="liveConnectionTone(connection)">
              {{ liveConnectionStatusLabel(connection) }}
            </AdminStatusBadge>
          </div>
          <p class="mt-2 text-[14px] text-muted-foreground">
            {{ connection.read_error || (connection.credential_configured ? 'Cloudflare API 尚未读取成功' : '尚未配置 Cloudflare 授权凭据') }}
          </p>
          <p v-if="connection.last_tested_at" class="mt-1 text-[14px] text-muted-foreground">
            最近测试 {{ formatDate(connection.last_tested_at) }} · {{ testLabel(connection.last_test_status) }}
          </p>
        </article>
      </div>
      <p v-else class="border-t border-dashed pt-3 text-[14px] text-muted-foreground">
        当前环境没有 Cloudflare 连接。
      </p>
    </section>

    <template v-else>
    <section class="grid gap-3 sm:grid-cols-2 xl:grid-cols-6">
 <div v-for="item in summaryItems" :key="item.label" class="border bg-card p-3">
 <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ item.label }}</p>
 <p class="mt-2 text-2xl font-black" :class="item.tone">{{ item.value }}</p>
      </div>
    </section>

    <section class="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
      <button
        v-for="item in capabilityItems"
        :key="item.key"
        type="button"
        class="border border-dashed border-border/80 bg-card p-3 text-left transition-colors hover:border-primary/50 hover:bg-muted/20"
        @click="activeTab = item.tab"
      >
        <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ item.label }}</p>
        <p class="mt-2 text-sm font-black">{{ item.value }}</p>
        <p class="mt-1 text-[14px] text-muted-foreground">{{ item.detail }}</p>
      </button>
    </section>

    <Tabs v-model="activeTab">
      <TabsList variant="line" class="max-w-full overflow-x-auto">
        <TabsTrigger value="connections"><Link2 class="size-3.5" />授权与权限</TabsTrigger>
        <TabsTrigger value="zones"><Globe2 class="size-3.5" />Zone / DNS</TabsTrigger>
        <TabsTrigger value="cache"><Gauge class="size-3.5" />Cache Rules</TabsTrigger>
        <TabsTrigger value="status"><Activity class="size-3.5" />状态</TabsTrigger>
      </TabsList>

 <TabsContent value="connections" class="mt-3">
 <div v-if="connections.length === 0" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
          尚未连接 Cloudflare
        </div>
 <section v-else class="grid gap-3 xl:grid-cols-2">
 <article v-for="connection in connections" :key="connection.id" class="border bg-card p-4">
 <div class="flex items-start justify-between gap-4">
 <div class="min-w-0">
 <p class="truncate font-black">{{ connection.name }}</p>
 <p class="mt-1 text-[14px] text-muted-foreground">{{ environmentLabel(connection.environment) }}</p>
              </div>
              <AdminStatusBadge :tone="liveConnectionTone(connection)">
                {{ liveConnectionStatusLabel(connection) }}
              </AdminStatusBadge>
            </div>

 <dl class="mt-5 grid gap-3 text-[14px] sm:grid-cols-2">
              <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">授权</dt>
 <dd class="mt-1 font-bold">{{ connection.credential_configured ? '已配置': '待配置'}}</dd>
              </div>
              <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">权限范围</dt>
 <dd class="mt-1 truncate font-bold" :title="connection.scopes">{{ connection.scopes || '-'}}</dd>
              </div>
              <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">最近测试</dt>
 <dd class="mt-1 font-bold">{{ formatDate(connection.last_tested_at) }}</dd>
              </div>
              <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">测试状态</dt>
 <dd class="mt-1 font-bold">{{ testLabel(connection.last_test_status) }}</dd>
              </div>
            </dl>

 <p v-if="connection.last_error" class="mt-4 border-l-2 border-rose-500 pl-3 text-[14px] text-rose-700">
              {{ connection.last_error }}
            </p>
            <p v-if="connection.read_error" class="mt-2 border-l-2 border-amber-500 pl-3 text-[14px] text-amber-800">
              {{ connection.read_error }}
            </p>

 <div v-if="canManage" class="mt-5 flex justify-end gap-2 border-t border-dashed pt-3">
              <Button
                size="icon"
                variant="outline"
                :title="`测试连接 ${connection.name}`"
                :disabled="testingID === connection.id || Boolean(oauthPending)"
                @click="testConnection(connection.id)"
              >
 <LoaderCircle v-if="testingID === connection.id" class="size-4 animate-spin" />
 <PlugZap v-else class="size-4" />
              </Button>
              <Button
                size="icon"
                variant="outline"
                :title="`重新授权 ${connection.name}`"
                :disabled="Boolean(oauthPending)"
                @click="startOAuth(connection.id)"
              >
 <KeyRound class="size-4" />
              </Button>
            </div>
          </article>
        </section>
      </TabsContent>

 <TabsContent value="zones" class="mt-3">
 <div v-if="zones.length === 0" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
          Cloudflare 当前没有返回 Zone
        </div>
 <section v-else class="space-y-3">
 <article v-for="zone in zones" :key="zoneKey(zone)" class="border bg-card">
 <div class="flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3">
 <div class="min-w-0">
 <p class="truncate font-black">{{ zone.name }}</p>
 <p class="mt-1 text-[14px] text-muted-foreground">
                  {{ environmentLabel(zone.environment) }} · {{ zone.connector_name }} · Cloudflare 实时读取
                </p>
              </div>
              <div class="flex items-center gap-2">
                <AdminStatusBadge :tone="zone.status === 'active' ? 'green' : 'amber'">{{ zone.status || '状态未知' }}</AdminStatusBadge>
                <span class="text-[14px] text-muted-foreground">SSL/TLS {{ zone.ssl_mode || '未读取' }}</span>
              </div>
            </div>
            <div v-if="zone.read_errors.length" class="space-y-1 border-b border-amber-200 bg-amber-50/70 px-4 py-3 text-[14px] text-amber-900">
              <p v-for="error in zone.read_errors" :key="error">{{ error }}</p>
            </div>
            <div v-if="zone.records.length" class="divide-y">
              <div v-for="record in zone.records" :key="record.id" class="grid gap-3 px-4 py-3 text-[14px] sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)_auto] sm:items-center">
                <span class="truncate font-mono font-bold">{{ record.name }}</span>
                <span class="font-mono">{{ record.type }}</span>
                <span class="truncate font-mono text-muted-foreground" :title="record.content">{{ record.content || '—' }}</span>
                <AdminStatusBadge :tone="record.proxied ? 'green' : 'gray'">
                  {{ record.proxied ? '已代理' : '仅 DNS' }}
                </AdminStatusBadge>
              </div>
            </div>
            <div v-else-if="!zone.read_errors.length" class="p-6 text-center text-[14px] text-muted-foreground">
              Cloudflare 没有返回 DNS 记录。
            </div>
          </article>
        </section>
      </TabsContent>

 <TabsContent value="cache" class="mt-3">
 <div class="flex flex-wrap items-center justify-between gap-2 border bg-card p-3">
          <select
            v-model="cacheTargetKey"
 class="h-9 min-w-64 border bg-background px-3 text-sm"
            aria-label="选择 Cloudflare Cache Rules Zone"
            :disabled="cacheTargets.length === 0 || cacheLoading"
          >
            <option v-for="target in cacheTargets" :key="target.key" :value="target.key">
              {{ target.zone }} · {{ environmentLabel(target.environment) }}
            </option>
          </select>
          <Button
            size="icon"
            variant="outline"
            title="刷新 Cache Rules"
            :disabled="cacheLoading || !selectedCacheTarget"
            @click="loadCacheRules"
          >
 <RefreshCw :class="['size-4', cacheLoading ? 'animate-spin': '']" />
          </Button>
        </div>

 <div v-if="cacheTargets.length === 0" class="mt-3 border border-dashed p-8 text-center text-sm text-muted-foreground">
          当前 Cloudflare 账号没有已读取的 Zone
        </div>
 <div v-else-if="cacheLoading" class="mt-3 border border-dashed p-8 text-center text-sm text-muted-foreground">
          正在读取 Cache Rules
        </div>
 <div v-else-if="cacheRules" class="mt-3 space-y-3">
 <section class="grid gap-3 md:grid-cols-3">
 <div class="border bg-card p-4">
 <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">来源策略</p>
 <p class="mt-3 text-sm font-black">{{ cacheOriginPolicyLabel(cacheRules.origin_cache_control_status) }}</p>
 <AdminStatusBadge class="mt-3" :tone="cacheOriginPolicyTone(cacheRules.origin_cache_control_status)">
                {{ cacheRules.origin_cache_control_status }}
              </AdminStatusBadge>
            </div>
 <div class="border bg-card p-4">
 <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">Ruleset</p>
 <p class="mt-3 truncate text-sm font-black" :title="cacheRules.ruleset_name || ''">
                {{ cacheRules.ruleset_name || '未配置' }}
              </p>
 <AdminStatusBadge class="mt-3" :tone="cacheRules.ruleset_configured ? 'green': 'gray'">
                {{ cacheRules.ruleset_configured ? '已读取' : '无规则' }}
              </AdminStatusBadge>
            </div>
 <div class="border bg-card p-4">
 <p class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">规则数</p>
 <p class="mt-3 text-sm font-black">{{ cacheRules.rules.length }}</p>
 <p class="mt-3 text-[14px] text-muted-foreground">{{ cacheRules.zone }}</p>
            </div>
          </section>

 <div v-if="cacheRules.rules.length === 0" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
            该 Zone 没有 Cache Rules
          </div>
 <section v-else class="divide-y border bg-card">
 <article v-for="rule in cacheRules.rules" :key="rule.id" class="grid gap-4 px-4 py-4 lg:grid-cols-[minmax(0,1fr)_minmax(10rem,0.7fr)_auto] lg:items-center">
 <div class="min-w-0">
 <div class="flex flex-wrap items-center gap-2">
 <p class="truncate text-sm font-black">{{ rule.description || rule.id }}</p>
                  <AdminStatusBadge :tone="cacheRuleOriginTone(rule.origin_cache_control_status)">
                    {{ cacheOriginPolicyLabel(rule.origin_cache_control_status) }}
                  </AdminStatusBadge>
                </div>
 <p class="mt-2 truncate font-mono text-[14px] text-muted-foreground" :title="rule.expression">{{ rule.expression }}</p>
              </div>
 <dl class="grid grid-cols-2 gap-3 text-[14px]">
                <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">动作</dt>
 <dd class="mt-1 font-bold">{{ rule.action || '-'}}</dd>
                </div>
                <div>
 <dt class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">Edge TTL</dt>
 <dd class="mt-1 font-bold">{{ rule.edge_ttl_mode || '-'}}</dd>
                </div>
              </dl>
 <div class="flex items-center justify-between gap-3 lg:justify-end">
 <span class="text-[14px] font-bold">{{ rule.enabled ? '已启用': '已停用'}}</span>
                <Switch
                  size="sm"
                  :model-value="rule.enabled"
                  :disabled="!canManage || cacheMutationRuleID === rule.id"
                  :aria-label="`${rule.enabled ? '停用' : '启用'}缓存规则 ${rule.description || rule.id}`"
                  @update:model-value="requestRuleEnabledChange(rule, Boolean($event))"
                />
              </div>
            </article>
          </section>
        </div>
      </TabsContent>

 <TabsContent value="status" class="mt-3">
 <div v-if="connections.length === 0" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
          暂无连接状态记录
        </div>
 <section v-else class="divide-y border bg-card">
 <div v-for="connection in connections" :key="`status-${connection.id}`" class="grid gap-2 px-4 py-3 text-[14px] sm:grid-cols-[minmax(0,1fr)_auto_auto] sm:items-center">
 <div class="min-w-0">
 <p class="truncate font-bold">{{ connection.name }}</p>
 <p class="mt-1 truncate text-[14px] text-muted-foreground">{{ connection.read_error || connection.last_error || '无最近错误'}}</p>
            </div>
            <span>{{ formatDate(connection.last_tested_at) }}</span>
            <AdminStatusBadge :tone="testTone(connection.last_test_status)">
              {{ testLabel(connection.last_test_status) }}
            </AdminStatusBadge>
          </div>
        </section>
      </TabsContent>
    </Tabs>

    <AdminConfirmDialog
      :open="Boolean(pendingRuleChange)"
      title="变更 Cloudflare Cache Rule"
      :description="pendingRuleChangeDescription"
      confirm-label="应用变更"
      :destructive="Boolean(pendingRuleChange?.rule.enabled && !pendingRuleChange?.enabled)"
      @update:open="handleRuleChangeDialog"
      @confirm="applyPendingRuleChange"
    />
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { Activity, ExternalLink, Gauge, Globe2, KeyRound, Link2, LoaderCircle, PlugZap, RefreshCw } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { opsConnectorEnvironmentOptions } from '@/modules/ops/opsConnectorBindingForm'
import AdminConfirmDialog from '@/components/admin/AdminConfirmDialog.vue'
import servicesApi, {
  type CloudflareCacheRule,
  type CloudflareCacheRules,
  type ServiceCenterCloudflareConnection,
  type ServiceCenterCloudflare,
} from '@/api/services'
import type { LiveDomainZoneConfiguration, OpsEnvironment } from '@/api/ops'
import { readOpsEnvironmentQuery, withOpsEnvironmentQuery } from '@/lib/opsEnvironment'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const canManage = computed(() => authStore.hasPermission('services:manage'))
const loading = ref(false)
const loadError = ref('')
const oauthPending = ref(false)
const testingID = ref(0)
const cloudflareTabs = ['connections', 'zones', 'cache', 'status']
const resolveCloudflareTab = (value: unknown): string => {
  const tab = Array.isArray(value) ? value[0] : value
  return typeof tab === 'string' && cloudflareTabs.includes(tab) ? tab : 'connections'
}
const activeTab = ref(resolveCloudflareTab(route.query.tab))
const environmentFilter = ref<OpsEnvironment | ''>(readOpsEnvironmentQuery(route.query.environment))
const cloudflare = ref<ServiceCenterCloudflare | null>(null)
const cacheTargetKey = ref('')
const cacheRules = ref<CloudflareCacheRules | null>(null)
const cacheLoading = ref(false)
const cacheMutationRuleID = ref('')
const pendingRuleChange = ref<{ rule: CloudflareCacheRule; enabled: boolean } | null>(null)

const connections = computed<ServiceCenterCloudflareConnection[]>(() => cloudflare.value?.connections || [])
const zones = computed<LiveDomainZoneConfiguration[]>(() => cloudflare.value?.zones || [])
const preferredCloudflareDashboardZoneKey = ref('')
const selectedCloudflareDashboardZone = computed(() => {
  if (loading.value) return undefined
  return zones.value.find(zone => zoneKey(zone) === preferredCloudflareDashboardZoneKey.value) ?? zones.value[0]
})
const selectedCloudflareDashboardZoneKey = computed({
  get: () => selectedCloudflareDashboardZone.value ? zoneKey(selectedCloudflareDashboardZone.value) : '',
  set: (key: string) => { preferredCloudflareDashboardZoneKey.value = key },
})
const cloudflareRecommendedSettings = computed(() => {
  const zone = selectedCloudflareDashboardZone.value
  const accountID = zone?.account_id
  const dashboardOrigin = 'https://dash.cloudflare.com'
  const settings: Array<{
    label: string
    description: string
    recommendation: string
    tone: AdminStatusTone
    linkLabel: string
    href: string
  }> = [
    {
      label: 'Web Analytics RUM',
      description: '已有 Lighthouse 合成检测。无需真实访客指标时，在 Web Analytics 选中站点 → 管理 → 禁用，省去 Beacon 下载与上报。排除欧盟仍会向其他地区访客注入。',
      recommendation: '强烈建议禁用',
      tone: 'amber',
      linkLabel: '打开 Web Analytics',
      href: '/:account/web-analytics',
    },
    {
      label: 'JavaScript Detections',
      description: '在 Security Settings 筛选 Bot traffic，有独立开关时建议关闭 HTML 注入。普通 Bot Fight Mode 会自动启用此项。',
      recommendation: '前台建议关闭',
      tone: 'amber',
      linkLabel: '打开安全设置',
      href: '/:account/:zone/security/settings',
    },
    {
      label: 'Rocket Loader',
      description: '在 Content Optimization 关闭此项，保留 Nuxt 设定的脚本执行顺序。',
      recommendation: '建议关闭',
      tone: 'amber',
      linkLabel: '打开速度设置',
      href: '/:account/:zone/speed/optimization',
    },
    {
      label: 'Zaraz',
      description: '进入 Zaraz 设置并确认目标站点。没有使用 Zaraz 管理脚本时，将 Auto-inject script 设为关闭。',
      recommendation: '建议关闭自动注入',
      tone: 'amber',
      linkLabel: '打开 Zaraz 设置',
      href: '/:account/tag-management/settings',
    },
  ]
  return [
    ...settings.map(setting => ({
      ...setting,
      href: accountID && zone
        ? dashboardOrigin + setting.href
          .replace(':account', encodeURIComponent(accountID))
          .replace(':zone', encodeURIComponent(zone.name))
        : `${dashboardOrigin}/?to=${setting.href}`,
    })),
    {
      label: 'Auto Minify',
      description: 'Cloudflare 已弃用此功能。旧站点如仍启用，可按官方说明通过 API 检查和关闭。',
      recommendation: '已弃用',
      tone: 'gray' as const,
      linkLabel: '查看旧设置关闭说明',
      href: 'https://developers.cloudflare.com/speed/optimization/content/troubleshooting/disable-auto-minify/',
    },
  ]
})
const hasLiveCloudflareAccess = computed(() => (cloudflare.value?.readable_connection_count || 0) > 0)
const liveDNSRecords = computed(() => zones.value.flatMap((zone) => zone.records))
const proxiedDNSRecordCount = computed(() => liveDNSRecords.value.filter((record) => record.proxied).length)
const cacheTargets = computed(() => zones.value
  .map((zone) => ({
    key: `${zone.environment}:${zone.connector_id}:${zone.name}`,
    connectorID: zone.connector_id,
    zone: zone.name,
    environment: zone.environment,
  })))
const selectedCacheTarget = computed(() => cacheTargets.value.find((target) => target.key === cacheTargetKey.value) || null)
const summaryItems = computed(() => [
  { label: '连接', value: cloudflare.value?.connection_count || 0, tone: '' },
  { label: '已启用', value: cloudflare.value?.active_connection_count || 0, tone: 'text-emerald-600' },
  { label: '实时读取', value: cloudflare.value?.readable_connection_count || 0, tone: 'text-primary' },
  { label: 'Zone', value: cloudflare.value?.zone_count || 0, tone: '' },
  { label: 'DNS 记录', value: cloudflare.value?.record_count || 0, tone: '' },
  { label: '待处理', value: cloudflare.value?.attention_count || 0, tone: 'text-amber-600' },
])
const capabilityItems = computed(() => {
  const configuredConnections = connections.value.filter((connection) => connection.credential_configured).length
  return [
    {
      key: 'authorization',
      label: 'API 授权',
      value: `${cloudflare.value?.readable_connection_count || 0} 个连接读取成功`,
      detail: `${configuredConnections} 个连接已配置凭据`,
      tab: 'connections',
    },
    {
      key: 'dns',
      label: 'Zone / DNS',
      value: `${zones.value.length} 个 Zone`,
      detail: `${cloudflare.value?.record_count || 0} 条 Cloudflare DNS 记录`,
      tab: 'zones',
    },
    {
      key: 'proxy',
      label: '代理 / TLS',
      value: `${proxiedDNSRecordCount.value} 条记录已代理`,
      detail: `${liveDNSRecords.value.length - proxiedDNSRecordCount.value} 条记录仅 DNS`,
      tab: 'zones',
    },
    {
      key: 'cache',
      label: 'Cache Rules',
      value: cacheTargets.value.length ? '可按 Zone 查看' : '暂无可用 Zone',
      detail: cacheTargets.value.length ? '进入后读取并管理规则' : '需要先绑定 Cloudflare Zone',
      tab: 'cache',
    },
  ]
})
const pendingRuleChangeDescription = computed(() => {
  if (!pendingRuleChange.value || !selectedCacheTarget.value) return ''
  const { rule, enabled } = pendingRuleChange.value
  return `${selectedCacheTarget.value.zone} / ${rule.description || rule.id}：${rule.enabled ? '已启用' : '已停用'} -> ${enabled ? '已启用' : '已停用'}`
})

const loadCloudflare = async (): Promise<void> => {
  loading.value = true
  loadError.value = ''
  try {
    cloudflare.value = await servicesApi.getCloudflare(environmentFilter.value || undefined)
    syncCacheTarget()
  } catch (error: any) {
    cloudflare.value = null
    cacheRules.value = null
    cacheTargetKey.value = ''
    loadError.value = error?.response?.data?.message || error?.response?.data?.error || 'Cloudflare 服务加载失败'
  } finally {
    loading.value = false
  }
}

const loadCacheRules = async (): Promise<void> => {
  const target = selectedCacheTarget.value
  if (!target) {
    cacheRules.value = null
    return
  }
  cacheLoading.value = true
  try {
    cacheRules.value = await servicesApi.getCloudflareCacheRules(target.connectorID, target.zone)
  } catch (error: any) {
    cacheRules.value = null
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'Cache Rules 加载失败')
  } finally {
    cacheLoading.value = false
  }
}

const syncCacheTarget = (): void => {
  if (cacheTargets.value.some((target) => target.key === cacheTargetKey.value)) return
  cacheTargetKey.value = cacheTargets.value[0]?.key || ''
  cacheRules.value = null
}

const requestRuleEnabledChange = (rule: CloudflareCacheRule, enabled: boolean): void => {
  if (!canManage.value || enabled === rule.enabled) return
  pendingRuleChange.value = { rule, enabled }
}

const handleRuleChangeDialog = (open: boolean): void => {
  if (!open) pendingRuleChange.value = null
}

const applyPendingRuleChange = async (): Promise<void> => {
  const target = selectedCacheTarget.value
  const change = pendingRuleChange.value
  if (!target || !change) return
  cacheMutationRuleID.value = change.rule.id
  try {
    cacheRules.value = await servicesApi.setCloudflareCacheRuleEnabled(
      target.connectorID,
      target.zone,
      change.rule.id,
      change.enabled,
    )
    toast.success(change.enabled ? 'Cache Rule 已启用' : 'Cache Rule 已停用')
    pendingRuleChange.value = null
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'Cache Rule 变更失败')
  } finally {
    cacheMutationRuleID.value = ''
  }
}

const changeEnvironment = (): void => {
  void router.replace({ query: withOpsEnvironmentQuery(route.query, environmentFilter.value) })
  void loadCloudflare()
}

const oauthReturnPath = (): string => {
  const query = new URLSearchParams()
  if (environmentFilter.value) query.set('environment', environmentFilter.value)
  return `/services/cloudflare${query.size ? `?${query.toString()}` : ''}`
}

const startOAuth = async (connectorID?: number): Promise<void> => {
  oauthPending.value = true
  try {
    const result = await servicesApi.startCloudflareOAuth(
      connectorID,
      oauthReturnPath(),
      environmentFilter.value || 'production',
    )
    window.location.assign(result.authorization_url)
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'Cloudflare 授权启动失败')
    oauthPending.value = false
  }
}

const testConnection = async (id: number): Promise<void> => {
  testingID.value = id
  try {
    const result = await servicesApi.testCloudflareConnection(id)
    toast.success(result.message || 'Cloudflare 连接测试成功')
    await loadCloudflare()
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'Cloudflare 连接测试失败')
  } finally {
    testingID.value = 0
  }
}

const handleOAuthReturn = (): void => {
  const query = new URLSearchParams(window.location.search)
  const status = query.get('ops_oauth_status')
  if (!status) return
  const connected = status === 'connected' || status === 'connected_with_warnings'
  const message = query.get('ops_oauth_message') || (connected ? 'Cloudflare 已连接' : 'Cloudflare 授权失败')
  toast[connected ? 'success' : 'error'](message)
  window.history.replaceState({}, document.title, `${window.location.pathname}${window.location.hash}`)
}

const environmentLabel = (value: string): string => (
  opsConnectorEnvironmentOptions.find((option) => option.value === value)?.label || value || '-'
)
const formatDate = (value?: string): string => value ? new Date(value).toLocaleString('zh-CN') : '未测试'
const testLabel = (value: string): string => value === 'success' ? '成功' : value === 'failed' ? '失败' : '未测试'
const liveConnectionStatusLabel = (connection: ServiceCenterCloudflareConnection): string => {
  if (!connection.enabled) return '已停用'
  if (!connection.credential_configured) return '未授权'
  if (!connection.reader_supported) return '未接入读取'
  if (connection.read_error) return '读取失败'
  return '读取成功'
}
const liveConnectionTone = (connection: ServiceCenterCloudflareConnection): AdminStatusTone => (
  !connection.enabled || !connection.credential_configured || connection.read_error
    ? 'amber'
    : connection.reader_supported ? 'green' : 'gray'
)
const testTone = (value: string): AdminStatusTone => value === 'success' ? 'green' : value === 'failed' ? 'coral' : 'gray'
const zoneKey = (zone: LiveDomainZoneConfiguration): string => `${zone.environment}-${zone.connector_id}-${zone.id}`
const cacheOriginPolicyLabel = (value: string): string => ({
  overridden: '覆盖源站',
  respected: '尊重源站',
  no_rules: '无 Cache Rules',
  not_applicable: '不适用',
}[value] || value)
const cacheOriginPolicyTone = (value: string): AdminStatusTone => (
  value === 'overridden' ? 'amber' : value === 'respected' ? 'green' : 'gray'
)
const cacheRuleOriginTone = (value: string): AdminStatusTone => (
  value === 'overridden' ? 'amber' : value === 'respected' ? 'green' : 'gray'
)

watch(() => route.query.environment, (value) => {
  const nextEnvironment = readOpsEnvironmentQuery(value)
  if (nextEnvironment === environmentFilter.value) return
  environmentFilter.value = nextEnvironment
  void loadCloudflare()
})
watch(() => route.query.tab, (value) => {
  const nextTab = resolveCloudflareTab(value)
  if (nextTab !== activeTab.value) activeTab.value = nextTab
})
watch(cacheTargetKey, () => {
  cacheRules.value = null
  if (activeTab.value === 'cache') void loadCacheRules()
})
watch(activeTab, (value) => {
  if (value === 'cache') void loadCacheRules()
})

onMounted(() => {
  handleOAuthReturn()
  void loadCloudflare()
})
</script>


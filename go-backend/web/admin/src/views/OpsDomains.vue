<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="域名中心 / 实际配置"
      description="只读查看已连接服务商或服务器返回的实际配置。这里不会编辑、保存或同步任何配置。"
    >
      <template #actions>
        <Button variant="outline" @click="openServiceConnectors">
          <PlugZap class="size-4" />
          连接服务商
        </Button>
        <Button variant="outline" :disabled="loading" @click="loadLiveDomainConfiguration">
          <RefreshCw :class="['size-4', loading ? 'animate-spin' : '']" />
          刷新实际配置
        </Button>
      </template>
    </AdminPageHeader>

    <section v-if="loading" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
      正在读取已连接的服务商和服务器配置…
    </section>

    <template v-else-if="snapshot">
      <section class="space-y-3 border bg-card p-4">
        <h2 class="text-sm font-black">配置来源</h2>
        <p v-if="!connections.length" class="text-[14px] text-muted-foreground">
          尚未配置域名服务商连接。配置你实际使用的服务商后，这里才会尝试读取它返回的配置。
        </p>
        <div v-else class="divide-y">
          <div v-for="connection in connections" :key="connection.id" class="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0">
            <div class="min-w-0">
              <p class="truncate text-sm font-bold">{{ connection.name }}</p>
              <p class="mt-1 text-[14px] text-muted-foreground">
                {{ providerLabel(connection.provider) }} · {{ environmentLabel(connection.environment) }}
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <AdminStatusBadge :tone="connectionStatusTone(connection)">
                {{ connectionStatusLabel(connection) }}
              </AdminStatusBadge>
              <span v-if="connection.read_error" class="text-[14px] text-muted-foreground">
                {{ connection.read_error }}
              </span>
            </div>
          </div>
        </div>
      </section>

      <section v-if="zones.length" class="space-y-4">
        <article v-for="zone in zones" :key="`${zone.connector_id}:${zone.id}`" class="border bg-card">
          <header class="border-b border-dashed px-4 py-3">
            <h2 class="truncate text-base font-black">{{ zone.name }}</h2>
            <p class="mt-1 text-[14px] text-muted-foreground">
              读取来源：{{ providerLabel(zone.provider) }} · {{ zone.connector_name }}
            </p>
          </header>

          <div v-if="zone.read_errors.length" class="space-y-1 border-b border-amber-200 bg-amber-50/70 px-4 py-3 text-[14px] text-amber-900">
            <p v-for="error in zone.read_errors" :key="error">{{ error }}</p>
          </div>

          <div v-if="zone.records.length" class="overflow-x-auto">
            <table class="w-full min-w-[600px] text-left text-[14px]">
              <thead class="border-b bg-muted/30 text-[14px] uppercase tracking-wider text-muted-foreground">
                <tr>
                  <th class="px-4 py-3">域名</th>
                  <th class="px-4 py-3">类型</th>
                  <th class="px-4 py-3">当前目标</th>
                </tr>
              </thead>
              <tbody class="divide-y">
                <tr v-for="record in zone.records" :key="record.id">
                  <td class="px-4 py-3 font-mono font-bold">{{ record.name }}</td>
                  <td class="px-4 py-3 font-mono">{{ record.type }}</td>
                  <td class="max-w-[40rem] truncate px-4 py-3 font-mono" :title="record.content">
                    {{ record.content || '—' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else-if="!zone.read_errors.length" class="p-6 text-center text-[14px] text-muted-foreground">
            服务商没有返回域名记录。
          </div>
        </article>
      </section>

      <section v-else class="border border-dashed p-6 text-center text-[14px] text-muted-foreground">
        当前没有服务商返回可显示的域名记录。页面不会用数据库预置内容补数据。
      </section>

      <section class="space-y-3 border bg-card p-4">
        <div>
          <h2 class="text-sm font-black">服务器当前路由配置</h2>
          <p class="mt-1 text-[14px] text-muted-foreground">
            服务器读取适配器当前读取 Caddy 路由文件；未配置读取通道或服务器使用其他方式时，会如实显示不可读取。
          </p>
        </div>
        <pre v-if="snapshot.server_route_available" class="max-h-[32rem] overflow-auto whitespace-pre-wrap break-words border bg-muted/20 p-4 font-mono text-[14px] leading-5">{{ snapshot.server_route_content }}</pre>
        <p v-else class="text-[14px] text-amber-800">
          {{ serverRouteReadMessage }}
        </p>
      </section>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { PlugZap, RefreshCw } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import opsApi, {
  type LiveDomainConfigurationSnapshot,
  type LiveDomainSourceConnection,
  type LiveDomainZoneConfiguration,
} from '@/api/ops'
import { opsEnvironmentOptions } from '@/lib/opsEnvironment'

const router = useRouter()
const loading = ref(false)
const snapshot = ref<LiveDomainConfigurationSnapshot | null>(null)

const connections = computed<LiveDomainSourceConnection[]>(() => snapshot.value?.connections || [])
const zones = computed<LiveDomainZoneConfiguration[]>(() => snapshot.value?.zones || [])
const serverRouteReadMessage = computed(() => {
  const error = snapshot.value?.server_route_read_error || ''
  if (!error || error.includes('reader is not configured')) {
    return '服务器直连读取尚未配置，因此当前无法读取服务器路由文件。'
  }
  return `无法读取服务器路由文件：${error}`
})

const loadLiveDomainConfiguration = async (): Promise<void> => {
  loading.value = true
  try {
    snapshot.value = await opsApi.listLiveDomainConfiguration()
  } catch (error: any) {
    snapshot.value = null
    toast.error(error?.response?.data?.message || error?.response?.data?.error || '读取实际域名配置失败')
  } finally {
    loading.value = false
  }
}

const openServiceConnectors = (): void => {
  void router.push('/services/connectors')
}

const providerLabel = (provider: string): string => ({
  cloudflare: 'Cloudflare',
  hostinger: 'Hostinger',
  other: '其他服务商',
}[provider] || provider || '未知服务商')

const environmentLabel = (value: string): string => (
  opsEnvironmentOptions.find((option) => option.value === value)?.label || value || '未指定环境'
)

const connectionStatusLabel = (connection: LiveDomainSourceConnection): string => {
  if (!connection.enabled) return '已停用'
  if (!connection.credential_configured) return '未配置凭据'
  if (!connection.reader_supported) return '凭据已配置，域名读取未接入'
  if (connection.read_error) return '读取失败'
  return '读取成功'
}

const connectionStatusTone = (connection: LiveDomainSourceConnection): AdminStatusTone => {
  if (!connection.enabled || !connection.credential_configured) return 'amber'
  if (!connection.reader_supported) return 'gray'
  return connection.read_error ? 'amber' : 'green'
}

onMounted(() => {
  void loadLiveDomainConfiguration()
})
</script>

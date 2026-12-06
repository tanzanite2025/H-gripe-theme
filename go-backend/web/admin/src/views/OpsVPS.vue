<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="VPS 中心 / 生产资源"
      description="只读取生产环境已连接服务商返回的 VPS 实例、配置规格和运行状态。"
    >
      <template #actions>
        <Button variant="outline" @click="openServiceConnectors">
          <PlugZap class="size-4" />
          连接 VPS 服务商
        </Button>
        <Button variant="outline" :disabled="loading" @click="loadProductionVPSConfiguration">
          <RefreshCw :class="['size-4', loading ? 'animate-spin' : '']" />
          刷新实际状态
        </Button>
      </template>
    </AdminPageHeader>

    <section v-if="loading" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
      正在读取生产环境 VPS 服务商账号…
    </section>

    <template v-else-if="snapshot">
      <section class="space-y-3 border bg-card p-4">
        <h2 class="text-sm font-black">生产环境连接</h2>
        <p v-if="!connections.length" class="text-[14px] text-muted-foreground">
          没有已配置的生产 VPS 服务商账号。连接 Hostinger 或接入其他服务商读取接口后，这里会显示实际实例。
        </p>
        <div v-else class="divide-y">
          <div v-for="connection in connections" :key="connection.id" class="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0">
            <div class="min-w-0">
              <p class="truncate text-sm font-bold">{{ connection.name }}</p>
              <p class="mt-1 text-[14px] text-muted-foreground">{{ providerLabel(connection.provider) }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <AdminStatusBadge :tone="connectionStatusTone(connection)">
                {{ connectionStatusLabel(connection) }}
              </AdminStatusBadge>
              <span v-if="connection.read_error" class="text-[14px] text-muted-foreground">{{ connection.read_error }}</span>
            </div>
          </div>
        </div>
      </section>

      <section v-if="instances.length" class="overflow-x-auto border bg-card">
        <table class="w-full min-w-[920px] text-left text-[14px]">
          <thead class="border-b bg-muted/30 text-[14px] uppercase tracking-wider text-muted-foreground">
            <tr>
              <th class="px-4 py-3">VPS</th>
              <th class="px-4 py-3">服务商 / 实例 ID</th>
              <th class="px-4 py-3">配置规格</th>
              <th class="px-4 py-3">运行状态</th>
              <th class="px-4 py-3">公网 IPv4</th>
              <th class="px-4 py-3">区域</th>
              <th class="px-4 py-3">操作系统</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-for="instance in instances" :key="`${instance.provider}:${instance.id}`">
              <td class="px-4 py-3">
                <p class="font-bold">{{ instance.name || instance.hostname || `VPS ${instance.id}` }}</p>
                <p v-if="instance.hostname && instance.hostname !== instance.name" class="mt-1 font-mono text-[14px] text-muted-foreground">
                  {{ instance.hostname }}
                </p>
              </td>
              <td class="px-4 py-3">
                <p>{{ providerLabel(instance.provider) }}</p>
                <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ instance.id }}</p>
              </td>
              <td class="px-4 py-3">{{ instance.plan || '服务商未返回规格' }}</td>
              <td class="px-4 py-3">
                <AdminStatusBadge :tone="instanceStatusTone(instance.observed_status)">
                  {{ instanceStatusLabel(instance.observed_status, instance.remote_state) }}
                </AdminStatusBadge>
              </td>
              <td class="px-4 py-3 font-mono">{{ instance.ipv4 || '—' }}</td>
              <td class="px-4 py-3">{{ instance.region || '—' }}</td>
              <td class="px-4 py-3">{{ instance.operating_system || '—' }}</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-else class="border border-dashed p-6 text-center text-[14px] text-muted-foreground">
        当前没有读取到生产 VPS 实例。连接账号或读取失败原因显示在上方。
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
  type LiveVPSConfigurationSnapshot,
  type LiveVPSInstance,
  type LiveVPSProviderConnection,
} from '@/api/ops'

const router = useRouter()
const loading = ref(false)
const snapshot = ref<LiveVPSConfigurationSnapshot | null>(null)

const connections = computed<LiveVPSProviderConnection[]>(() => snapshot.value?.connections || [])
const instances = computed<LiveVPSInstance[]>(() => snapshot.value?.instances || [])

const loadProductionVPSConfiguration = async (): Promise<void> => {
  loading.value = true
  try {
    snapshot.value = await opsApi.listLiveProductionVPSConfiguration()
  } catch (error: any) {
    snapshot.value = null
    toast.error(error?.response?.data?.message || error?.response?.data?.error || '读取生产 VPS 配置失败')
  } finally {
    loading.value = false
  }
}

const openServiceConnectors = (): void => {
  void router.push('/services/connectors?environment=production')
}

const providerLabel = (provider: string): string => ({
  hostinger: 'Hostinger',
  other: '其他服务商',
}[provider] || provider || '未知服务商')

const connectionStatusLabel = (connection: LiveVPSProviderConnection): string => {
  if (!connection.enabled) return '已停用'
  if (!connection.credential_configured) return '未配置凭据'
  if (!connection.reader_supported) return 'VPS 读取未接入'
  if (connection.read_error) return '读取失败'
  return '读取成功'
}

const connectionStatusTone = (connection: LiveVPSProviderConnection): AdminStatusTone => {
  if (!connection.enabled || !connection.credential_configured) return 'amber'
  if (!connection.reader_supported) return 'gray'
  return connection.read_error ? 'amber' : 'green'
}

const instanceStatusLabel = (status: string, remoteState: string): string => {
  if (status === 'healthy') return '运行中'
  if (status === 'offline') return '已停止'
  if (status === 'degraded') return `状态变更中${remoteState ? `（${remoteState}）` : ''}`
  return remoteState || '未知'
}

const instanceStatusTone = (status: string): AdminStatusTone => {
  if (status === 'healthy') return 'green'
  if (status === 'offline') return 'coral'
  if (status === 'degraded') return 'amber'
  return 'gray'
}

onMounted(() => {
  void loadProductionVPSConfiguration()
})
</script>

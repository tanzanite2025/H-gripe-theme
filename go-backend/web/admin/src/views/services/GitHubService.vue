<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="GitHub 仓库"
      description="连接 GitHub 并绑定仓库，查看代码差异、提交记录和 CI 结果。"
    >
      <template #actions>
        <Button variant="outline" :disabled="loading || Boolean(oauthPending)" @click="loadGitHub">
          <RefreshCw :class="['size-4', loading ? 'animate-spin' : '']" />
          刷新
        </Button>
        <Button v-if="canManage" variant="outline" :disabled="Boolean(oauthPending)" @click="startOAuth">
          <LoaderCircle v-if="oauthPending" class="size-4 animate-spin" />
          <GitBranch v-else class="size-4" />
          {{ githubConnections.length ? '重新连接 GitHub' : '连接 GitHub' }}
        </Button>
      </template>
    </AdminPageHeader>

    <section class="border bg-card p-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-sm font-black">绑定仓库</h2>
          <p class="mt-1 text-[14px] text-muted-foreground">选择 GitHub 仓库和分支。</p>
        </div>
        <AdminStatusBadge :tone="githubIsConnected ? 'green' : 'amber'">
          {{ githubIsConnected ? 'GitHub 已连接' : 'GitHub 未连接' }}
        </AdminStatusBadge>
      </div>

      <div v-if="canManage" class="mt-4 grid gap-3 lg:grid-cols-[1.4fr_1fr_auto] lg:items-end">
        <AdminFormField label="GitHub 仓库">
          <select
            v-model="selectedRepositoryKey"
            class="h-10 w-full border bg-background px-3 font-mono text-[14px]"
            :disabled="bindingSaving || !availableRepositories.length"
          >
            <option value="">选择已授权仓库</option>
            <option v-for="repository in availableRepositories" :key="repositoryKey(repository)" :value="repositoryKey(repository)">
              {{ repository.full_name }}
            </option>
          </select>
        </AdminFormField>
        <AdminFormField label="分支" description="留空时使用仓库默认分支">
          <Input v-model="selectedBranch" placeholder="main" :disabled="bindingSaving || !selectedRepository" />
        </AdminFormField>
        <Button :disabled="bindingSaving || !selectedRepository" @click="bindSelectedRepository">
          <LoaderCircle v-if="bindingSaving" class="size-4 animate-spin" />
          <Link2 v-else class="size-4" />
          {{ selectedRepository && boundRepositoryKeys.has(repositoryKey(selectedRepository)) ? '更新绑定' : '绑定仓库' }}
        </Button>
      </div>

      <p v-if="repositoryReadErrors.length" class="mt-3 border border-amber-300 bg-amber-50 p-3 text-[14px] text-amber-900">
        {{ repositoryReadErrors.join(' · ') }}
      </p>
    </section>

    <section class="space-y-3">
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 class="text-base font-black">已绑定仓库</h2>
          <p class="mt-1 text-[14px] text-muted-foreground">
            {{ github?.runtime_environment === 'local' ? (canManage ? '本地调试显示工作区差异、推送操作和 CI 结果。' : '本地调试下，管理员可查看差异并推送。') : '线上查看 GitHub 提交、CI 状态和失败诊断。' }}
          </p>
        </div>
        <span class="text-[14px] text-muted-foreground">读取于 {{ generatedLabel }}</span>
      </div>

      <div v-if="loading" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
        正在读取 GitHub 仓库状态…
      </div>
      <div v-else-if="!repositoryBindings.length" class="border border-dashed p-8 text-center text-sm text-muted-foreground">
        连接 GitHub 后，选择并绑定要查看的仓库。
      </div>

      <article v-for="binding in repositoryBindings" :key="binding.id" class="border bg-card">
        <header class="flex flex-wrap items-start justify-between gap-3 border-b border-dashed px-4 py-3">
          <div class="min-w-0">
            <p class="text-sm font-black">{{ binding.repository_full_name }}</p>
            <p class="mt-1 truncate font-mono text-[14px] text-muted-foreground">{{ binding.branch }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <a v-if="binding.repository_url" :href="binding.repository_url" target="_blank" rel="noreferrer" class="text-[14px] text-primary hover:underline">
              打开 GitHub
            </a>
            <AdminStatusBadge v-if="binding.repository_archived" tone="amber">仓库已归档</AdminStatusBadge>
            <AdminStatusBadge v-if="binding.workflow_run" :tone="workflowTone(binding.workflow_run.status, binding.workflow_run.conclusion)">
              {{ workflowLabel(binding.workflow_run.status, binding.workflow_run.conclusion) }}
            </AdminStatusBadge>
            <AdminStatusBadge v-else-if="!binding.read_errors.length" tone="gray">暂无 CI 运行</AdminStatusBadge>
          </div>
        </header>

        <div :class="canManage && github?.runtime_environment === 'local' ? 'grid gap-px bg-border lg:grid-cols-2' : 'grid bg-border'">
          <section v-if="canManage && github?.runtime_environment === 'local'" class="bg-card p-4">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-[14px] font-black">本地代码差异</h3>
              <span v-if="localRepositoryStatuses[binding.id]?.available" class="text-[14px] text-muted-foreground">
                {{ localRepositoryStatuses[binding.id].changed_files.length }} 个未提交改动
              </span>
            </div>
            <p v-if="localDiffLoading" class="mt-2 text-[14px] text-muted-foreground">正在读取本地工作区…</p>
            <p v-else-if="!localRepositoryStatuses[binding.id]?.available" class="mt-2 text-[14px] text-muted-foreground">
              {{ localRepositoryStatuses[binding.id]?.push_disabled_reason || '当前运行目录没有可读取的 Git 仓库。' }}
            </p>
            <template v-else>
              <p class="mt-2 text-[14px] text-muted-foreground">
                本地分支 {{ localRepositoryStatuses[binding.id].current_branch || '未知' }}
                <span class="px-1">·</span>
                领先 {{ localRepositoryStatuses[binding.id].ahead_commits }} 个提交
                <span class="px-1">·</span>
                落后 {{ localRepositoryStatuses[binding.id].behind_commits }} 个提交
              </p>
              <ul v-if="localRepositoryStatuses[binding.id].changed_files.length" class="mt-3 max-h-36 space-y-1 overflow-auto font-mono text-xs">
                <li v-for="file in localRepositoryStatuses[binding.id].changed_files" :key="`${file.status}:${file.path}`" class="flex gap-2">
                  <span class="w-10 shrink-0 text-muted-foreground">{{ changedFileStatusLabel(file.status) }}</span>
                  <span class="break-all">{{ file.path }}</span>
                </li>
              </ul>
              <p v-else-if="!localRepositoryStatuses[binding.id].ahead_commits" class="mt-2 text-[14px] text-emerald-700">
                本地代码与 GitHub 分支一致。
              </p>
              <details v-if="localRepositoryStatuses[binding.id].diff_preview" class="mt-3">
                <summary class="cursor-pointer text-[14px] text-primary">查看代码差异</summary>
                <pre class="mt-2 max-h-80 overflow-auto border bg-muted/30 p-3 font-mono text-xs leading-5">{{ localRepositoryStatuses[binding.id].diff_preview }}</pre>
              </details>
              <p v-if="localRepositoryStatuses[binding.id].push_disabled_reason" class="mt-3 text-[14px] text-muted-foreground">
                {{ localRepositoryStatuses[binding.id].push_disabled_reason }}
              </p>
              <div v-if="canManage && localRepositoryStatuses[binding.id].can_push" class="mt-4 flex flex-wrap items-end gap-2">
                <AdminFormField label="提交说明" description="提交当前工作区的全部改动" class="min-w-56 flex-1">
                  <Input v-model="commitMessage" maxlength="500" placeholder="同步本地代码改动" />
                </AdminFormField>
                <Button :disabled="pushPendingBindingID === binding.id || !commitMessage.trim()" @click="pushLocalRepositoryChanges(binding)">
                  <LoaderCircle v-if="pushPendingBindingID === binding.id" class="size-4 animate-spin" />
                  <GitBranch v-else class="size-4" />
                  {{ localRepositoryStatuses[binding.id].changed_files.length ? '提交并推送' : '推送本地提交' }}
                </Button>
              </div>
            </template>
          </section>

          <section class="bg-card p-4">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-[14px] font-black">GitHub 最新提交</h3>
              <a v-if="binding.latest_commit?.url" :href="binding.latest_commit.url" target="_blank" rel="noreferrer" class="text-[14px] text-primary hover:underline">
                查看提交
              </a>
            </div>
            <p v-if="binding.latest_commit" class="mt-2 text-[14px] font-bold">{{ binding.latest_commit.message || '（无提交说明）' }}</p>
            <p v-if="binding.latest_commit" class="mt-1 break-all font-mono text-[14px] text-muted-foreground">
              {{ binding.latest_commit.sha }} · {{ binding.latest_commit.author || '未知作者' }} · {{ formatDate(binding.latest_commit.committed_at) }}
            </p>
            <p v-else class="mt-2 text-[14px] text-muted-foreground">暂无可读取提交</p>
            <template v-if="binding.workflow_run">
              <p class="mt-4 border-t border-dashed pt-3 text-[14px] font-bold">
                {{ binding.workflow_run.display_title || binding.workflow_run.name || 'GitHub Actions' }}
              </p>
              <p class="mt-1 text-[14px] text-muted-foreground">
                {{ binding.workflow_run.event }} · {{ binding.workflow_run.branch }} · {{ formatDate(binding.workflow_run.updated_at) }}
              </p>
              <p v-if="binding.workflow_run.conclusion === 'failure'" class="mt-1 text-[14px] text-rose-700">
                CI 失败。{{ binding.failed_jobs.map((job) => job.name).join('、') }}
              </p>
            </template>
            <p v-else class="mt-2 text-[14px] text-muted-foreground">暂无可读取的 Actions 运行</p>
          </section>
        </div>

        <div v-if="binding.read_errors.length || binding.failed_jobs.length || binding.workflow_run?.conclusion === 'failure'" class="space-y-2 border-t border-dashed p-4">
          <p v-for="error in binding.read_errors" :key="error" class="border border-amber-300 bg-amber-50 p-3 text-[14px] text-amber-900">
            {{ error }}
          </p>
          <div v-for="job in binding.failed_jobs" :key="job.name" class="border border-rose-300 bg-rose-50 p-3 text-[14px] text-rose-900">
            <p class="font-black">{{ job.name }} · {{ job.conclusion }}</p>
            <p v-if="job.failed_steps.length" class="mt-1">失败步骤：{{ job.failed_steps.join('、') }}</p>
            <p v-else class="mt-1">GitHub 标记该任务失败，详细日志请打开 CI 运行记录。</p>
          </div>
          <div class="flex flex-wrap gap-2">
            <Button v-if="binding.workflow_run && (binding.workflow_run.conclusion === 'failure' || binding.failed_jobs.length)" size="sm" variant="outline" @click="copyFailureContext(binding)">
              <Copy class="size-4" />
              复制 CI 错误给 AI
            </Button>
            <Button v-if="canManage" size="sm" variant="ghost" class="text-rose-700" :disabled="unbindingBindingID === binding.id" @click="unbindRepository(binding)">
              <LoaderCircle v-if="unbindingBindingID === binding.id" class="size-4 animate-spin" />
              <Unlink v-else class="size-4" />
              解除绑定
            </Button>
          </div>
        </div>
        <div v-else-if="canManage" class="border-t border-dashed px-4 py-2 text-right">
          <Button size="sm" variant="ghost" class="text-rose-700" :disabled="unbindingBindingID === binding.id" @click="unbindRepository(binding)">
            <LoaderCircle v-if="unbindingBindingID === binding.id" class="size-4 animate-spin" />
            <Unlink v-else class="size-4" />
            解除绑定
          </Button>
        </div>
      </article>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { Copy, GitBranch, Link2, LoaderCircle, RefreshCw, Unlink } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import servicesApi, {
  type GitHubLocalRepositoryDiffStatus,
  type GitHubRepositoryBindingStatus,
  type ServiceCenterGitHub,
  type ServiceCenterGitHubRepository,
} from '@/api/services'
import type { OpsConnector } from '@/api/ops'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const canManage = computed(() => authStore.hasPermission('services:manage'))
const loading = ref(false)
const localDiffLoading = ref(false)
const oauthPending = ref(false)
const bindingSaving = ref(false)
const pushPendingBindingID = ref(0)
const unbindingBindingID = ref(0)
const github = ref<ServiceCenterGitHub | null>(null)
const localRepositoryStatuses = ref<Record<number, GitHubLocalRepositoryDiffStatus>>({})
const selectedRepositoryKey = ref('')
const selectedBranch = ref('')
const commitMessage = ref('同步本地代码改动')

const connections = computed<OpsConnector[]>(() => github.value?.connections || [])
const githubConnections = computed(() => connections.value.filter((connection) => connection.provider === 'github'))
const githubIsConnected = computed(() => githubConnections.value.some((connection) => connection.enabled && connection.credential_configured))
const repositories = computed<ServiceCenterGitHubRepository[]>(() => github.value?.repositories || [])
const repositoryBindings = computed<GitHubRepositoryBindingStatus[]>(() => github.value?.repository_bindings || [])
const repositoryReadErrors = computed(() => github.value?.repository_read_errors || [])
const generatedLabel = computed(() => github.value?.generated_at ? formatDate(github.value.generated_at) : '尚未读取')
const boundRepositoryKeys = computed(() => new Set(repositoryBindings.value.map((binding) => `${binding.connector_id}:${binding.repository_full_name}`)))
const availableRepositories = computed(() => repositories.value.filter((repository) => {
  const connector = githubConnections.value.find((item) => item.id === repository.connector_id)
  return connector?.enabled && connector.credential_configured
}))
const selectedRepository = computed(() => availableRepositories.value.find((repository) => repositoryKey(repository) === selectedRepositoryKey.value))

const repositoryKey = (repository: ServiceCenterGitHubRepository): string => `${repository.connector_id}:${repository.full_name}`

const loadLocalRepositoryDiffs = async (): Promise<void> => {
  if (!canManage.value || !repositoryBindings.value.length || github.value?.runtime_environment !== 'local') {
    localRepositoryStatuses.value = {}
    return
  }
  localDiffLoading.value = true
  const results = await Promise.allSettled(repositoryBindings.value.map((binding) => servicesApi.getLocalGitHubRepositoryDiff(binding.id)))
  const statuses: Record<number, GitHubLocalRepositoryDiffStatus> = {}
  results.forEach((result, index) => {
    const binding = repositoryBindings.value[index]
    if (result.status === 'fulfilled') {
      statuses[binding.id] = result.value
      return
    }
    const error = result.reason as any
    statuses[binding.id] = {
      available: false,
      repository_matches: false,
      current_branch: '',
      target_branch: binding.branch,
      changed_files: [],
      diff_preview: '',
      ahead_commits: 0,
      behind_commits: 0,
      can_push: false,
      push_disabled_reason: error?.response?.data?.message || error?.response?.data?.error || '本地差异读取失败',
    }
  })
  localRepositoryStatuses.value = statuses
  localDiffLoading.value = false
}

const loadGitHub = async (): Promise<void> => {
  loading.value = true
  try {
    github.value = await servicesApi.getGitHub()
    if (!availableRepositories.value.some((repository) => repositoryKey(repository) === selectedRepositoryKey.value)) {
      selectedRepositoryKey.value = ''
      selectedBranch.value = ''
    }
    await loadLocalRepositoryDiffs()
  } catch (error: any) {
    github.value = null
    localRepositoryStatuses.value = {}
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'GitHub 状态读取失败')
  } finally {
    loading.value = false
  }
}

const startOAuth = async (): Promise<void> => {
  oauthPending.value = true
  try {
    const connectorID = githubConnections.value[0]?.id
    const result = await servicesApi.startGitHubOAuth(connectorID, '/services/github')
    window.location.assign(result.authorization_url)
  } catch (error: any) {
    oauthPending.value = false
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'GitHub 授权启动失败')
  }
}

const bindSelectedRepository = async (): Promise<void> => {
  if (!selectedRepository.value) return
  bindingSaving.value = true
  try {
    await servicesApi.bindGitHubRepository({
      connector_id: selectedRepository.value.connector_id,
      repository_full_name: selectedRepository.value.full_name,
      branch: selectedBranch.value.trim(),
    })
    toast.success(`${selectedRepository.value.full_name} 已绑定`)
    await loadGitHub()
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || 'GitHub 仓库绑定失败')
  } finally {
    bindingSaving.value = false
  }
}

const unbindRepository = async (binding: GitHubRepositoryBindingStatus): Promise<void> => {
  unbindingBindingID.value = binding.id
  try {
    await servicesApi.unbindGitHubRepository(binding.id)
    toast.success(`${binding.repository_full_name} 的绑定已解除`)
    await loadGitHub()
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || '解除 GitHub 仓库绑定失败')
  } finally {
    unbindingBindingID.value = 0
  }
}

const pushLocalRepositoryChanges = async (binding: GitHubRepositoryBindingStatus): Promise<void> => {
  pushPendingBindingID.value = binding.id
  try {
    localRepositoryStatuses.value = {
      ...localRepositoryStatuses.value,
      [binding.id]: await servicesApi.commitAndPushLocalGitHubRepository(binding.id, commitMessage.value.trim()),
    }
    toast.success(`${binding.repository_full_name} 已推送到 GitHub`)
    await loadGitHub()
  } catch (error: any) {
    toast.error(error?.response?.data?.message || error?.response?.data?.error || '本地代码推送失败')
  } finally {
    pushPendingBindingID.value = 0
  }
}

const copyFailureContext = async (binding: GitHubRepositoryBindingStatus): Promise<void> => {
  const run = binding.workflow_run
  const failedJobs = binding.failed_jobs.map((job) => {
    const failedSteps = job.failed_steps.length ? `\n失败步骤：${job.failed_steps.join('、')}` : ''
    return `- ${job.name}：${job.conclusion}${failedSteps}`
  }).join('\n') || '- GitHub Actions 未返回具体失败任务，请打开运行日志查看。'
  const context = [
    '请帮我分析这次 GitHub Actions 失败。以下是仓库和 CI 状态，不包含访问令牌。',
    `仓库：${binding.repository_full_name}`,
    `分支：${run?.branch || binding.branch}`,
    `运行：${run?.display_title || run?.name || 'GitHub Actions'}`,
    `状态：${run?.status || 'unknown'} / ${run?.conclusion || 'unknown'}`,
    `提交：${run?.head_sha || binding.latest_commit?.sha || 'unknown'}`,
    `运行链接：${run?.url || binding.repository_url || '无'}`,
    '失败任务与步骤：',
    failedJobs,
    binding.read_errors.length ? `读取提示：${binding.read_errors.join('；')}` : '',
    '请指出最可能的失败原因、需要查看的日志位置和建议修复方式。',
  ].filter(Boolean).join('\n')
  try {
    await navigator.clipboard.writeText(context)
    toast.success('CI 诊断信息已复制，可以发送给 AI')
  } catch {
    toast.error('复制失败，请检查浏览器剪贴板权限')
  }
}

const changedFileStatusLabel = (status: string): string => {
  if (status.includes('?') || status.includes('A')) return '新增'
  if (status.includes('D')) return '删除'
  if (status.includes('R')) return '重命名'
  return '修改'
}

const formatDate = (value?: string): string => value ? new Date(value).toLocaleString('zh-CN') : '—'

const workflowLabel = (status: string, conclusion: string): string => {
  if (status !== 'completed') return status === 'in_progress' || status === 'queued' ? 'CI 运行中' : `CI ${status || '状态未知'}`
  return ({ success: 'CI 通过', failure: 'CI 失败', cancelled: 'CI 已取消', timed_out: 'CI 超时', neutral: 'CI 未执行' }[conclusion] || `CI ${conclusion || '结果未知'}`)
}

const workflowTone = (status: string, conclusion: string): AdminStatusTone => {
  if (status !== 'completed') return 'amber'
  if (conclusion === 'success') return 'green'
  if (conclusion === 'failure' || conclusion === 'timed_out') return 'coral'
  return 'gray'
}

const handleOAuthReturn = (): void => {
  const query = new URLSearchParams(window.location.search)
  const status = query.get('ops_oauth_status')
  if (!status || query.get('ops_oauth_provider') && query.get('ops_oauth_provider') !== 'github') return
  const connected = status === 'connected' || status === 'connected_with_warnings'
  const message = query.get('ops_oauth_message') || (connected ? 'GitHub 已连接' : 'GitHub 授权失败')
  toast[status === 'connected_with_warnings' ? 'warning' : connected ? 'success' : 'error'](message)
  for (const key of ['ops_oauth_status', 'ops_oauth_provider', 'ops_oauth_message', 'ops_oauth_connector_id']) query.delete(key)
  const nextSearch = query.toString()
  window.history.replaceState({}, document.title, `${window.location.pathname}${nextSearch ? `?${nextSearch}` : ''}${window.location.hash}`)
}

watch(() => selectedRepositoryKey.value, (key) => {
  const repository = availableRepositories.value.find((item) => repositoryKey(item) === key)
  selectedBranch.value = repository?.default_branch || ''
})

onMounted(() => {
  handleOAuthReturn()
  void loadGitHub()
})
</script>

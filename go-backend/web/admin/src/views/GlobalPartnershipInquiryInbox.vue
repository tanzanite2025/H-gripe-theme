<template>
  <div class="flex min-h-0 flex-col gap-4 overflow-auto pb-2">
    <AdminPageHeader title="合作咨询" description="查看单独保存的合作申请及邮件通知状态">
      <template #actions>
        <Button variant="outline" size="sm" class="h-9 rounded-full" :disabled="loading" @click="loadInquiries">
          <RefreshCw :class="['size-3.5', { 'animate-spin': loading }]" />
          刷新
        </Button>
      </template>
    </AdminPageHeader>

    <p v-if="errorMessage" class="rounded-2xl border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm text-destructive" role="alert">
      {{ errorMessage }}
    </p>

    <div class="grid min-h-[32rem] gap-4 xl:grid-cols-[minmax(320px,0.85fr)_minmax(0,1.15fr)]">
      <section class="min-w-0 overflow-hidden rounded-3xl border bg-card shadow-sm">
        <div class="flex items-center justify-between border-b px-4 py-3">
          <h2 class="text-sm font-black">申请列表</h2>
          <span class="text-xs text-muted-foreground">{{ pagination.total }} 条</span>
        </div>

        <div v-if="loading && inquiries.length === 0" class="p-5 text-sm text-muted-foreground">
          正在加载合作咨询…
        </div>
        <div v-else-if="inquiries.length === 0" class="p-5 text-sm text-muted-foreground">
          暂无合作咨询记录。
        </div>
        <div v-else class="max-h-[38rem] divide-y overflow-y-auto">
          <button
            v-for="item in inquiries"
            :key="item.inquiry.id"
            type="button"
            class="block w-full px-4 py-3 text-left transition hover:bg-muted/50"
            :class="{ 'bg-primary/5': selectedInquiryId === item.inquiry.id }"
            :aria-current="selectedInquiryId === item.inquiry.id ? 'true' : undefined"
            @click="selectInquiry(item.inquiry.id)"
          >
            <div class="flex items-start justify-between gap-3">
              <span class="min-w-0 truncate text-sm font-bold text-foreground">
                {{ item.inquiry.name }}
                <span v-if="item.inquiry.organization" class="font-normal text-muted-foreground">· {{ item.inquiry.organization }}</span>
              </span>
              <span class="shrink-0 text-xs text-muted-foreground">{{ formatDate(item.inquiry.created_at) }}</span>
            </div>
            <div class="mt-1 flex items-center justify-between gap-3 text-xs">
              <span class="truncate text-muted-foreground">{{ item.inquiry.email }}</span>
              <span :class="emailStatusClass(item.email.email_delivery_status)">
                {{ emailStatusLabel(item.email.email_delivery_status) }}
              </span>
            </div>
          </button>
        </div>

        <div class="flex items-center justify-between border-t px-4 py-3">
          <span class="text-xs text-muted-foreground">第 {{ pagination.page }} / {{ Math.max(pagination.total_pages, 1) }} 页</span>
          <div class="flex gap-2">
            <Button variant="outline" size="sm" :disabled="loading || pagination.page <= 1" @click="changePage(pagination.page - 1)">
              上一页
            </Button>
            <Button variant="outline" size="sm" :disabled="loading || pagination.page >= pagination.total_pages" @click="changePage(pagination.page + 1)">
              下一页
            </Button>
          </div>
        </div>
      </section>

      <section class="min-w-0 rounded-3xl border bg-card p-4 shadow-sm sm:p-5">
        <div v-if="detailLoading" class="py-8 text-sm text-muted-foreground">正在加载申请内容…</div>
        <div v-else-if="selectedInquiry" class="space-y-5">
          <div class="flex flex-wrap items-start justify-between gap-3 border-b pb-4">
            <div>
              <p class="text-xs font-bold uppercase tracking-wide text-muted-foreground">合作方向</p>
              <h2 class="mt-1 text-lg font-black text-foreground">{{ partnershipTypeLabel(selectedInquiry.partnership_type) }}</h2>
              <p class="mt-1 text-sm text-muted-foreground">申请编号 {{ selectedInquiry.id }} · {{ formatDate(selectedInquiry.created_at) }}</p>
            </div>
            <span :class="emailStatusClass(selectedEmailStatus?.email_delivery_status || '')">
              {{ emailStatusLabel(selectedEmailStatus?.email_delivery_status || '') }}
            </span>
          </div>

          <dl class="grid gap-x-5 gap-y-3 sm:grid-cols-2">
            <div>
              <dt class="text-xs text-muted-foreground">联系人</dt>
              <dd class="mt-1 text-sm font-semibold">{{ selectedInquiry.name }}</dd>
            </div>
            <div>
              <dt class="text-xs text-muted-foreground">身份</dt>
              <dd class="mt-1 text-sm font-semibold">{{ businessTypeLabel(selectedInquiry.business_type) }}</dd>
            </div>
            <div>
              <dt class="text-xs text-muted-foreground">邮箱</dt>
              <dd class="mt-1 break-all text-sm font-semibold">{{ selectedInquiry.email }}</dd>
            </div>
            <div>
              <dt class="text-xs text-muted-foreground">公司或组织</dt>
              <dd class="mt-1 text-sm font-semibold">{{ selectedInquiry.organization || '未填写' }}</dd>
            </div>
            <div>
              <dt class="text-xs text-muted-foreground">WhatsApp</dt>
              <dd class="mt-1 text-sm font-semibold">{{ selectedInquiry.whatsapp || '未填写' }}</dd>
            </div>
            <div>
              <dt class="text-xs text-muted-foreground">微信号 / 手机号</dt>
              <dd class="mt-1 text-sm font-semibold">{{ selectedInquiry.wechat || '未填写' }}</dd>
            </div>
          </dl>

          <div class="rounded-2xl bg-muted/35 p-4">
            <h3 class="text-xs font-bold uppercase tracking-wide text-muted-foreground">合作意向</h3>
            <p class="mt-2 whitespace-pre-wrap break-words text-sm leading-6 text-foreground">{{ selectedInquiry.message }}</p>
          </div>

          <div class="rounded-2xl border px-4 py-3">
            <h3 class="text-sm font-bold">邮件通知状态</h3>
            <p class="mt-1 text-sm text-muted-foreground">
              {{ emailStatusDescription(selectedEmailStatus) }}
            </p>
            <p v-if="selectedEmailStatus?.email_delivery_error" class="mt-2 break-words text-xs text-destructive" role="status">
              {{ selectedEmailStatus.email_delivery_error }}
            </p>
          </div>
        </div>
        <div v-else class="flex min-h-72 items-center justify-center text-sm text-muted-foreground">
          选择一条申请查看详情。
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RefreshCw } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { globalPartnershipInquiryApi } from '@/api/globalPartnershipInquiry'
import type {
  GlobalPartnershipInquiry,
  GlobalPartnershipInquiryEmailStatus,
  GlobalPartnershipInquiryListItem,
  GlobalPartnershipInquiryPagination,
} from '@/api/globalPartnershipInquiry'

const pageSize = 30
const inquiries = ref<GlobalPartnershipInquiryListItem[]>([])
const selectedInquiry = ref<GlobalPartnershipInquiry | null>(null)
const selectedEmailStatus = ref<GlobalPartnershipInquiryEmailStatus | null>(null)
const selectedInquiryId = ref<number | null>(null)
const loading = ref(false)
const detailLoading = ref(false)
const errorMessage = ref('')
const pagination = ref<GlobalPartnershipInquiryPagination>({ page: 1, page_size: pageSize, total: 0, total_pages: 0 })

const partnershipTypeLabels: Record<string, string> = {
  'oem-odm': 'OEM / ODM 品牌代工',
  'dealer-builder': '车店 / 编轮技师批发',
  'teams-ambassadors': '车队 / 骑行大使合作',
}
const businessTypeLabels: Record<string, string> = {
  brand: '自行车品牌',
  bike_shop: '车店 / 经销商',
  wheel_builder: '独立编轮技师',
  team: '车队 / 俱乐部',
  rider: '个人车手',
  other: '其他',
}

const partnershipTypeLabel = (value: string) => partnershipTypeLabels[value] || value
const businessTypeLabel = (value: string) => businessTypeLabels[value] || value
const formatDate = (value: string) => new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value))

const emailStatusLabel = (value: string) => {
  const labels: Record<string, string> = {
    pending: '排队中 / 重试中',
    processing: '发送中',
    processed: '已交给邮件服务商',
    failed: '等待重试',
    dead_letter: '发送失败',
    unknown: '等待确认',
    ignored: '已忽略',
  }
  return labels[value] || '状态未知'
}

const emailStatusDescription = (status: GlobalPartnershipInquiryEmailStatus | null) => {
  if (!status) return '暂无邮件派发记录。'
  if (status.email_delivery_status === 'processed') return `邮件服务商已接受发送任务，共尝试 ${status.email_delivery_attempts} 次。`
  if (status.email_delivery_status === 'dead_letter') return `自动重试已结束，共尝试 ${status.email_delivery_attempts} 次。`
  if (status.email_delivery_status === 'ignored') return '此邮件事件已被管理员忽略。'
  return `已尝试 ${status.email_delivery_attempts} 次。系统会按队列状态继续处理。`
}

const emailStatusClass = (value: string) => {
  if (value === 'processed') return 'shrink-0 rounded-full bg-emerald-500/10 px-2.5 py-1 text-xs font-bold text-emerald-700'
  if (value === 'dead_letter') return 'shrink-0 rounded-full bg-destructive/10 px-2.5 py-1 text-xs font-bold text-destructive'
  return 'shrink-0 rounded-full bg-amber-500/10 px-2.5 py-1 text-xs font-bold text-amber-700'
}

const loadInquiries = async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await globalPartnershipInquiryApi.list(pagination.value.page, pageSize)
    inquiries.value = result.inquiries
    pagination.value = result.pagination
    if (selectedInquiryId.value && !inquiries.value.some(item => item.inquiry.id === selectedInquiryId.value)) {
      selectedInquiryId.value = null
      selectedInquiry.value = null
      selectedEmailStatus.value = null
    }
  } catch {
    errorMessage.value = '合作咨询列表加载失败，请刷新重试。'
  } finally {
    loading.value = false
  }
}

const selectInquiry = async (id: number) => {
  selectedInquiryId.value = id
  detailLoading.value = true
  errorMessage.value = ''
  try {
    const result = await globalPartnershipInquiryApi.get(id)
    if (selectedInquiryId.value !== id) return
    selectedInquiry.value = result.inquiry
    selectedEmailStatus.value = result.email
  } catch {
    if (selectedInquiryId.value === id) errorMessage.value = '申请详情加载失败，请重试。'
  } finally {
    if (selectedInquiryId.value === id) detailLoading.value = false
  }
}

const changePage = async (page: number) => {
  if (page < 1 || page > pagination.value.total_pages) return
  pagination.value.page = page
  selectedInquiryId.value = null
  selectedInquiry.value = null
  selectedEmailStatus.value = null
  await loadInquiries()
}

onMounted(loadInquiries)
</script>

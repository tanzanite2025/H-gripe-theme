<template>
  <div class="space-y-4 animate-in fade-in duration-500">
    <DashboardHeader :current-date="currentDate" />

    <DashboardBusinessFollowUpHomePreview v-if="['ops:view', 'order:view', 'ticket:view', 'product:view', 'merchant:view'].some(permission => authStore.hasPermission(permission))" />

    <DashboardMetricGrid
      :metric-cards="metricCards"
      :metric-tone-class="metricToneClass"
      @navigate="navigateTo"
    />

    <section class="grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,2fr)_minmax(280px,0.8fr)]">
      <DashboardSalesChartPanel
        :chart-loading="chartLoading"
        :chart-option="chartOption"
        @refresh="fetchSalesChart"
      />

      <DashboardQuickActionsPanel
        :actions="visibleQuickActions"
        :metric-tone-class="metricToneClass"
        @navigate="navigateTo"
      />
    </section>

    <DashboardActivityPanel
      v-model:active-activity="activeActivity"
      :recent-orders="recentOrders"
      :recent-users="recentUsers"
      :format-money="formatDashboardMoney"
      :get-order-status-name="getDashboardOrderStatusName"
      :order-status-tone="orderStatusTone"
      :get-role-name="getDashboardRoleName"
      :role-tone="roleTone"
      @navigate="navigateTo"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  FileText,
  Headset,
  PackagePlus,
  Settings,
  ShoppingCart,
  Users,
  WalletCards
} from '@lucide/vue'
import DashboardActivityPanel from '@/components/admin/dashboard/DashboardActivityPanel.vue'
import DashboardHeader from '@/components/admin/dashboard/DashboardHeader.vue'
import DashboardMetricGrid from '@/components/admin/dashboard/DashboardMetricGrid.vue'
import DashboardBusinessFollowUpHomePreview from '@/components/admin/dashboard/DashboardBusinessFollowUpHomePreview.vue'
import DashboardQuickActionsPanel from '@/components/admin/dashboard/DashboardQuickActionsPanel.vue'
import DashboardSalesChartPanel from '@/components/admin/dashboard/DashboardSalesChartPanel.vue'
import type {
  DashboardActivity,
  DashboardMetricCard,
  DashboardQuickAction,
  DashboardRecentOrder,
  DashboardRecentUser,
  DashboardSalesChartResponse,
  DashboardStats
} from '@/modules/dashboard/dashboardTypes'
import {
  buildSalesChartOption,
  currentDashboardDate,
  formatRevenueByCurrency,
  formatMinorMoney,
  metricToneClass,
  orderStatusTone,
  roleTone
} from '@/lib/dashboardPresentation'
import { useAuthStore } from '@/stores/auth'
import axios from '@/utils/axios'
import { useAdminI18n } from '@/i18n'

const router = useRouter()
const authStore = useAuthStore()
const { locale, t } = useAdminI18n()

const stats = ref<DashboardStats>({})
const chartLoading = ref(false)
const chartData = ref<DashboardSalesChartResponse['data']>([])
const recentOrders = ref<DashboardRecentOrder[]>([])
const recentUsers = ref<DashboardRecentUser[]>([])
const activeActivity = ref<DashboardActivity>('orders')

const currentDate = computed(() => currentDashboardDate(locale.value))
const chartOption = computed(() => buildSalesChartOption(chartData.value, locale.value, {
  orderCount: t('dashboard.chart.orderCount'),
  revenue: t('dashboard.chart.revenue'),
}))
const formatDashboardMoney = (amountMinor?: number | string | bigint | null, currency?: string | null): string =>
  formatMinorMoney(amountMinor, currency, locale.value)
const dashboardOrderStatusKeys: Record<string, string> = {
  pending: 'pending',
  paid: 'paid',
  processing: 'processing',
  shipped: 'shipped',
  completed: 'completed',
  payment_expired: 'paymentExpired',
  cancelled: 'cancelled',
}
const dashboardRoleKeys: Record<string, string> = {
  admin: 'admin',
  manager: 'manager',
  editor: 'editor',
  support: 'support',
  viewer: 'viewer',
}
const getDashboardOrderStatusName = (status?: string | null): string => {
  const translationKey = status ? dashboardOrderStatusKeys[status] : undefined
  return translationKey ? t(`dashboard.orderStatuses.${translationKey}`) : status || '-'
}
const getDashboardRoleName = (role?: string | null): string => {
  const translationKey = role ? dashboardRoleKeys[role] : undefined
  return translationKey ? t(`roles.${translationKey}`) : role || '-'
}

const metricCards = computed<DashboardMetricCard[]>(() => [
  {
    key: 'orders',
    label: t('dashboard.totalOrders'),
    value: stats.value.orders?.total || 0,
    detailLabel: t('dashboard.todayNew'),
    detailValue: stats.value.orders?.today || 0,
    icon: ShoppingCart,
    tone: 'blue',
    path: '/orders'
  },
  {
    key: 'users',
    label: t('dashboard.totalUsers'),
    value: stats.value.users?.total || 0,
    detailLabel: t('dashboard.todayNew'),
    detailValue: stats.value.users?.today || 0,
    icon: Users,
    tone: 'green',
    path: '/access/admin-users'
  },
  {
    key: 'revenue',
    label: t('dashboard.totalRevenue'),
    value: formatRevenueByCurrency(stats.value.orders?.revenue_by_currency, locale.value),
    detailLabel: t('dashboard.todaySales'),
    detailValue: formatRevenueByCurrency(stats.value.orders?.today_revenue_by_currency, locale.value),
    icon: WalletCards,
    tone: 'amber',
    path: '/orders'
  },
])

const quickActions = computed<DashboardQuickAction[]>(() => [
  { label: t('dashboard.addProduct'), path: '/catalog/products', permission: 'product:create', icon: PackagePlus, tone: 'blue' },
  { label: t('dashboard.viewOrders'), path: '/orders', permission: 'order:view', icon: ShoppingCart, tone: 'green' },
  { label: t('dashboard.adminAccounts'), path: '/access/admin-users', permission: 'user:view', icon: Users, tone: 'amber' },
  { label: t('dashboard.customerConversations'), path: '/support/conversations', permission: 'ticket:view', icon: Headset, tone: 'blue' },
  { label: t('dashboard.blogContent'), path: '/content/blog', permission: 'content:view', icon: FileText, tone: 'gray' },
  { label: t('dashboard.systemSettings'), path: '/settings', permission: 'settings:view', icon: Settings, tone: 'gray' }
])

const visibleQuickActions = computed(() =>
  quickActions.value.filter((action) => authStore.hasPermission(action.permission))
)

const navigateTo = (path: string): void => {
  void router.push(path)
}

const notifyLoadFailure = (): void => {
  toast.error(t('dashboard.loadFailed'), { id: 'dashboard-load-error' })
}

const fetchStats = async (): Promise<void> => {
  try {
    const response = await axios.get<DashboardStats>('/api/admin/dashboard/stats')
    stats.value = response.data
  } catch (error) {
    console.error('Failed to fetch stats:', error)
    notifyLoadFailure()
  }
}

const fetchSalesChart = async (): Promise<void> => {
  chartLoading.value = true
  try {
    const response = await axios.get<DashboardSalesChartResponse>('/api/admin/dashboard/sales-chart')
    const data = response.data.data || []
    chartData.value = data
  } catch (error) {
    console.error('Failed to fetch sales chart:', error)
    notifyLoadFailure()
  } finally {
    chartLoading.value = false
  }
}

const fetchRecentOrders = async (): Promise<void> => {
  try {
    const response = await axios.get<{ orders?: DashboardRecentOrder[] }>('/api/admin/dashboard/recent-orders')
    if (!response.data || !Array.isArray(response.data.orders)) {
      throw new Error('[CRITICAL] Missing orders array in response')
    }
    recentOrders.value = response.data.orders
  } catch (error) {
    console.error('Failed to fetch recent orders:', error)
    notifyLoadFailure()
  }
}

const fetchRecentUsers = async (): Promise<void> => {
  try {
    const response = await axios.get<{ users?: DashboardRecentUser[] }>('/api/admin/dashboard/recent-users')
    if (!response.data || !Array.isArray(response.data.users)) {
      throw new Error('[CRITICAL] Missing users array in response')
    }
    recentUsers.value = response.data.users
  } catch (error) {
    console.error('Failed to fetch recent users:', error)
    notifyLoadFailure()
  }
}

onMounted(() => {
  void fetchStats()
  void fetchSalesChart()
  void fetchRecentOrders()
  void fetchRecentUsers()
})
</script>


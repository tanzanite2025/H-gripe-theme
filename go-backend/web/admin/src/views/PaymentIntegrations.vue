<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <AdminPageHeader
      class="shrink-0"
      :title="pageTitle"
      :description="pageDescription"
    />

    <div class="min-h-0 flex-1 overflow-auto">
      <Tabs v-model="activeTab" class="space-y-4">
        <TabsList variant="line" class="h-10 w-full justify-start border-b bg-transparent p-0">
          <TabsTrigger value="runtime" class="gap-2 rounded-none px-3 text-[14px] font-black">
            {{ t('payment.runtimeTab') }}
          </TabsTrigger>
          <TabsTrigger value="guide" class="gap-2 rounded-none px-3 text-[14px] font-black">
            {{ t('payment.onboardingGuide.tab') }}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="runtime" class="mt-0 space-y-6">
          <PaymentGatewayRuntimePanel
            v-model:selected-gateway="selectedGateway"
            :runtime="paymentRuntime"
            :loading="loadingPaymentRuntime"
            :can-edit="canEdit"
            :providers="visibleProviders"
            @refresh="fetchPaymentRuntime"
          />
        </TabsContent>
        <TabsContent value="guide" class="mt-0">
          <PaymentGatewayOnboardingGuideTab
            :selected-gateway="selectedGateway"
            :status="selectedRuntimeStatus"
          />
        </TabsContent>
      </Tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import PaymentGatewayRuntimePanel from '@/components/admin/settings/PaymentGatewayRuntimePanel.vue'
import PaymentGatewayOnboardingGuideTab from '@/components/admin/settings/PaymentGatewayOnboardingGuideTab.vue'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAdminI18n } from '@/i18n'
import { getPaymentChannelLabel, normalizePaymentChannelKey } from '@/lib/paymentChannels'
import { useAuthStore } from '@/stores/auth'
import axios from '@/utils/axios'
import type { PaymentGatewayRuntime } from '@/modules/settings/types'

const props = withDefaults(defineProps<{
  provider?: string
}>(), {
  provider: '',
})

const authStore = useAuthStore()
const { t } = useAdminI18n()

const paymentRuntime = ref<PaymentGatewayRuntime | null>(null)
const loadingPaymentRuntime = ref(false)
const selectedGateway = ref('stripe')
const activeTab = ref<'runtime' | 'guide'>('runtime')

const canEdit = computed(() => authStore.hasPermission('settings:edit'))
const providerKey = computed(() => {
  return normalizePaymentChannelKey(String(props.provider || ''))
})
const providerLabel = computed(() => getPaymentChannelLabel(providerKey.value))
const visibleProviders = computed(() => (providerKey.value ? [providerKey.value] : []))
const selectedRuntimeStatus = computed(() => (
  paymentRuntime.value?.gateways?.find((gateway) => gateway.provider === selectedGateway.value) || null
))
const pageTitle = computed(() => providerKey.value ? `${providerLabel.value} 接入` : t('settings.paymentTitle'))
const pageDescription = computed(() => (
  providerKey.value
    ? `管理 ${providerLabel.value} 收款凭据、回调和运行状态。`
    : t('settings.paymentDescription')
))

const fetchPaymentRuntime = async () => {
  loadingPaymentRuntime.value = true
  try {
    const response = await axios.get('/api/admin/settings/payment-runtime')
    paymentRuntime.value = response.data?.data || response.data || null
  } catch (error) {
    console.error('Failed to fetch payment runtime:', error)
    paymentRuntime.value = null
  } finally {
    loadingPaymentRuntime.value = false
  }
}

watch([paymentRuntime, providerKey], ([runtime, provider]) => {
  if (provider) {
    selectedGateway.value = provider
    return
  }

  const firstGateway = runtime?.gateways?.find((gateway) => gateway.provider)?.provider || ''
  if (!firstGateway) return

  const availableGateways = new Set((runtime?.gateways || []).map((gateway) => String(gateway.provider || '').trim()).filter(Boolean))
  if (!selectedGateway.value || !availableGateways.has(selectedGateway.value)) {
    selectedGateway.value = firstGateway
  }
}, { immediate: true })

onMounted(fetchPaymentRuntime)
</script>

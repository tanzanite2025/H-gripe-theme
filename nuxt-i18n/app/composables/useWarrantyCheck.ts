import { ref } from 'vue'
import { useAuth } from '~/composables/useAuth'
import { getStorefrontLocaleLanguageTag } from '~/utils/storefrontLocales'
import { warrantyResultFromResponse } from '~/utils/warrantyResponse'

interface WarrantyRemaining {
  months: number
  days: number
  total_days: number
  expired_days?: number
}

interface WarrantyResult {
  shipping_images?: string[]
  order_number?: string
  product_type: {
    code: string
    name: string
    name_zh: string
  }
  product_name: string
  ship_date: string
  warranty_months: number
  warranty_end: string
  status: 'valid' | 'expired'
  remaining: WarrantyRemaining
  records: Array<{
    type: string
    type_name: string
    type_name_zh: string
    date: string
    description?: string
  }>
}

interface WarrantyCheckResponse {
  code: number
  data?: {
    success: boolean
    data?: WarrantyResult
  }
}

// Warranty check composable: shared logic for querying warranty status
export const useWarrantyCheck = () => {
  const { locale } = useI18n()
  const auth = useAuth()

  // 表单与结果状态
  const orderNumber = ref('')
  const searchedOrderNumber = ref('')
  const loading = ref(false)
  const error = ref(false)
  const result = ref<WarrantyResult | null>(null)

  const checkWarranty = async () => {
    if (!orderNumber.value.trim()) return

    loading.value = true
    error.value = false
    result.value = null
    searchedOrderNumber.value = orderNumber.value.trim()

    try {
      const response = await auth.request<WarrantyCheckResponse>(
        `/warranty/orders/${encodeURIComponent(searchedOrderNumber.value)}`,
        {
          headers: { accept: 'application/json' },
        },
        'Warranty record not found'
      )

      const warrantyResult = warrantyResultFromResponse(response)
      if (warrantyResult) {
        result.value = warrantyResult
      } else {
        error.value = true
      }
    } catch (e: unknown) {
      // eslint-disable-next-line no-console
      console.error('Warranty check error:', e)
      error.value = true
    } finally {
      loading.value = false
    }
  }

  const reset = () => {
    orderNumber.value = ''
    searchedOrderNumber.value = ''
    error.value = false
    result.value = null
  }

  const formatDate = (dateStr: string): string => {
    if (!dateStr) return '-'
    const [year = '', month = ''] = dateStr.split('-')
    const yearNumber = Number(year)
    const monthNumber = Number(month)
    if (!/^\d{4}$/.test(year) || !/^\d{2}$/.test(month) || yearNumber < 100 || monthNumber < 1 || monthNumber > 12) {
      return dateStr
    }

    return new Intl.DateTimeFormat(getStorefrontLocaleLanguageTag(locale.value, 'en-US'), {
      month: 'long',
      year: 'numeric',
      calendar: 'gregory',
      timeZone: 'UTC',
    }).format(new Date(Date.UTC(yearNumber, monthNumber - 1, 1)))
  }

  return {
    orderNumber,
    searchedOrderNumber,
    loading,
    error,
    result,
    checkWarranty,
    reset,
    formatDate,
  }
}

import { computed } from 'vue'
import { useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse } from '~/composables/useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse'
import { fetchAllFaqData, resolvePageFaqDataList } from '~/data/faq'

export async function useFaqCatalog() {
  const { locale } = useI18n()
  const {
    data: asyncAllPages,
    pending,
    error,
    refresh: refreshFaqCatalog,
    hasFreshSuccessfulResponse,
  } = await useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse(
    () => `faq-catalog-${locale.value}`,
    () => fetchAllFaqData(),
  )

  const allPages = computed(() => resolvePageFaqDataList(asyncAllPages.value || []))

  return {
    allPages,
    pending,
    error,
    refreshFaqCatalog,
    hasFreshSuccessfulResponse,
  }
}

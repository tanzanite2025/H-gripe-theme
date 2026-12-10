import { computed } from 'vue'
import { useI18n } from '#imports'
import { useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse } from '~/composables/useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse'
import { fetchAllUrlSearchData } from '~/data/url-search/backend'
import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'

export async function useUrlSearchCatalog() {
  const { locale } = useI18n()
  const requestedLocale = computed(() => normalizeStorefrontLocaleCode(locale.value) || 'en')
  const {
    data: urlSearchProfiles,
    pending,
    error,
    refresh: refreshUrlSearchCatalog,
  } = await useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse(
    () => `url-search-catalog-${requestedLocale.value}`,
    () => fetchAllUrlSearchData(requestedLocale.value),
    { lazy: false },
  )

  const profiles = computed(() => urlSearchProfiles.value || [])

  return {
    urlSearchProfiles: profiles,
    pending,
    error,
    refreshUrlSearchCatalog,
  }
}

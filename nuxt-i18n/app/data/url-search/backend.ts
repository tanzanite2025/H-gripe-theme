import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'
import { useApiRequest } from '~/composables/useApiRequest'
import type { StorefrontURLSearchProfile } from './types'

function getBackendUrlSearchLocale() {
  try {
    const { locale } = useI18n()
    return normalizeStorefrontLocaleCode(locale.value) || 'en'
  } catch {
    return 'en'
  }
}

export async function fetchAllUrlSearchData(
  locale = getBackendUrlSearchLocale(),
): Promise<StorefrontURLSearchProfile[]> {
  const { request } = useApiRequest()
  const response = await request<{ items?: StorefrontURLSearchProfile[] }>(
    '/storefront/url-search-index',
    {
      query: { locale },
      headers: { accept: 'application/json' },
    },
    'Failed to fetch storefront URL search index',
  )
  if (!Array.isArray(response?.items)) {
    throw new Error('Storefront URL search index response is malformed')
  }
  return response.items
}

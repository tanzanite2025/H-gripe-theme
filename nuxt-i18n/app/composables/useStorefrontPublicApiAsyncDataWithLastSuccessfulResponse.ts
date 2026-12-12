import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useAsyncData, useState } from '#imports'

const successfulPublicApiResponseCacheLifetimeMs = 5 * 60 * 1000
const successfulPublicApiResponseDisplayRetentionMs = 24 * 60 * 60 * 1000
const maximumSuccessfulPublicApiResponseCacheEntries = 40

interface SuccessfulPublicApiResponse<Value> {
  requestKey: string
  value: Value
  fetchedAt: number
}

/** Load public storefront API data once per Nuxt key and retain its last success. */
export async function useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse<Value>(
  requestKey: MaybeRefOrGetter<string>,
  fetchPublicApiResponse: () => Promise<Value>,
  options: { lazy?: boolean } = {},
) {
  // useState is request-scoped on the server and survives client navigation.
  // Keep this cache limited to public data and out of localStorage or process state.
  const successfulResponses = useState<Record<string, SuccessfulPublicApiResponse<unknown>>>(
    'storefront-public-api-last-successful-responses',
    () => ({}),
  )

  const findLastSuccessfulResponse = (key: string): SuccessfulPublicApiResponse<Value> | undefined => {
    const response = successfulResponses.value[key]
    if (!response || Date.now() - response.fetchedAt >= successfulPublicApiResponseDisplayRetentionMs) return
    return response as SuccessfulPublicApiResponse<Value>
  }

  const findFreshSuccessfulResponse = (key: string): SuccessfulPublicApiResponse<Value> | undefined => {
    const response = findLastSuccessfulResponse(key)
    if (!response || Date.now() - response.fetchedAt >= successfulPublicApiResponseCacheLifetimeMs) return
    return response
  }

  const hasFreshSuccessfulResponse = () => Boolean(findFreshSuccessfulResponse(toValue(requestKey)))

  const { data: response, status, error, refresh } = await useAsyncData(
    requestKey,
    async () => {
      const key = toValue(requestKey)
      const value = await fetchPublicApiResponse()
      // The envelope lets SSR serialize successful null or empty responses too.
      const successfulResponse = { requestKey: key, value, fetchedAt: Date.now() }
      successfulResponses.value[key] = successfulResponse
      const retainedKeys = Object.keys(successfulResponses.value)
        .sort((left, right) => successfulResponses.value[right]!.fetchedAt - successfulResponses.value[left]!.fetchedAt)
      for (const expiredKey of retainedKeys.slice(maximumSuccessfulPublicApiResponseCacheEntries)) {
        delete successfulResponses.value[expiredKey]
      }
      return successfulResponse
    },
    {
      lazy: options.lazy ?? true,
      dedupe: 'defer',
      getCachedData(key, nuxtApp, context) {
        // Explicit retries and route or locale refreshes always reach the API.
        if (context.cause !== 'initial') return
        if (nuxtApp.isHydrating && nuxtApp.payload.data[key] !== undefined) {
          return nuxtApp.payload.data[key]
        }
        return findFreshSuccessfulResponse(key)
      },
    },
  )

  const data = computed(() => {
    const key = toValue(requestKey)
    // Do not show another route or locale while the matching response loads.
    if (response.value?.requestKey === key
      && Date.now() - response.value.fetchedAt < successfulPublicApiResponseDisplayRetentionMs) {
      return response.value.value
    }
    return findLastSuccessfulResponse(key)?.value
  })

  return {
    data,
    pending: computed(() => status.value === 'pending'
      || (status.value === 'idle' && !error.value && data.value === undefined)),
    error,
    refresh,
    hasFreshSuccessfulResponse,
  }
}

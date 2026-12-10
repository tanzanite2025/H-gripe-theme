import { computed } from 'vue'
import { useApiRequest } from '~/composables/useApiRequest'
import { useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse } from '~/composables/useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse'
import {
  createWheelsetLacingTopologySelectOptions,
  normalizeWheelsetLacingTopologyCatalogResponse,
} from '~/utils/wheelsetLacingTopologyCatalog'
import type { SpokeCalculatorTopologySummary } from '~/types/spokeCalculator'

export const useWheelsetLacingTopologyOptions = async () => {
  const { baseURL, request } = useApiRequest()
  const {
    data: loadedTopologies,
    pending: loading,
    error,
    refresh,
  } = await useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse<SpokeCalculatorTopologySummary[]>(
    `wheelset-lacing-topologies:${baseURL}`,
    async () => normalizeWheelsetLacingTopologyCatalogResponse(await request<unknown>(
      '/wheelset-lacing/topologies',
      {},
      'Failed to load wheelset lacing topologies',
    )),
  )

  const topologies = computed(() => loadedTopologies.value ?? [])
  const source = computed(() => {
    if (loadedTopologies.value !== undefined) {
      if (error.value) return 'stale'
      return loadedTopologies.value.length > 0 ? 'api' : 'empty'
    }
    if (error.value) return 'error'
    return loading.value ? 'loading' : 'empty'
  })

  const loadTopologies = async (): Promise<SpokeCalculatorTopologySummary[]> => {
    await refresh()
    return topologies.value
  }

  return {
    topologies,
    options: computed(() => createWheelsetLacingTopologySelectOptions(topologies.value)),
    loading,
    error,
    source,
    loadTopologies,
  }
}

import { computed, onMounted } from 'vue'
import { useState } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import {
  createWheelsetLacingTopologySelectOptions,
  normalizeWheelsetLacingTopologyCatalogResponse,
} from '~/utils/wheelsetLacingTopologyCatalog'
import type { SpokeCalculatorTopologySummary } from '~/types/spokeCalculator'

interface WheelsetLacingTopologyOptionsState {
  topologies: SpokeCalculatorTopologySummary[]
  loading: boolean
  error: string | null
  source: 'empty' | 'api' | 'error'
}

const inFlightWheelsetLacingTopologyLoads: Record<string, Promise<SpokeCalculatorTopologySummary[]> | undefined> = {}

export const useWheelsetLacingTopologyOptions = () => {
  const { baseURL, request } = useApiRequest()
  const state = useState<WheelsetLacingTopologyOptionsState>(
    `wheelset-lacing-topology-options:${baseURL}`,
    () => ({ topologies: [], loading: false, error: null, source: 'empty' }),
  )

  const loadTopologies = async (): Promise<SpokeCalculatorTopologySummary[]> => {
    if (state.value.loading && inFlightWheelsetLacingTopologyLoads[baseURL]) {
      return inFlightWheelsetLacingTopologyLoads[baseURL]!
    }

    state.value.loading = true
    state.value.error = null
    const loadRequest = request<unknown>(
      '/wheelset-lacing/topologies',
      {},
      'Failed to load wheelset lacing topologies',
    )
      .then(normalizeWheelsetLacingTopologyCatalogResponse)
      .then((topologies) => {
        state.value.topologies = topologies
        state.value.source = 'api'
        return topologies
      })
      .catch((error: unknown) => {
        state.value.topologies = []
        state.value.source = 'error'
        state.value.error = error instanceof Error ? error.message : 'Failed to load wheelset lacing topologies'
        return []
      })
      .finally(() => {
        state.value.loading = false
        inFlightWheelsetLacingTopologyLoads[baseURL] = undefined
      })

    inFlightWheelsetLacingTopologyLoads[baseURL] = loadRequest
    return loadRequest
  }

  // Keep the initial server and client renders identical. A fast response
  // during hydration would otherwise replace the placeholder with options
  // before Vue finishes reconciling the server-rendered button.
  onMounted(() => {
    if ((state.value.source === 'empty' || state.value.source === 'error') && !inFlightWheelsetLacingTopologyLoads[baseURL]) {
      void loadTopologies()
    }
  })

  return {
    topologies: computed(() => state.value.topologies),
    options: computed(() => createWheelsetLacingTopologySelectOptions(state.value.topologies)),
    loading: computed(() => state.value.loading),
    error: computed(() => state.value.error),
    source: computed(() => state.value.source),
    loadTopologies,
  }
}

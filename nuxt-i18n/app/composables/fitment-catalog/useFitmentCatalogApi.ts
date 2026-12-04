import { useApiRequest } from '~/composables/useApiRequest'
import type {
  FitmentCatalogEnvelope,
  FitmentCatalogListQuery,
  FitmentAxleInterfaceStandardCatalogResponse,
  BicycleWheelsetFitmentOptionsResponse,
  FitmentFrameEntriesResponse,
  FitmentFrameEntry,
  FitmentForkEntriesResponse,
  FitmentForkEntry,
} from '~/types/fitmentCatalog'

const fitmentCatalogPath = '/fitment-catalog'

type QueryValue = string | number | undefined

const appendQuery = (path: string, values: Record<string, QueryValue>) => {
  const params = new URLSearchParams()

  Object.entries(values).forEach(([key, value]) => {
    if (value === undefined || value === '') return
    params.set(key, String(value))
  })

  const query = params.toString()
  return query ? `${path}?${query}` : path
}

const listQueryValues = (query: FitmentCatalogListQuery) => ({
  search: query.search?.trim(),
  year: query.year === undefined || query.year === '' ? undefined : query.year,
  page: query.page,
  page_size: query.page_size,
})

export function useFitmentCatalogApi() {
  const { request } = useApiRequest()

  const fetchBicycleWheelsetOptions = (query: Pick<FitmentCatalogListQuery, 'search'> = {}) => {
    return request<FitmentCatalogEnvelope<BicycleWheelsetFitmentOptionsResponse>>(
      appendQuery(`${fitmentCatalogPath}/bicycle-wheelset-options`, {
        search: query.search?.trim(),
      }),
      {},
      'Failed to load bicycle wheelset fitment options',
    )
  }

  const fetchAxleInterfaceStandards = (query: Pick<FitmentCatalogListQuery, 'page' | 'page_size'> = {}) => {
    return request<FitmentCatalogEnvelope<FitmentAxleInterfaceStandardCatalogResponse>>(
      appendQuery(`${fitmentCatalogPath}/axle-interface-standards`, {
        page: query.page,
        page_size: query.page_size,
      }),
      {},
      'Failed to load bicycle axle interface standards',
    )
  }

  const fetchFrameEntries = (query: FitmentCatalogListQuery = {}) => {
    return request<FitmentCatalogEnvelope<FitmentFrameEntriesResponse>>(
      appendQuery(`${fitmentCatalogPath}/frame-entries`, listQueryValues(query)),
      {},
      'Failed to load frame fitment records',
    )
  }

  const fetchFrameEntry = (id: number) => {
    return request<FitmentCatalogEnvelope<{ entry: FitmentFrameEntry }>>(
      `${fitmentCatalogPath}/frame-entries/${encodeURIComponent(String(id))}`,
      {},
      'Failed to load frame fitment record',
    )
  }

  const fetchForkEntries = (query: FitmentCatalogListQuery = {}) => {
    return request<FitmentCatalogEnvelope<FitmentForkEntriesResponse>>(
      appendQuery(`${fitmentCatalogPath}/fork-entries`, listQueryValues(query)),
      {},
      'Failed to load fork fitment records',
    )
  }

  const fetchForkEntry = (id: number) => {
    return request<FitmentCatalogEnvelope<{ entry: FitmentForkEntry }>>(
      `${fitmentCatalogPath}/fork-entries/${encodeURIComponent(String(id))}`,
      {},
      'Failed to load fork fitment record',
    )
  }

  return {
    fetchBicycleWheelsetOptions,
    fetchAxleInterfaceStandards,
    fetchFrameEntries,
    fetchFrameEntry,
    fetchForkEntries,
    fetchForkEntry,
  }
}

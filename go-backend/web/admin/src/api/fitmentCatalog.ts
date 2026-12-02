export * from './fitmentCatalog/types'
export { frameFitmentEntriesApi } from './fitmentCatalog/frameEntries'
export { forkFitmentEntriesApi } from './fitmentCatalog/forkEntries'

import { frameFitmentEntriesApi } from './fitmentCatalog/frameEntries'
import { forkFitmentEntriesApi } from './fitmentCatalog/forkEntries'

export const fitmentCatalogApi = {
  ...frameFitmentEntriesApi,
  ...forkFitmentEntriesApi,
}

export default fitmentCatalogApi

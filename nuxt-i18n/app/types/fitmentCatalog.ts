export type FitmentCatalogYearMode = 'single' | 'range' | 'all' | 'unknown'

export type FitmentAxleInterfacePosition = 'front' | 'rear'

export type FitmentAxleInterfaceType =
  | 'quick_release'
  | 'thru_axle'
  | 'bolt_on'
  | 'other'

export interface FitmentCatalogPagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface FitmentAxleInterfaceStandard {
  id: number
  standard_code: string
  display_name: string
  position: FitmentAxleInterfacePosition
  axle_type: FitmentAxleInterfaceType
  hub_over_locknut_dimension_mm: number
  dropout_interface_diameter_mm?: number | null
  interface_variant: string
  lifecycle_status: 'active' | 'retired'
}

export interface FitmentAxleInterfaceStandardCatalogResponse {
  standards: FitmentAxleInterfaceStandard[]
  pagination: FitmentCatalogPagination
}

export interface FitmentFrameEntry {
  id: number
  brand_name: string
  model_name: string
  series_name?: string
  generation_name?: string
  year_mode: FitmentCatalogYearMode
  year_from?: number | null
  year_to?: number | null
  market_code?: string
  wheel_size?: string
  notes?: string
  created_at?: string
  updated_at?: string
  latest_current_verified_at?: string | null
  axle_interface_standards: FitmentAxleInterfaceStandard[]
  axle_interface_standard_count: number
}

export interface FitmentForkEntry {
  id: number
  brand_name: string
  model_name: string
  series_name?: string
  generation_name?: string
  year_mode: FitmentCatalogYearMode
  year_from?: number | null
  year_to?: number | null
  market_code?: string
  wheel_size?: string
  notes?: string
  created_at?: string
  updated_at?: string
  latest_current_verified_at?: string | null
  axle_interface_standards: FitmentAxleInterfaceStandard[]
  axle_interface_standard_count: number
}

export interface FitmentFrameEntriesResponse {
  frame_entries: FitmentFrameEntry[]
  pagination: FitmentCatalogPagination
}

export interface FitmentForkEntriesResponse {
  fork_entries: FitmentForkEntry[]
  pagination: FitmentCatalogPagination
}

export interface BicycleWheelsetFitmentOption {
  frame: FitmentFrameEntry
  fork: FitmentForkEntry
  selection_status: 'available' | 'incomplete'
  unavailability_reasons: (
    | 'front_wheel_size_unverified'
    | 'rear_wheel_size_unverified'
    | 'front_axle_standard_unavailable'
    | 'rear_axle_standard_unavailable'
  )[]
  wheelset_product_query?: {
    category_slug: 'wheelset'
    spec_filters: Record<string, string[]>
  }
}

export interface BicycleWheelsetFitmentOptionsResponse {
  brand_groups: {
    brand_name: string
    options: BicycleWheelsetFitmentOption[]
  }[]
  requires_refined_search: boolean
}

export interface FitmentCatalogEnvelope<T> {
  code: number
  data: T
}

export interface FitmentCatalogListQuery {
  search?: string
  year?: number | string
  page?: number
  page_size?: number
}

export type FitmentCatalogResourceType = 'frame' | 'fork'

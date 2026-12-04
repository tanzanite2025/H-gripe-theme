export type FitmentYearMode = 'single' | 'range' | 'all' | 'unknown'

import type { BicycleAxleInterfaceStandardReference } from '../bicycleAxleInterfaceStandards'

export interface FrameFitmentEntry {
  id: number
  brand_name: string
  model_name: string
  series_name: string
  generation_name: string
  year_mode: FitmentYearMode
  year_from: number | null
  year_to: number | null
  market_code: string
  wheel_size: string
  notes: string
  is_enabled: boolean
  sort_order: number
  axle_interface_standards: BicycleAxleInterfaceStandardReference[]
  axle_interface_standard_count: number
  created_at?: string
  updated_at?: string
}

export interface FrameFitmentEntryPayload {
  brand_name: string
  model_name: string
  series_name: string
  generation_name: string
  year_mode: FitmentYearMode
  year_from: number | null
  year_to: number | null
  market_code: string
  wheel_size: string
  notes: string
  is_enabled: boolean
  sort_order: number
  axle_interface_standard_ids: number[]
}

export interface ForkFitmentEntry {
  id: number
  brand_name: string
  model_name: string
  series_name: string
  generation_name: string
  year_mode: FitmentYearMode
  year_from: number | null
  year_to: number | null
  market_code: string
  wheel_size: string
  notes: string
  is_enabled: boolean
  sort_order: number
  axle_interface_standards: BicycleAxleInterfaceStandardReference[]
  axle_interface_standard_count: number
  created_at?: string
  updated_at?: string
}

export interface ForkFitmentEntryPayload {
  brand_name: string
  model_name: string
  series_name: string
  generation_name: string
  year_mode: FitmentYearMode
  year_from: number | null
  year_to: number | null
  market_code: string
  wheel_size: string
  notes: string
  is_enabled: boolean
  sort_order: number
  axle_interface_standard_ids: number[]
}

export interface FitmentCatalogPagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

export interface FrameFitmentEntryListPayload {
  entries: FrameFitmentEntry[]
  pagination: FitmentCatalogPagination
}

export interface ForkFitmentEntryListPayload {
  entries: ForkFitmentEntry[]
  pagination: FitmentCatalogPagination
}

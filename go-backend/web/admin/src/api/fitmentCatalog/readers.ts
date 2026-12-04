import {
  requireApiArray,
  requireApiBooleanField,
  requireApiNumberField,
  requireApiObject,
  requireApiStringField,
} from '@/utils/apiResponse'
import { readBicycleAxleInterfaceStandardReference } from '../bicycleAxleInterfaceStandards'
import type {
  FitmentYearMode,
  ForkFitmentEntry,
  FrameFitmentEntry,
} from './types'

export const readNullableNumber = (value: Record<string, unknown>, field: string, endpoint: string): number | null => {
  if (!(field in value)) {
    throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: required field "${field}" is missing`)
  }
  const fieldValue = value[field]
  if (fieldValue === null) return null
  if (typeof fieldValue !== 'number' || !Number.isFinite(fieldValue)) {
    throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: field "${field}" must be a number or null`)
  }
  return fieldValue
}

export const readYearMode = (value: unknown, endpoint: string): FitmentYearMode => {
  if (value === 'single' || value === 'range' || value === 'all' || value === 'unknown') return value
  throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: unsupported year_mode`)
}

export const readForkFitmentEntry = (value: unknown, endpoint: string): ForkFitmentEntry => {
  const entry = requireApiObject(value, endpoint, 'entry')
	const axleInterfaceStandards = entry.axle_interface_standards === null
    ? []
		: requireApiArray<unknown>(entry.axle_interface_standards, endpoint, 'field "axle_interface_standards"')
			.map((standard) => readBicycleAxleInterfaceStandardReference(standard, endpoint))
  return {
    id: requireApiNumberField(entry, 'id', endpoint),
    brand_name: requireApiStringField(entry, 'brand_name', endpoint),
    model_name: requireApiStringField(entry, 'model_name', endpoint),
    series_name: requireApiStringField(entry, 'series_name', endpoint),
    generation_name: requireApiStringField(entry, 'generation_name', endpoint),
    year_mode: readYearMode(requireApiStringField(entry, 'year_mode', endpoint), endpoint),
    year_from: readNullableNumber(entry, 'year_from', endpoint),
    year_to: readNullableNumber(entry, 'year_to', endpoint),
    market_code: requireApiStringField(entry, 'market_code', endpoint),
    wheel_size: requireApiStringField(entry, 'wheel_size', endpoint),
    notes: requireApiStringField(entry, 'notes', endpoint),
    is_enabled: requireApiBooleanField(entry, 'is_enabled', endpoint),
    sort_order: requireApiNumberField(entry, 'sort_order', endpoint),
		axle_interface_standards: axleInterfaceStandards,
		axle_interface_standard_count: requireApiNumberField(entry, 'axle_interface_standard_count', endpoint),
    created_at: entry.created_at === undefined ? undefined : String(entry.created_at),
    updated_at: entry.updated_at === undefined ? undefined : String(entry.updated_at),
  }
}

export const readFrameFitmentEntry = (value: unknown, endpoint: string): FrameFitmentEntry => {
  const entry = requireApiObject(value, endpoint, 'entry')
	const axleInterfaceStandards = entry.axle_interface_standards === null
    ? []
		: requireApiArray<unknown>(entry.axle_interface_standards, endpoint, 'field "axle_interface_standards"')
			.map((standard) => readBicycleAxleInterfaceStandardReference(standard, endpoint))
  return {
    id: requireApiNumberField(entry, 'id', endpoint),
    brand_name: requireApiStringField(entry, 'brand_name', endpoint),
    model_name: requireApiStringField(entry, 'model_name', endpoint),
    series_name: requireApiStringField(entry, 'series_name', endpoint),
    generation_name: requireApiStringField(entry, 'generation_name', endpoint),
    year_mode: readYearMode(requireApiStringField(entry, 'year_mode', endpoint), endpoint),
    year_from: readNullableNumber(entry, 'year_from', endpoint),
    year_to: readNullableNumber(entry, 'year_to', endpoint),
    market_code: requireApiStringField(entry, 'market_code', endpoint),
    wheel_size: requireApiStringField(entry, 'wheel_size', endpoint),
    notes: requireApiStringField(entry, 'notes', endpoint),
    is_enabled: requireApiBooleanField(entry, 'is_enabled', endpoint),
    sort_order: requireApiNumberField(entry, 'sort_order', endpoint),
		axle_interface_standards: axleInterfaceStandards,
		axle_interface_standard_count: requireApiNumberField(entry, 'axle_interface_standard_count', endpoint),
    created_at: entry.created_at === undefined ? undefined : String(entry.created_at),
    updated_at: entry.updated_at === undefined ? undefined : String(entry.updated_at),
  }
}

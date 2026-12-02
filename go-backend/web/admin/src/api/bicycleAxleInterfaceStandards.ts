import axios from '@/utils/axios'
import {
  requireApiArrayField,
  requireApiNumberField,
  requireApiObject,
  requireApiObjectField,
  requireApiPagination,
  requireApiStringField,
  readApiBody,
} from '@/utils/apiResponse'

export type BicycleAxleInterfacePosition = 'front' | 'rear'
export type BicycleAxleType = 'quick_release' | 'thru_axle' | 'bolt_on' | 'other'
export type BicycleAxleInterfaceLifecycleStatus = 'draft' | 'active' | 'retired' | 'withdrawn'
export type BicycleAxleInterfaceSourceType = 'manufacturer_document' | 'formal_standard' | 'manufacturer_product_page' | 'other'
export type BicycleAxleInterfaceSourceReviewStatus = 'submitted' | 'verified' | 'rejected' | 'withdrawn'

export interface BicycleAxleInterfaceSourceEvidence {
  id: number
  standard_id: number
  source_type: BicycleAxleInterfaceSourceType
  publisher_name: string
  document_title: string
  source_url: string
  document_identifier: string
  page_reference: string
  published_at: string | null
  source_version: string
  reviewed_fields: string[]
  review_status: BicycleAxleInterfaceSourceReviewStatus
  verified_at: string | null
  verified_by_user_id: number | null
  review_notes: string
  created_at?: string
}

export interface BicycleAxleInterfaceStandardStatusEvent {
  id: number
  standard_id: number
  previous_status: BicycleAxleInterfaceLifecycleStatus
  new_status: BicycleAxleInterfaceLifecycleStatus
  changed_by_user_id: number | null
  reason: string
  created_at: string
}

export interface BicycleAxleInterfaceStandardReference {
  id: number
  standard_code: string
  display_name: string
  position: BicycleAxleInterfacePosition
  axle_type: BicycleAxleType
  hub_over_locknut_dimension_mm: number
  dropout_interface_diameter_mm: number | null
  interface_variant: string
  lifecycle_status: BicycleAxleInterfaceLifecycleStatus
  sort_order: number
}

export interface BicycleAxleInterfaceStandard extends BicycleAxleInterfaceStandardReference {
  notes: string
  created_at: string
  updated_at: string
  sources: BicycleAxleInterfaceSourceEvidence[]
  status_events: BicycleAxleInterfaceStandardStatusEvent[]
}

export interface BicycleAxleInterfaceStandardPayload {
  standard_code: string
  display_name: string
  position: BicycleAxleInterfacePosition
  axle_type: BicycleAxleType
  hub_over_locknut_dimension_mm: number
  dropout_interface_diameter_mm: number | null
  interface_variant: string
  notes: string
  sort_order: number
}

export interface BicycleAxleInterfaceSourcePayload {
  source_type: BicycleAxleInterfaceSourceType
  publisher_name: string
  document_title: string
  source_url: string
  document_identifier: string
  page_reference: string
  published_at: string | null
  source_version: string
}

export interface BicycleAxleInterfaceStandardListPayload {
  standards: BicycleAxleInterfaceStandard[]
  pagination: {
    page: number
    page_size: number
    total: number
    total_pages: number
  }
}

const readStringOrNull = (record: Record<string, unknown>, field: string, endpoint: string): string | null => {
  if (!(field in record)) throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: missing "${field}"`)
  const value = record[field]
  if (value === null) return null
  if (typeof value !== 'string') throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: "${field}" must be a string or null`)
  return value
}

const readNumberOrNull = (record: Record<string, unknown>, field: string, endpoint: string): number | null => {
  if (!(field in record)) throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: missing "${field}"`)
  const value = record[field]
  if (value === null) return null
  if (typeof value !== 'number' || !Number.isFinite(value)) throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: "${field}" must be a number or null`)
  return value
}

const readOneOf = <T extends string>(value: string, values: readonly T[], field: string, endpoint: string): T => {
  if (values.includes(value as T)) return value as T
  throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: unsupported "${field}"`)
}

export const readBicycleAxleInterfaceStandardReference = (
  value: unknown,
  endpoint: string,
): BicycleAxleInterfaceStandardReference => {
  const standard = requireApiObject(value, endpoint, 'axle interface standard reference')
  const position = requireApiStringField(standard, 'position', endpoint)
  const axleType = requireApiStringField(standard, 'axle_type', endpoint)
  const lifecycleStatus = requireApiStringField(standard, 'lifecycle_status', endpoint)
  return {
    id: requireApiNumberField(standard, 'id', endpoint),
    standard_code: requireApiStringField(standard, 'standard_code', endpoint),
    display_name: requireApiStringField(standard, 'display_name', endpoint),
    position: readOneOf(position, ['front', 'rear'], 'position', endpoint),
    axle_type: readOneOf(axleType, ['quick_release', 'thru_axle', 'bolt_on', 'other'], 'axle_type', endpoint),
    hub_over_locknut_dimension_mm: requireApiNumberField(standard, 'hub_over_locknut_dimension_mm', endpoint),
    dropout_interface_diameter_mm: readNumberOrNull(standard, 'dropout_interface_diameter_mm', endpoint),
    interface_variant: requireApiStringField(standard, 'interface_variant', endpoint),
    lifecycle_status: readOneOf(lifecycleStatus, ['draft', 'active', 'retired', 'withdrawn'], 'lifecycle_status', endpoint),
    sort_order: requireApiNumberField(standard, 'sort_order', endpoint),
  }
}

const readSourceEvidence = (value: unknown, endpoint: string): BicycleAxleInterfaceSourceEvidence => {
  const source = requireApiObject(value, endpoint, 'source evidence')
  const sourceType = requireApiStringField(source, 'source_type', endpoint)
  const reviewStatus = requireApiStringField(source, 'review_status', endpoint)
  const reviewedFields = requireApiArrayField<string>(source, 'reviewed_fields', endpoint)
  if (!reviewedFields.every((field) => typeof field === 'string')) {
    throw new Error(`[CRITICAL] Invalid API response for ${endpoint}: reviewed_fields must contain strings`)
  }
  return {
    id: requireApiNumberField(source, 'id', endpoint),
    standard_id: requireApiNumberField(source, 'standard_id', endpoint),
    source_type: readOneOf(sourceType, ['manufacturer_document', 'formal_standard', 'manufacturer_product_page', 'other'], 'source_type', endpoint),
    publisher_name: requireApiStringField(source, 'publisher_name', endpoint),
    document_title: requireApiStringField(source, 'document_title', endpoint),
    source_url: requireApiStringField(source, 'source_url', endpoint),
    document_identifier: requireApiStringField(source, 'document_identifier', endpoint),
    page_reference: requireApiStringField(source, 'page_reference', endpoint),
    published_at: readStringOrNull(source, 'published_at', endpoint),
    source_version: requireApiStringField(source, 'source_version', endpoint),
    reviewed_fields: reviewedFields,
    review_status: readOneOf(reviewStatus, ['submitted', 'verified', 'rejected', 'withdrawn'], 'review_status', endpoint),
    verified_at: readStringOrNull(source, 'verified_at', endpoint),
    verified_by_user_id: readNumberOrNull(source, 'verified_by_user_id', endpoint),
    review_notes: requireApiStringField(source, 'review_notes', endpoint),
    created_at: source.created_at === undefined ? undefined : String(source.created_at),
  }
}

const readStatusEvent = (value: unknown, endpoint: string): BicycleAxleInterfaceStandardStatusEvent => {
  const event = requireApiObject(value, endpoint, 'status event')
  const previousStatus = requireApiStringField(event, 'previous_status', endpoint)
  const newStatus = requireApiStringField(event, 'new_status', endpoint)
  const statuses = ['draft', 'active', 'retired', 'withdrawn'] as const
  return {
    id: requireApiNumberField(event, 'id', endpoint),
    standard_id: requireApiNumberField(event, 'standard_id', endpoint),
    previous_status: readOneOf(previousStatus, statuses, 'previous_status', endpoint),
    new_status: readOneOf(newStatus, statuses, 'new_status', endpoint),
    changed_by_user_id: readNumberOrNull(event, 'changed_by_user_id', endpoint),
    reason: requireApiStringField(event, 'reason', endpoint),
    created_at: requireApiStringField(event, 'created_at', endpoint),
  }
}

const readStandard = (value: unknown, endpoint: string): BicycleAxleInterfaceStandard => {
  const standard = requireApiObject(value, endpoint, 'axle interface standard')
  return {
    ...readBicycleAxleInterfaceStandardReference(standard, endpoint),
    notes: requireApiStringField(standard, 'notes', endpoint),
    sort_order: requireApiNumberField(standard, 'sort_order', endpoint),
    created_at: requireApiStringField(standard, 'created_at', endpoint),
    updated_at: requireApiStringField(standard, 'updated_at', endpoint),
    sources: requireApiArrayField<unknown>(standard, 'sources', endpoint).map((source) => readSourceEvidence(source, endpoint)),
    status_events: requireApiArrayField<unknown>(standard, 'status_events', endpoint).map((event) => readStatusEvent(event, endpoint)),
  }
}

export const bicycleAxleInterfaceStandardsApi = {
  async list(params: Record<string, unknown> = {}): Promise<BicycleAxleInterfaceStandardListPayload> {
    const endpoint = '/api/admin/axle-interface-standards'
    const body = requireApiObject(readApiBody(await axios.get(endpoint, { params }), endpoint), endpoint, 'response body')
    return {
      standards: requireApiArrayField<unknown>(body, 'standards', endpoint).map((standard) => readStandard(standard, endpoint)),
      pagination: requireApiPagination(body, body, endpoint),
    }
  },
  async listActiveForPosition(position: BicycleAxleInterfacePosition): Promise<BicycleAxleInterfaceStandardReference[]> {
    const firstPage = await this.list({
      page: 1,
      page_size: 100,
      position,
      lifecycle_status: 'active',
    })
    const standards: BicycleAxleInterfaceStandardReference[] = [...firstPage.standards]
    for (let page = 2; page <= firstPage.pagination.total_pages; page++) {
      const result = await this.list({
        page,
        page_size: 100,
        position,
        lifecycle_status: 'active',
      })
      standards.push(...result.standards)
    }
    return standards
  },
  async get(id: number): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = `/api/admin/axle-interface-standards/${id}`
    const body = requireApiObject(readApiBody(await axios.get(endpoint), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
  async create(payload: BicycleAxleInterfaceStandardPayload): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = '/api/admin/axle-interface-standards'
    const body = requireApiObject(readApiBody(await axios.post(endpoint, payload), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
  async updateDraft(id: number, payload: BicycleAxleInterfaceStandardPayload): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = `/api/admin/axle-interface-standards/${id}`
    const body = requireApiObject(readApiBody(await axios.put(endpoint, payload), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
  async addSource(id: number, payload: BicycleAxleInterfaceSourcePayload): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = `/api/admin/axle-interface-standards/${id}/sources`
    const body = requireApiObject(readApiBody(await axios.post(endpoint, payload), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
  async reviewSource(id: number, sourceID: number, payload: {
    review_status: BicycleAxleInterfaceSourceReviewStatus
    reviewed_fields: string[]
    review_notes: string
  }): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = `/api/admin/axle-interface-standards/${id}/sources/${sourceID}/review`
    const body = requireApiObject(readApiBody(await axios.patch(endpoint, payload), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
  async updateStatus(id: number, payload: { lifecycle_status: BicycleAxleInterfaceLifecycleStatus; reason: string }): Promise<BicycleAxleInterfaceStandard> {
    const endpoint = `/api/admin/axle-interface-standards/${id}/status`
    const body = requireApiObject(readApiBody(await axios.patch(endpoint, payload), endpoint), endpoint, 'response body')
    return readStandard(requireApiObjectField(body, 'standard', endpoint), endpoint)
  },
}

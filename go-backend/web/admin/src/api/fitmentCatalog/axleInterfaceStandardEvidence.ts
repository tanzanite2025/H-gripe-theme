import axios from '@/utils/axios'
import {
  requireApiArrayField,
  requireApiObject,
  readApiBody,
} from '@/utils/apiResponse'

export type FitmentEntryType = 'frame' | 'fork'
export type FitmentEvidenceSourceType = 'manufacturer_document' | 'formal_standard' | 'manufacturer_product_page' | 'other'
export type FitmentEvidenceReviewStatus = 'submitted' | 'verified' | 'rejected' | 'withdrawn'

export interface FitmentEvidenceReviewEvent {
  id: number
  previous_status: FitmentEvidenceReviewStatus
  new_status: FitmentEvidenceReviewStatus
  reviewer_user_id: number
  reviewed_fields: string[]
  review_notes: string
  created_at: string
}

export interface FitmentAxleInterfaceSourceEvidence {
  id: number
  relation_id: number
  source_type: FitmentEvidenceSourceType
  publisher_name: string
  document_title: string
  source_url: string
  document_identifier: string
  page_reference: string
  published_at: string | null
  source_version: string
  applicability_scope: string
  applicability_snapshot: Record<string, string | number | null>
  review_status: FitmentEvidenceReviewStatus
  submitted_by_user_id: number | null
  verified_at: string | null
  verified_by_user_id: number | null
  review_events: FitmentEvidenceReviewEvent[]
  created_at: string
  updated_at?: string
}

export interface FitmentAxleInterfaceEvidenceRelation {
  relation_id: number
  standard_id: number
  standard_code: string
  display_name: string
  is_active: boolean
  evidence: FitmentAxleInterfaceSourceEvidence[]
}

export interface FitmentSourceEvidencePayload {
  source_type: FitmentEvidenceSourceType
  publisher_name: string
  document_title: string
  source_url: string
  document_identifier: string
  page_reference: string
  published_at: string | null
  source_version: string
  applicability_scope: string
}

export interface FitmentEvidenceReviewPayload {
  review_status: Extract<FitmentEvidenceReviewStatus, 'verified' | 'rejected' | 'withdrawn'>
  reviewed_fields: string[]
  review_notes: string
}

const getEntryEndpoint = (entryType: FitmentEntryType, entryId: number | string) =>
  `/api/admin/fitment-catalog/${entryType === 'frame' ? 'frame-entries' : 'fork-entries'}/${entryId}`

export const fitmentAxleInterfaceStandardEvidenceApi = {
  async list(entryType: FitmentEntryType, entryId: number | string): Promise<FitmentAxleInterfaceEvidenceRelation[]> {
    const endpoint = `${getEntryEndpoint(entryType, entryId)}/evidence`
    const body = requireApiObject(readApiBody(await axios.get(endpoint), endpoint), endpoint, 'response body')
    return requireApiArrayField<FitmentAxleInterfaceEvidenceRelation>(body, 'relations', endpoint)
  },

  async create(
    entryType: FitmentEntryType,
    entryId: number | string,
    relationId: number,
    payload: FitmentSourceEvidencePayload,
  ): Promise<void> {
    const endpoint = `${getEntryEndpoint(entryType, entryId)}/relations/${relationId}/evidence`
    await axios.post(endpoint, payload)
  },

  async review(
    entryType: FitmentEntryType,
    entryId: number | string,
    evidenceId: number,
    payload: FitmentEvidenceReviewPayload,
  ): Promise<void> {
    const endpoint = `${getEntryEndpoint(entryType, entryId)}/evidence/${evidenceId}/review`
    await axios.patch(endpoint, payload)
  },
}

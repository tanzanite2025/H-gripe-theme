import axios from '@/utils/axios'
import {
  requireApiArrayField,
  requireApiObject,
  requireApiObjectField,
  unwrapApiPayload,
} from '@/utils/apiResponse'

export interface GlobalPartnershipInquirySummary {
  id: number
  partnership_type: string
  business_type: string
  organization: string
  name: string
  email: string
  created_at: string
}

export interface GlobalPartnershipInquiry extends GlobalPartnershipInquirySummary {
  whatsapp: string
  wechat: string
  message: string
  locale: string
}

export interface GlobalPartnershipInquiryEmailStatus {
  email_delivery_status: string
  email_delivery_attempts: number
  email_delivery_error?: string
}

export interface GlobalPartnershipInquiryListItem {
  inquiry: GlobalPartnershipInquirySummary
  email: GlobalPartnershipInquiryEmailStatus
}

export interface GlobalPartnershipInquiryPagination {
  page: number
  page_size: number
  total: number
  total_pages: number
}

const listPath = '/api/admin/global-partnership-inquiries'

export const globalPartnershipInquiryApi = {
  async list(page: number, pageSize: number) {
    const response = await axios.get(listPath, { params: { page, page_size: pageSize } })
    const payload = requireApiObject(unwrapApiPayload(response, listPath), listPath)
    const inquiries = requireApiArrayField(payload, 'inquiries', listPath) as GlobalPartnershipInquiryListItem[]
    const pagination = requireApiObjectField<GlobalPartnershipInquiryPagination>(payload, 'pagination', listPath)
    return { inquiries, pagination }
  },

  async get(id: number) {
    const path = `${listPath}/${encodeURIComponent(String(id))}`
    const response = await axios.get(path)
    const payload = requireApiObject(unwrapApiPayload(response, path), path)
    return {
      inquiry: requireApiObjectField<GlobalPartnershipInquiry>(payload, 'inquiry', path),
      email: requireApiObjectField<GlobalPartnershipInquiryEmailStatus>(payload, 'email', path),
    }
  },
}

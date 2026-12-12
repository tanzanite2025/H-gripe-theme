import axios from '@/utils/axios'
import {
  requireApiArray,
  requireApiNumberField,
  requireApiObject,
  requireApiStringField,
  requireApiBooleanField,
  unwrapApiPayload,
} from '@/utils/apiResponse'

export interface ProductRidingUseRecord {
  id: number
  code: string
  name_zh: string
  name_en: string
  is_enabled: boolean
  sort_order: number
}

const readProductRidingUse = (value: unknown, endpoint: string): ProductRidingUseRecord => {
  const item = requireApiObject(value, endpoint) as unknown as ProductRidingUseRecord
  requireApiNumberField(item, 'id', endpoint)
  requireApiStringField(item, 'code', endpoint)
  requireApiStringField(item, 'name_zh', endpoint)
  requireApiStringField(item, 'name_en', endpoint)
  requireApiBooleanField(item, 'is_enabled', endpoint)
  requireApiNumberField(item, 'sort_order', endpoint)
  return item
}

export const productRidingUseApi = {
  async list(includeDisabled = false): Promise<ProductRidingUseRecord[]> {
    const endpoint = '/api/admin/product-riding-uses'
    const payload = unwrapApiPayload(await axios.get(endpoint, {
      params: { include_disabled: includeDisabled ? 'true' : 'false' },
    }), endpoint)
    return requireApiArray<ProductRidingUseRecord>(payload, endpoint, 'data')
      .map(item => readProductRidingUse(item, endpoint))
  },

  async create(payload: Omit<ProductRidingUseRecord, 'id'>): Promise<ProductRidingUseRecord> {
    const endpoint = '/api/admin/product-riding-uses'
    return readProductRidingUse(unwrapApiPayload(await axios.post(endpoint, payload), endpoint), endpoint)
  },

  async update(id: number, payload: Omit<ProductRidingUseRecord, 'id'>): Promise<ProductRidingUseRecord> {
    const endpoint = `/api/admin/product-riding-uses/${id}`
    return readProductRidingUse(unwrapApiPayload(await axios.put(endpoint, payload), endpoint), endpoint)
  },
}

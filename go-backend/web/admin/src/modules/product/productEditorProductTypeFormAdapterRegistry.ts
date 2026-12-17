import { bicycleTireDedicatedProductEditorFormAdapter } from './bicycleTireDedicatedProductEditorFormAdapter'
import { carbonRimDedicatedProductEditorFormAdapter } from './carbonRimDedicatedProductEditorFormAdapter'
import { carbonSpokeDedicatedProductEditorFormAdapter } from './carbonSpokeDedicatedProductEditorFormAdapter'
import { genericProductEditorFormAdapter } from './genericProductEditorFormAdapter'
import { hubDedicatedProductEditorFormAdapter } from './hubDedicatedProductEditorFormAdapter'
import { spokeNippleDedicatedProductEditorFormAdapter } from './spokeNippleDedicatedProductEditorFormAdapter'
import { spokesDedicatedProductEditorFormAdapter } from './spokesDedicatedProductEditorFormAdapter'
import { wheelsetDedicatedProductEditorFormAdapter } from './wheelsetDedicatedProductEditorFormAdapter'
import type { ProductEditorProductTypeFormAdapter } from './productEditorProductTypeFormAdapter'

const productEditorProductTypeFormAdapters: Record<string, ProductEditorProductTypeFormAdapter> = {
  bicycle_tire: bicycleTireDedicatedProductEditorFormAdapter,
  carbon_rim: carbonRimDedicatedProductEditorFormAdapter,
  carbon_spoke: carbonSpokeDedicatedProductEditorFormAdapter,
  '': genericProductEditorFormAdapter,
  hub: hubDedicatedProductEditorFormAdapter,
  spoke: spokesDedicatedProductEditorFormAdapter,
  spoke_nipple: spokeNippleDedicatedProductEditorFormAdapter,
  wheelset: wheelsetDedicatedProductEditorFormAdapter,
}

export const getProductEditorProductTypeFormAdapter = (
  productType: string | null | undefined,
): ProductEditorProductTypeFormAdapter | undefined => {
  const normalizedProductType = String(productType || '').trim()
  return productEditorProductTypeFormAdapters[normalizedProductType]
}

export const getProductEditorProductTypeFormResetFields = (
  productType: string | null | undefined,
): Record<string, any> => (
  getProductEditorProductTypeFormAdapter(productType)?.resetProductFormFields?.() || {}
)

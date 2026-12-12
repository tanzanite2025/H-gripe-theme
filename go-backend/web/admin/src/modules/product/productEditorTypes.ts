export interface ProductFormRecord {
  id: number | string | null
  product_type?: string
  carbon_rim_specification?: import('./carbonRimDedicatedSpecificationFormValuesAndValidation').CarbonRimSpecificationForm | null
  bicycle_tire_specification?: import('./bicycleTireDedicatedSpecificationFormValuesAndValidation').BicycleTireSpecificationForm | null
  wheelset_specification?: import('./wheelsetDedicatedProductSpecificationFormValuesAndValidation').WheelsetSpecificationForm | null
  hub_specification?: import('./hubDedicatedProductSpecificationFormValuesAndValidation').HubSpecificationForm | null
  spoke_specification?: import('./spokesDedicatedProductSpecificationFormValuesAndValidation').SpokesProductSpecificationForm | null
  spoke_nipple_specification?: import('./spokeNippleDedicatedProductSpecificationFormValuesAndValidation').SpokeNippleProductSpecificationForm | null
  carbon_spoke_specification?: import('./carbonSpokeDedicatedProductSpecificationFormValuesAndValidation').CarbonSpokeProductSpecificationForm | null
  generic_product_schema?: {
    schema_version: 1
    model: string
    material: string
    color: string
    size: string
    weight_g: number | null
  } | null
  product_category_id: number | string | null
  brand_id: number | string | null
  after_sales_template_id: number | string | null
  packaging_template_id: number | string | null
  customs_classification_profile_id: number | string | null
  hs_code: string
  cn_code: string
  country_of_origin: string
  customs_description: string
  merchant_product_identifier: string
  manufacturer_product_identifier: string
  standard_product_identifier: string
  name: string
  slug: string
  locale: string
  currency: string
  description: string
  short_description: string
  status: string
  featured: boolean
  variants: any[]
  media: any[]
  [key: string]: any
}

export type CarbonRimProductEditorStepId =
  | 'product-details'
  | 'rim-specification'
  | 'customs-information'
  | 'sales-variants'
  | 'media'
  | 'publishing'

export type ProductMediaType = 'image' | 'video'

export interface ProductMediaForm {
  id: number | string | null
  local_key?: string
  variant_id: number | string | null
  media_asset_id?: number | string | null
  media_type: ProductMediaType | string
  role?: string
  url: string
  thumbnail_url?: string
  poster_url?: string
  image_variants?: Record<string, ProductMediaImageVariant>
  alt?: string
  title?: string
  locale?: string
  sort_order?: number | string
  is_primary?: boolean
  is_visible?: boolean
}

export interface ProductVariantForm {
  manufacturer_product_identifier?: string
  standard_product_identifier?: string
  carbon_rim_specification?: import('./carbonRimDedicatedSpecificationFormValuesAndValidation').CarbonRimVariantSpecificationForm
  wheelset_variant_specification?: import('./salesVariantSharedAxleInterfaceCatalogFormValuesAndValidation').WheelsetSalesVariantAxleInterfaceForm
  hub_variant_specification?: import('./hubDedicatedProductSpecificationFormValuesAndValidation').HubVariantSpecificationForm
  id?: number | string | null
  sku?: string
  title?: string
  currency?: string
  price?: string
  price_minor?: number | string
  weight_grams?: number | string
  shipping_template_ids?: Array<number | string>
  stock?: number | string
  is_default?: boolean
  is_active?: boolean
  sort_order?: number | string
}

export interface ProductTemplateSyncDiffItem {
  spec_definition_id: number
  group_slug: string
  group_name: string
  value_key: string
  changes: string[]
  current_label?: string
  template_label?: string
  current_enabled?: boolean
  template_enabled?: boolean
  current_price_delta_minor?: number | string | null
  template_price_delta_minor?: number | string | null
}

export interface ProductTemplateSyncDiff {
  product_id: number
  template_id: number
  materialized_revision: number
  template_revision: number
  revision_changed: boolean
  has_changes: boolean
  items: ProductTemplateSyncDiffItem[]
  summary: {
    added: number
    disabled: number
    enabled: number
    label_changed: number
    price_changed: number
    removed: number
  }
}

export interface ProductOptionGroupVariantRuleForm {
  id?: number | string | null
  spec_definition_id: number | string
  is_applicable: boolean
  min_selections_override?: number | string | null
  max_selections_override?: number | string | null
}

export interface ProductOptionValueVariantRuleForm {
  id?: number | string | null
  product_variant_option_value_id: number | string
  is_enabled: boolean
  price_delta_minor_override?: number | string | null
  unavailable_reason?: string
}

export type ProductOptionValueRelationType = 'requires' | 'conflicts'

export interface ProductOptionValueRelationForm {
  id?: number | string | null
  source_option_value_id: number | string | null
  target_option_value_id: number | string | null
  relation_type: ProductOptionValueRelationType
}

export interface ProductVariantRecord extends ProductVariantForm {
  id?: number | string
  product_id?: number | string
  is_default?: boolean
  is_active?: boolean
  sort_order?: number | string
}

export interface ProductVariantOptionValueForm {
  id: number | string | null
  local_key?: string
  spec_definition_id: number | string
  template_option_item_id?: number | string | null
  source_template_revision?: number | string
  value_key: string
  label: string
  color_hex: string
  swatch_media_asset_id: number | string | null
  swatch_url: string
  sort_order: number
  is_enabled: boolean
  price_delta_minor?: number | string | null
  is_default?: boolean
  inventory_policy?: string
  component_variant_id?: number | string | null
  component_quantity?: number | string
  weight_delta_grams?: number | string
  packaging_weight_delta_grams?: number | string
  production_lead_time_days?: number | string
  requires_production?: boolean
  cancellation_policy?: string
  return_policy?: string
}

export interface ProductSpecDefinition {
  id?: number | string
  slug: string
  name: string
  field_type: string
  presentation?: string
  is_required?: boolean
  role?: string
  selection_mode?: string
  min_selections?: number
  max_selections?: number | null
  unit?: string
  option_items?: Array<{ value_key?: string; default_label?: string }>
}

export interface ShippingTemplateRecord {
  id: number | string
  name: string
  enabled?: boolean
}

export interface ProductRecord {
  id?: number | string
  sku?: string
  name?: string
  short_description?: string
  media?: unknown
  price_decimal?: string
  currency?: string
  stock?: number | string
  status?: string
  featured?: boolean
  locale?: string
  created_at?: string | number | Date | null
  variants?: ProductVariantRecord[]
  translation_group?: ProductTranslationGroup | null
  [key: string]: any
}

export interface ProductMediaImageVariant {
  url?: string
  width?: number | string
  height?: number | string
  mime_type?: string
}

export interface ProductTranslation {
  id: number | string
  parent_id?: number | string | null
  locale?: string | null
  name?: string | null
  slug?: string | null
  sku?: string | null
  status?: string | null
  is_root?: boolean
}

export interface ProductTranslationGroup {
  root_id: number | string
  source_id: number | string
  translations: ProductTranslation[]
  missing_locales: string[]
}

export interface ProductPagination {
  page: number
  pageSize: number
  total: number
}

export interface HomeMainProductCategoryItem {
  id: string
  src: string
  altText: string
  title: string
  caption: string
  desktopOrder: number
  targetUrl: string
}

export interface HomeMainProductCategoryApiItem {
  id?: number | string
  image_url?: string
  thumbnail_url?: string
  alt_text?: string
  title?: string
  caption?: string
  desktop_order?: number | string
  target_url: string
}

export interface HomeMainProductCategoriesApiEnvelope {
  data?: {
    locale?: string
    requested_locale?: string
    fallback?: boolean
    configured_count?: number | string
    items?: HomeMainProductCategoryApiItem[]
  }
}

export const defaultStorefrontProductCategoryImageBySlug: Readonly<Record<string, string>> = {
  wheelset: '/images/shop/product-categories/flagship-products/carbon-wheelsets.webp',
  'carbon-rim': '/images/shop/product-categories/flagship-products/carbon-rim.webp',
  'carbon-spokes': '/images/shop/product-categories/flagship-products/carbon-fiber-spokes.webp',
  tire: '/images/shop/product-categories/wheel-components/tires.webp',
  hub: '/images/shop/product-categories/wheel-components/hubs.webp',
  'spoke-repair-kits': '/images/shop/product-categories/wheel-components/spoke-repair-kits.webp',
  spokes: '/images/shop/product-categories/wheel-components/stainless-steel-spokes.webp',
  'spoke-nipples': '/images/shop/product-categories/wheel-components/spoke-nipples.webp',
}

export const getDefaultStorefrontProductCategoryImageUrl = (categorySlug: string): string => (
  defaultStorefrontProductCategoryImageBySlug[String(categorySlug || '').trim()] || ''
)

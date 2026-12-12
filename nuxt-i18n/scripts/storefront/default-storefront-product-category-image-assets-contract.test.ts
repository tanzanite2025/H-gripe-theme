import assert from 'node:assert/strict'
import { existsSync } from 'node:fs'
import { resolve } from 'node:path'
import {
  defaultStorefrontProductCategoryImageBySlug,
  getDefaultStorefrontProductCategoryImageUrl,
} from '../../app/utils/defaultStorefrontProductCategoryImages.ts'

const requiredHomepageProductCategorySlugs = [
  'wheelset',
  'carbon-rim',
  'carbon-spokes',
  'tire',
  'hub',
  'spoke-repair-kits',
  'spokes',
  'spoke-nipples',
].sort()

assert.deepEqual(
  Object.keys(defaultStorefrontProductCategoryImageBySlug).sort(),
  requiredHomepageProductCategorySlugs,
  'Every homepage product category needs an explicit default image mapping.',
)

for (const [categorySlug, imageUrl] of Object.entries(defaultStorefrontProductCategoryImageBySlug)) {
  assert.ok(
    imageUrl.startsWith('/images/shop/product-categories/'),
    `${categorySlug} must use an image hosted by this storefront.`,
  )
  assert.ok(
    existsSync(resolve(process.cwd(), 'public', imageUrl.replace(/^\/+/, ''))),
    `${categorySlug} points to a missing bundled image at ${imageUrl}.`,
  )
  assert.equal(getDefaultStorefrontProductCategoryImageUrl(categorySlug), imageUrl)
}

assert.equal(getDefaultStorefrontProductCategoryImageUrl('unknown-category'), '')

console.log('Storefront product category image asset contract checks passed.')

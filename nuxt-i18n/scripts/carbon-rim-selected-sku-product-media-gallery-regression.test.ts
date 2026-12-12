import assert from 'node:assert/strict'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { effectScope, nextTick, ref, type ComputedRef } from 'vue'
import vuePlugin from '@vitejs/plugin-vue'
import { createServer } from 'vite'
import type { ProductGalleryItem, ProductPreviewMedia } from '../app/types/productDetail'

const storefrontDirectory = fileURLToPath(new URL('..', import.meta.url))
const compilationServer = await createServer({
  root: storefrontDirectory,
  configFile: false,
  plugins: [vuePlugin()],
  resolve: { alias: { '~': path.join(storefrontDirectory, 'app') } },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
})

try {
  const { useProductDetailMedia } = await compilationServer.ssrLoadModule('/app/composables/useProductDetailMedia.ts')
  const product = ref({
    id: 71,
    product_type: 'carbon_rim',
    name: 'Carbon rim R45',
    thumbnail: '/media/carbon-rim-thumbnail.webp',
    variants: [
      { id: 11, carbon_rim_specification: { spoke_hole_count: 24, drilling_pattern: 'uniform', finish_code: 'ud-matte' } },
      { id: 12, carbon_rim_specification: { spoke_hole_count: 28, drilling_pattern: 'uniform', finish_code: 'ud-gloss' } },
      { id: 13, carbon_rim_specification: { spoke_hole_count: 32, drilling_pattern: 'uniform', finish_code: 'ud-gloss' } },
    ],
    media: [
      { id: 101, variant_id: 11, url: '/media/carbon-rim-24-hole.webp', media_type: 'image', is_visible: true },
      { id: 102, variant_id: 12, url: '/media/carbon-rim-28-hole.webp', media_type: 'image', is_visible: true },
      { id: 103, url: '/media/carbon-rim-shared-angle.webp', media_type: 'image', is_primary: true, is_visible: true },
      { id: 104, url: '/media/carbon-rim-24-hole.webp', media_type: 'image', is_visible: true },
    ],
  })
  const selectedVariantId = ref<number | null>(11)
  const scope = effectScope()
  const mediaState = scope.run(() => useProductDetailMedia({ product, selectedVariantId }))
  assert.ok(mediaState)
  const productGalleryItems = mediaState.productGalleryItems as ComputedRef<ProductGalleryItem[]>
  const previewMedia = mediaState.previewMedia as ComputedRef<ProductPreviewMedia | null>
  await nextTick()

  const firstVariantMedia = productGalleryItems.value[0]
  assert.equal(firstVariantMedia?.url, '/media/carbon-rim-24-hole.webp')
  assert.equal(productGalleryItems.value.filter(item => item.url === '/media/carbon-rim-24-hole.webp').length, 1)
  assert.ok(productGalleryItems.value.some(item => item.url === '/media/carbon-rim-shared-angle.webp'))
  assert.ok(productGalleryItems.value.some(item => item.url === '/media/carbon-rim-thumbnail.webp'))
  assert.equal(previewMedia.value?.url, '/media/carbon-rim-24-hole.webp')

  selectedVariantId.value = 12
  await nextTick()
  assert.equal(previewMedia.value?.url, '/media/carbon-rim-28-hole.webp')
  assert.ok(productGalleryItems.value.some(item => item.url === '/media/carbon-rim-shared-angle.webp'))

  selectedVariantId.value = 13
  await nextTick()
  assert.equal(previewMedia.value?.url, '/media/carbon-rim-thumbnail.webp')
  assert.equal(productGalleryItems.value.some(item => item.isVariantSpecific), false)

  scope.stop()
  console.log('PASS carbon rim gallery switches SKU images, retains shared images, removes duplicates, and falls back to product media')
} finally {
  await compilationServer.close()
}

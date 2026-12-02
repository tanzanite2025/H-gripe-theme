import assert from 'node:assert/strict'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import vuePlugin from '@vitejs/plugin-vue'
import { renderToString } from '@vue/server-renderer'
import { createSSRApp, h } from 'vue'
import { createServer } from 'vite'

const frontendDirectory = fileURLToPath(new URL('..', import.meta.url))
const compilationServer = await createServer({
  root: frontendDirectory,
  configFile: false,
  plugins: [vuePlugin()],
  resolve: { alias: { '~': path.join(frontendDirectory, 'app') } },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
})

try {
  const { default: selector } = await compilationServer.ssrLoadModule('/app/components/shop/product-detail/ProductDetailVariantSelector.vue')
  const choices = [{ id: 41, label: 'Front hub' }, { id: 42, label: 'Rear hub' }, { id: 43, label: 'Hubset' }]
  for (const choice of choices) {
    const app = createSSRApp({
      render: () => h(selector, { variantChoices: choices, variantOptionGroups: [], selectedVariantId: choice.id, selectedVariantWeight: 500 }),
    })
    app.component('StorefrontImage', { render: () => null })
    const markup = await renderToString(app)
    const selectedOptions = [...markup.matchAll(/<option\b([^>]*)>/g)].filter(match => /\bselected(?:\s|=|$)/.test(match[1]))
    assert.equal(selectedOptions.length, 1, 'initial HTML must select exactly the requested sales variant')
    assert.match(selectedOptions[0][1], new RegExp(`\\bvalue="${choice.id}"`), 'a rear/hubset URL must not initially display the first front-hub option')
    assert.ok(markup.includes(`title="${choice.label}"`))
  }
  console.log('PASS server-rendered front/rear/hubset selection matches the requested sales variant before hydration')
} finally {
  await compilationServer.close()
}

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import vuePlugin from '@vitejs/plugin-vue'
import { renderToString } from '@vue/server-renderer'
import { createServer } from 'vite'
import { createSSRApp, defineComponent, h, type Component } from 'vue'
import { createI18n } from 'vue-i18n'
import type { RouteRecordNormalized } from 'vue-router'

type MobileNavigationHrefAlignmentTestContext = {
  routes: RouteRecordNormalized[]
  productCategories: Array<Record<string, unknown>>
}

type MobileNavigationHrefAlignmentSsrContext = {
  teleports?: Record<string, string>
}

const frontendDirectory = fileURLToPath(new URL('..', import.meta.url))
const zhCnStorefrontRoutes = [
  '/shop',
  '/technology/rim-test-report',
  '/resources/blog',
  '/support/shipping',
  '/company/about',
  '/tools/spoke-length-calculator',
  '/guides/tireguides',
  '/policies/privacy-policy',
  '/website/about',
].map(path => ({
  path,
  name: path,
  meta: {},
})) as unknown as RouteRecordNormalized[]

const mobileNavigationHrefAlignmentTestContext: MobileNavigationHrefAlignmentTestContext = {
  routes: zhCnStorefrontRoutes,
  productCategories: [
    {
      name: 'Wheel Parts',
      slug: 'wheel-parts',
      routePath: '/zh_cn/shop/wheel-parts',
      children: [
        { name: 'Spokes', slug: 'spokes' },
      ],
    },
  ],
}

const globalMobileNavigationHrefAlignmentTestContext = globalThis as typeof globalThis & {
  mobileNavigationHrefAlignmentTestContext?: MobileNavigationHrefAlignmentTestContext
}
globalMobileNavigationHrefAlignmentTestContext.mobileNavigationHrefAlignmentTestContext = (
  mobileNavigationHrefAlignmentTestContext
)

const componentCompilationServer = await createServer({
  root: frontendDirectory,
  configFile: false,
  plugins: [
    vuePlugin(),
    {
      name: 'provide-isolated-nuxt-context-for-mobile-navigation-href-alignment-test',
      enforce: 'pre',
      resolveId(source) {
        if (source === '#imports') return '\0mobile-navigation-href-alignment-test-imports'

        const normalizedSource = source.replaceAll('\\', '/').replace(/\.ts$/, '')
        if (normalizedSource.endsWith('/composables/useProductCategories')) {
          return '\0mobile-navigation-href-alignment-test-product-categories'
        }
        if (normalizedSource.endsWith('/composables/usePublicSettings')) {
          return '\0mobile-navigation-href-alignment-test-public-settings'
        }
        if (normalizedSource.endsWith('/composables/usePageMessages')) {
          return '\0mobile-navigation-href-alignment-test-page-messages'
        }
      },
      load(moduleId) {
        if (moduleId === '\0mobile-navigation-href-alignment-test-imports') {
          return `
            export { useI18n } from 'vue-i18n';
            export const useLocalePath = () => path => path.startsWith('http') ? path : '/zh_cn' + path;
            export const useRouter = () => ({
              getRoutes: () => globalThis.mobileNavigationHrefAlignmentTestContext.routes,
            });
          `
        }
        if (moduleId === '\0mobile-navigation-href-alignment-test-product-categories') {
          return `
            import { ref } from 'vue';
            export const useProductCategories = () => ({
              tree: ref(globalThis.mobileNavigationHrefAlignmentTestContext.productCategories),
              loadCategories: async () => [],
            });
          `
        }
        if (moduleId === '\0mobile-navigation-href-alignment-test-public-settings') {
          return `
            import { ref } from 'vue';
            export const useSiteSettings = () => ({ siteSettings: ref({}) });
          `
        }
        if (moduleId === '\0mobile-navigation-href-alignment-test-page-messages') {
          return `
            export const pageMessageNamespaces = [];
            export const usePageMessages = () => ({ loadPageMessages: async () => {} });
          `
        }
      },
    },
  ],
  resolve: { alias: { '~': path.join(frontendDirectory, 'app') } },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
})

const extractRenderedAnchorHrefs = (markup: string): string[] => (
  [...markup.matchAll(/\shref="([^"]+)"/g)].map(([, href]) => href || '').sort()
)

try {
  const footerSiteOverviewComponent = (await componentCompilationServer.ssrLoadModule(
    '/app/components/FooterSiteOverview.vue',
  )).default as Component
  const footerMenusComponent = (await componentCompilationServer.ssrLoadModule(
    '/app/components/FooterMenus.vue',
  )).default as Component
  const mobileNavigationDialogComponent = (await componentCompilationServer.ssrLoadModule(
    '/app/components/MobileStorefrontSiteNavigationDialog.vue',
  )).default as Component
  const { useStorefrontFooterNavigationSections } = await componentCompilationServer.ssrLoadModule(
    '/app/composables/useStorefrontFooterNavigationSections.ts',
  )

  const renderFooterAndMobileNavigation = defineComponent({
    setup() {
      const {
        siteOverviewLinks,
        routeMenuSections,
      } = useStorefrontFooterNavigationSections()

      return () => h('main', [
        h('footer', [
          h(footerSiteOverviewComponent, { links: siteOverviewLinks.value }),
          h(footerMenusComponent, {
            menus: routeMenuSections.value,
            waitForTranslations: false,
          }),
        ]),
        h(mobileNavigationDialogComponent, {
          open: true,
          dialogId: 'mobile-storefront-site-navigation-dialog',
        }),
      ])
    },
  })

  const zhCnMessages = JSON.parse(await readFile(
    path.join(frontendDirectory, 'app/i18n/locales/zh_cn.json'),
    'utf8',
  ))
  const i18n = createI18n({
    legacy: false,
    locale: 'zh_cn',
    fallbackLocale: false,
    messages: { zh_cn: zhCnMessages },
  })
  const application = createSSRApp(renderFooterAndMobileNavigation)
  application.use(i18n)
  application.component('NuxtLink', defineComponent({
    props: ['to'],
    setup: (props, { slots }) => () => h('a', { href: props.to }, slots.default?.()),
  }))
  application.component('Icon', defineComponent({
    setup: () => () => h('svg', { 'aria-hidden': 'true' }),
  }))

  const ssrContext: MobileNavigationHrefAlignmentSsrContext = {}
  const footerAndDialogMarkup = await renderToString(application, ssrContext)
  const renderedFooterHrefs = extractRenderedAnchorHrefs(footerAndDialogMarkup)
  const renderedMobileDialogHrefs = extractRenderedAnchorHrefs(ssrContext.teleports?.body || '')

  assert.deepEqual(
    renderedMobileDialogHrefs,
    renderedFooterHrefs,
    'Mobile navigation anchor hrefs must exactly match every link rendered by the footer.',
  )
  assert.ok(renderedMobileDialogHrefs.includes('/zh_cn/shop/wheel-parts'))
  assert.ok(renderedMobileDialogHrefs.includes('/zh_cn/shop/spokes'))

  console.log(`Mobile navigation hrefs match the server-rendered footer (${renderedFooterHrefs.length} links).`)
} finally {
  await componentCompilationServer.close()
  delete globalMobileNavigationHrefAlignmentTestContext.mobileNavigationHrefAlignmentTestContext
}

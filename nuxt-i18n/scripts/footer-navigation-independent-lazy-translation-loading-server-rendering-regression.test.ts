import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import type { LocaleMessage } from '@intlify/core-base'
import vuePlugin from '@vitejs/plugin-vue'
import { renderToString } from '@vue/server-renderer'
import { createServer } from 'vite'
import { createSSRApp, defineComponent, h, type Component } from 'vue'
import { createI18n } from 'vue-i18n'
import type { FooterNavigationItem, FooterSection } from '../app/utils/footerMenus.js'
import storefrontLocales from '../app/i18n/locales.manifest.js'

const frontendDirectory = fileURLToPath(new URL('..', import.meta.url))
const footerTranslationTestContext = {
  nuxtApp: {
    $i18n: {
      mergeLocaleMessage: (_locale: string, _messages: Record<string, unknown>): void => {},
    },
  },
}
const globalFooterTranslationTestContext = globalThis as typeof globalThis & {
  footerTranslationTestContext?: typeof footerTranslationTestContext
}
globalFooterTranslationTestContext.footerTranslationTestContext = footerTranslationTestContext

const componentCompilationServer = await createServer({
  root: frontendDirectory,
  configFile: false,
  plugins: [
    vuePlugin(),
    {
      name: 'provide-isolated-nuxt-context-for-footer-translation-tests',
      enforce: 'pre',
      resolveId(source) {
        if (source === '#imports') return '\0footer-translation-test-nuxt-imports'
      },
      load(moduleId) {
        if (moduleId === '\0footer-translation-test-nuxt-imports') {
          return `
            export { useI18n } from 'vue-i18n';
            export const useLocalePath = () => to => to;
            export const useRouter = () => ({ getRoutes: () => [] });
            export const useNuxtApp = () => globalThis.footerTranslationTestContext.nuxtApp;
          `
        }
      },
    },
  ],
  resolve: { alias: { '~': path.join(frontendDirectory, 'app') } },
  server: { middlewareMode: true, hmr: false, ws: false, watch: null },
})

const flattenFooterNavigationItemsForTranslationVerification = (
  items: readonly FooterNavigationItem[],
): FooterNavigationItem[] => items.flatMap(item => [
  item,
  ...flattenFooterNavigationItemsForTranslationVerification(item.children || []),
])

try {
  const footerMenusComponent = (await componentCompilationServer.ssrLoadModule(
    '/app/components/FooterMenus.vue',
  )).default as Component
  const footerNavigationItemComponent = (await componentCompilationServer.ssrLoadModule(
    '/app/components/FooterMenuNavigationItem.vue',
  )).default as Component
  const { createFooterMenusFromRoutes } = await componentCompilationServer.ssrLoadModule(
    '/app/utils/footerMenus.ts',
  )
  const menuSections: FooterSection[] = createFooterMenusFromRoutes([
    { path: '/guides/tireguides', name: 'tireguides', meta: {} },
    { path: '/guides/wheelset-buyers', name: 'wheelset-buyers', meta: {} },
  ])
  const guideItems = flattenFooterNavigationItemsForTranslationVerification(
    menuSections.flatMap(section => section.links),
  ).filter(item => item.labelKey?.startsWith('nav.guideTabs.'))
  assert.equal(guideItems.length, 7, 'All tire and wheelset guide child links must be exercised')

  for (const { code: locale } of storefrontLocales) {
    const baseMessages = JSON.parse(await readFile(
      path.join(frontendDirectory, `app/i18n/locales/${locale}.json`), 'utf8',
    )) as LocaleMessage<string>
    const missingTranslationKeys: string[] = []
    const applicationTranslations = createI18n({
      legacy: false,
      locale,
      fallbackLocale: false,
      messages: { [locale]: baseMessages },
      missing: (_locale, key) => { missingTranslationKeys.push(key) },
    })
    const loadedNamespaces: string[] = []
    footerTranslationTestContext.nuxtApp.$i18n.mergeLocaleMessage = (requestedLocale, messages) => {
      assert.equal(requestedLocale, locale)
      loadedNamespaces.push(...Object.keys(messages))
      applicationTranslations.global.mergeLocaleMessage(requestedLocale, messages)
    }
    assert.equal(applicationTranslations.global.te(guideItems[0]!.labelKey!), true)

    // A pending or unavailable locale lookup should still render the link.
    const fallbackApplication = createSSRApp({
      render: () => h(footerNavigationItemComponent, {
        item: { ...guideItems[0], labelKey: 'nav.guideTabs.unavailableLabel' },
      }),
    })
    fallbackApplication.use(applicationTranslations)
    fallbackApplication.component('NuxtLink', defineComponent({
      props: ['to'],
      setup: (props, { slots }) => () => h('a', { href: props.to }, slots.default?.()),
    }))
    const fallbackMarkup = await renderToString(fallbackApplication)
    assert.ok(fallbackMarkup.includes(guideItems[0]!.fallback!))
    assert.deepEqual(missingTranslationKeys, [], 'Pending item translations must use the fallback without warnings')

    // A fresh footer only needs the shared navigation dictionary for guide links.
    const application = createSSRApp({
      render: () => h(footerMenusComponent, { menus: menuSections }),
    })
    application.use(applicationTranslations)
    application.component('NuxtLink', defineComponent({
      props: ['to'],
      setup: (props, { slots }) => () => h('a', { href: props.to }, slots.default?.()),
    }))
    application.component('Icon', defineComponent({
      setup: () => () => h('svg', { 'aria-hidden': 'true' }),
    }))
    const renderErrors: unknown[] = []
    application.config.errorHandler = error => { renderErrors.push(error) }
    const markup = await renderToString(application)
    assert.deepEqual(renderErrors, [])
    assert.deepEqual(loadedNamespaces, [], 'Guide labels must not request guide page message namespaces')
    assert.deepEqual(missingTranslationKeys, [], 'Fresh footer SSR must not produce missing-key warnings')
    const localizedNavigationMessages = JSON.parse(await readFile(
      path.join(frontendDirectory, `app/i18n/messages/${locale}/nav.json`), 'utf8',
    )) as { guideTabs: Record<string, string> }
    for (const item of guideItems) {
      const translatedLabel = applicationTranslations.global.t(item.labelKey!)
      assert.notEqual(translatedLabel, item.labelKey)
      const expectedLocalizedLabel = localizedNavigationMessages.guideTabs[item.labelKey!.slice('nav.guideTabs.'.length)]
      assert.equal(typeof expectedLocalizedLabel, 'string', `${locale}: every guide link needs its own translation`)
      assert.equal(translatedLabel, expectedLocalizedLabel, `${locale}: guide links must use the selected language`)
      const escapedLabel = translatedLabel.replaceAll('&', '&amp;').replaceAll('<', '&lt;')
        .replaceAll('>', '&gt;').replaceAll('"', '&quot;').replaceAll("'", '&#39;')
      assert.ok(markup.includes(escapedLabel), `Initial footer HTML must contain ${translatedLabel}`)
      assert.ok(markup.includes(`href="${item.to}"`), 'Translated child links must keep their canonical routes')
    }
  }
  console.log('Footer guide links render in all 20 languages from shared navigation messages, with no guide page dictionaries requested.')
} finally {
  await componentCompilationServer.close()
  delete globalFooterTranslationTestContext.footerTranslationTestContext
}

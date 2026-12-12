import { spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, readFileSync } from 'node:fs'
import { gzipSync } from 'node:zlib'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { resolvePreviewPort } from './preview-port.js'
import postcss from 'postcss'
import { locales, type LocaleManifestEntry } from '../../app/i18n/locales.manifest.ts'
import {
  storefrontAdditionalFontPreloadLinkForLocale,
  storefrontFirstViewportCjkFontPreloadLinksForLocale,
} from '../../app/utils/storefrontFonts.ts'
import { findPreloadedLocalFontAssetPaths } from '../../server/utils/filterCriticalCssFontFacesByDocumentPreload.ts'
import { LATIN_FONT_PRELOAD_HREF } from '../../server/utils/fontPreloadPriority.ts'

const scriptDir = dirname(fileURLToPath(import.meta.url))
const projectRoot = resolve(scriptDir, '../..')
const serverEntry = resolve(projectRoot, '.output/server/index.mjs')
const serverLauncher = resolve(projectRoot, 'scripts/storefront/run-production-server.mjs')
const publicDirectory = resolve(projectRoot, '.output/public')
const port = await resolvePreviewPort(process.env.CRITICAL_CSS_CHECK_PORT, 4021)
const origin = `http://127.0.0.1:${port}`
const maxBlockingCssGzipBytes = 20 * 1024
const maxInlineCriticalCssGzipBytes = 16 * 1024
const maxBuyerGuideCriticalCssGzipBytes = 20 * 1024

interface RouteCriticalCssUsage {
  routePath: string
  fontFaces: number
  gzipBytes: number
}

const forbiddenStylesheetNames = [
  'AuthModal',
  'BrowsingHistoryDark',
  'CartDrawer',
  'CheckoutModal',
  'HeaderMegaMenu',
  'LeverAndPoint',
  'GlobalProductDetailBottomSheet',
  'ProductCategoryNavigationCards',
  'QuickBuyEntryRouterPopover',
  'ShopProductDisplayCard',
  'ShopProductQuickSearchForm',
  'ShopSearchSheet',
  'WhatsAppChatModal',
  'guide-sections',
  'whatsapp-mobile-drawer',
]

const timeout = (ms: number): Promise<void> => new Promise(resolveTimeout => setTimeout(resolveTimeout, ms))

const stripNoscriptContent = (html: string): string => html.replace(/<noscript\b[^>]*>[\s\S]*?<\/noscript>/gi, '')

const findStylesheetHrefs = (html: string): string[] => {
  const linkTags = stripNoscriptContent(html).match(/<link\b[^>]*>/gi) || []

  return linkTags
    .filter(tag => /\brel=(['"])stylesheet\1/i.test(tag))
    .map((tag) => tag.match(/\bhref=(['"])(.*?)\1/i)?.[2] || '')
    .filter(Boolean)
}

const findInlineCriticalCss = (html: string): string => (
  html.match(/<style\b[^>]*\bdata-storefront-critical-css=(['"])entry\1[^>]*>([\s\S]*?)<\/style>/i)?.[2] || ''
)

const hasEntryCssPreload = (html: string): boolean => (
  /<link\b(?=[^>]*\brel=(['"])preload\1)(?=[^>]*\bas=(['"])style\2)(?=[^>]*\bhref=(['"])\/_nuxt\/entry\.[^"']+\.css\3)[^>]*>/i.test(html)
)

const hasEntryCssLoader = (html: string): boolean => (
  /<script\b[^>]*\bdata-storefront-critical-css-loader=(['"])entry\1[^>]*>/i.test(html)
)

const findBuyerGuideCriticalCss = (html: string): string => (
  html.match(/<style\b[^>]*\bdata-storefront-critical-css=(['"])buyer-guide\1[^>]*>([\s\S]*?)<\/style>/i)?.[2] || ''
)

const findBuyerGuideCriticalCssLoaderScript = (html: string): string => (
  html.match(/<script\b[^>]*\bdata-storefront-critical-css-loader=(['"])buyer-guide\1[^>]*>([\s\S]*?)<\/script>/i)?.[2] || ''
)

const assertRouteCriticalCssFontFaces = (
  html: string,
  criticalCss: string,
  contentSecurityPolicy: string,
  routePath: string,
  locale: LocaleManifestEntry,
): number => {
  const actualLanguageTag = html.match(/<html\b[^>]*\blang=(['"])(.*?)\1/i)?.[2]
  if (actualLanguageTag !== locale.iso) {
    throw new Error(`${routePath} rendered language ${actualLanguageTag}; expected ${locale.iso}`)
  }

  const expectedFontPaths = new Set([
    LATIN_FONT_PRELOAD_HREF,
    storefrontAdditionalFontPreloadLinkForLocale(locale.code)?.href,
    ...storefrontFirstViewportCjkFontPreloadLinksForLocale(locale.code).map(link => link.href),
  ].filter((path): path is string => Boolean(path)))
  const preloadedFontPaths = findPreloadedLocalFontAssetPaths(html)
  if (preloadedFontPaths.size !== expectedFontPaths.size) {
    throw new Error(`${routePath} rendered an unexpected number of font preloads: ${[...preloadedFontPaths].join(', ')}`)
  }

  for (const assetPath of expectedFontPaths) {
    if (!preloadedFontPaths.has(assetPath)) {
      throw new Error(`${routePath} did not preload the expected font ${assetPath}`)
    }
    if (!existsSync(resolve(publicDirectory, `.${assetPath}`))) {
      throw new Error(`${routePath} preloads a missing production font ${assetPath}`)
    }
  }

  const fontFacePaths = new Set<string>()
  postcss.parse(criticalCss).walkAtRules('font-face', (rule) => {
    const sources: string[] = []
    rule.walkDecls('src', (declaration) => {
      for (const url of declaration.value.matchAll(/url\(\s*(?:"([^"]*)"|'([^']*)'|([^)'"\s]+))\s*\)/gi)) {
        sources.push(url[1] ?? url[2] ?? url[3] ?? '')
      }
    })
    const [fontFacePath] = sources
    if (sources.length !== 1 || !fontFacePath || !expectedFontPaths.has(fontFacePath) || fontFacePaths.has(fontFacePath)) {
      throw new Error(`${routePath} inlines an unexpected font-face rule: ${rule}`)
    }
    fontFacePaths.add(fontFacePath)
  })
  for (const assetPath of expectedFontPaths) {
    if (!fontFacePaths.has(assetPath)) {
      throw new Error(`${routePath} preloads ${assetPath} without an inline critical font-face rule`)
    }
  }

  const criticalStyleHash = `'sha256-${createHash('sha256').update(criticalCss).digest('base64')}'`
  const styleElementDirective = contentSecurityPolicy.split(';').find(directive => directive.trim().startsWith('style-src-elem ')) || ''
  if (!styleElementDirective.includes(criticalStyleHash)) {
    throw new Error(`${routePath} production CSP does not allow its filtered critical CSS`)
  }

  return fontFacePaths.size
}

const checkInlineCssBudget = (
  criticalCss: string,
  headerLayoutCss: string,
  maximumGzipBytes: number,
  routePath: string,
): number => {
  const gzipBytes = gzipSync(criticalCss + headerLayoutCss).byteLength
  if (gzipBytes > maximumGzipBytes) {
    throw new Error(
      `${routePath} inline critical CSS with the header is ${(gzipBytes / 1024).toFixed(2)} KiB gzip; `
      + `budget is ${maximumGzipBytes / 1024} KiB`,
    )
  }
  return gzipBytes
}

const findNuxtStylesheetPreloadHrefs = (html: string): string[] => {
  const linkTags = html.match(/<link\b[^>]*>/gi) || []

  return linkTags
    .filter(tag => /\brel=(['"])preload\1/i.test(tag) && /\bas=(['"])style\1/i.test(tag))
    .map((tag) => tag.match(/\bhref=(['"])(.*?)\1/i)?.[2] || '')
    .filter(href => href.startsWith('/_nuxt/') && /\.css(?:[?#]|$)/i.test(href))
}

const assertServerRenderedHeaderLayoutAndContentSecurityPolicy = (html: string, contentSecurityPolicy: string): string => {
  if (/<img\b[^>]*\son[a-z]+\s*=/i.test(html)) {
    throw new Error('Server-rendered images must not contain inline event handlers blocked by production CSP')
  }
  const headerLayoutCss = html.match(/<style\b[^>]*\bdata-storefront-header-critical-layout(?:=(['"])[^'"]*\1)?[^>]*>([\s\S]*?)<\/style>/i)?.[2]
  if (!headerLayoutCss) {
    throw new Error('Header layout must be available in the server HTML before external CSS or hydration')
  }

  const requiredLayoutSelectors = [
    '.site-header-mainbar',
    '.site-header-brand__image',
    '.site-header-mobile-topbar',
    '.site-header-mobile-site-navigation-trigger',
    '.site-header-search-hint',
    '.site-header-layout-spacer',
  ]
  for (const selector of requiredLayoutSelectors) {
    if (!headerLayoutCss.includes(selector)) throw new Error(`Header critical layout is missing ${selector}`)
  }

  const headerStyleHash = `'sha256-${createHash('sha256').update(headerLayoutCss).digest('base64')}'`
  const styleElementDirective = contentSecurityPolicy.split(';').find(directive => directive.trim().startsWith('style-src-elem ')) || ''
  if (!styleElementDirective.includes(headerStyleHash)) {
    throw new Error('Production CSP must allow the server-rendered header layout style')
  }
  return headerLayoutCss
}

const assertBuyerGuideCriticalCssAndContentSecurityPolicy = (
  html: string,
  contentSecurityPolicy: string,
): string => {
  const criticalCss = findBuyerGuideCriticalCss(html)
  if (!criticalCss) {
    throw new Error('Buyer guide route critical CSS was not inlined')
  }
  if (!/@font-face\b/i.test(criticalCss)) {
    throw new Error('Buyer guide route critical CSS is missing font-face declarations')
  }

  const requiredSelectors = [
    '.site-header-layout-spacer',
    '.page-content-shell',
  ]
  for (const selector of requiredSelectors) {
    if (!criticalCss.includes(selector)) {
      throw new Error(`Buyer guide route critical CSS is missing ${selector}`)
    }
  }

  const loaderScript = findBuyerGuideCriticalCssLoaderScript(html)
  if (!loaderScript) {
    throw new Error('Buyer guide route full CSS loader was not rendered')
  }

  const directives = contentSecurityPolicy.split(';').map(directive => directive.trim())
  const styleDirective = directives.find(directive => directive.startsWith('style-src-elem ')) || ''
  const scriptDirective = directives.find(directive => directive.startsWith('script-src-elem ')) || ''
  const criticalStyleHash = `'sha256-${createHash('sha256').update(criticalCss).digest('base64')}'`
  const loaderScriptHash = `'sha256-${createHash('sha256').update(loaderScript).digest('base64')}'`

  if (!styleDirective.includes(criticalStyleHash)) {
    throw new Error('Production CSP must allow the buyer guide route critical CSS')
  }
  if (!scriptDirective.includes(loaderScriptHash)) {
    throw new Error('Production CSP must allow the buyer guide route CSS loader')
  }

  const inlineComponentStyles = (html.match(/<style\b[^>]*>[\s\S]*?<\/style>/gi) || []).join('')
  if (!inlineComponentStyles.includes('.guide-category-child-route-navigation-cards[data-v-')) {
    throw new Error('Buyer guide route component CSS must remain inline with the SSR HTML')
  }
  if (!inlineComponentStyles.includes('.buyer-guide-category-landing[data-v-')) {
    throw new Error('Buyer guide mobile content gutter must remain inline with the SSR HTML')
  }

  return criticalCss
}

const waitForReady = async (): Promise<void> => {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    try {
      const response = await fetch(`${origin}/`)
      if (response.status < 500) return
    } catch {
      // The preview server is still starting.
    }
    await timeout(250)
  }

  throw new Error(`Nuxt preview did not become ready on ${origin}`)
}

const getAssetPath = (href: string): string => {
  const pathname = new URL(href, origin).pathname
  if (!pathname.startsWith('/_nuxt/')) {
    throw new Error(`Unexpected critical stylesheet path: ${href}`)
  }

  return resolve(publicDirectory, `.${pathname}`)
}

if (!existsSync(serverEntry)) {
  console.error(`[critical-css] FAILED: Missing ${serverEntry}. Run npm run build first.`)
  process.exit(1)
}
if (!existsSync(serverLauncher)) {
  console.error(`[critical-css] FAILED: Missing ${serverLauncher}.`)
  process.exit(1)
}

const child = spawn(process.execPath, [serverLauncher], {
  cwd: projectRoot,
  env: {
    ...process.env,
    NODE_ENV: 'production',
    HOST: '127.0.0.1',
    PORT: String(port),
    NITRO_PORT: String(port),
    NUXT_HTML_CACHE_ENABLED: 'false',
  },
  stdio: ['ignore', 'pipe', 'pipe'],
  windowsHide: true,
})

const logs: string[] = []
const capture = (chunk: Buffer): void => {
  logs.push(String(chunk))
  if (logs.length > 20) logs.shift()
}
child.stdout.on('data', capture)
child.stderr.on('data', capture)

try {
  await waitForReady()

  const response = await fetch(`${origin}/`)
  const html = await response.text()
  if (response.status !== 200) {
    throw new Error(`Homepage returned HTTP ${response.status}`)
  }

  const headerLayoutCss = assertServerRenderedHeaderLayoutAndContentSecurityPolicy(html, response.headers.get('content-security-policy') || '')
  const shopResponse = await fetch(`${origin}/shop`)
  if (shopResponse.status !== 200) throw new Error(`Shop returned HTTP ${shopResponse.status}`)
  assertServerRenderedHeaderLayoutAndContentSecurityPolicy(await shopResponse.text(), shopResponse.headers.get('content-security-policy') || '')

  const homepageCriticalCssChecks: RouteCriticalCssUsage[] = []
  for (const locale of locales) {
    const routePath = locale.code === 'en' ? '/' : `/${locale.code}`
    const localizedResponse = routePath === '/' ? response : await fetch(`${origin}${routePath}`)
    if (!localizedResponse.ok) throw new Error(`${routePath} returned HTTP ${localizedResponse.status}`)
    const localizedHtml = routePath === '/' ? html : await localizedResponse.text()
    const contentSecurityPolicy = localizedResponse.headers.get('content-security-policy') || ''
    const inlineCriticalCss = findInlineCriticalCss(localizedHtml)
    if (!inlineCriticalCss || !hasEntryCssPreload(localizedHtml) || !hasEntryCssLoader(localizedHtml)) {
      throw new Error(`${routePath} did not render inline critical CSS and its asynchronous entry stylesheet`)
    }
    const localizedHeaderLayoutCss = routePath === '/' ? headerLayoutCss
      : assertServerRenderedHeaderLayoutAndContentSecurityPolicy(localizedHtml, contentSecurityPolicy)
    const fontFaces = assertRouteCriticalCssFontFaces(localizedHtml, inlineCriticalCss, contentSecurityPolicy, routePath, locale)
    const gzipBytes = checkInlineCssBudget(inlineCriticalCss, localizedHeaderLayoutCss, maxInlineCriticalCssGzipBytes, routePath)
    homepageCriticalCssChecks.push({ routePath, fontFaces, gzipBytes })
  }

  const buyerGuideCriticalCssChecks: RouteCriticalCssUsage[] = []
  for (const locale of locales.filter(entry => entry.code === 'en' || entry.code === 'zh_cn')) {
    const localePrefix = locale.code === 'en' ? '' : `/${locale.code}`
    const routePath = `${localePrefix}/guides/wheelset-buyers`
    const buyerGuideResponse = await fetch(`${origin}${routePath}`)
    if (!buyerGuideResponse.ok) throw new Error(`${routePath} returned HTTP ${buyerGuideResponse.status}`)
    const buyerGuideHtml = await buyerGuideResponse.text()
    const contentSecurityPolicy = buyerGuideResponse.headers.get('content-security-policy') || ''
    const buyerGuideCriticalCss = assertBuyerGuideCriticalCssAndContentSecurityPolicy(buyerGuideHtml, contentSecurityPolicy)
    const buyerGuideHeaderLayoutCss = assertServerRenderedHeaderLayoutAndContentSecurityPolicy(buyerGuideHtml, contentSecurityPolicy)
    const fontFaces = assertRouteCriticalCssFontFaces(buyerGuideHtml, buyerGuideCriticalCss, contentSecurityPolicy, routePath, locale)
    const gzipBytes = checkInlineCssBudget(buyerGuideCriticalCss, buyerGuideHeaderLayoutCss, maxBuyerGuideCriticalCssGzipBytes, routePath)
    buyerGuideCriticalCssChecks.push({ routePath, fontFaces, gzipBytes })

    const blockingStylesheets = findStylesheetHrefs(buyerGuideHtml).filter(href => href.startsWith('/_nuxt/'))
    if (blockingStylesheets.length > 0) {
      throw new Error(`${routePath} Nuxt CSS is still blocking: ${blockingStylesheets.join(', ')}`)
    }
    const preloadedStylesheets = findNuxtStylesheetPreloadHrefs(buyerGuideHtml)
    if (preloadedStylesheets.length === 0) {
      throw new Error(`${routePath} full CSS stylesheets were not preloaded`)
    }
    for (const href of preloadedStylesheets) {
      if (!existsSync(getAssetPath(href))) {
        throw new Error(`Missing buyer guide stylesheet asset: ${href}`)
      }
    }
  }

  const stylesheets = findStylesheetHrefs(html)
  const blockingEntryStylesheets = stylesheets.filter(href => new URL(href, origin).pathname.startsWith('/_nuxt/entry.'))
  if (blockingEntryStylesheets.length > 0) {
    throw new Error(`Homepage entry CSS is still blocking: ${blockingEntryStylesheets.join(', ')}`)
  }

  const forbiddenStylesheets = stylesheets.filter(href =>
    forbiddenStylesheetNames.some(name => href.includes(name)),
  )
  if (forbiddenStylesheets.length > 0) {
    throw new Error(`Deferred UI CSS was rendered as blocking: ${forbiddenStylesheets.join(', ')}`)
  }

  const blockingCssGzipBytes = stylesheets.reduce((total, href) => {
    const assetPath = getAssetPath(href)
    if (!existsSync(assetPath)) {
      throw new Error(`Missing critical stylesheet asset: ${href}`)
    }
    return total + gzipSync(readFileSync(assetPath)).byteLength
  }, 0)

  if (blockingCssGzipBytes > maxBlockingCssGzipBytes) {
    throw new Error(
      `Homepage blocking CSS is ${(blockingCssGzipBytes / 1024).toFixed(2)} KiB gzip; `
      + `budget is ${(maxBlockingCssGzipBytes / 1024).toFixed(0)} KiB`,
    )
  }

  const formatRouteUsage = ({ routePath, fontFaces, gzipBytes }: RouteCriticalCssUsage) => (
    `${routePath} ${(gzipBytes / 1024).toFixed(2)} KiB / ${fontFaces} faces`
  )
  console.log(
    `[critical-css] OK: ${stylesheets.length} homepage blocking stylesheet(s), `
    + `${(blockingCssGzipBytes / 1024).toFixed(2)} KiB blocking gzip`,
  )
  console.log(`[critical-css] Homepage routes: ${homepageCriticalCssChecks.map(formatRouteUsage).join(', ')}`)
  console.log(`[critical-css] Buyer guide routes: ${buyerGuideCriticalCssChecks.map(formatRouteUsage).join(', ')}`)
} catch (error: unknown) {
  console.error(`[critical-css] FAILED: ${error instanceof Error ? error.message : String(error)}`)
  if (logs.length > 0) {
    console.error('[critical-css] Recent server output:')
    console.error(logs.join('').trim())
  }
  process.exitCode = 1
} finally {
  child.kill('SIGTERM')
  setTimeout(() => {
    if (!child.killed) child.kill('SIGKILL')
  }, 1000).unref()
}

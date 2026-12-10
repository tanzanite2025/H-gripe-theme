import { existsSync, readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { getRequestURL } from 'h3'
import { defineNitroPlugin } from 'nitropack/runtime'
import { filterCriticalCssFontFacesByDocumentPreload } from '../utils/filterCriticalCssFontFacesByDocumentPreload'

interface RenderResponse {
  body?: unknown
  headers?: Record<string, string>
}

const HOMEPAGE_CRITICAL_CSS_FILENAME = 'home-entry.css'
const BUYER_GUIDE_CRITICAL_CSS_FILENAME = 'wheelset-buyers-critical.css'
const BUYER_GUIDE_CRITICAL_CSS_ROUTE = '/guides/wheelset-buyers'
const ENTRY_STYLESHEET_PATTERN = /<link\b(?=[^>]*\brel=(["'])stylesheet\1)(?=[^>]*\bhref=(["'])(\/_nuxt\/entry\.[^"']+\.css)\2)[^>]*>/i
const NUXT_STYLESHEET_PATTERN = /<link\b(?=[^>]*\brel=(["'])stylesheet\1)(?=[^>]*\bhref=(["'])\/_nuxt\/[^"']+\.css(?:[?#][^"']*)?\2)[^>]*>/gi

const isTruthyEnv = (value: string | undefined): boolean => ['1', 'true', 'yes', 'on'].includes(
  String(value || '').trim().toLowerCase(),
)

const escapeHtmlAttribute = (value: string): string => (
  value
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
)

const escapeStyleText = (value: string): string => value.replace(/<\/style/gi, '<\\/style')
const escapeScriptText = (value: string): string => value.replace(/<\/script/gi, '<\\/script')

const loadCriticalCss = (filename: string, overridePath = ''): string => {
  if (isTruthyEnv(process.env.NUXT_CRITICAL_CSS_DISABLED)) return ''

  // Nitro bundles server plugins through an import-meta shim. On Windows the
  // standalone node-server preset can expose that shim as `file:///_entry.js`,
  // which is not a valid Windows file URL and makes fileURLToPath throw before
  // the normal cwd-based candidates can be checked. The cwd candidates are
  // sufficient for the production artifact, so keep them as the safe fallback.
  let currentDirectory = process.cwd()
  try {
    currentDirectory = dirname(fileURLToPath(import.meta.url))
  } catch {
    currentDirectory = process.cwd()
  }
  const candidates = [
    overridePath,
    resolve(process.cwd(), '.output/server/critical-css', filename),
    resolve(process.cwd(), 'server/critical-css', filename),
    resolve(currentDirectory, '../../critical-css', filename),
    resolve(currentDirectory, '../critical-css', filename),
  ].filter(Boolean)

  for (const candidate of candidates) {
    if (!existsSync(candidate)) continue
    return readFileSync(candidate, 'utf8').trim()
  }

  return ''
}

const isBuyerGuideRoutePath = (pathname: string): boolean => {
  const normalizedPathname = pathname.replace(/\/+$/, '') || '/'
  return normalizedPathname === BUYER_GUIDE_CRITICAL_CSS_ROUTE || normalizedPathname.endsWith(BUYER_GUIDE_CRITICAL_CSS_ROUTE)
}

const shouldTransformHtml = (html: string): boolean => (
  html.includes('<html') &&
  html.includes('home-hero') &&
  html.includes('site-header-root') &&
  !html.includes('data-storefront-critical-css="entry"') &&
  ENTRY_STYLESHEET_PATTERN.test(html)
)

const buildAsyncEntryCssMarkup = (linkTag: string, href: string, criticalCss: string): string => {
  const escapedHref = escapeHtmlAttribute(href)
  const crossorigin = /\bcrossorigin(?:=(["']).*?\1)?/i.test(linkTag) ? ' crossorigin=""' : ''
  const integrity = linkTag.match(/\bintegrity=(["'])(.*?)\1/i)?.[2] || ''
  const integrityAttribute = integrity ? ` integrity="${escapeHtmlAttribute(integrity)}"` : ''
  const stylesheetAttributes = `href="${escapedHref}"${crossorigin}${integrityAttribute}`
  const loaderScript = `(() => {
  const href = ${JSON.stringify(href)};
  const absoluteHref = new URL(href, document.baseURI).href;
  const links = document.getElementsByTagName('link');
  for (let index = 0; index < links.length; index += 1) {
    const link = links[index];
    if (link.rel === 'stylesheet' && link.href === absoluteHref) return;
  }
  const link = document.createElement('link');
  link.rel = 'stylesheet';
  link.href = href;
  ${crossorigin ? "link.crossOrigin = '';" : ''}
  link.setAttribute('data-storefront-full-css', 'entry');
  document.head.appendChild(link);
})();`

  return [
    `<style data-storefront-critical-css="entry">${escapeStyleText(criticalCss)}</style>`,
    `<link rel="preload" as="style" ${stylesheetAttributes} data-storefront-entry-css="preload">`,
    `<noscript><link rel="stylesheet" ${stylesheetAttributes}></noscript>`,
    `<script data-storefront-critical-css-loader="entry">${escapeScriptText(loaderScript)}</script>`,
  ].join('')
}

const markStylesheetAsPreload = (linkTag: string): string => (
  linkTag
    .replace(/\brel=(["'])stylesheet\1/i, 'rel="preload" as="style"')
    .replace(/\s*\/?>(\s*)$/, (closing, trailingWhitespace: string) => (
      `${closing.includes('/') ? ' ' : ' '}data-storefront-buyer-guide-css="preload"${closing.includes('/') ? ' />' : '>'}${trailingWhitespace}`
    ))
)

const buildAsyncBuyerGuideCssMarkup = (linkTags: string[], criticalCss: string): string => {
  const preloadedStylesheets = linkTags.map(markStylesheetAsPreload).join('')
  const noScriptStylesheets = `<noscript>${linkTags.join('')}</noscript>`
  const loaderScript = `(() => {
  const preloads = document.querySelectorAll('link[data-storefront-buyer-guide-css="preload"]');
  for (const preload of preloads) {
    const parent = preload.parentNode;
    if (!parent) continue;

    const stylesheet = document.createElement('link');
    stylesheet.rel = 'stylesheet';
    stylesheet.href = preload.href;
    for (const attribute of ['crossorigin', 'integrity', 'media', 'referrerpolicy', 'title']) {
      const value = preload.getAttribute(attribute);
      if (value !== null) stylesheet.setAttribute(attribute, value);
    }
    stylesheet.setAttribute('data-storefront-full-css', 'buyer-guide');
    parent.insertBefore(stylesheet, preload);
    preload.remove();
  }
})();`

  return [
    `<style data-storefront-critical-css="buyer-guide">${escapeStyleText(criticalCss)}</style>`,
    preloadedStylesheets,
    noScriptStylesheets,
    `<script data-storefront-critical-css-loader="buyer-guide">${escapeScriptText(loaderScript)}</script>`,
  ].join('')
}

const transformBuyerGuideHtml = (html: string, criticalCss: string): string => {
  const linkTags = html.match(NUXT_STYLESHEET_PATTERN) || []
  if (linkTags.length === 0) return html

  let replacedStylesheetCount = 0
  return html.replace(NUXT_STYLESHEET_PATTERN, () => {
    replacedStylesheetCount += 1
    return replacedStylesheetCount === 1
      ? buildAsyncBuyerGuideCssMarkup(linkTags, criticalCss)
      : ''
  })
}

export default defineNitroPlugin((nitroApp) => {
  const homepageCriticalCss = loadCriticalCss(
    HOMEPAGE_CRITICAL_CSS_FILENAME,
    process.env.NUXT_CRITICAL_CSS_HOME_PATH || '',
  )
  const buyerGuideCriticalCss = loadCriticalCss(
    BUYER_GUIDE_CRITICAL_CSS_FILENAME,
    process.env.NUXT_CRITICAL_CSS_BUYER_GUIDE_PATH || '',
  )
  if (!homepageCriticalCss && !buyerGuideCriticalCss) return

  nitroApp.hooks.hook('render:response', (response: RenderResponse, context) => {
    if (typeof response.body !== 'string') return

    if (
      buyerGuideCriticalCss &&
      isBuyerGuideRoutePath(getRequestURL(context.event).pathname) &&
      response.body.includes('guide-category-child-route-navigation-cards') &&
      response.body.includes('site-header-root') &&
      !response.body.includes('data-storefront-critical-css="buyer-guide"')
    ) {
      const filteredCriticalCss = filterCriticalCssFontFacesByDocumentPreload(
        buyerGuideCriticalCss,
        response.body,
      )
      response.body = transformBuyerGuideHtml(response.body, filteredCriticalCss.css)
      return
    }

    if (!homepageCriticalCss || !shouldTransformHtml(response.body)) return

    const filteredCriticalCss = filterCriticalCssFontFacesByDocumentPreload(
      homepageCriticalCss,
      response.body,
    )
    response.body = response.body.replace(ENTRY_STYLESHEET_PATTERN, (linkTag: string, _relQuote: string, _hrefQuote: string, href: string) => (
      buildAsyncEntryCssMarkup(linkTag, href, filteredCriticalCss.css)
    ))
  })
})

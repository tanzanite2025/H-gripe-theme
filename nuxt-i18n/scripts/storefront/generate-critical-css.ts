import { spawn } from 'node:child_process'
import {
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  statSync,
  writeFileSync,
} from 'node:fs'
import { basename, dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { gzipSync } from 'node:zlib'
import { parse } from 'parse5'
import postcss, { type Container } from 'postcss'
import { resolvePreviewPort } from './preview-port.js'
import { filterCriticalCssFontFacesByDocumentPreload } from '../../server/utils/filterCriticalCssFontFacesByDocumentPreload.ts'

interface ParsedHtmlNode {
  tagName?: string
  value?: string
  attrs?: Array<{
    name: string
    value: string
  }>
  childNodes?: ParsedHtmlNode[]
}

interface CriticalInventory {
  classes: Set<string>
  ids: Set<string>
  tags: Set<string>
}

interface CriticalCssTarget {
  path: string
  cssFilename: string
  manifestFilename: string
  expectedHtmlMarkers: string[]
  requiredCriticalClasses: string[]
  requiredGlobalCriticalClasses: string[]
  rootOnlyClasses: Set<string>
  subtreeRootClasses: Set<string>
  includeEveryRenderedStylesheet: boolean
  usePostcssRuleExtraction: boolean
  maximumGzipBytes: number
}

interface CssRule {
  prelude: string
  content: string
  full: string
}

interface ExtractionStats {
  fontFaceRules: number
  baseRules: number
  matchedRules: number
  keyframeRules: number
  wrapperRules: number
}

const scriptDir = dirname(fileURLToPath(import.meta.url))
const projectRoot = resolve(scriptDir, '../..')
const publicNuxtDirectory = resolve(projectRoot, '.output/public/_nuxt')
const serverEntry = resolve(projectRoot, '.output/server/index.mjs')
const serverLauncher = resolve(projectRoot, 'scripts/storefront/run-production-server.mjs')
const outputDirectory = resolve(projectRoot, '.output/server/critical-css')
const port = await resolvePreviewPort(process.env.CRITICAL_CSS_GENERATE_PORT, 4023)
const origin = `http://127.0.0.1:${port}`
const maxCriticalCssGzipBytes = Number.parseInt(
  process.env.CRITICAL_CSS_MAX_GZIP_BYTES || String(16 * 1024),
  10,
)
const requiredCriticalClasses = [
  'tz-light-theme',
  'tz-text-primary',
  'tz-text-secondary',
  'site-header-layout-spacer',
  'page-content-shell',
  'premium-button',
  'premium-button--active',
  'home-hero',
  'min-h-[100dvh]',
]
const requiredGlobalCriticalClasses = [
  'site-header-layout-spacer',
  'page-content-shell',
  'premium-button',
  'premium-button--active',
  'min-h-[100dvh]',
]
const rootOnlyClasses = new Set([
  'layout',
  'layout-main',
  'site-header-layout-spacer',
  'tz-light-theme',
  'tz-text-primary',
])
const subtreeRootClasses = new Set([
  'home-hero',
  'site-header-root',
])
const homepageCriticalCssTarget: CriticalCssTarget = {
  path: process.env.CRITICAL_CSS_TARGET_PATH || '/',
  cssFilename: 'home-entry.css',
  manifestFilename: 'manifest.json',
  expectedHtmlMarkers: ['home-hero', 'site-header-root'],
  requiredCriticalClasses,
  requiredGlobalCriticalClasses,
  rootOnlyClasses,
  subtreeRootClasses,
  includeEveryRenderedStylesheet: false,
  usePostcssRuleExtraction: false,
  maximumGzipBytes: maxCriticalCssGzipBytes,
}

const buyerGuideCriticalCssTarget: CriticalCssTarget = {
  path: '/guides/wheelset-buyers',
  cssFilename: 'wheelset-buyers-critical.css',
  manifestFilename: 'wheelset-buyers-manifest.json',
  expectedHtmlMarkers: [
    'site-header-root',
    'guide-category-child-route-navigation-cards',
  ],
  requiredCriticalClasses: [
    'tz-light-theme',
    'tz-text-primary',
    'tz-text-secondary',
    'site-header-layout-spacer',
    'page-content-shell',
    'guide-category-child-route-navigation-cards',
    'dock-bar',
    'cookie-banner',
  ],
  requiredGlobalCriticalClasses: [
    'site-header-layout-spacer',
    'page-content-shell',
  ],
  rootOnlyClasses: new Set([
    'layout',
    'layout-main',
    'page-content-shell',
    'site-header-layout-spacer',
    'tz-light-theme',
    'tz-text-primary',
  ]),
  subtreeRootClasses: new Set([
    'site-header-root',
    'guide-category-child-route-navigation-cards',
    'dock-bar',
    'cookie-banner',
    'page-faq-slot',
  ]),
  includeEveryRenderedStylesheet: true,
  usePostcssRuleExtraction: true,
  maximumGzipBytes: Number.parseInt(
    process.env.BUYER_GUIDE_CRITICAL_CSS_MAX_GZIP_BYTES || String(20 * 1024),
    10,
  ),
}

const timeout = (ms: number): Promise<void> => new Promise(resolveTimeout => setTimeout(resolveTimeout, ms))
const previewReadyAttempts = 240

const fail = (message: string): never => {
  console.error(`[critical-css-generate] FAILED: ${message}`)
  process.exit(1)
  throw new Error(message)
}

const requiredFile = (filePath: string): void => {
  if (!existsSync(filePath)) fail(`Missing ${filePath}. Run npm run build first.`)
}

const attributeValue = (node: ParsedHtmlNode, attributeName: string): string => (
  node.attrs?.find(attribute => attribute.name.toLowerCase() === attributeName)?.value || ''
)

const classList = (node: ParsedHtmlNode): string[] => (
  attributeValue(node, 'class')
    .split(/\s+/)
    .map(value => value.trim())
    .filter(Boolean)
)

const addNodeToInventory = (node: ParsedHtmlNode, inventory: CriticalInventory): void => {
  const tagName = String(node.tagName || '').toLowerCase()
  if (tagName) inventory.tags.add(tagName)

  const id = attributeValue(node, 'id')
  if (id) inventory.ids.add(id)

  for (const className of classList(node)) {
    inventory.classes.add(className)
  }
}

const addSubtreeToInventory = (node: ParsedHtmlNode, inventory: CriticalInventory): void => {
  addNodeToInventory(node, inventory)
  for (const child of node.childNodes || []) {
    addSubtreeToInventory(child, inventory)
  }
}

const collectCriticalInventory = (
  html: string,
  target: CriticalCssTarget,
): CriticalInventory => {
  const document = parse(html) as unknown as ParsedHtmlNode
  const inventory: CriticalInventory = {
    classes: new Set(target.requiredCriticalClasses),
    ids: new Set(),
    tags: new Set(['html', 'body']),
  }

  const walk = (node: ParsedHtmlNode): void => {
    const classes = classList(node)
    const tagName = String(node.tagName || '').toLowerCase()

    if (
      tagName === 'html' ||
      tagName === 'body' ||
      classes.some(className => target.rootOnlyClasses.has(className))
    ) {
      addNodeToInventory(node, inventory)
    }

    if (classes.some(className => target.subtreeRootClasses.has(className))) {
      addSubtreeToInventory(node, inventory)
      return
    }

    for (const child of node.childNodes || []) {
      walk(child)
    }
  }

  walk(document)
  return inventory
}

const waitForReady = async (targetPath: string): Promise<void> => {
  for (let attempt = 0; attempt < previewReadyAttempts; attempt += 1) {
    try {
      const response = await fetch(`${origin}${targetPath}`)
      if (response.status < 500) return
    } catch {
      // The production server is still starting.
    }
    await timeout(250)
  }

  throw new Error(`Nuxt preview did not become ready on ${origin} after ${previewReadyAttempts * 250}ms`)
}

const fetchCriticalCssTargetHtml = async (target: CriticalCssTarget): Promise<string> => {
  requiredFile(serverEntry)
  requiredFile(serverLauncher)

  const child = spawn(process.execPath, [serverLauncher], {
    cwd: projectRoot,
    env: {
      ...process.env,
      NODE_ENV: 'production',
      HOST: '127.0.0.1',
      PORT: String(port),
      NITRO_PORT: String(port),
      NUXT_HTML_CACHE_ENABLED: 'false',
      NUXT_CRITICAL_CSS_DISABLED: 'true',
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

  let targetHtml = ''

  try {
    await waitForReady(target.path)
    const response = await fetch(`${origin}${target.path}`)
    const html = await response.text()

    if (response.status !== 200) {
      fail(`${target.path} returned HTTP ${response.status}`)
    }
    const missingMarkers = target.expectedHtmlMarkers.filter(marker => !html.includes(marker))
    if (missingMarkers.length > 0) {
      fail(`${target.path} is missing expected SSR markers: ${missingMarkers.join(', ')}`)
    }

    targetHtml = html
  } catch (error: unknown) {
    if (logs.length > 0) {
      console.error('[critical-css-generate] Recent server output:')
      console.error(logs.join('').trim())
    }
    fail(error instanceof Error ? error.message : String(error))
  } finally {
    child.kill('SIGTERM')
    setTimeout(() => {
      if (!child.killed) child.kill('SIGKILL')
    }, 1000).unref()
  }

  if (!targetHtml) fail(`Unable to fetch critical CSS target HTML for ${target.path}`)
  return targetHtml
}

const findEntryCssAsset = (): { name: string; path: string } => {
  if (!existsSync(publicNuxtDirectory)) {
    fail(`Missing ${publicNuxtDirectory}. Run npm run build first.`)
  }

  const candidates = readdirSync(publicNuxtDirectory)
    .filter(name => /^entry\.[\w-]+\.css$/i.test(name))
    .map(name => ({
      name,
      path: resolve(publicNuxtDirectory, name),
      size: statSync(resolve(publicNuxtDirectory, name)).size,
    }))
    .sort((a, b) => b.size - a.size)

  if (candidates.length === 0) {
    fail('Unable to find .output/public/_nuxt/entry.*.css')
  }

  return {
    name: candidates[0]!.name,
    path: candidates[0]!.path,
  }
}

const findRenderedNuxtStylesheetAssets = (html: string): Array<{ href: string; name: string; path: string }> => {
  if (!existsSync(publicNuxtDirectory)) {
    fail(`Missing ${publicNuxtDirectory}. Run npm run build first.`)
  }

  const htmlWithoutNoscript = html.replace(/<noscript\b[^>]*>[\s\S]*?<\/noscript>/gi, '')
  const linkTags = htmlWithoutNoscript.match(/<link\b[^>]*>/gi) || []
  const hrefs = linkTags
    .filter(tag => /\brel=(['"])stylesheet\1/i.test(tag))
    .map(tag => tag.match(/\bhref=(['"])(.*?)\1/i)?.[2] || '')
    .filter(href => href.startsWith('/_nuxt/') && /\.css(?:[?#]|$)/i.test(href))
  const uniqueHrefs = [...new Set(hrefs)]

  if (uniqueHrefs.length === 0) {
    fail('Unable to find rendered Nuxt CSS stylesheets for the buyer guide route')
  }

  return uniqueHrefs.map((href) => {
    const pathname = new URL(href, origin).pathname
    const stylesheetPath = resolve(publicNuxtDirectory, basename(pathname))
    if (!existsSync(stylesheetPath)) {
      fail(`Missing critical stylesheet asset: ${href}`)
    }

    return {
      href,
      name: basename(stylesheetPath),
      path: stylesheetPath,
    }
  })
}

const stripCssComments = (css: string): string => css.replace(/\/\*[\s\S]*?\*\//g, '')

const findBlockEnd = (css: string, openIndex: number): number => {
  let depth = 0
  let quote = ''
  let escaped = false

  for (let index = openIndex; index < css.length; index += 1) {
    const char = css[index]!

    if (quote) {
      if (escaped) {
        escaped = false
      } else if (char === '\\') {
        escaped = true
      } else if (char === quote) {
        quote = ''
      }
      continue
    }

    if (char === '"' || char === "'") {
      quote = char
      continue
    }
    if (char === '{') {
      depth += 1
    } else if (char === '}') {
      depth -= 1
      if (depth === 0) return index
    }
  }

  return -1
}

const findNextRuleBoundary = (css: string, start: number): { type: 'block' | 'semicolon'; index: number } | null => {
  let quote = ''
  let escaped = false

  for (let index = start; index < css.length; index += 1) {
    const char = css[index]!

    if (quote) {
      if (escaped) {
        escaped = false
      } else if (char === '\\') {
        escaped = true
      } else if (char === quote) {
        quote = ''
      }
      continue
    }

    if (char === '"' || char === "'") {
      quote = char
      continue
    }
    if (char === '{') return { type: 'block', index }
    if (char === ';') return { type: 'semicolon', index }
  }

  return null
}

const splitTopLevelRules = (css: string): CssRule[] => {
  const rules: CssRule[] = []
  let cursor = 0

  while (cursor < css.length) {
    while (cursor < css.length && /\s/.test(css[cursor]!)) cursor += 1
    if (cursor >= css.length) break

    const boundary = findNextRuleBoundary(css, cursor)
    if (!boundary) break

    if (boundary.type === 'semicolon') {
      cursor = boundary.index + 1
      continue
    }

    const end = findBlockEnd(css, boundary.index)
    if (end === -1) break

    const prelude = css.slice(cursor, boundary.index).trim()
    const content = css.slice(boundary.index + 1, end)
    if (prelude) {
      rules.push({
        prelude,
        content,
        full: `${prelude}{${content}}`,
      })
    }
    cursor = end + 1
  }

  return rules
}

const extractFontFaceRules = (css: string): string[] => {
  const rules: string[] = []

  for (const match of css.matchAll(/@font-face\s*\{/gi)) {
    const start = match.index ?? -1
    const openIndex = start >= 0 ? css.indexOf('{', start) : -1
    if (openIndex < 0) continue

    const end = findBlockEnd(css, openIndex)
    if (end < 0) continue

    rules.push(css.slice(start, end + 1))
  }

  return rules
}

const decodeCssIdentifier = (value: string): string => (
  value
    .replace(/\\([0-9a-fA-F]{1,6})\s?/g, (_, hex: string) => String.fromCodePoint(Number.parseInt(hex, 16)))
    .replace(/\\(.)/g, '$1')
)

const extractCssClasses = (selector: string): string[] => {
  const classes: string[] = []
  const pattern = /(^|[^\\])\.((?:\\[0-9a-fA-F]{1,6}\s?|\\.|[-_a-zA-Z0-9])+)/g

  for (const match of selector.matchAll(pattern)) {
    classes.push(decodeCssIdentifier(match[2] || ''))
  }

  return classes
}

const extractCssIds = (selector: string): string[] => {
  const ids: string[] = []
  const pattern = /(^|[^\\])#((?:\\[0-9a-fA-F]{1,6}\s?|\\.|[-_a-zA-Z0-9])+)/g

  for (const match of selector.matchAll(pattern)) {
    ids.push(decodeCssIdentifier(match[2] || ''))
  }

  return ids
}

const isScopedComponentSelector = (selector: string): boolean => /\[data-v-[a-f0-9]+\]/i.test(selector)

const isBaseSelector = (selector: string): boolean => {
  if (isScopedComponentSelector(selector)) return false

  const classes = extractCssClasses(selector)
  const ids = extractCssIds(selector)
  if (classes.length > 0 || ids.length > 0) return false

  return true
}

const shouldKeepStyleRule = (
  selector: string,
  inventory: CriticalInventory,
): 'base' | 'matched' | false => {
  if (isBaseSelector(selector)) return 'base'
  if (isScopedComponentSelector(selector)) return false

  const classes = extractCssClasses(selector)
  if (classes.some(className => inventory.classes.has(className))) return 'matched'

  const ids = extractCssIds(selector)
  if (ids.some(id => inventory.ids.has(id))) return 'matched'

  return false
}

const collectAnimationNames = (css: string): Set<string> => {
  const names = new Set<string>()

  for (const match of css.matchAll(/animation(?:-name)?\s*:\s*([^;}]+)/gi)) {
    const value = match[1] || ''
    for (const part of value.split(',')) {
      const tokens = part.trim().split(/\s+/)
      const candidate = tokens.find(token => (
        token &&
        !/^(?:none|linear|ease|ease-in|ease-out|ease-in-out|infinite|alternate|normal|forwards|backwards|both|running|paused)$/i.test(token) &&
        !/^-?\d*\.?\d+(?:ms|s)$/.test(token) &&
        !/^-?\d*\.?\d+$/.test(token) &&
        !/^(?:cubic-bezier|steps)\(/i.test(token)
      ))
      if (candidate) names.add(candidate.replace(/^['"]|['"]$/g, ''))
    }
  }

  return names
}

const keyframeName = (prelude: string): string => (
  prelude.replace(/^@(?:-\w+-)?keyframes\s+/i, '').trim().replace(/^['"]|['"]$/g, '')
)

const extractCriticalCss = (
  css: string,
  inventory: CriticalInventory,
): { css: string; stats: ExtractionStats } => {
  const normalizedCss = stripCssComments(css)
  const fontFaceRules = extractFontFaceRules(normalizedCss)
  const keyframes = new Map<string, string>()
  const stats: ExtractionStats = {
    fontFaceRules: fontFaceRules.length,
    baseRules: 0,
    matchedRules: 0,
    keyframeRules: 0,
    wrapperRules: 0,
  }

  const extractFromBlock = (source: string): string => {
    const parts: string[] = []

    for (const rule of splitTopLevelRules(source)) {
      const prelude = rule.prelude

      if (/^@font-face\b/i.test(prelude)) {
        continue
      }

      if (/^@(?:-\w+-)?keyframes\b/i.test(prelude)) {
        keyframes.set(keyframeName(prelude), rule.full)
        continue
      }

      if (/^@(?:media|supports|container|layer)\b/i.test(prelude)) {
        const innerCss = extractFromBlock(rule.content)
        if (innerCss) {
          stats.wrapperRules += 1
          parts.push(`${prelude}{${innerCss}}`)
        }
        continue
      }

      if (prelude.startsWith('@')) continue

      const keepReason = shouldKeepStyleRule(prelude, inventory)
      if (keepReason === 'base') {
        stats.baseRules += 1
        parts.push(rule.full)
      } else if (keepReason === 'matched') {
        stats.matchedRules += 1
        parts.push(rule.full)
      }
    }

    return parts.join('')
  }

  let extractedCss = fontFaceRules.join('') + extractFromBlock(normalizedCss)
  const animationNames = collectAnimationNames(extractedCss)
  for (const name of animationNames) {
    const keyframe = keyframes.get(name)
    if (!keyframe) continue
    stats.keyframeRules += 1
    extractedCss += keyframe
  }

  return {
    css: extractedCss,
    stats,
  }
}

const extractCriticalCssWithPostcss = (
  css: string,
  inventory: CriticalInventory,
): { css: string; stats: ExtractionStats } => {
  const root = postcss.parse(stripCssComments(css), { from: undefined })
  const fontFaceRules: string[] = []
  const keyframes = new Map<string, string>()
  const stats: ExtractionStats = {
    fontFaceRules: 0,
    baseRules: 0,
    matchedRules: 0,
    keyframeRules: 0,
    wrapperRules: 0,
  }

  root.walkAtRules((rule) => {
    if (rule.name.toLowerCase() === 'font-face') {
      fontFaceRules.push(rule.toString())
      stats.fontFaceRules += 1
    } else if (/^(?:-\w+-)?keyframes$/i.test(rule.name)) {
      keyframes.set(keyframeName(`@${rule.name} ${rule.params}`), rule.toString())
    }
  })

  const extractFromContainer = (container: Container): string => {
    const parts: string[] = []

    for (const node of container.nodes || []) {
      if (node.type === 'rule') {
        const keepReason = shouldKeepStyleRule(node.selector, inventory)
        if (keepReason === 'base') {
          stats.baseRules += 1
          parts.push(node.toString())
        } else if (keepReason === 'matched') {
          stats.matchedRules += 1
          parts.push(node.toString())
        }
        continue
      }

      if (node.type !== 'atrule') continue
      const atRuleName = node.name.toLowerCase()
      if (atRuleName === 'font-face' || /^(?:-\w+-)?keyframes$/i.test(atRuleName)) continue
      if (!/^(media|supports|container|layer)$/.test(atRuleName)) continue

      const nestedCss = extractFromContainer(node)
      if (!nestedCss) continue

      stats.wrapperRules += 1
      parts.push(`@${node.name}${node.params ? ` ${node.params}` : ''}{${nestedCss}}`)
    }

    return parts.join('')
  }

  let extractedCss = fontFaceRules.join('') + extractFromContainer(root)
  for (const name of collectAnimationNames(extractedCss)) {
    const keyframe = keyframes.get(name)
    if (!keyframe) continue

    stats.keyframeRules += 1
    extractedCss += keyframe
  }

  return {
    css: extractedCss,
    stats,
  }
}

const assertRequiredCriticalSelectors = (
  criticalCss: string,
  requiredClasses: string[],
): void => {
  const missing = requiredClasses.filter((className) => {
    const escapedClassFragment = className
      .replace(/\\/g, '\\\\')
      .replace(/([!"#$%&'()*+,./:;<=>?@[\\\]^`{|}~])/g, '\\$1')

    return !criticalCss.includes(`.${escapedClassFragment}`)
  })

  if (!criticalCss.includes(':root{')) missing.push(':root')

  if (missing.length > 0) {
    fail(`Critical CSS is missing required selectors: ${missing.join(', ')}`)
  }
}

const generateCriticalCssForTarget = async (target: CriticalCssTarget): Promise<void> => {
  const html = await fetchCriticalCssTargetHtml(target)
  const stylesheetAssets = target.includeEveryRenderedStylesheet
    ? findRenderedNuxtStylesheetAssets(html)
    : [findEntryCssAsset()]
  const sourceCss = stylesheetAssets
    .map(asset => readFileSync(asset.path, 'utf8'))
    .join('\n')
    // Vite resolves these against /_nuxt/ in the external stylesheet.
    // Inline styles resolve against the page URL, which can be nested.
    .replace(/(url\(\s*['"]?)\.\.\/fonts\//gi, '$1/fonts/')
  const inventory = collectCriticalInventory(html, target)
  const extracted = target.usePostcssRuleExtraction
    ? extractCriticalCssWithPostcss(sourceCss, inventory)
    : extractCriticalCss(sourceCss, inventory)
  const filteredCriticalCss = filterCriticalCssFontFacesByDocumentPreload(extracted.css, html)
  const inlineCriticalCssGzipBytes = gzipSync(filteredCriticalCss.css).byteLength

  if (!extracted.css.trim()) {
    fail(`Critical CSS extraction produced an empty stylesheet for ${target.path}`)
  }

  assertRequiredCriticalSelectors(extracted.css, target.requiredGlobalCriticalClasses)

  if (filteredCriticalCss.preloadedFontAssetPaths.length === 0 || filteredCriticalCss.missingPreloadFontAssetPaths.length > 0) {
    fail(`Font preloads for ${target.path} do not match the generated critical CSS: ${filteredCriticalCss.missingPreloadFontAssetPaths.join(', ') || 'no local font preloads'}`)
  }

  if (inlineCriticalCssGzipBytes > target.maximumGzipBytes) {
    fail(
      `Critical CSS for ${target.path} is ${(inlineCriticalCssGzipBytes / 1024).toFixed(2)} KiB gzip; `
      + `budget is ${(target.maximumGzipBytes / 1024).toFixed(0)} KiB gzip`,
    )
  }

  mkdirSync(outputDirectory, { recursive: true })
  const outputCssPath = resolve(outputDirectory, target.cssFilename)
  const outputManifestPath = resolve(outputDirectory, target.manifestFilename)
  writeFileSync(outputCssPath, extracted.css)
  writeFileSync(outputManifestPath, `${JSON.stringify({
    sources: stylesheetAssets.map(asset => `/_nuxt/${asset.name}`),
    output: target.cssFilename,
    targetPath: target.path,
    generatedAt: new Date().toISOString(),
    bytes: Buffer.byteLength(extracted.css, 'utf8'),
    gzipBytes: gzipSync(extracted.css).byteLength,
    inlineGzipBytesForTarget: inlineCriticalCssGzipBytes,
    inventory: {
      classes: inventory.classes.size,
      ids: inventory.ids.size,
      tags: inventory.tags.size,
    },
    rules: extracted.stats,
  }, null, 2)}\n`)

  console.log(
    `[critical-css-generate] OK: ${target.path} -> ${target.cssFilename} `
    + `${(inlineCriticalCssGzipBytes / 1024).toFixed(2)} KiB gzip after matching the route's font preloads`,
  )
}

await generateCriticalCssForTarget(homepageCriticalCssTarget)
await generateCriticalCssForTarget(buyerGuideCriticalCssTarget)

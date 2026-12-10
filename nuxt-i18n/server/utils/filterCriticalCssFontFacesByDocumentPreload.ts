import { parseFragment } from 'parse5'

export interface CriticalCssFontFacePreloadFilterResult {
  css: string
  preloadedFontAssetPaths: string[]
  matchedPreloadFontAssetPaths: string[]
  removedFontFaceCount: number
  missingPreloadFontAssetPaths: string[]
  wasFiltered: boolean
}

const getLocalFontAssetPath = (value: string): string | null => (
  value.match(/^(\/fonts\/[\w.-]+\.woff2(?:\?[^#]*)?)(?:#.*)?$/i)?.[1] ?? null
)

export const findPreloadedLocalFontAssetPaths = (html: string): Set<string> => {
  const paths = new Set<string>()
  const head = html.match(/<head\b[^>]*>([\s\S]*?)<\/head\s*>/i)?.[1]
  if (!head) return paths

  for (const node of parseFragment(head).childNodes) {
    if (node.nodeName !== 'link' || !('attrs' in node)) continue
    const attributes = new Map(node.attrs.map(({ name, value }) => [name, value]))
    if (!attributes.get('rel')?.toLowerCase().split(/\s+/).includes('preload')) continue
    if (attributes.get('as')?.toLowerCase() !== 'font') continue

    const assetPath = getLocalFontAssetPath(attributes.get('href') || '')
    if (assetPath) paths.add(assetPath)
  }

  return paths
}

const findLocalFontAssetPathsInFontFace = (fontFaceRule: string): Set<string> => {
  const paths = new Set<string>()
  const sourceDeclaration = fontFaceRule.match(/[{;]\s*src\s*:\s*([^;}]+)/i)?.[1] || ''

  for (const match of sourceDeclaration.matchAll(/url\(\s*(?:"([^"]*)"|'([^']*)'|([^)'"\s]+))\s*\)/gi)) {
    const assetPath = getLocalFontAssetPath(match[1] ?? match[2] ?? match[3] ?? '')
    if (assetPath) paths.add(assetPath)
  }

  return paths
}

export const filterCriticalCssFontFacesByDocumentPreload = (
  criticalCss: string,
  html: string,
): CriticalCssFontFacePreloadFilterResult => {
  const preloadedFontAssetPaths = findPreloadedLocalFontAssetPaths(html)
  const fontFaceRulePattern = /@font-face\s*\{[^{}]*\}/gi
  const fontFaceRules = [...criticalCss.matchAll(fontFaceRulePattern)]
  const matchedPreloadFontAssetPaths = new Set<string>()
  const retainedFontFaceRuleIndexes = new Set<number>()

  fontFaceRules.forEach((match, index) => {
    const fontFaceRule = match[0] || ''

    for (const assetPath of findLocalFontAssetPathsInFontFace(fontFaceRule)) {
      if (preloadedFontAssetPaths.has(assetPath)) {
        matchedPreloadFontAssetPaths.add(assetPath)
        retainedFontFaceRuleIndexes.add(index)
      }
    }
  })

  const missingPreloadFontAssetPaths = [...preloadedFontAssetPaths]
    .filter(assetPath => !matchedPreloadFontAssetPaths.has(assetPath))
  const canSafelyFilter = (
    preloadedFontAssetPaths.size > 0
    && fontFaceRules.length > 0
    && missingPreloadFontAssetPaths.length === 0
  )

  if (!canSafelyFilter) {
    return {
      css: criticalCss,
      preloadedFontAssetPaths: [...preloadedFontAssetPaths],
      matchedPreloadFontAssetPaths: [...matchedPreloadFontAssetPaths],
      removedFontFaceCount: 0,
      missingPreloadFontAssetPaths,
      wasFiltered: false,
    }
  }

  let fontFaceRuleIndex = 0
  const css = criticalCss.replace(fontFaceRulePattern, (fontFaceRule) => {
    const shouldRetain = retainedFontFaceRuleIndexes.has(fontFaceRuleIndex)
    fontFaceRuleIndex += 1
    return shouldRetain ? fontFaceRule : ''
  })

  return {
    css,
    preloadedFontAssetPaths: [...preloadedFontAssetPaths],
    matchedPreloadFontAssetPaths: [...matchedPreloadFontAssetPaths],
    removedFontFaceCount: fontFaceRules.length - retainedFontFaceRuleIndexes.size,
    missingPreloadFontAssetPaths,
    wasFiltered: retainedFontFaceRuleIndexes.size < fontFaceRules.length,
  }
}

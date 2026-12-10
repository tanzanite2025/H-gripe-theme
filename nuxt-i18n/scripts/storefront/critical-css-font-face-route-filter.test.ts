import assert from 'node:assert/strict'
import { filterCriticalCssFontFacesByDocumentPreload } from '../../server/utils/filterCriticalCssFontFacesByDocumentPreload.ts'

const latinFontFace = '@font-face{font-family:MapleUILatin;src:url("/fonts/maple-ui-latin.woff2") format("woff2");font-display:block}'
const chineseFontFace = '@font-face{font-family:MapleUICJK;src:url(/fonts/maple-ui-han.woff2) format("woff2");font-display:block}'
const unusedFontFace = '@font-face{font-family:MapleUICJK;src:url(/fonts/maple-ui-hangul.woff2) format("woff2");font-display:block}'
const completeCriticalCss = `${latinFontFace}${chineseFontFace}${unusedFontFace}.home-hero{display:grid}`

const chineseHomepageHtml = [
  '<html><head>',
  '<link as="font" crossorigin="anonymous" href="/fonts/maple-ui-latin.woff2" rel="preload">',
  '<link rel="preload" href="/fonts/maple-ui-han.woff2" as="font">',
  '<link rel="preload" as="font" href="https://example.test/fonts/maple-ui-hangul.woff2">',
  '<!-- <link rel="preload" as="font" href="/fonts/maple-ui-hangul.woff2"> -->',
  '</head><body><main class="home-hero">首页</main></body></html>',
].join('')

const filtered = filterCriticalCssFontFacesByDocumentPreload(completeCriticalCss, chineseHomepageHtml)
assert.equal(filtered.wasFiltered, true, 'A page with matching preloads should receive a filtered font-face set.')
assert.equal(filtered.removedFontFaceCount, 1, 'Font faces for other language routes should be removed.')
assert.equal(filtered.missingPreloadFontAssetPaths.length, 0, 'Every preloaded font should have a matching critical font face.')
assert.ok(filtered.css.includes(latinFontFace), 'The Latin font face should remain available.')
assert.ok(filtered.css.includes(chineseFontFace), 'The page language font face should remain available.')
assert.ok(!filtered.css.includes(unusedFontFace), 'An unrelated language font face should not be inlined.')

const noPreload = filterCriticalCssFontFacesByDocumentPreload(completeCriticalCss, '<html><head></head><body></body></html>')
assert.equal(noPreload.css, completeCriticalCss, 'Missing preloads should preserve the complete critical CSS.')
assert.equal(noPreload.wasFiltered, false)

const unknownPreloadHtml = '<link rel="preload" as="font" href="/fonts/not-in-critical-css.woff2">'
const unknownPreload = filterCriticalCssFontFacesByDocumentPreload(
  completeCriticalCss,
  `<head>${unknownPreloadHtml}</head>`,
)
assert.equal(unknownPreload.css, completeCriticalCss, 'Unknown preload paths should preserve the complete critical CSS.')
assert.deepEqual(unknownPreload.missingPreloadFontAssetPaths, ['/fonts/not-in-critical-css.woff2'])

const mixedKnownAndUnknownPreloads = filterCriticalCssFontFacesByDocumentPreload(
  completeCriticalCss,
  chineseHomepageHtml.replace('</head>', `${unknownPreloadHtml}</head>`),
)
assert.equal(mixedKnownAndUnknownPreloads.css, completeCriticalCss, 'A partial match should never cause partial font-face removal.')
assert.equal(mixedKnownAndUnknownPreloads.wasFiltered, false)

const distinctPreloadRequest = filterCriticalCssFontFacesByDocumentPreload(
  completeCriticalCss,
  chineseHomepageHtml.replace('maple-ui-latin.woff2', 'maple-ui-latin.woff2?v=1'),
)
assert.deepEqual(distinctPreloadRequest.missingPreloadFontAssetPaths, ['/fonts/maple-ui-latin.woff2?v=1'])

console.log('Critical CSS font-face route filter regression checks passed.')

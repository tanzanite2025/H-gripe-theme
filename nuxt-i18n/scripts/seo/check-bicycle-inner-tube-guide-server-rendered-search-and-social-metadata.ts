import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { parse, type DefaultTreeAdapterMap } from 'parse5'
import sharp from 'sharp'
import { locales as storefrontLocales } from '../../app/i18n/locales.manifest.ts'

type SearchMetadataHtmlNode = DefaultTreeAdapterMap['node']
type SearchMetadataHtmlElement = DefaultTreeAdapterMap['element']

const storefrontBaseUrl = process.env.SEO_STOREFRONT_BASE_URL
if (!storefrontBaseUrl) {
  throw new Error('Set SEO_STOREFRONT_BASE_URL to the running storefront origin before checking inner-tube guide metadata.')
}

function collectSearchMetadataHtmlElements(node: SearchMetadataHtmlNode): SearchMetadataHtmlElement[] {
  const elements: SearchMetadataHtmlElement[] = 'tagName' in node ? [node] : []
  if ('childNodes' in node) {
    for (const child of node.childNodes) elements.push(...collectSearchMetadataHtmlElements(child))
  }
  return elements
}

function readSearchMetadataElementAttribute(element: SearchMetadataHtmlElement, name: string): string {
  return element.attrs.find(attribute => attribute.name === name)?.value || ''
}

function readSearchMetadataElementText(node: SearchMetadataHtmlNode): string {
  if (node.nodeName === '#text' && 'value' in node) return node.value
  return 'childNodes' in node ? node.childNodes.map(readSearchMetadataElementText).join('') : ''
}

function readUniqueSearchMetadataContent(elements: SearchMetadataHtmlElement[], identifier: string): string {
  const matchingElements = elements.filter(element => element.tagName === 'meta' && (
    readSearchMetadataElementAttribute(element, 'name') === identifier
    || readSearchMetadataElementAttribute(element, 'property') === identifier
  ))
  assert.equal(matchingElements.length, 1, `Expected one ${identifier} meta tag`)
  const content = readSearchMetadataElementAttribute(matchingElements[0]!, 'content')
  assert.ok(content.trim(), `${identifier} must not be empty`)
  return content
}

async function fetchServerRenderedGuideMetadata(routePath: string) {
  const response = await fetch(new URL(routePath, storefrontBaseUrl), { signal: AbortSignal.timeout(60000) })
  assert.equal(response.status, 200, `${routePath} must return HTTP 200`)
  const document = parse(await response.text())
  const elements = collectSearchMetadataHtmlElements(document)
  const head = elements.find(element => element.tagName === 'head')
  assert.ok(head, `${routePath} must have a document head`)
  const titleElements = head.childNodes.filter((child): child is SearchMetadataHtmlElement => (
    'tagName' in child && child.tagName === 'title'
  ))
  assert.equal(titleElements.length, 1, `${routePath} must have one title`)
  const canonicalElements = elements.filter(element => element.tagName === 'link'
    && readSearchMetadataElementAttribute(element, 'rel') === 'canonical')
  assert.equal(canonicalElements.length, 1, `${routePath} must have one canonical`)
  const canonicalUrl = new URL(readSearchMetadataElementAttribute(canonicalElements[0]!, 'href'))
  const requestedUrl = new URL(routePath, storefrontBaseUrl)
  const calculatorCanonicalQuery = requestedUrl.pathname.endsWith('/valve-length-fitment-calculator')
    && requestedUrl.searchParams.get('tab') === 'calculator' ? '?tab=calculator' : ''
  assert.equal(canonicalUrl.pathname, requestedUrl.pathname)
  assert.equal(canonicalUrl.search, calculatorCanonicalQuery, 'Only the explicit calculator tab may enter the canonical URL')
  assert.equal(canonicalUrl.hash, '')
  return { elements, title: readSearchMetadataElementText(titleElements[0]!), canonicalUrl }
}

const innerTubeGuideRouteChecks = storefrontLocales.flatMap((locale) => {
  const messages = JSON.parse(readFileSync(
    new URL(`../../app/i18n/page-messages/guidesTireguides/${locale.code}.json`, import.meta.url),
    'utf8',
  ))
  const prefix = locale.code === 'en' ? '' : `/${locale.code}`
  const routePath = `${prefix}/tools/valve-length-fitment-calculator`
  const isIndexable = locale.code === 'en' || locale.code === 'zh_cn'
  return [
    {
      routePath,
      title: messages.seo.innerTube.title,
      description: messages.seo.innerTube.description,
      imageAlt: messages.seo.innerTube.imageAlt,
      locale: messages.seo.innerTube.openGraphLocale,
      isIndexable,
    },
    {
      routePath: `${routePath}?tab=calculator`,
      title: messages.seo.innerTubeCalculator.title,
      description: messages.seo.innerTubeCalculator.description,
      imageAlt: messages.seo.innerTube.imageAlt,
      locale: messages.seo.innerTube.openGraphLocale,
      isIndexable,
    },
  ]
})

for (const localeCode of ['en', 'zh_cn'] as const) {
  const locale = storefrontLocales.find(entry => entry.code === localeCode)!
  const messages = JSON.parse(readFileSync(
    new URL(`../../app/i18n/page-messages/guidesTireguides/${locale.code}.json`, import.meta.url),
    'utf8',
  ))
  const prefix = locale.code === 'en' ? '' : `/${locale.code}`
  innerTubeGuideRouteChecks.push({
    routePath: `${prefix}/tools/valve-length-fitment-calculator?rim_depth=80&fitment_mode=manual&valve_length=80`,
    title: messages.seo.innerTube.title,
    description: messages.seo.innerTube.description,
    imageAlt: messages.seo.innerTube.imageAlt,
    locale: messages.seo.innerTube.openGraphLocale,
    isIndexable: true,
  })
}

innerTubeGuideRouteChecks.push({
  routePath: '/tools/valve-length-fitment-calculator?tab=introduction&rim_depth=80',
  title: 'Bicycle Inner Tube Sizes & Valve Calculator',
  description: 'Compare Presta, Schrader and Dunlop valves, choose TPU, latex or butyl, and estimate valve length for deep rims. Includes ETRTO sizing guidance.',
  imageAlt: 'Bicycle inner tube guide: Presta, Schrader and Dunlop valves, tube materials, and a rim-depth and exposed-valve diagram.',
  locale: 'en_US',
  isIndexable: true,
})

const checkedSocialPreviewImageUrls = new Set<string>()
for (const guideCheck of innerTubeGuideRouteChecks) {
  const { elements, title, canonicalUrl } = await fetchServerRenderedGuideMetadata(guideCheck.routePath)
  assert.ok(title === guideCheck.title || title.startsWith(`${guideCheck.title} | `), 'Expected localized guide title with an optional configured brand')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:title'), title)
  assert.equal(readUniqueSearchMetadataContent(elements, 'twitter:title'), title)
  const description = readUniqueSearchMetadataContent(elements, 'description')
  assert.equal(description, guideCheck.description)
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:description'), description)
  assert.equal(readUniqueSearchMetadataContent(elements, 'twitter:description'), description)
  if (canonicalUrl.search) {
    const alternates = elements.filter(element => element.tagName === 'link'
      && readSearchMetadataElementAttribute(element, 'rel') === 'alternate')
    assert.equal(alternates.length, 3)
    for (const alternate of alternates) {
      assert.equal(new URL(readSearchMetadataElementAttribute(alternate, 'href')).search, '?tab=calculator')
    }
  }
  assert.ok(elements.some(element => element.tagName === 'a'
    && /[?&]tab=calculator(?:&|#|$)/.test(readSearchMetadataElementAttribute(element, 'href'))),
  'The calculator URL must be discoverable through a server-rendered link')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:type'), 'article')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:locale'), guideCheck.locale)
  const robotsContent = elements.filter(element => element.tagName === 'meta'
    && readSearchMetadataElementAttribute(element, 'name') === 'robots')
    .map(element => readSearchMetadataElementAttribute(element, 'content').toLowerCase())
    .join(',')
  if (guideCheck.isIndexable) assert.doesNotMatch(robotsContent, /noindex|none/)
  else assert.equal(robotsContent, 'noindex,follow')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:url'), canonicalUrl.toString())
  assert.equal(readUniqueSearchMetadataContent(elements, 'twitter:card'), 'summary_large_image')
  const imageUrl = new URL(readUniqueSearchMetadataContent(elements, 'og:image'))
  assert.equal(imageUrl.origin, canonicalUrl.origin)
  assert.ok(imageUrl.pathname.endsWith('/bicycle-inner-tube-size-valve-and-rim-depth-guide-social-preview.png'))
  assert.equal(readUniqueSearchMetadataContent(elements, 'twitter:image'), imageUrl.toString())
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:image:type'), 'image/png')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:image:width'), '1200')
  assert.equal(readUniqueSearchMetadataContent(elements, 'og:image:height'), '630')
  const imageAlt = readUniqueSearchMetadataContent(elements, 'og:image:alt')
  assert.equal(imageAlt, guideCheck.imageAlt)
  assert.equal(readUniqueSearchMetadataContent(elements, 'twitter:image:alt'), imageAlt)
  assert.doesNotMatch(title + description + imageAlt, /guidesTireguides\./, 'Translation keys must not leak into HTML')
  checkedSocialPreviewImageUrls.add(imageUrl.toString())
  console.log(`Inner-tube guide SSR metadata passed: ${guideCheck.routePath}`)
}

for (const imageUrl of checkedSocialPreviewImageUrls) {
  // Fetch through the verification storefront even when its canonical points
  // at a production hostname; do not accidentally check an older live asset.
  const imageResponse: Response = await fetch(new URL(new URL(imageUrl).pathname, storefrontBaseUrl))
  assert.equal(imageResponse.status, 200, 'The configured social preview must be served without authentication')
  assert.match(imageResponse.headers.get('content-type') || '', /^image\/png\b/)
  const imageBytes = Buffer.from(await imageResponse.arrayBuffer())
  assert.ok(imageBytes.length <= 30_000, 'Keep the dedicated share image within its 30 KB transfer budget')
  const imageMetadata = await sharp(imageBytes).metadata()
  assert.equal(imageMetadata.format, 'png')
  assert.equal(imageMetadata.width, 1200)
  assert.equal(imageMetadata.height, 630)
  console.log(`Inner-tube guide social preview passed: PNG, 1200 × 630, HTTP 200, ${imageBytes.length} bytes`)
}

for (const routePath of ['/guides/tireguides', '/guides/tireguides/tire-frame-clearance', '/zh_cn/guides/tireguides/tire-frame-clearance', '/tools/tire-rim-width-compatibility-engine']) {
  const { elements, title } = await fetchServerRenderedGuideMetadata(routePath)
  assert.doesNotMatch(title, /Bicycle Inner Tube Sizes|自行车内胎选择指南/)
  const metadataContents = elements.filter(element => element.tagName === 'meta')
    .map(element => readSearchMetadataElementAttribute(element, 'content')).join(' ')
  assert.doesNotMatch(metadataContents, /bicycle-inner-tube-size-valve-and-rim-depth-guide-social-preview/)
  assert.doesNotMatch(metadataContents, /Compare Presta, Schrader and Dunlop valves|通过框高与气筒夹头参数/)
  console.log(`Other guide SSR metadata isolation passed: ${routePath}`)
}

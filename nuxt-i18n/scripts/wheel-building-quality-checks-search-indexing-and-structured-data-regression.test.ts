import assert from 'node:assert/strict'
import { parse, type DefaultTreeAdapterMap } from 'parse5'

type HtmlNode = DefaultTreeAdapterMap['node']
type HtmlElement = DefaultTreeAdapterMap['element']
type StructuredData = Record<string, unknown>

const storefrontOrigin = process.env.SEO_STOREFRONT_BASE_URL || 'http://127.0.0.1:20240'
const wheelBuildingPath = '/technology/wheel-building-quality-checks'
const wheelBuildingSitemapPath = '/__sitemap__'
const expectedLanguagePaths = [
  ['en-US', wheelBuildingPath],
  ['zh-CN', `/zh_cn${wheelBuildingPath}`],
  ['x-default', wheelBuildingPath],
]

function collectHtmlElements(node: HtmlNode): HtmlElement[] {
  return [
    ...('tagName' in node ? [node] : []),
    ...('childNodes' in node ? node.childNodes.flatMap(collectHtmlElements) : []),
  ]
}

function readHtmlAttribute(element: HtmlElement, name: string): string {
  return element.attrs.find(attribute => attribute.name === name)?.value || ''
}

function readHtmlText(node: HtmlNode): string {
  if ('value' in node && node.nodeName === '#text') return node.value
  return 'childNodes' in node ? node.childNodes.map(readHtmlText).join('') : ''
}

function isStructuredDataType(entity: StructuredData, type: string): boolean {
  const declaredType = entity['@type']
  return declaredType === type || (Array.isArray(declaredType) && declaredType.includes(type))
}

async function fetchStorefrontResource(path: string): Promise<Response> {
  const response = await fetch(new URL(path, storefrontOrigin), { signal: AbortSignal.timeout(20_000) })
  assert.equal(response.status, 200, path)
  return response
}

for (const { localePath, siteLanguage, contentLanguage, title, firstStep, indexable } of [
  { localePath: '', siteLanguage: 'en-US', contentLanguage: 'en-US', title: 'Wheel Building & Quality Checks', firstStep: 'Preparation', indexable: true },
  { localePath: '/zh_cn', siteLanguage: 'zh-CN', contentLanguage: 'zh-CN', title: '编轮与质检', firstStep: '准备工作', indexable: true },
  { localePath: '/fr', siteLanguage: 'fr-FR', contentLanguage: 'en-US', title: 'Wheel Building & Quality Checks', firstStep: 'Preparation', indexable: false },
]) {
  const routePath = `${localePath}${wheelBuildingPath}`
  const [pageResponse, sitemapResponse] = await Promise.all([
    fetchStorefrontResource(`${routePath}?utm_source=seo-check`),
    fetchStorefrontResource(`${wheelBuildingSitemapPath}/${siteLanguage}.xml`),
  ])
  const elements = collectHtmlElements(parse(await pageResponse.text()))
  const metadata = (name: string) => elements
    .filter(element => element.tagName === 'meta' && (
      readHtmlAttribute(element, 'name') === name || readHtmlAttribute(element, 'property') === name
    ))
    .map(element => readHtmlAttribute(element, 'content'))
  const canonicals = elements
    .filter(element => element.tagName === 'link' && readHtmlAttribute(element, 'rel') === 'canonical')
    .map(element => readHtmlAttribute(element, 'href'))
  assert.equal(canonicals.length, 1, routePath)
  const canonicalUrl = new URL(canonicals[0]!)
  assert.equal(canonicalUrl.href, new URL(routePath, canonicalUrl.origin).href)
  assert.deepEqual(metadata('robots'), [indexable ? 'index,follow,max-image-preview:large' : 'noindex,follow'])
  if (indexable) assert.doesNotMatch(pageResponse.headers.get('x-robots-tag') || '', /noindex/i)
  assert.deepEqual(metadata('og:url'), [canonicalUrl.href])
  assert.deepEqual(metadata('twitter:card'), ['summary_large_image'])
  assert.deepEqual(metadata('twitter:image'), metadata('og:image'))

  const expectedAlternates = expectedLanguagePaths.map(([language, path]) => [language, new URL(path!, canonicalUrl).href])
  const alternates = elements.filter(element => element.tagName === 'link' && readHtmlAttribute(element, 'hreflang'))
    .map(element => [readHtmlAttribute(element, 'hreflang'), readHtmlAttribute(element, 'href')])
  assert.deepEqual(alternates.sort(), expectedAlternates.sort())

  const article = elements.find(element => readHtmlAttribute(element, 'id') === 'wheel-building-guide')
  assert.ok(article)
  assert.equal(article.tagName, 'article')
  assert.equal(readHtmlAttribute(article, 'lang'), contentLanguage)
  const articleElements = collectHtmlElements(article)
  assert.deepEqual(elements.filter(element => element.tagName === 'h1').map(element => readHtmlText(element).trim()), [title])
  const publication = articleElements.find(element => readHtmlAttribute(element, 'class').split(/\s+/).includes('wheel-building-publication'))
  assert.ok(publication)
  const publicationDate = collectHtmlElements(publication).find(element => element.tagName === 'time')
  assert.ok(publicationDate)
  assert.equal(readHtmlAttribute(publicationDate, 'datetime'), '2026-12-06')
  assert.equal(readHtmlText(publicationDate).trim(), contentLanguage === 'zh-CN' ? '2026年12月6日' : 'December 6, 2026')
  assert.match(readHtmlText(publication), /wangguangen/)
  assert.deepEqual(metadata('author'), ['wangguangen'])
  assert.deepEqual(metadata('article:published_time'), ['2026-12-06'])
  assert.equal(readHtmlText(articleElements.find(element => element.tagName === 'h3')!).trim(), firstStep)
  assert.ok(articleElements.some(element => element.tagName === 'h2' && readHtmlAttribute(element, 'id') === 'wheel-building-spoke-tension-heading'))
  const photos = articleElements.filter(element => element.tagName === 'img' && readHtmlAttribute(element, 'src').includes('/wheelsetassembly/'))
  assert.equal(photos.length, 12)
  assert.ok(photos.every(element => readHtmlAttribute(element, 'alt').trim()))

  const schemas: StructuredData[] = elements
    .filter(element => element.tagName === 'script' && readHtmlAttribute(element, 'type') === 'application/ld+json')
    .flatMap(element => {
      const schema = JSON.parse(readHtmlText(element))
      return schema['@graph'] || [schema]
    })
  const articleSchemas = schemas.filter(entity => isStructuredDataType(entity, 'TechArticle'))
  assert.equal(articleSchemas.length, indexable ? 1 : 0)
  if (indexable) {
    const articleSchema = articleSchemas[0]!
    assert.ok(isStructuredDataType(articleSchema, 'Article'))
    assert.equal(articleSchema.headline, title)
    assert.deepEqual(articleSchema.author, { '@type': 'Person', name: 'wangguangen' })
    assert.equal(articleSchema.datePublished, readHtmlAttribute(publicationDate, 'datetime'))
    assert.equal(articleSchema.inLanguage, contentLanguage)
    assert.deepEqual(metadata('description'), [articleSchema.description])
    assert.equal(articleSchema['@id'], `${canonicalUrl.href}#wheel-building-guide`)
    const webPage = schemas.find(entity => isStructuredDataType(entity, 'WebPage'))
    assert.equal(webPage?.['@id'], `${canonicalUrl.href}#webpage`)
    assert.deepEqual(webPage?.mainEntity, { '@id': articleSchema['@id'] })
    assert.deepEqual(articleSchema.mainEntityOfPage, { '@id': webPage?.['@id'] })
    const sectionIds = ['wheelset-assembly-instructions', 'spoke-tension']
    assert.deepEqual(articleSchema.hasPart, sectionIds.map(sectionId => ({ '@id': `${canonicalUrl.href}#${sectionId}` })))
    for (const sectionId of sectionIds) {
      const section = articleElements.find(element => readHtmlAttribute(element, 'id') === sectionId)
      assert.ok(section)
      const headingId = readHtmlAttribute(section, 'aria-labelledby')
      const heading = articleElements.find(element => readHtmlAttribute(element, 'id') === headingId)
      assert.ok(heading)
      const sectionUrl = `${canonicalUrl.href}#${sectionId}`
      const sectionSchema = schemas.find(entity => entity['@id'] === sectionUrl && isStructuredDataType(entity, 'WebPageElement'))
      assert.ok(sectionSchema)
      assert.equal(sectionSchema.url, sectionUrl)
      assert.equal(sectionSchema.name, readHtmlText(heading).trim())
      assert.equal(sectionSchema.inLanguage, contentLanguage)
      assert.ok(typeof sectionSchema.description === 'string' && sectionSchema.description.trim().length > 30)
    }
    const breadcrumbs = schemas.find(entity => isStructuredDataType(entity, 'BreadcrumbList'))
    assert.ok(breadcrumbs)
    assert.deepEqual(webPage?.breadcrumb, { '@id': breadcrumbs['@id'] })
    assert.ok(Array.isArray(breadcrumbs.itemListElement))
    assert.deepEqual(breadcrumbs.itemListElement.map(item => item.item), [new URL(localePath || '/', canonicalUrl).href, canonicalUrl.href])
    const image = schemas.find(entity => isStructuredDataType(entity, 'ImageObject'))
    assert.ok(image)
    assert.deepEqual(articleSchema.image, { '@id': image['@id'] })
    assert.deepEqual(metadata('og:image'), [image.contentUrl])
    assert.ok(photos.some(photo => readHtmlAttribute(photo, 'src').endsWith(new URL(String(image.contentUrl)).pathname)))
    const faqSchemas = schemas.filter(entity => isStructuredDataType(entity, 'FAQPage'))
    assert.equal(faqSchemas.length, 1)
    assert.deepEqual(faqSchemas[0]?.isPartOf, { '@id': webPage?.['@id'] })
  }

  const sitemapElements = collectHtmlElements(parse(await sitemapResponse.text()))
  const sitemapEntries = sitemapElements.filter(element => element.tagName === 'url' && element.childNodes.some(child =>
    'tagName' in child && child.tagName === 'loc' && new URL(readHtmlText(child).trim()).pathname === routePath,
  ))
  assert.equal(sitemapEntries.length, indexable ? 1 : 0)
  if (indexable) {
    const sitemapAlternates = collectHtmlElements(sitemapEntries[0]!)
      .filter(element => element.tagName === 'xhtml:link')
      .map(element => [readHtmlAttribute(element, 'hreflang'), new URL(readHtmlAttribute(element, 'href')).pathname])
    assert.deepEqual(sitemapAlternates.sort(), [...expectedLanguagePaths].sort())
  }
  console.log(`PASS ${routePath}: crawl response, canonical, hreflang, content, JSON-LD and sitemap`)
}

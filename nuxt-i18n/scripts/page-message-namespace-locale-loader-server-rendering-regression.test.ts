import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { pathToFileURL } from 'node:url'
import { parse, type DefaultTreeAdapterMap } from 'parse5'
import { fullyTranslatedStorefrontPageMessageNamespaces } from '../app/i18n/fullyTranslatedStorefrontPageMessageNamespaces.ts'
import localeManifest from '../app/i18n/locales.manifest.ts'

const storefrontOrigin = process.env.PAGE_MESSAGE_NAMESPACE_LOCALE_LOADER_SSR_ORIGIN
  || 'http://127.0.0.1:20240'
const supportedLocales = ['en', 'zh_cn', 'fr'] as const
const manifestLocaleCodes = localeManifest.map(locale => normalizePageMessageLocale(locale.code)).sort()
const pageMessageNamespacesDirectory = path.resolve(process.cwd(), 'app/i18n/page-messages')
const pageMessageLoaderModulesDirectory = path.resolve(
  process.cwd(),
  'app/i18n/page-message-namespace-locale-loaders',
)

type ServerRenderedNode = DefaultTreeAdapterMap['node']
type ServerRenderedElement = DefaultTreeAdapterMap['element']
interface PageMessageRegressionRoute {
  namespace: string
  routePath: string
  headingKey: string
  titleKey: string
  descriptionKey: string
  structuredDataType: 'WebApplication' | 'TechArticle'
  publishedLocalePolicy?: 'spokeCalculator' | 'lacingTopology'
}

const regressionRoutes: readonly PageMessageRegressionRoute[] = [
  {
    namespace: 'resourcesSpokeCalculator',
    routePath: '/tools/spoke-length-calculator',
    headingKey: 'title',
    titleKey: 'seo.title',
    descriptionKey: 'seo.description',
    structuredDataType: 'WebApplication',
    publishedLocalePolicy: 'spokeCalculator',
  },
  {
    namespace: 'wheelsetLacingTopology',
    routePath: '/tools/spoke-lacing-topology-simulator',
    headingKey: 'title',
    titleKey: 'seo.title',
    descriptionKey: 'seo.description',
    structuredDataType: 'TechArticle',
    publishedLocalePolicy: 'lacingTopology',
  },
  {
    namespace: 'guidesSpokeDislocationMechanics',
    routePath: '/tools/spoke-stress-relief-mechanics',
    headingKey: 'title',
    titleKey: 'seo.title',
    descriptionKey: 'seo.description',
    structuredDataType: 'TechArticle',
  },
]

function collectServerRenderedElements(node: ServerRenderedNode): ServerRenderedElement[] {
  return [
    ...('tagName' in node ? [node] : []),
    ...('childNodes' in node ? node.childNodes.flatMap(collectServerRenderedElements) : []),
  ]
}

function readServerRenderedAttribute(element: ServerRenderedElement, name: string): string {
  return element.attrs.find(attribute => attribute.name === name)?.value || ''
}

function readServerRenderedText(node: ServerRenderedNode): string {
  if (node.nodeName === '#text' && 'value' in node) return node.value
  return 'childNodes' in node ? node.childNodes.map(readServerRenderedText).join('') : ''
}

function readPageMessageValue(messages: Record<string, unknown>, keyPath: string): unknown {
  return keyPath.split('.').reduce<unknown>((value, key) => {
    if (!value || typeof value !== 'object') return undefined
    return (value as Record<string, unknown>)[key]
  }, messages)
}

function normalizePageMessageLocale(locale: string): string {
  return locale.trim().replace(/_/g, '-').toLowerCase()
}

function readLocalePageMessages(
  namespace: string,
  locale: string,
): { messages: Record<string, unknown>; resolvedLocale: string } {
  const normalizedLocale = normalizePageMessageLocale(locale)
  const baseLocale = normalizedLocale.split('-')[0] || normalizedLocale
  const pageMessageDirectory = path.resolve(process.cwd(), 'app/i18n/page-messages', namespace)
  const availableLocaleFiles = new Map(fs.readdirSync(pageMessageDirectory)
    .filter(fileName => fileName.endsWith('.json'))
    .map(fileName => [
      normalizePageMessageLocale(path.basename(fileName, '.json')),
      fileName,
    ]))
  const resolvedLocale = [normalizedLocale, baseLocale, 'en']
    .find(candidate => availableLocaleFiles.has(candidate)) || 'en'
  const localeFileName = availableLocaleFiles.get(resolvedLocale)
  assert.ok(localeFileName, `${namespace}/${resolvedLocale} locale file exists`)
  const messages = JSON.parse(fs.readFileSync(path.join(pageMessageDirectory, localeFileName), 'utf8')) as Record<string, unknown>
  return { messages, resolvedLocale }
}

function listPageMessageNamespaceDirectories(): string[] {
  return fs.readdirSync(pageMessageNamespacesDirectory, { withFileTypes: true })
    .filter(entry => entry.isDirectory())
    .map(entry => entry.name)
    .sort((left, right) => left.localeCompare(right))
}

async function checkGeneratedNamespaceLocaleLoaders(): Promise<number> {
  let checkedLocaleLoaderCount = 0
  const namespaceDirectories = listPageMessageNamespaceDirectories()

  for (const namespace of fullyTranslatedStorefrontPageMessageNamespaces) {
    assert.ok(namespaceDirectories.includes(namespace), `${namespace} is an existing page message namespace`)
  }

  for (const namespace of namespaceDirectories) {
    const namespaceLoaderPath = path.join(pageMessageLoaderModulesDirectory, `${namespace}.ts`)
    const namespaceLoaderModule = await import(pathToFileURL(namespaceLoaderPath).href) as {
      default: Record<string, () => Promise<{ default?: unknown }>>
    }
    const namespaceLoaderMap = namespaceLoaderModule.default
    const namespaceDirectory = path.join(pageMessageNamespacesDirectory, namespace)
    const localeFileNames = fs.readdirSync(namespaceDirectory)
      .filter(fileName => fileName.endsWith('.json'))
      .sort()
    const expectedLocaleCodes = localeFileNames
      .map(fileName => normalizePageMessageLocale(path.basename(fileName, '.json')))
      .sort()

    assert.deepEqual(Object.keys(namespaceLoaderMap).sort(), expectedLocaleCodes, `${namespace} locale loader keys`)
    if (fullyTranslatedStorefrontPageMessageNamespaces.has(namespace)) {
      assert.deepEqual(expectedLocaleCodes, manifestLocaleCodes, `${namespace} includes every supported locale`)
    }

    for (const fileName of localeFileNames) {
      const localeCode = normalizePageMessageLocale(path.basename(fileName, '.json'))
      const loadedModule = await namespaceLoaderMap[localeCode]!()
      const sourceMessages = JSON.parse(fs.readFileSync(path.join(namespaceDirectory, fileName), 'utf8'))
      assert.deepEqual(loadedModule.default, sourceMessages, `${namespace}/${localeCode} loader data`)
      checkedLocaleLoaderCount += 1
    }
  }

  return checkedLocaleLoaderCount
}

function getPublishedLocaleAlternates(elements: ServerRenderedElement[]): Map<string, string> {
  return new Map(elements
    .filter(element => element.tagName === 'link' && readServerRenderedAttribute(element, 'hreflang'))
    .map(element => [
      readServerRenderedAttribute(element, 'hreflang'),
      new URL(readServerRenderedAttribute(element, 'href')).pathname,
    ]))
}

function assertPublishedLocalePolicy(
  elements: ServerRenderedElement[],
  routePath: string,
  locale: string,
  policy: 'spokeCalculator' | 'lacingTopology',
): void {
  const robots = elements.filter(element => element.tagName === 'meta'
    && readServerRenderedAttribute(element, 'name') === 'robots')
    .map(element => readServerRenderedAttribute(element, 'content'))
  const expectedRobots = locale === 'en' || locale === 'zh_cn'
    ? 'index,follow'
    : policy === 'lacingTopology' ? 'noindex,follow,noarchive' : 'noindex,follow'
  assert.deepEqual(robots, [expectedRobots], `${routePath} robots policy`)

  const expectedAlternates = new Map([
    ['en-US', routePath.replace(/^\/(?:zh_cn|fr)\//, '/')],
    ['zh-CN', routePath.startsWith('/zh_cn/') ? routePath : `/zh_cn${routePath.replace(/^\/fr/, '')}`],
    ['x-default', routePath.replace(/^\/(?:zh_cn|fr)\//, '/')],
  ])
  assert.deepEqual(getPublishedLocaleAlternates(elements), expectedAlternates, `${routePath} published alternates`)
}

async function checkServerRenderedPageMessages(): Promise<number> {
  let checkedRouteCount = 0

  for (const locale of supportedLocales) {
    const localePrefix = locale === 'en' ? '' : `/${locale}`

    for (const route of regressionRoutes) {
      const routePath = `${localePrefix}${route.routePath}`
      const { messages, resolvedLocale } = await readLocalePageMessages(route.namespace, locale)
      const response = await fetch(new URL(routePath, storefrontOrigin), {
        signal: AbortSignal.timeout(60_000),
      })
      assert.equal(response.status, 200, `${routePath} HTTP status`)

      const html = await response.text()
      const elements = collectServerRenderedElements(parse(html))
      const htmlElement = elements.find(element => element.tagName === 'html')
      assert.ok(htmlElement, `${routePath} html element exists`)
      const routeLocaleEntry = localeManifest.find(entry => (
        normalizePageMessageLocale(entry.code) === normalizePageMessageLocale(locale)
      ))
      const expectedHtmlLanguage = routeLocaleEntry?.language || routeLocaleEntry?.iso
      if (expectedHtmlLanguage) {
        assert.equal(readServerRenderedAttribute(htmlElement, 'lang'), expectedHtmlLanguage, `${routePath} html language`)
      }
      const titleElement = elements.find(element => element.tagName === 'title')
      assert.ok(titleElement, `${routePath} title exists`)
      const expectedTitle = String(readPageMessageValue(messages, route.titleKey)).replaceAll("{'|'}", '|')
      assert.ok(readServerRenderedText(titleElement).startsWith(expectedTitle), `${routePath} localized title`)

      const expectedDescription = String(readPageMessageValue(messages, route.descriptionKey))
      const descriptionElements = elements.filter(element => element.tagName === 'meta'
        && readServerRenderedAttribute(element, 'name') === 'description')
      assert.ok(descriptionElements.some(element => (
        readServerRenderedAttribute(element, 'content') === expectedDescription
      )), `${routePath} localized description`)

      const heading = elements.find(element => element.tagName === 'h1')
      assert.ok(heading, `${routePath} H1 exists`)
      assert.equal(
        readServerRenderedText(heading).trim(),
        String(readPageMessageValue(messages, route.headingKey)),
        `${routePath} localized H1`,
      )

      assert.equal(html.includes(`${route.namespace}.`), false, `${routePath} has no untranslated keys`)
      const canonical = elements.find(element => element.tagName === 'link'
        && readServerRenderedAttribute(element, 'rel') === 'canonical')
      assert.ok(canonical, `${routePath} canonical exists`)
      assert.equal(new URL(readServerRenderedAttribute(canonical, 'href')).pathname, routePath)

      const structuredData = elements
        .filter(element => element.tagName === 'script'
          && readServerRenderedAttribute(element, 'type') === 'application/ld+json')
        .flatMap(element => {
          const schema = JSON.parse(readServerRenderedText(element)) as Record<string, unknown>
          return Array.isArray(schema['@graph']) ? schema['@graph'] as Record<string, unknown>[] : [schema]
        })
      const articleOrApplication = structuredData.find(entity => entity['@type'] === route.structuredDataType)
      assert.ok(articleOrApplication, `${routePath} ${route.structuredDataType} structured data exists`)
      assert.equal(articleOrApplication.description, expectedDescription)

      const expectedContentLanguage = localeManifest.find(entry => entry.code.replace(/_/g, '-').toLowerCase() === resolvedLocale)?.iso
      if (expectedContentLanguage && 'inLanguage' in articleOrApplication) {
        assert.equal(articleOrApplication.inLanguage, expectedContentLanguage, `${routePath} content language`)
      }

      if (route.publishedLocalePolicy) {
        assertPublishedLocalePolicy(elements, routePath, locale, route.publishedLocalePolicy)
      }

      checkedRouteCount += 1
    }
  }

  return checkedRouteCount
}

const checkedLocaleLoaderCount = await checkGeneratedNamespaceLocaleLoaders()
const checkedRouteCount = await checkServerRenderedPageMessages()
console.log(`Page message namespace locale loader regression passed: ${checkedLocaleLoaderCount} JSON loaders and ${checkedRouteCount} localized SSR routes.`)

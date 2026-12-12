import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { parse, type DefaultTreeAdapterMap } from 'parse5'
import localeManifest from '../app/i18n/locales.manifest.ts'
import { createHomePurchasePathSection } from '../app/utils/homePurchasePath.ts'

const storefrontOrigin = process.env.HOMEPAGE_TRANSLATION_SSR_ORIGIN
  || 'http://127.0.0.1:20240'
const homepageMessagesDirectory = path.resolve(process.cwd(), 'app/i18n/page-messages/home')
const englishMessages = readHomepageMessages('en')

type ServerRenderedNode = DefaultTreeAdapterMap['node']
type ServerRenderedElement = DefaultTreeAdapterMap['element']

function readHomepageMessages(locale: string): Record<string, unknown> {
  const filePath = path.join(homepageMessagesDirectory, `${locale}.json`)
  return JSON.parse(fs.readFileSync(filePath, 'utf8')) as Record<string, unknown>
}

function flattenHomepageMessages(
  value: unknown,
  prefix = '',
  output = new Map<string, string>(),
): Map<string, string> {
  if (Array.isArray(value)) {
    value.forEach((child, index) => {
      flattenHomepageMessages(child, `${prefix}.${index}`, output)
    })
  } else if (value && typeof value === 'object') {
    for (const [key, child] of Object.entries(value)) {
      flattenHomepageMessages(child, prefix ? `${prefix}.${key}` : key, output)
    }
  } else if (typeof value === 'string') {
    output.set(prefix, value)
  }

  return output
}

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

function readHomepageMessage(messages: Record<string, unknown>, keyPath: string): string {
  const value = keyPath.split('.').reduce<unknown>((current, key) => {
    if (!current || typeof current !== 'object') return undefined
    return (current as Record<string, unknown>)[key]
  }, messages)

  assert.equal(typeof value, 'string', `home.${keyPath} is a string`)
  return value as string
}

function readPlaceholders(message: string): string[] {
  return [...message.matchAll(/\{[^{}]+\}/g)]
    .map(match => match[0])
    .sort((left, right) => left.localeCompare(right))
}

function assertCompleteHomepageTranslations(): void {
  const englishMessagesByKey = flattenHomepageMessages(englishMessages)

  assert.equal(localeManifest.length, 20, 'the storefront supports twenty locales')

  for (const locale of localeManifest) {
    const localeMessages = readHomepageMessages(locale.code)
    const localeMessagesByKey = flattenHomepageMessages(localeMessages)
    const localizedPurchasePath = createHomePurchasePathSection((key) => (
      localeMessagesByKey.get(key.replace(/^home\./, '')) || key
    ))
    const expectedPurchasePathMessages = [
      ['eyebrow', localizedPurchasePath.eyebrow],
      ['title', localizedPurchasePath.title],
      ['cards.fitGuide.title', localizedPurchasePath.cards[0]?.title],
      ['cards.fitGuide.description', localizedPurchasePath.cards[0]?.description],
      ['cards.fitGuide.action', localizedPurchasePath.cards[0]?.actionLabel],
      ['cards.contactSupport.title', localizedPurchasePath.cards[1]?.title],
      ['cards.contactSupport.description', localizedPurchasePath.cards[1]?.description],
      ['cards.contactSupport.action', localizedPurchasePath.cards[1]?.actionLabel],
      ['cards.quickBuy.title', localizedPurchasePath.cards[2]?.title],
      ['cards.quickBuy.description', localizedPurchasePath.cards[2]?.description],
      ['cards.quickBuy.actions.directSelect', localizedPurchasePath.cards[2]?.quickBuyActions?.[0]?.label],
      ['cards.quickBuy.actions.findBikeSpecs', localizedPurchasePath.cards[2]?.quickBuyActions?.[1]?.label],
    ] as const

    assert.equal(localizedPurchasePath.cards.length, 3, `${locale.code} retains three purchase path cards`)
    assert.equal(localizedPurchasePath.cards[0]?.kind, 'route', `${locale.code} keeps the guide route action`)
    assert.equal(localizedPurchasePath.cards[0]?.route, '/guides/wheelset-buyers')
    assert.equal(localizedPurchasePath.cards[1]?.kind, 'contact-service')
    assert.equal(localizedPurchasePath.cards[2]?.kind, 'quickbuy-options')

    for (const [key, message] of expectedPurchasePathMessages) {
      assert.ok(message, `${locale.code} home.purchasePath.${key} is a string`)
      assert.equal(
        message,
        readHomepageMessage(localeMessages, `purchasePath.${key}`),
        `${locale.code} purchase path uses its homepage translation for ${key}`,
      )
    }
  }
  const heroSource = fs.readFileSync(
    path.resolve(process.cwd(), 'app/components/home/HomeHero.vue'),
    'utf8',
  )
  const finalCtaSource = fs.readFileSync(
    path.resolve(process.cwd(), 'app/components/home/HomeFinalCta.vue'),
    'utf8',
  )

  assert.match(heroSource, /home\.hero\.cta\.findWheelset/)
  assert.match(heroSource, /home\.hero\.cta\.shopBestSellers/)
  assert.doesNotMatch(heroSource, /Find my wheelset|Shop best sellers/)
  assert.match(finalCtaSource, /home\.finalCta\.availableForWork/)
  assert.doesNotMatch(finalCtaSource, /Available for work/)

  const purchasePathSource = fs.readFileSync(
    path.resolve(process.cwd(), 'app/utils/homePurchasePath.ts'),
    'utf8',
  )
  const purchasePathComponentSource = fs.readFileSync(
    path.resolve(process.cwd(), 'app/components/home/HomePurchasePath.vue'),
    'utf8',
  )
  assert.match(purchasePathComponentSource, /createHomePurchasePathSection\(t\)/)
  assert.match(purchasePathSource, /home\.purchasePath\.cards\.fitGuide\.description/)
  assert.match(purchasePathSource, /home\.purchasePath\.cards\.contactSupport\.description/)
  assert.match(purchasePathSource, /home\.purchasePath\.cards\.quickBuy\.actions\.findBikeSpecs/)
  assert.doesNotMatch(purchasePathSource, /Not sure which wheelset fits|Need a fit check|Choose your QuickBuy path/)
}

async function assertLocalizedHomepageServerRendering(): Promise<number> {
  let checkedLocaleCount = 0

  for (const locale of localeManifest) {
    const routePath = locale.code === 'en' ? '/' : `/${locale.code}`
    const localizedMessages = readHomepageMessages(locale.code)
    const response = await fetch(new URL(routePath, storefrontOrigin), {
      signal: AbortSignal.timeout(60_000),
    })
    assert.equal(response.status, 200, `${routePath} returns HTTP 200`)

    const html = await response.text()
    const document = parse(html)
    const elements = collectServerRenderedElements(document)
    const renderedText = readServerRenderedText(document).replace(/\s+/g, ' ')
    const htmlElement = elements.find(element => element.tagName === 'html')
    assert.ok(htmlElement, `${routePath} includes an html element`)
    assert.equal(
      readServerRenderedAttribute(htmlElement, 'lang'),
      locale.language || locale.iso,
      `${routePath} declares its locale language`,
    )

    const titleElement = elements.find(element => element.tagName === 'title')
    assert.ok(titleElement, `${routePath} includes a title`)
    assert.ok(
      readServerRenderedText(titleElement).trim(),
      `${routePath} renders a page title from the locale-specific SEO settings`,
    )

    const descriptionElement = elements.find(element => element.tagName === 'meta'
      && readServerRenderedAttribute(element, 'name') === 'description')
    assert.ok(descriptionElement, `${routePath} includes a description`)
    assert.ok(
      readServerRenderedAttribute(descriptionElement, 'content').trim(),
      `${routePath} renders a description from the locale-specific SEO settings`,
    )

    const expectedHeading = readHomepageMessage(localizedMessages, 'hero.title')
    const renderedHeadings = elements
      .filter(element => element.tagName === 'h1')
      .map(element => readServerRenderedText(element).replace(/\s+/g, ' ').trim())
    assert.ok(renderedHeadings.includes(expectedHeading), `${routePath} renders its localized H1`)

    for (const key of ['hero.cta.findWheelset', 'hero.cta.shopBestSellers']) {
      const expectedCallToAction = readHomepageMessage(localizedMessages, key)
      assert.ok(renderedText.includes(expectedCallToAction), `${routePath} renders localized ${key}`)
    }

    for (const key of [
      'purchasePath.eyebrow',
      'purchasePath.title',
      'purchasePath.cards.fitGuide.title',
      'purchasePath.cards.fitGuide.description',
      'purchasePath.cards.fitGuide.action',
      'purchasePath.cards.contactSupport.title',
      'purchasePath.cards.contactSupport.description',
      'purchasePath.cards.contactSupport.action',
      'purchasePath.cards.quickBuy.title',
      'purchasePath.cards.quickBuy.description',
      'purchasePath.cards.quickBuy.actions.directSelect',
      'purchasePath.cards.quickBuy.actions.findBikeSpecs',
    ]) {
      const expectedPurchasePathCopy = readHomepageMessage(localizedMessages, key)
      assert.ok(renderedText.includes(expectedPurchasePathCopy), `${routePath} renders localized ${key}`)
    }

    const canonicalElement = elements.find(element => element.tagName === 'link'
      && readServerRenderedAttribute(element, 'rel') === 'canonical')
    assert.ok(canonicalElement, `${routePath} includes a canonical link`)
    assert.equal(
      new URL(readServerRenderedAttribute(canonicalElement, 'href')).pathname,
      routePath,
      `${routePath} retains its canonical path`,
    )

    checkedLocaleCount += 1
  }

  return checkedLocaleCount
}

assertCompleteHomepageTranslations()
const checkedLocaleCount = await assertLocalizedHomepageServerRendering()
console.log(`Homepage translation and SEO SSR regression passed for ${checkedLocaleCount} locales.`)

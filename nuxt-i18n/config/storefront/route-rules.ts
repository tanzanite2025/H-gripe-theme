import {
  storefrontHtmlCachePolicies,
  storefrontNoStorePagePaths,
  type StorefrontHtmlCachePolicy,
} from './html-cache-policies.js'
import { htmlRouteCacheStorageBase } from './html-cache-runtime.js'

type StorefrontRouteRule = {
  proxy?: string
  redirect?: string | {
    to: string
    statusCode: 301 | 308
  }
  headers?: Record<string, string>
  cache?: false | {
    base: string
    maxAge: number
    staleMaxAge: number
    swr: true
  }
}

type StorefrontRouteRules = Record<string, StorefrontRouteRule>

interface BuildStorefrontRouteRulesOptions {
  internalApiOrigin: string
  localeCodes: string[]
  defaultLocale: string
  htmlCacheEnabled?: boolean
}

const immutableAssetHeaders = {
  'cache-control': 'public, max-age=31536000, immutable',
}

const immutableFontHeaders = {
  ...immutableAssetHeaders,
  'access-control-allow-origin': '*',
}

const revalidatingFontStylesheetHeaders = {
  'cache-control': 'no-cache',
  'access-control-allow-origin': '*',
}

const noStoreHeaders = {
  'cache-control': 'no-store, max-age=0',
}

const immutableAssetRoutePatterns = [
  '/_nuxt/**',
  '/company/aboutus/**',
  '/company/globalpartners/**',
  '/media/company/ourstory/factory/**',
  '/media/company/ourstory/holepatterns/**',
  '/media/company/ourstory/ourstory/**',
  '/icons/**',
  '/images/**',
  '/testreport/**',
  '/twemoji/svg/**',
  '/whatsappmodel/**',
]

// Retired pages have no aliases or redirects and must stay out of sitemap,
// including when API route catalogs still carry their previous paths.
export const storefrontRetiredPagePaths: readonly string[] = [
  '/support/test-report',
  '/support/test-report/rim-test-report',
  '/support/test-report/wheelset-test-report',
  '/support/test-report/wheelset-assembly',
  '/support/test-report/tension',
  '/technology/test-report',
  '/technology/test-report/rim-test-report',
  '/technology/test-report/wheelset-test-report',
  '/technology/test-report/wheelset-assembly',
  '/technology/test-report/tension',
  '/guides/tireguides/schwalbe-tire-selector',
  '/guides/spokeguides/brand-wheelset-spoke-specs',
  '/guides/spokeguides/spoke-length-calculator',
  '/guides/wheelset-buyers/wheelset-spoke-lacing-topology-and-geometry-reference',
  '/guides/wheelset-spoke-lacing-topology-and-geometry-reference',
  '/resources/wheelset-spoke-lacing-topology-and-geometry-reference',
  '/guides/tireguides/tire-pressure',
  '/guides/tireguides/choose-inner-tube',
  '/guides/tireguides/tire-rim-width-compatibility',
  '/guides/tireguides/tire-size-markings',
  '/guides/wheelset-buyers/choose-freehub',
  '/guides/spokeguides',
  '/guides/spokeguides/stainless-steel-microstructural-dislocation-mechanics',
]

export const storefrontRedirects = [
  {
    from: '/guides/technical',
    to: '/guides',
    statusCode: 301,
  },
  {
    from: '/faq',
    to: '/support/faqs',
    statusCode: 301,
  },
] as const

const normalizePath = (path: string) => {
  if (path === '/') return '/'
  return `/${path.replace(/^\/+/, '')}`.replace(/\/+$/, '')
}

const localizedPaths = (path: string, localeCodes: string[], defaultLocale: string) => {
  const normalized = normalizePath(path)
  const paths = normalized === '/' ? [] : [normalized]

  for (const locale of localeCodes) {
    if (!locale || locale === defaultLocale) continue
    paths.push(`/${locale}${normalized === '/' ? '' : normalized}`)
  }

  return paths
}

const cacheRule = (policy: Pick<StorefrontHtmlCachePolicy, 'maxAge' | 'staleMaxAge'>) => ({
  cache: {
    base: htmlRouteCacheStorageBase,
    maxAge: policy.maxAge,
    staleMaxAge: policy.staleMaxAge,
    swr: true,
  },
} satisfies StorefrontRouteRule)

const addLocalizedRule = (
  routeRules: StorefrontRouteRules,
  paths: readonly string[],
  localeCodes: string[],
  defaultLocale: string,
  rule: StorefrontRouteRule,
) => {
  for (const path of paths) {
    for (const localizedPath of localizedPaths(path, localeCodes, defaultLocale)) {
      routeRules[localizedPath] = rule
    }
  }
}

const addLocalizedRedirect = (
  routeRules: StorefrontRouteRules,
  from: string,
  to: string,
  statusCode: 301 | 308,
  localeCodes: string[],
  defaultLocale: string,
) => {
  routeRules[normalizePath(from)] = {
    redirect: {
      to: normalizePath(to),
      statusCode,
    },
  }

  for (const locale of localeCodes) {
    if (!locale || locale === defaultLocale) continue
    routeRules[`/${locale}${normalizePath(from)}`] = {
      redirect: {
        to: `/${locale}${normalizePath(to)}`,
        statusCode,
      },
    }
  }
}

export const buildStorefrontRouteRules = ({
  internalApiOrigin,
  localeCodes,
  defaultLocale,
  htmlCacheEnabled = true,
}: BuildStorefrontRouteRulesOptions) => {
  const routeRules: StorefrontRouteRules = {
    '/r/**': {
      // Same-origin capture must preserve the backend's attribution cookie.
      proxy: `${internalApiOrigin.replace(/\/$/, '')}/r/**`,
      headers: noStoreHeaders,
    },
    '/api/**': {
      proxy: `${internalApiOrigin.replace(/\/$/, '')}/api/**`,
      headers: noStoreHeaders,
    },
    '/': {
      // "/" can redirect based on the i18n cookie. Do not cache that decision.
      headers: noStoreHeaders,
    },
    '/_internal/**': {
      headers: noStoreHeaders,
    },
  }

  for (const pattern of immutableAssetRoutePatterns) {
    routeRules[pattern] = {
      headers: immutableAssetHeaders,
    }
  }

  routeRules['/fonts/**'] = {
    headers: immutableFontHeaders,
  }

  // Stripe loads this stable path inside an iframe; its referenced font files are content-addressed.
  routeRules['/fonts/maple-ui.css'] = {
    headers: revalidatingFontStylesheetHeaders,
  }

  if (htmlCacheEnabled) {
    for (const policy of storefrontHtmlCachePolicies) {
      addLocalizedRule(routeRules, policy.paths, localeCodes, defaultLocale, cacheRule(policy))
    }
  }

  addLocalizedRule(routeRules, storefrontNoStorePagePaths, localeCodes, defaultLocale, {
    headers: noStoreHeaders,
  })

  // Retired guide paths inherit /guides/** otherwise. Disable route caching
  // explicitly so an older cached page cannot survive removal of its route.
  addLocalizedRule(routeRules, storefrontRetiredPagePaths, localeCodes, defaultLocale, {
    headers: noStoreHeaders,
    cache: false,
  })

  for (const redirect of storefrontRedirects) {
    addLocalizedRedirect(routeRules, redirect.from, redirect.to, redirect.statusCode, localeCodes, defaultLocale)
  }

  return routeRules
}

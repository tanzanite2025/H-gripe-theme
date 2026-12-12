import { computed, ref } from 'vue'
import { useNuxtApp } from '#imports'
import { fullyTranslatedStorefrontPageMessageNamespaces } from '../i18n/fullyTranslatedStorefrontPageMessageNamespaces'

type PageMessageValue = Record<string, unknown>
type PageMessageModule = { default?: unknown }
type PageMessageLoader = () => Promise<PageMessageModule>

type PageMessageNamespaceLocaleLoaders = Record<string, PageMessageLoader>
type PageMessageNamespaceLocaleLoaderModule = {
  default?: PageMessageNamespaceLocaleLoaders
}
type PageMessageNamespaceLocaleLoaderImporter = () => Promise<PageMessageNamespaceLocaleLoaderModule>

const pageMessageNamespaceLoaderModules = import.meta.glob(
  '../i18n/page-message-namespace-locale-loaders/*.ts',
) as Record<string, PageMessageNamespaceLocaleLoaderImporter>

const normalizeLocale = (locale: string): string => (
  locale.trim().replace(/_/g, '-').toLowerCase()
)

const pageMessageNamespaceLoaders = new Map<string, PageMessageNamespaceLocaleLoaderImporter>()

for (const [modulePath, importer] of Object.entries(pageMessageNamespaceLoaderModules)) {
  const match = modulePath.match(/(?:^|\/)page-message-namespace-locale-loaders\/([^/]+)\.ts$/)
  if (!match) continue

  const namespace = match[1]
  if (!namespace) continue
  pageMessageNamespaceLoaders.set(namespace, importer)
}

export const pageMessageNamespaces = [...pageMessageNamespaceLoaders.keys()]

const isPageMessageValue = (value: unknown): value is PageMessageValue => (
  value !== null && typeof value === 'object' && !Array.isArray(value)
)

const mergePageMessageValues = (
  base: PageMessageValue,
  override: PageMessageValue,
): PageMessageValue => {
  const merged: PageMessageValue = { ...base }

  for (const [key, value] of Object.entries(override)) {
    const baseValue = merged[key]
    if (isPageMessageValue(baseValue) && isPageMessageValue(value)) {
      merged[key] = mergePageMessageValues(baseValue, value)
    } else {
      merged[key] = value
    }
  }

  return merged
}

const loadedPageMessageNamespaceLoaders = new Map<string, Promise<PageMessageNamespaceLocaleLoaders>>()

const loadPageMessageNamespaceLoaders = async (
  namespace: string,
): Promise<PageMessageNamespaceLocaleLoaders> => {
  const existingLoad = loadedPageMessageNamespaceLoaders.get(namespace)
  if (existingLoad) return existingLoad

  const importer = pageMessageNamespaceLoaders.get(namespace)
  if (!importer) {
    throw new Error(`Page message namespace not found: ${namespace}`)
  }

  const load = importer().then((module) => {
    const localeLoaders = module.default
    if (!localeLoaders || typeof localeLoaders !== 'object') {
      throw new Error(`Page message locale loaders must be an object: ${namespace}`)
    }
    return localeLoaders
  })

  loadedPageMessageNamespaceLoaders.set(namespace, load)
  try {
    return await load
  } catch (cause) {
    loadedPageMessageNamespaceLoaders.delete(namespace)
    throw cause
  }
}

const resolveLocaleLoader = (
  namespaceLoaders: PageMessageNamespaceLocaleLoaders,
  locale: string,
) => {
  const normalizedLocale = normalizeLocale(locale)
  const baseLocale = normalizedLocale.split('-')[0] || normalizedLocale
  const candidates = [
    normalizedLocale,
    baseLocale,
  ]

  for (const candidate of candidates) {
    const loader = namespaceLoaders[candidate]
    if (loader) {
      return {
        loader,
        locale: candidate,
      }
    }
  }

  return null
}

export function usePageMessages(namespace: string) {
  const nuxtApp = useNuxtApp()
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref<Error | null>(null)
  const resolvedLocale = ref('')
  const loadedRequests = new Map<string, Promise<void>>()

  const loadPageMessages = async (requestedLocale: string): Promise<void> => {
    const locale = String(requestedLocale || 'en').trim() || 'en'
    const requestKey = `${namespace}:${normalizeLocale(locale)}`
    const existingRequest = loadedRequests.get(requestKey)
    if (existingRequest) {
      await existingRequest
      return
    }

    const request = (async () => {
      loading.value = true
      error.value = null

      try {
        const namespaceLoaders = await loadPageMessageNamespaceLoaders(namespace)
        const baseLoader = namespaceLoaders.en
        if (!baseLoader) {
          throw new Error(`English page message resource not found: ${namespace}/en`)
        }

        const resolvedOverride = resolveLocaleLoader(namespaceLoaders, locale)
        const useOnlyLocalizedMessages = resolvedOverride && fullyTranslatedStorefrontPageMessageNamespaces.has(namespace)
        const primaryLoader = useOnlyLocalizedMessages ? resolvedOverride.loader : baseLoader
        const overrideLoader = resolvedOverride?.loader
        const [baseModule, overrideModule] = await Promise.all([
          primaryLoader(),
          overrideLoader !== primaryLoader ? overrideLoader?.() : undefined,
        ])
        const baseMessage = baseModule.default ?? baseModule
        const rawOverrideMessage = overrideModule?.default ?? overrideModule

        if (!isPageMessageValue(baseMessage)) {
          throw new Error(`Page message resource must be an object: ${namespace}/${useOnlyLocalizedMessages ? resolvedOverride.locale : 'en'}`)
        }

        let overrideMessage: PageMessageValue | undefined
        if (overrideModule) {
          if (!isPageMessageValue(rawOverrideMessage)) {
            throw new Error(
              `Page message resource must be an object: ${namespace}/${resolvedOverride?.locale}`,
            )
          }
          overrideMessage = rawOverrideMessage
        }

        const message = overrideMessage
          ? mergePageMessageValues(baseMessage, overrideMessage)
          : baseMessage
        nuxtApp.$i18n.mergeLocaleMessage(locale, {
          [namespace]: message,
        })
        resolvedLocale.value = resolvedOverride?.locale || 'en'
        loaded.value = true
      } catch (cause) {
        error.value = cause instanceof Error ? cause : new Error(String(cause))
        throw error.value
      } finally {
        loading.value = false
      }
    })()

    loadedRequests.set(requestKey, request)
    try {
      await request
    } catch (cause) {
      loadedRequests.delete(requestKey)
      throw cause
    }
  }

  return {
    isLoading: computed(() => loading.value),
    isLoaded: computed(() => loaded.value),
    error: computed(() => error.value),
    resolvedLocale: computed(() => resolvedLocale.value),
    loadPageMessages,
  }
}

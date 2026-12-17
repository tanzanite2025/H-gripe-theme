import { computed, onMounted, watch } from 'vue'
import { useAsyncData, useI18n, useState } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'

export interface StorefrontAnnouncementCard {
  id: string
  title?: string
  titleKey?: string
  description?: string
  descriptionKey?: string
  linkTo?: string
  linkLabel?: string
  linkLabelKey?: string
  showRegistrationButton?: boolean
}

interface StorefrontAnnouncementApiRecord {
  id?: unknown
  title?: unknown
  description?: unknown
  linkTo?: unknown
  linkLabel?: unknown
  enabled?: unknown
  showRegistrationButton?: unknown
}

interface StorefrontAnnouncementSettingsResponse {
  locale?: string
  settings?: Array<{ key?: string; value?: string }>
}

const defaultStorefrontAnnouncementCards: readonly StorefrontAnnouncementCard[] = [
  {
    id: 'membership-benefits-v1',
    titleKey: 'dockMenu.announcementTitle',
    descriptionKey: 'dockMenu.announcementDescription',
    linkTo: '/resources/membershipandpoints',
    linkLabelKey: 'dockMenu.viewMembershipBenefits',
    showRegistrationButton: true,
  },
]

const storefrontAnnouncementReadStorageKey = 'storefront-announcement-read-ids'
const storefrontLegacyAnnouncementReadStorageKey = 'storefront-announcement-read-id'

const parseStorefrontAnnouncementRecords = (value: unknown): StorefrontAnnouncementCard[] => {
  if (!Array.isArray(value)) return []

  return value.flatMap((record: StorefrontAnnouncementApiRecord) => {
    const id = String(record?.id || '').trim()
    const title = String(record?.title || '').trim()
    const description = String(record?.description || '').trim()
    if (!id || !title || !description || record.enabled === false) return []

    const linkTo = String(record.linkTo || '').trim()
    if (linkTo && !isValidStorefrontAnnouncementLink(linkTo)) return []

    return [{
      id,
      title,
      description,
      linkTo,
      linkLabel: String(record.linkLabel || '').trim(),
      showRegistrationButton: record.showRegistrationButton === true,
    }]
  })
}

const isValidStorefrontAnnouncementLink = (value: string) => {
  if (value.startsWith('/') && !value.startsWith('//')) return true
  try {
    return ['http:', 'https:'].includes(new URL(value).protocol)
  } catch {
    return false
  }
}

export async function loadStorefrontAnnouncementSettings() {
  const { locale } = useI18n()
  const { request } = useApiRequest()
  const announcementCards = useState<StorefrontAnnouncementCard[]>(
    'storefront-announcement-cards',
    () => [...defaultStorefrontAnnouncementCards],
  )
  const hasConfiguredAnnouncements = useState(
    'storefront-announcements-configured',
    () => false,
  )

  const { data: response } = await useAsyncData<StorefrontAnnouncementSettingsResponse | null>(
    computed(() => `storefront-announcements-${locale.value}`),
    async () => {
      try {
        const settingsResponse = await request<Omit<StorefrontAnnouncementSettingsResponse, 'locale'>>(
          '/settings/group/announcements',
          { params: { locale: locale.value } },
          'Failed to load storefront announcements',
        )
        return { ...settingsResponse, locale: locale.value }
      } catch (error) {
        console.warn('Failed to load storefront announcements:', error)
        return null
      }
    },
    { default: () => null },
  )

  watch(response, (settingsResponse) => {
    if (settingsResponse?.locale && settingsResponse.locale !== locale.value) return
    const announcementSetting = settingsResponse?.settings?.find(
      setting => setting.key === 'storefront_announcements',
    )
    if (!announcementSetting) {
      hasConfiguredAnnouncements.value = false
      announcementCards.value = [...defaultStorefrontAnnouncementCards]
      return
    }

    try {
      const parsedAnnouncements: unknown = JSON.parse(announcementSetting.value || '[]')
      announcementCards.value = parseStorefrontAnnouncementRecords(parsedAnnouncements)
      hasConfiguredAnnouncements.value = true
    } catch (error) {
      console.warn('Failed to parse storefront announcements:', error)
      hasConfiguredAnnouncements.value = false
      announcementCards.value = [...defaultStorefrontAnnouncementCards]
    }
  }, { immediate: true })

  watch(locale, () => {
    hasConfiguredAnnouncements.value = false
    announcementCards.value = [...defaultStorefrontAnnouncementCards]
  })

  return { announcementCards, hasConfiguredAnnouncements }
}

export function useStorefrontAnnouncementReadAndDialogState() {
  const isAnnouncementDialogOpen = useState(
    'storefront-announcement-dialog-open',
    () => false,
  )
  const isRegistrationDialogOpen = useState(
    'storefront-registration-dialog-open',
    () => false,
  )
  const readAnnouncementIds = useState<string[]>(
    'storefront-announcement-read-ids',
    () => [],
  )
  const { announcementCards, hasConfiguredAnnouncements } = loadAnnouncementState()
  const visibleAnnouncementCards = computed(() => (
    hasConfiguredAnnouncements.value
      ? announcementCards.value
      : [...defaultStorefrontAnnouncementCards]
  ))
  const unreadAnnouncementCount = computed(() => visibleAnnouncementCards.value.filter(
    announcement => !readAnnouncementIds.value.includes(announcement.id),
  ).length)
  const hasUnreadAnnouncement = computed(
    () => unreadAnnouncementCount.value > 0,
  )

  onMounted(() => {
    try {
      const storedReadAnnouncementIds = window.localStorage.getItem(
        storefrontAnnouncementReadStorageKey,
      )
      const legacyReadAnnouncementId = window.localStorage.getItem(
        storefrontLegacyAnnouncementReadStorageKey,
      )
      const parsedReadAnnouncementIds: unknown = storedReadAnnouncementIds
        ? JSON.parse(storedReadAnnouncementIds)
        : []
      const parsedReadIds = Array.isArray(parsedReadAnnouncementIds)
        ? parsedReadAnnouncementIds.filter((announcementId): announcementId is string => (
          typeof announcementId === 'string'
        ))
        : []
      readAnnouncementIds.value = parsedReadIds.length
        ? parsedReadIds
        : legacyReadAnnouncementId === 'membership-benefits-v1'
          ? [legacyReadAnnouncementId]
          : []
    } catch {
      readAnnouncementIds.value = []
    }
  })

  const openAnnouncementDialog = () => {
    isAnnouncementDialogOpen.value = true
  }

  const closeAnnouncementDialog = () => {
    isAnnouncementDialogOpen.value = false
  }

  const openRegistrationDialog = () => {
    closeAnnouncementDialog()
    isRegistrationDialogOpen.value = true
  }

  const isAnnouncementRead = (announcementId: string) => (
    readAnnouncementIds.value.includes(announcementId)
  )

  const markAnnouncementAsRead = (announcementId: string) => {
    if (
      isAnnouncementRead(announcementId)
      || !visibleAnnouncementCards.value.some(announcement => announcement.id === announcementId)
    ) {
      return
    }

    readAnnouncementIds.value = [...readAnnouncementIds.value, announcementId]
    try {
      window.localStorage.setItem(
        storefrontAnnouncementReadStorageKey,
        JSON.stringify(readAnnouncementIds.value),
      )
    } catch {
      // Keep the announcement marked read for this page session.
    }
  }

  return {
    storefrontAnnouncementCards: visibleAnnouncementCards,
    isAnnouncementDialogOpen,
    isRegistrationDialogOpen,
    hasUnreadAnnouncement,
    unreadAnnouncementCount,
    isAnnouncementRead,
    openAnnouncementDialog,
    openRegistrationDialog,
    closeAnnouncementDialog,
    markAnnouncementAsRead,
  }
}

const loadAnnouncementState = () => {
  const announcementCards = useState<StorefrontAnnouncementCard[]>(
    'storefront-announcement-cards',
    () => [...defaultStorefrontAnnouncementCards],
  )
  const hasConfiguredAnnouncements = useState(
    'storefront-announcements-configured',
    () => false,
  )
  return { announcementCards, hasConfiguredAnnouncements }
}

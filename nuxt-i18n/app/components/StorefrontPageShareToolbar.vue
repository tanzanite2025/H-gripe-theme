<template>
  <section class="storefront-page-share-toolbar" :aria-label="shareLabel">
    <div class="storefront-page-share-toolbar__targets" role="group" :aria-label="shareLabel">
      <button
        v-for="target in shareTargets"
        :key="target.id"
        type="button"
        class="storefront-page-share-toolbar__target tz-pill-button-standard-size"
        :class="`storefront-page-share-toolbar__target--${target.id}`"
        :aria-label="`${shareLabel}: ${target.label}`"
        :title="`${shareLabel}: ${target.label}`"
        @click="handleShareTarget(target.id)"
      >
        <img
          v-if="target.iconSrc"
          :src="target.iconSrc"
          alt=""
          class="storefront-page-share-toolbar__target-icon"
          aria-hidden="true"
          width="28"
          height="28"
          decoding="async"
        />
        <Icon
          v-if="target.iconName"
          :name="target.iconName"
          class="storefront-page-share-toolbar__target-icon"
          aria-hidden="true"
        />
        <span>{{ target.label }}</span>
      </button>
    </div>

    <label v-if="showManualCopyFallback" class="storefront-page-share-toolbar__manual-link">
      <span>{{ props.manualCopyLabel?.trim() || t('common.embeddedBrowserCompatibility.linkLabel', 'Current page link') }}</span>
      <input
        v-if="!props.copyContent"
        :value="shareUrl"
        type="text"
        readonly
        @focus="($event.target as HTMLInputElement).select()"
      />
      <textarea
        v-else
        :value="shareCopyValue"
        rows="5"
        readonly
        @focus="($event.target as HTMLTextAreaElement).select()"
      />
    </label>

    <p v-if="statusMessage" class="storefront-page-share-toolbar__status" role="status">
      {{ statusMessage }}
    </p>
    <p
      v-else
      class="storefront-page-share-toolbar__status storefront-page-share-toolbar__status--reserved"
      aria-hidden="true"
    >
      {{ copiedLabel }}
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from '#imports'
import { useStorefrontSeoLinks } from '~/composables/seo/useStorefrontSeoLinks'
import {
  buildStorefrontSocialPlatformShareUrl,
  type StorefrontSocialSharePlatform,
} from '~/utils/storefrontSocialPlatformShareUrl'

type SocialSharePlatform = StorefrontSocialSharePlatform
type ShareTargetId = SocialSharePlatform | 'copy'

interface ShareTarget {
  id: ShareTargetId
  label: string
  iconName?: string
  iconSrc?: string
}

const props = defineProps<{
  title?: string
  description?: string
  platformShareText?: string
  url?: string
  label?: string
  platforms?: SocialSharePlatform[]
  copyContent?: boolean
  copyActionLabel?: string
  copySuccessLabel?: string
  copyFailureLabel?: string
  manualCopyLabel?: string
}>()

const { t } = useI18n()
const { canonicalUrl } = useStorefrontSeoLinks()
const showManualCopyFallback = ref(false)
const statusMessage = ref('')

const shareLabel = computed(() => props.label?.trim() || t('common.share', 'Share'))
const shareIconSrc = (name: string) => `/icons/social-share/${name}.svg`
const copyLinkLabel = computed(() => props.copyActionLabel?.trim() || t('common.embeddedBrowserCompatibility.copyLink', 'Copy link'))
const copiedLabel = computed(() => props.copySuccessLabel?.trim() || t('common.embeddedBrowserCompatibility.copied', 'Link copied'))
const copyFailedLabel = computed(() => props.copyFailureLabel?.trim() || t(
  'common.embeddedBrowserCompatibility.copyFailed',
  'Could not copy the link. Please copy it manually.',
))
const shareUrl = computed(() => props.url?.trim() || canonicalUrl.value)
const shareCopyValue = computed(() => props.copyContent
  ? [props.title?.trim(), props.description?.trim(), shareUrl.value].filter(Boolean).join('\n\n')
  : shareUrl.value)
const platformTargets: ShareTarget[] = [
  { id: 'facebook', label: 'Facebook', iconSrc: shareIconSrc('facebook') },
  { id: 'x', label: 'X', iconSrc: shareIconSrc('x') },
  { id: 'whatsapp', label: 'WhatsApp', iconSrc: shareIconSrc('whatsapp') },
  { id: 'linkedin', label: 'LinkedIn', iconSrc: shareIconSrc('linkedin') },
  { id: 'reddit', label: 'Reddit', iconSrc: shareIconSrc('reddit') },
]
const shareTargets = computed<ShareTarget[]>(() => [
  ...platformTargets.filter(target => !props.platforms || props.platforms.includes(target.id as SocialSharePlatform)),
  { id: 'copy', label: copyLinkLabel.value, iconName: 'lucide:copy' },
])

const clearShareStatus = () => {
  statusMessage.value = ''
  showManualCopyFallback.value = false
}

const openShareWindow = (targetId: SocialSharePlatform) => {
  const documentPageTitle = typeof document === 'undefined'
    ? ''
    : document.querySelector('main h1')?.textContent?.trim() || document.title.trim()
  const documentPageDescription = typeof document === 'undefined'
    ? ''
    : document.querySelector<HTMLMetaElement>('meta[name="description"]')?.content.trim() || ''
  const targetUrl = buildStorefrontSocialPlatformShareUrl(targetId, {
    url: shareUrl.value,
    title: props.title?.trim() || documentPageTitle,
    description: props.description?.trim() || documentPageDescription,
    shareText: props.platformShareText?.trim(),
  })
  window.open(targetUrl, '_blank', 'noopener,noreferrer')
}

const copyShareContent = async () => {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(shareCopyValue.value)
    } else {
      const textarea = document.createElement('textarea')
      textarea.value = shareCopyValue.value
      textarea.readOnly = true
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      try {
        document.body.appendChild(textarea)
        textarea.select()
        const copied = document.execCommand('copy')
        if (!copied) throw new Error('Clipboard copy was rejected')
      } finally {
        textarea.remove()
      }
    }
    statusMessage.value = copiedLabel.value
    showManualCopyFallback.value = false
  } catch {
    statusMessage.value = copyFailedLabel.value
    showManualCopyFallback.value = true
  }
}

const handleShareTarget = async (targetId: ShareTargetId) => {
  clearShareStatus()
  if (!shareUrl.value) {
    statusMessage.value = copyFailedLabel.value
    return
  }
  if (targetId === 'copy') {
    await copyShareContent()
    return
  }
  openShareWindow(targetId)
}
</script>

<style scoped>
.storefront-page-share-toolbar {
  display: flex;
  width: 100%;
  flex-direction: column;
  align-items: center;
  gap: 0.6rem;
  color: var(--tz-text-primary, #202b34);
}

.storefront-page-share-toolbar__targets {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 0.55rem;
}

.storefront-page-share-toolbar__target {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  border: 1px solid var(--tz-border-subtle, rgba(20, 32, 43, 0.16));
  border-radius: 999px;
  background: var(--tz-card-surface, #fff);
  padding-inline: 0.65rem;
  color: var(--tz-text-primary, #202b34);
  font-family: inherit;
  font-size: 0.875rem;
  font-weight: 650;
  text-align: left;
  cursor: pointer;
  box-shadow: 0 2px 8px rgba(20, 32, 43, 0.08);
  transition: transform 160ms ease, border-color 160ms ease, box-shadow 160ms ease;
}

.storefront-page-share-toolbar__target:hover,
.storefront-page-share-toolbar__target:focus-visible {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: 2px;
  border-color: var(--tz-site-accent, #059669);
  box-shadow: 0 5px 14px rgba(20, 32, 43, 0.14);
  transform: translateY(-1px);
}

.storefront-page-share-toolbar__target-icon {
  display: block;
  width: 1.125rem;
  height: 1.125rem;
  flex: 0 0 auto;
  object-fit: contain;
}

.storefront-page-share-toolbar__status {
  margin: 0;
  padding: 0.4rem 0.65rem 0.25rem;
  color: var(--tz-text-secondary, #60717d);
  font-size: 0.75rem;
}

.storefront-page-share-toolbar__status--reserved {
  display: none;
  visibility: hidden;
}

.storefront-page-share-toolbar__manual-link {
  display: grid;
  gap: 0.35rem;
  padding: 0.45rem 0.65rem 0.3rem;
  color: var(--tz-text-secondary, #60717d);
  font-size: 0.75rem;
}

.storefront-page-share-toolbar__manual-link input,
.storefront-page-share-toolbar__manual-link textarea {
  width: 100%;
  min-width: 0;
  border: 1px solid var(--tz-border-subtle, rgba(20, 32, 43, 0.14));
  border-radius: 0.45rem;
  background: var(--tz-surface-page, #fff);
  padding: 0.45rem;
  color: var(--tz-text-primary, #202b34);
  font-size: 0.75rem;
}

.storefront-page-share-toolbar__manual-link textarea {
  resize: vertical;
  line-height: 1.45;
}

@media (max-width: 639px) {
  .storefront-page-share-toolbar__status--reserved {
    display: block;
  }
}

@media (prefers-reduced-motion: reduce) {
  .storefront-page-share-toolbar__target {
    transition: none;
  }
}
</style>

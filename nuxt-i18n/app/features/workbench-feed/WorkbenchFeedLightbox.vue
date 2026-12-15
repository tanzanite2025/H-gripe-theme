<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="workbench-feed-lightbox"
      data-mobile-page-scroll-lock="true"
      role="dialog"
      aria-modal="true"
      :aria-label="t('workbenchFeed.lightbox.label')"
    >
      <button type="button" class="workbench-feed-lightbox__backdrop" :aria-label="t('workbenchFeed.lightbox.close')" @click="$emit('close')"></button>
      <div class="workbench-feed-lightbox__panel">
        <button type="button" class="tz-global-close-btn workbench-feed-lightbox__close" :aria-label="t('workbenchFeed.lightbox.close')" :title="t('workbenchFeed.lightbox.close')" @click="$emit('close')">
          <Icon name="lucide:x" aria-hidden="true" />
        </button>
        <button v-if="media.length > 1" type="button" class="workbench-feed-lightbox__nav workbench-feed-lightbox__nav--prev" :aria-label="t('workbenchFeed.lightbox.previousPhoto')" :title="t('workbenchFeed.lightbox.previousPhoto')" @click="$emit('previous')">
          <Icon name="lucide:chevron-left" aria-hidden="true" />
        </button>
        <StorefrontImage v-if="activeMedia" :src="activeMedia.file_path" :alt="activeMedia.caption || t('workbenchFeed.entry.workshopPhoto')" preset="gallery" loading="eager" class="workbench-feed-lightbox__image" />
        <button v-if="media.length > 1" type="button" class="workbench-feed-lightbox__nav workbench-feed-lightbox__nav--next" :aria-label="t('workbenchFeed.lightbox.nextPhoto')" :title="t('workbenchFeed.lightbox.nextPhoto')" @click="$emit('next')">
          <Icon name="lucide:chevron-right" aria-hidden="true" />
        </button>
        <p v-if="activeMedia?.caption" class="workbench-feed-lightbox__caption">{{ activeMedia.caption }}</p>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import type { WorkbenchFeedMedia } from './types'

const props = defineProps<{
  open: boolean
  media: WorkbenchFeedMedia[]
  activeMedia: WorkbenchFeedMedia | null
}>()

const emit = defineEmits<{
  (event: 'close'): void
  (event: 'previous'): void
  (event: 'next'): void
}>()

const { t } = useI18n()

useVisibleOverlayBackRegistration('workbench-feed-lightbox', () => props.open, () => emit('close'))
</script>

<style scoped>
.workbench-feed-lightbox { position: fixed; inset: 0; z-index: 12000; display: grid; place-items: center; padding: 1rem; }
.workbench-feed-lightbox__backdrop { position: absolute; inset: 0; border: 0; background: rgb(2 6 23 / 82%); }
.workbench-feed-lightbox__panel { position: relative; z-index: 1; display: grid; width: min(92vw, 1000px); max-height: 92vh; place-items: center; }
.workbench-feed-lightbox__image { display: block; width: auto; max-width: 100%; max-height: 82vh; object-fit: contain; }
.workbench-feed-lightbox__close, .workbench-feed-lightbox__nav { position: absolute; z-index: 2; }
.workbench-feed-lightbox__close { top: -3rem; right: 0; }
.workbench-feed-lightbox__nav { top: 50%; transform: translateY(-50%); }
.workbench-feed-lightbox__nav--prev { left: .75rem; }
.workbench-feed-lightbox__nav--next { right: .75rem; }
.workbench-feed-lightbox__caption { margin: .75rem 0 0; color: #fff; font-size: max(14px, .8rem); text-align: center; }
@media (max-width: 767px) {
  .workbench-feed-lightbox__nav {
    width: var(--tz-mobile-directional-arrow-button-size);
    height: var(--tz-mobile-directional-arrow-button-size);
  }
  .workbench-feed-lightbox__nav--prev {
    left: 1rem;
  }
  .workbench-feed-lightbox__nav--next {
    right: 1rem;
  }
}
</style>

<template>
  <figure
    v-bind="$attrs"
    class="guide-image"
    :class="{ 'guide-image--clickable': props.zoomOnClick }"
    @click="handleClick"
    :tabindex="props.zoomOnClick ? 0 : -1"
    :role="props.zoomOnClick ? 'button' : undefined"
  >
    <div
      class="guide-image__frame"
      :class="{ 'guide-image__frame--custom-ratio': props.aspectRatio }"
      :style="frameStyle"
    >
      <StorefrontImage
        :src="props.src"
        :alt="props.alt || ''"
        class="guide-image__img"
        preset="content"
      />
    </div>
    <figcaption
      v-if="props.caption"
      class="guide-image__caption"
    >
      {{ props.caption }}
    </figcaption>
  </figure>

  <Teleport to="body" v-if="props.zoomOnClick && isOpen">
    <div class="guide-image__overlay" data-mobile-page-scroll-lock="true" @click.self="close">
      <button type="button" class="tz-global-close-btn guide-image__close" @click="close">
        <Icon name="lucide:x" aria-hidden="true" />
      </button>
      <StorefrontImage
        :src="props.src"
        :alt="props.alt || ''"
        class="guide-image__overlay-img"
        preset="gallery"
        loading="eager"
      />
    </div>
  </Teleport>
</template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'

defineOptions({
  inheritAttrs: false,
})

interface Props {
  src: string
  alt?: string
  zoomOnClick?: boolean
  caption?: string
  aspectRatio?: string
}

const props = withDefaults(defineProps<Props>(), {
  zoomOnClick: false,
})

const frameStyle = computed<Record<string, string> | undefined>(() => (
  props.aspectRatio
    ? { '--guide-image-aspect-ratio': props.aspectRatio }
    : undefined
))

onMounted(() => {
  if (!props.alt) {
    // eslint-disable-next-line no-console
    console.warn('[GuideImage] Missing alt text for image with src:', props.src)
  }
})

const isOpen = ref(false)

const handleClick = () => {
  if (!props.zoomOnClick) return
  isOpen.value = true
}

const close = () => {
  isOpen.value = false
}

useVisibleOverlayBackRegistration('guide-image-lightbox', () => props.zoomOnClick && isOpen.value, close)
</script>

<style scoped>
.guide-image {
  margin: 0;
}

.guide-image__frame {
  position: relative;
  width: 100%;
  padding-top: 56.25%; /* 16:9 aspect ratio */
}

.guide-image__frame--custom-ratio {
  padding-top: 0;
  aspect-ratio: var(--guide-image-aspect-ratio);
}

.guide-image__img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  border-radius: 0.5rem;
  border: none;
  box-shadow: 2px 2px 4px rgba(0, 0, 0, 0.9);
  object-fit: contain;
}

.guide-image--clickable {
  cursor: zoom-in;
}

.guide-image__overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.85);
  display: flex;
  align-items: center;
  justify-content: center;
  padding:
    var(--tz-safe-area-top, 0px)
    var(--tz-safe-area-right, 0px)
    var(--tz-safe-area-bottom, 0px)
    var(--tz-safe-area-left, 0px);
  z-index: 2000;
}

.guide-image__overlay-img {
  max-width: 90vw;
  max-height: min(90vh, var(--tz-mobile-safe-viewport-height, 90vh));
  object-fit: contain;
  border-radius: 0.75rem;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 1);
}

.guide-image__close {
  position: absolute;
  top: max(1rem, calc(1rem + var(--tz-safe-area-top, 0px)));
  right: max(1rem, calc(1rem + var(--tz-safe-area-right, 0px)));
}

.guide-image__caption {
  margin-top: 0.35rem;
  font-size: 14px;
  line-height: 1.4;
  color: var(--tz-text-secondary);
}
</style>

<template>
  <section
    v-if="areTestReportMessagesReady && areMediaMessagesReady"
    :id="usePageAnchor ? testDefinition.sectionId : testReportInstanceId"
    ref="testReportSectionElement"
    class="test-report-media-layout"
    :class="{ 'test-report-media-layout--dialog': presentation === 'dialog' }"
    :data-test-report-id="testDefinition.sectionId"
    :aria-labelledby="`${testReportInstanceId}-heading`"
  >
    <header class="test-report-media-layout__header">
      <component :is="headingTag" :id="`${testReportInstanceId}-heading`" class="test-report-media-layout__title">
        {{ testTitle }}
      </component>
      <div class="test-report-media-layout__header-actions">
        <span v-if="testDefinition.hasStandard" class="test-report-media-layout__standard">
          <Icon name="lucide:book-open" aria-hidden="true" />
          {{ t(`${testMessagePrefix}.standard`) }}
        </span>
        <slot name="header-actions" />
      </div>
    </header>

    <div class="test-report-media-layout__layout">
      <div class="test-report-media-layout__description">
        <div class="test-report-media-layout__purpose">
          <component :is="subheadingTag" class="test-report-media-layout__subheading">
            {{ t(`${messageNamespace}.labels.purpose`) }}
          </component>
          <p>{{ t(`${testMessagePrefix}.purpose`) }}</p>
        </div>

        <div class="test-report-media-layout__description-group">
          <component :is="subheadingTag" class="test-report-media-layout__subheading">
            {{ t(`${messageNamespace}.labels.testMethod`) }}
          </component>
          <ol class="test-report-media-layout__methods">
            <li v-for="methodIndex in testDefinition.methodCount" :key="methodIndex">
              {{ t(`${testMessagePrefix}.method.${methodIndex - 1}`) }}
            </li>
          </ol>
        </div>

        <div class="test-report-media-layout__description-group">
          <component :is="subheadingTag" class="test-report-media-layout__subheading">
            {{ t(`${messageNamespace}.labels.evaluationCriteria`) }}
          </component>
          <ul class="test-report-media-layout__criteria">
            <li v-for="criterionIndex in testDefinition.criteriaCount" :key="criterionIndex">
              {{ t(`${testMessagePrefix}.criteria.${criterionIndex - 1}`) }}
            </li>
          </ul>
        </div>
      </div>

      <div class="test-report-media-layout__media">
        <div
          ref="testReportMediaRail"
          class="test-report-media-layout__media-rail"
          @scroll.passive="updateActiveTestReportMediaSlideFromScroll"
        >
          <figure
            :id="`${testReportInstanceId}-video`"
            class="test-report-media-layout__media-item"
            data-test-report-media-slide
            :inert="isTestReportMediaMounted && !isWideTestReportLayout && activeTestReportMediaSlideIndex !== 0"
          >
            <component :is="subheadingTag" class="test-report-media-layout__subheading">
              {{ t(mediaMessage('videoTitle'), { test: testTitle }) }}
            </component>
            <div class="test-report-media-layout__video-frame">
              <video
                v-if="mediaConfiguration.videoSourcePath"
                ref="testReportVideo"
                :src="mediaConfiguration.videoSourcePath"
                :poster="mediaConfiguration.videoPosterPath || undefined"
                :aria-label="t(mediaMessage('videoTitle'), { test: testTitle })"
                controls
                playsinline
                preload="none"
              />
              <div v-else class="test-report-media-layout__placeholder">
                <Icon name="lucide:video" class="test-report-media-layout__placeholder-icon" aria-hidden="true" />
                <span class="test-report-media-layout__placeholder-status">{{ t(mediaMessage('videoPending')) }}</span>
              </div>
            </div>
            <figcaption v-if="te(`${testMessagePrefix}.media.videoCaption`)">
              {{ t(`${testMessagePrefix}.media.videoCaption`) }}
            </figcaption>
          </figure>

          <figure
            :id="`${testReportInstanceId}-photos`"
            class="test-report-media-layout__media-item"
            data-test-report-media-slide
            :inert="isTestReportMediaMounted && !isWideTestReportLayout && activeTestReportMediaSlideIndex !== 1"
          >
            <component :is="subheadingTag" class="test-report-media-layout__subheading">
              {{ t(mediaMessage('photoTitle'), { test: testTitle }) }}
            </component>
            <div class="test-report-media-layout__photo-grid">
              <div
                v-for="(photoSourcePath, photoIndex) in mediaConfiguration.photoSourcePaths"
                :key="photoIndex"
                class="test-report-media-layout__photo-frame"
              >
                <StorefrontImage
                  v-if="photoSourcePath"
                  :src="photoSourcePath"
                  :alt="t(mediaMessage('photoAlt'), { test: testTitle, number: photoIndex + 1 })"
                  preset="content"
                  sizes="50vw lg:16vw"
                />
                <div v-else class="test-report-media-layout__placeholder test-report-media-layout__placeholder--photo">
                  <Icon name="lucide:image" class="test-report-media-layout__placeholder-icon" aria-hidden="true" />
                  <span class="test-report-media-layout__placeholder-status">
                    {{ t(mediaMessage('photoPending'), { number: photoIndex + 1 }) }}
                  </span>
                </div>
              </div>
            </div>
            <figcaption v-if="te(`${testMessagePrefix}.media.photoCaption`)">
              {{ t(`${testMessagePrefix}.media.photoCaption`) }}
            </figcaption>
          </figure>
        </div>

        <div
          class="tz-carousel-pagination test-report-media-layout__pagination"
          role="group"
          :aria-label="t(mediaMessage('paginationLabel'), { test: testTitle })"
          @keydown="handleTestReportMediaPaginationKeydown"
        >
          <button
            v-for="(mediaSlide, mediaSlideIndex) in testReportMediaSlides"
            :key="mediaSlide.panelId"
            type="button"
            class="tz-carousel-pagination__dot"
            :class="{ 'is-active': activeTestReportMediaSlideIndex === mediaSlideIndex }"
            :aria-label="t(mediaSlide.titleKey, { test: testTitle })"
            :aria-controls="mediaSlide.panelId"
            :aria-pressed="activeTestReportMediaSlideIndex === mediaSlideIndex"
            @click="scrollToTestReportMediaSlide(mediaSlideIndex)"
          />
        </div>
      </div>
    </div>
  </section>
  <TestReportContentLoadingAndRetryStatus
    v-else
    :failed="Boolean(testReportMessageLoadingError || mediaMessageLoadingError)"
    @retry="retryLoadingTestReportDescriptionAndMediaMessages"
  />
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useResizeObserver } from '@vueuse/core'
import { useI18n } from '#imports'
import StorefrontImage from '~/components/StorefrontImage.vue'
import TestReportContentLoadingAndRetryStatus from '~/components/technology/test-reports/TestReportContentLoadingAndRetryStatus.vue'
import type { TestReportBlockPresentationProps } from '~/types/testReportBlock'
import type { TestReportDescriptionVideoAndFourPhotoGridLayoutTestDefinition } from '~/types/testReportDescriptionVideoAndFourPhotoGridLayout'
import { useIndependentTestReportMessages } from '~/composables/useIndependentTestReportMessages'

const {
  headingTag = 'h2',
  usePageAnchor = false,
  presentation = 'standalone',
  messageNamespace = 'testReportRim',
  testDefinition,
} = defineProps<TestReportBlockPresentationProps & {
  messageNamespace?: string
  testDefinition: TestReportDescriptionVideoAndFourPhotoGridLayoutTestDefinition
}>()

const { t, te } = useI18n()
const { areTestReportMessagesReady, testReportMessageLoadingError, retryLoadingTestReportMessages } = useIndependentTestReportMessages(() => messageNamespace)
const {
  areTestReportMessagesReady: areMediaMessagesReady,
  testReportMessageLoadingError: mediaMessageLoadingError,
  retryLoadingTestReportMessages: retryLoadingMediaMessages,
} = messageNamespace === 'testReportRim'
  ? { areTestReportMessagesReady, testReportMessageLoadingError, retryLoadingTestReportMessages }
  : useIndependentTestReportMessages('testReportRim')

const testReportInstanceId = `${testDefinition.sectionId}-${useId()}`
const subheadingTag = computed(() => ({ h2: 'h3', h3: 'h4', h4: 'h5' })[headingTag])
const testMessagePrefix = computed(() => `${messageNamespace}.tests.${testDefinition.id}`)
const testTitle = computed(() => t(testMessagePrefix.value + '.title'))
const mediaConfiguration = computed(() => testDefinition.mediaConfiguration ?? {
  videoSourcePath: null,
  videoPosterPath: null,
  photoSourcePaths: [null, null, null, null] as const,
})
const mediaMessage = (key: string): string => `testReportRim.media.${key}`
const testReportSectionElement = ref<HTMLElement | null>(null)
const testReportMediaRail = ref<HTMLElement | null>(null)
const testReportVideo = ref<HTMLVideoElement | null>(null)
const activeTestReportMediaSlideIndex = ref(0)
const isTestReportMediaMounted = ref(false)
const isWideTestReportLayout = ref(false)
const testReportMediaSlides = computed(() => [
  { panelId: testReportInstanceId + '-video', titleKey: mediaMessage('videoTitle') },
  { panelId: testReportInstanceId + '-photos', titleKey: mediaMessage('photoTitle') },
])

onMounted(() => {
  isTestReportMediaMounted.value = true
})

async function retryLoadingTestReportDescriptionAndMediaMessages() {
  await Promise.all([
    retryLoadingTestReportMessages(),
    messageNamespace === 'testReportRim' ? undefined : retryLoadingMediaMessages(),
  ])
}

function scrollToTestReportMediaSlide(slideIndex: number, behavior: ScrollBehavior = 'smooth') {
  const mediaRail = testReportMediaRail.value
  const mediaSlide = mediaRail?.querySelectorAll<HTMLElement>('[data-test-report-media-slide]')[slideIndex]
  if (!mediaRail || !mediaSlide || isWideTestReportLayout.value) return

  mediaRail.scrollTo({
    left: mediaRail.scrollLeft + mediaSlide.getBoundingClientRect().left - mediaRail.getBoundingClientRect().left,
    behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : behavior,
  })
}

function updateActiveTestReportMediaSlideFromScroll() {
  const mediaRail = testReportMediaRail.value
  if (!mediaRail || !mediaRail.clientWidth || isWideTestReportLayout.value) return

  const railCenter = mediaRail.getBoundingClientRect().left + mediaRail.clientWidth / 2
  const mediaSlides = Array.from(mediaRail.querySelectorAll<HTMLElement>('[data-test-report-media-slide]'))
  let nearestSlideIndex = 0
  let nearestSlideDistance = Number.POSITIVE_INFINITY

  mediaSlides.forEach((mediaSlide, slideIndex) => {
    const slideBounds = mediaSlide.getBoundingClientRect()
    const slideDistance = Math.abs(slideBounds.left + slideBounds.width / 2 - railCenter)
    if (slideDistance < nearestSlideDistance) {
      nearestSlideIndex = slideIndex
      nearestSlideDistance = slideDistance
    }
  })
  activeTestReportMediaSlideIndex.value = nearestSlideIndex
}

function handleTestReportMediaPaginationKeydown(event: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return

  const pagination = event.currentTarget as HTMLElement
  const paginationButtons = Array.from(pagination.querySelectorAll<HTMLButtonElement>('button'))
  const focusedButtonIndex = paginationButtons.indexOf(event.target as HTMLButtonElement)
  if (focusedButtonIndex < 0) return

  const lastSlideIndex = testReportMediaSlides.value.length - 1
  const arrowDirection = event.key === 'ArrowRight' ? 1 : -1
  const nextSlideIndex = event.key === 'Home' ? 0
    : event.key === 'End' ? lastSlideIndex
      : (focusedButtonIndex + arrowDirection + testReportMediaSlides.value.length) % testReportMediaSlides.value.length

  event.preventDefault()
  paginationButtons[nextSlideIndex]?.focus({ preventScroll: true })
  scrollToTestReportMediaSlide(nextSlideIndex)
}

useResizeObserver(testReportSectionElement, (entries) => {
  const contentWidth = entries[0]?.contentRect.width
  if (contentWidth === undefined) return
  isWideTestReportLayout.value = contentWidth >= 896
  void nextTick(() => scrollToTestReportMediaSlide(activeTestReportMediaSlideIndex.value, 'instant'))
})

watch([activeTestReportMediaSlideIndex, isWideTestReportLayout], ([slideIndex, isWideLayout]) => {
  if (!isWideLayout && slideIndex !== 0) testReportVideo.value?.pause()
})

onBeforeUnmount(() => testReportVideo.value?.pause())
</script>

<style scoped>
.test-report-media-layout {
  container: test-report-content / inline-size;
  margin-top: 1rem;
  padding: clamp(1.25rem, 2.5vw, 2rem);
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1rem;
  background: var(--tz-card-surface);
  box-shadow: 0 4px 18px rgba(20, 32, 43, 0.05);
  text-align: start;
  scroll-margin-top: calc(var(--tz-site-header-spacer-height, 120px) + 1rem);
}

.test-report-media-layout--dialog {
  margin: 0;
  border: 0;
  border-radius: 0;
  box-shadow: none;
}

.test-report-media-layout__header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding-bottom: 1.25rem;
  border-bottom: 1px solid var(--tz-border-subtle);
}

.test-report-media-layout__title {
  margin: 0;
  font-size: var(--tz-type-section-title);
  line-height: 1.35;
  font-weight: 600;
  color: var(--tz-text-primary);
}

.test-report-media-layout__header-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.65rem;
}

.test-report-media-layout__standard {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.4rem 0.65rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.5rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.3;
}

.test-report-media-layout__layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.75rem;
  padding-top: 1.5rem;
}

.test-report-media-layout__description,
.test-report-media-layout__media {
  min-width: 0;
}

.test-report-media-layout__description {
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.85;
}

.test-report-media-layout__subheading {
  margin: 0 0 0.6rem;
  color: var(--tz-text-primary);
  font-size: 0.9rem;
  line-height: 1.5;
  font-weight: 600;
}

.test-report-media-layout__purpose p {
  margin: 0;
}

.test-report-media-layout__description-group {
  margin-top: 1.5rem;
}

.test-report-media-layout__methods,
.test-report-media-layout__criteria {
  display: grid;
  gap: 0.65rem;
  margin: 0;
  padding-inline-start: 1.4rem;
}

.test-report-media-layout__methods {
  list-style: decimal;
}

.test-report-media-layout__criteria {
  list-style: disc;
}

.test-report-media-layout__methods li,
.test-report-media-layout__criteria li {
  padding-inline-start: 0.25rem;
}

.test-report-media-layout__methods li::marker,
.test-report-media-layout__criteria li::marker {
  color: var(--tz-text-accent);
  font-weight: 600;
}

.test-report-media-layout__media-rail {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 100%;
  align-items: start;
  gap: 1rem;
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scroll-snap-type: x mandatory;
  scrollbar-width: none;
}

.test-report-media-layout__media-rail::-webkit-scrollbar {
  display: none;
}

.test-report-media-layout__media-item {
  min-width: 0;
  margin: 0;
  scroll-snap-align: start;
}

.test-report-media-layout__video-frame,
.test-report-media-layout__photo-frame {
  position: relative;
  overflow: hidden;
  border: 1px dashed var(--tz-border-strong);
  border-radius: 0.75rem;
  background: var(--tz-surface-inset);
}

.test-report-media-layout__video-frame {
  aspect-ratio: 16 / 9;
}

.test-report-media-layout__photo-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(2, minmax(0, 1fr));
  gap: 0.5rem;
  aspect-ratio: 16 / 9;
}

.test-report-media-layout__photo-frame {
  min-width: 0;
  min-height: 0;
  border-radius: 0.5rem;
}

.test-report-media-layout__video-frame video,
.test-report-media-layout__photo-frame :deep(img) {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.test-report-media-layout__placeholder {
  display: flex;
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  padding: 1rem;
  text-align: center;
}

.test-report-media-layout__placeholder-icon {
  width: 1.75rem;
  height: 1.75rem;
  margin-bottom: 0.25rem;
  color: var(--tz-text-accent);
}

.test-report-media-layout__placeholder-status {
  color: var(--tz-text-secondary);
  font-size: 14px;
}

.test-report-media-layout__placeholder--photo {
  gap: 0.3rem;
  padding: 0.4rem;
}

.test-report-media-layout__placeholder--photo .test-report-media-layout__placeholder-icon {
  width: 1.1rem;
  height: 1.1rem;
  margin: 0;
}

.test-report-media-layout__placeholder--photo .test-report-media-layout__placeholder-status {
  font-size: 14px;
  line-height: 1.4;
}

.test-report-media-layout__pagination {
  margin-top: 0.5rem;
}

.test-report-media-layout__media-item figcaption {
  margin-top: 0.65rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.65;
}

/* Keep this container breakpoint in sync with the ResizeObserver width above. */
@container test-report-content (min-width: 896px) {
  .test-report-media-layout__layout {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    align-items: start;
    gap: clamp(1.25rem, 2vw, 2rem);
  }

  .test-report-media-layout__media,
  .test-report-media-layout__media-rail {
    display: contents;
  }

  .test-report-media-layout__pagination {
    display: none;
  }
}
</style>

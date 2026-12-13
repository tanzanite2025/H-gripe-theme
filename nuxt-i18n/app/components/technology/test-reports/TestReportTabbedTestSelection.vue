<template>
  <div ref="testReportTabs" class="test-report-tabs">
    <div ref="testNavigation" class="test-report-tabs__navigation">
      <button
        v-show="hasOverflowingTestTabs"
        type="button"
        class="test-report-tabs__arrow"
        :aria-label="t(`${messageNamespace}.navigation.previousTests`)"
        :disabled="tabRailEdges.left"
        @click="scrollTestTabRail(-1)"
      >
        <Icon name="lucide:chevron-left" aria-hidden="true" />
      </button>

      <div ref="testTabRail" class="test-report-tabs__rail">
        <div ref="testTabList" class="test-report-tabs__list" role="tablist" :aria-label="t(`${messageNamespace}.title`)">
          <button
            v-for="(test, testIndex) in tests"
            :id="getTestTabId(test.id)"
            :key="test.id"
            type="button"
            role="tab"
            class="test-report-tabs__button"
            :aria-selected="selectedTestId === test.id"
            :aria-controls="getTestTabPanelId(test.id)"
            :tabindex="selectedTestId === test.id ? 0 : -1"
            @click="selectTestReportTab(test.id)"
            @keydown="handleTestReportTabKeydown($event, testIndex)"
          >
            <span>{{ t(`${messageNamespace}.tests.${test.id}.title`) }}</span>
          </button>
        </div>
      </div>

      <button
        v-show="hasOverflowingTestTabs"
        type="button"
        class="test-report-tabs__arrow"
        :aria-label="t(`${messageNamespace}.navigation.nextTests`)"
        :disabled="tabRailEdges.right"
        @click="scrollTestTabRail(1)"
      >
        <Icon name="lucide:chevron-right" aria-hidden="true" />
      </button>
    </div>

    <div
      v-for="test in tests"
      v-show="selectedTestId === test.id"
      :id="getTestTabPanelId(test.id)"
      :key="test.id"
      role="tabpanel"
      :aria-labelledby="getTestTabId(test.id)"
      tabindex="0"
    >
      <slot :test="test" />
    </div>
  </div>
</template>

<script setup lang="ts" generic="TestDefinition extends { id: string; sectionId: string }">
import { nextTick, onMounted, ref, useId, watch } from 'vue'
import { useResizeObserver, useScroll } from '@vueuse/core'
import { useI18n, useRoute } from '#imports'

const { tests, messageNamespace } = defineProps<{
  tests: readonly TestDefinition[]
  messageNamespace: 'testReportRim' | 'testReportWheelset'
}>()
defineSlots<{ default(props: { test: TestDefinition }): unknown }>()

const { t } = useI18n()
const route = useRoute()
const instanceId = useId()
const testReportTabs = ref<HTMLElement | null>(null)
const testNavigation = ref<HTMLElement | null>(null)
const testTabRail = ref<HTMLElement | null>(null)
const testTabList = ref<HTMLElement | null>(null)
const selectedTestId = ref(tests[0]?.id)
const hasOverflowingTestTabs = ref(false)
const { arrivedState: tabRailEdges, measure: measureTestTabRail } = useScroll(testTabRail)

const getTestTabId = (testId: string) => `test-report-tab-${instanceId}-${testId}`
const getTestTabPanelId = (testId: string) => `test-report-panel-${instanceId}-${testId}`

useResizeObserver([testNavigation, testTabList], async () => {
  const navigation = testNavigation.value
  const tabList = testTabList.value
  if (!navigation || !tabList) return
  hasOverflowingTestTabs.value = tabList.scrollWidth > navigation.clientWidth + 1
  await nextTick()
  revealSelectedTestReportTab()
  measureTestTabRail()
})

function scrollTestTabRail(direction: -1 | 1) {
  const rail = testTabRail.value
  if (!rail) return
  const inlineDirection = getComputedStyle(rail).direction === 'rtl' ? -1 : 1
  rail.scrollBy({ left: direction * inlineDirection * rail.clientWidth * 0.75 })
}

function selectTestReportTab(testId: string, focusTab = false) {
  if (selectedTestId.value !== testId) {
    if (selectedTestId.value) {
      document.getElementById(getTestTabPanelId(selectedTestId.value))
        ?.querySelectorAll('video').forEach(video => video.pause())
    }
    selectedTestId.value = testId
  }

  revealSelectedTestReportTab(focusTab)
}

function revealSelectedTestReportTab(focusTab = false) {
  if (!selectedTestId.value) return
  const tab = document.getElementById(getTestTabId(selectedTestId.value))
  const rail = testTabRail.value
  if (!tab || !rail) return
  if (focusTab) tab.focus({ preventScroll: true })

  const tabBounds = tab.getBoundingClientRect()
  const railBounds = rail.getBoundingClientRect()
  const offset = tabBounds.left < railBounds.left + 4 ? tabBounds.left - railBounds.left - 4
    : Math.max(0, tabBounds.right - railBounds.right + 4)
  if (offset) rail.scrollBy({ left: offset, behavior: 'instant' })
}

function handleTestReportTabKeydown(event: KeyboardEvent, testIndex: number) {
  const testCount = tests.length
  const inlineDirection = getComputedStyle(event.currentTarget as HTMLElement).direction === 'rtl' ? -1 : 1
  let nextTestIndex: number
  switch (event.key) {
    case 'ArrowLeft':
      nextTestIndex = (testIndex - inlineDirection + testCount) % testCount
      break
    case 'ArrowRight':
      nextTestIndex = (testIndex + inlineDirection + testCount) % testCount
      break
    case 'Home':
      nextTestIndex = 0
      break
    case 'End':
      nextTestIndex = testCount - 1
      break
    default:
      return
  }
  const nextTest = tests[nextTestIndex]
  if (!nextTest) return
  event.preventDefault()
  selectTestReportTab(nextTest.id, true)
}

async function openTestReportTabFromPageAnchor(hash: string) {
  const test = tests.find(definition => `#${definition.sectionId}` === hash)
  if (!test) return
  await nextTick()
  if (route.hash !== hash) return
  selectTestReportTab(test.id)
  testReportTabs.value?.scrollIntoView({ block: 'start' })
}

onMounted(() => {
  void openTestReportTabFromPageAnchor(route.hash)
  watch(() => route.hash, openTestReportTabFromPageAnchor)
})
</script>

<style scoped>
.test-report-tabs {
  min-width: 0;
  margin-top: 1rem;
  scroll-margin-top: calc(var(--tz-site-header-spacer-height, 120px) + 1rem);
}

.test-report-tabs__navigation {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.375rem;
}

.test-report-tabs__rail {
  container-type: inline-size;
  min-width: 0;
  flex: 1;
  overflow-x: auto;
  overscroll-behavior-inline: contain;
  scroll-behavior: smooth;
  scrollbar-width: none;
}

.test-report-tabs__list {
  display: flex;
  width: max-content;
  min-width: 100%;
  justify-content: center;
  gap: 0.5rem;
  padding: 4px;
}

.test-report-tabs__button,
.test-report-tabs__arrow {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 999px;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  cursor: pointer;
}

.test-report-tabs__button {
  max-inline-size: calc(100cqi - 8px);
  flex: none;
  min-height: 2.2rem;
  padding-block: 0.25rem;
  padding-inline: clamp(0.75rem, 1.65vw, 1.25rem);
  font-size: 0.9rem;
  font-weight: 600;
  line-height: 1.2;
  overflow-wrap: anywhere;
}

.test-report-tabs__button:hover,
.test-report-tabs__arrow:hover:not(:disabled) {
  border-color: var(--tz-text-accent);
}

.test-report-tabs__button[aria-selected='true'] {
  border-color: #000;
  background: #000;
  color: #fff;
}

.test-report-tabs__button:focus-visible,
.test-report-tabs__arrow:focus-visible {
  outline: 2px solid var(--tz-text-accent);
  outline-offset: 2px;
}

.test-report-tabs__arrow {
  width: 2.2rem;
  min-height: 2.2rem;
  flex: none;
  padding: 0;
}

.test-report-tabs__arrow:not(:disabled) {
  border-color: #000;
  background: #000;
  color: #fff;
}

.test-report-tabs__arrow:disabled {
  opacity: 0.42;
  cursor: default;
}

.test-report-tabs__arrow :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.test-report-tabs__arrow:dir(rtl) :deep(svg) {
  transform: scaleX(-1);
}

@media (max-width: 767px) {
  .test-report-tabs__arrow {
    width: var(--tz-mobile-directional-arrow-button-size);
    min-height: var(--tz-mobile-directional-arrow-button-size);
  }
}

@media (prefers-reduced-motion: reduce) {
  .test-report-tabs__rail {
    scroll-behavior: auto;
  }
}
</style>

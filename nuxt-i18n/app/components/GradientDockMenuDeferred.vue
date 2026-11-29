<template>
  <ClientOnly>
    <component
      :is="gradientDockMenuComponent"
      v-if="mounted"
    />
    <GradientDockMenuShell
      v-else
      class="dock-shell--deferred-entry"
      @expand="activateDock"
    />
    <template #fallback>
      <GradientDockMenuShell class="dock-shell--deferred-entry" />
    </template>
  </ClientOnly>
</template>

<script setup lang="ts">
import { defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import GradientDockMenuShell from '~/components/GradientDockMenuShell.vue'
import { useQuickBuyOpenRequestState } from '~/composables/useQuickBuyOpenRequestState'

const mounted = ref(false)
const { requestOpen: requestQuickBuyOpen } = useQuickBuyOpenRequestState()
let dockModulePromise: Promise<{ default: Component }> | null = null
let lastObservedScrollY = 0
let scrollActivationTimer: ReturnType<typeof setTimeout> | null = null
let lastTrustedDownwardScrollIntentAt = 0
let touchScrollGestureStartY: number | null = null
let pointerScrollGestureStart: { pointerId: number; clientY: number } | null = null

const DOWNWARD_SCROLL_INTENT_WINDOW_MS = 1500
const DOWNWARD_SCROLL_GESTURE_THRESHOLD_PX = 8

const loadGradientDockMenu = () => {
  dockModulePromise ??= import('./GradientDockMenu.vue')
  return dockModulePromise
}

const gradientDockMenuComponent = defineAsyncComponent(loadGradientDockMenu)

const activateDock = async () => {
  if (mounted.value) return
  await loadGradientDockMenu()
  mounted.value = true
  await nextTick()
}

const isMobileDockViewport = () => window.matchMedia('(max-width: 767.98px)').matches

const activateDockForDesktopViewport = () => {
  if (!mounted.value && !isMobileDockViewport()) {
    void activateDock()
  }
}

const recordTrustedDownwardScrollIntent = () => {
  lastTrustedDownwardScrollIntentAt = performance.now()
}

const recordDownwardWheelIntent = (event: WheelEvent) => {
  if (!event.isTrusted || !isMobileDockViewport() || event.deltaY <= 0) return
  recordTrustedDownwardScrollIntent()
}

const startTouchScrollGesture = (event: TouchEvent) => {
  if (!event.isTrusted || !isMobileDockViewport() || event.touches.length !== 1) {
    touchScrollGestureStartY = null
    return
  }

  touchScrollGestureStartY = event.touches[0]?.clientY ?? null
}

const recordDownwardTouchScrollIntent = (event: TouchEvent) => {
  if (!event.isTrusted || !isMobileDockViewport() || event.touches.length !== 1) return

  const currentTouchY = event.touches[0]?.clientY
  if (
    touchScrollGestureStartY === null
    || currentTouchY === undefined
    || touchScrollGestureStartY - currentTouchY < DOWNWARD_SCROLL_GESTURE_THRESHOLD_PX
  ) {
    return
  }

  recordTrustedDownwardScrollIntent()
}

const startPointerScrollGesture = (event: PointerEvent) => {
  if (
    !event.isTrusted
    || !isMobileDockViewport()
    || event.pointerType === 'touch'
    || !event.isPrimary
    || event.button !== 0
  ) {
    pointerScrollGestureStart = null
    return
  }

  pointerScrollGestureStart = {
    pointerId: event.pointerId,
    clientY: event.clientY,
  }
}

const recordDownwardPointerScrollIntent = (event: PointerEvent) => {
  if (
    !event.isTrusted
    || !isMobileDockViewport()
    || !pointerScrollGestureStart
    || pointerScrollGestureStart.pointerId !== event.pointerId
    || (event.buttons & 1) === 0
    || pointerScrollGestureStart.clientY - event.clientY < DOWNWARD_SCROLL_GESTURE_THRESHOLD_PX
  ) {
    return
  }

  recordTrustedDownwardScrollIntent()
}

const clearPointerScrollGesture = (event: PointerEvent) => {
  if (pointerScrollGestureStart?.pointerId === event.pointerId) {
    pointerScrollGestureStart = null
  }
}

const clearTouchScrollGesture = () => {
  touchScrollGestureStartY = null
}

const markKeyboardScrollIntent = (event: KeyboardEvent) => {
  if (
    !event.isTrusted
    || event.defaultPrevented
    || !isMobileDockViewport()
    || !['ArrowDown', 'PageDown', ' ', 'End'].includes(event.key)
  ) return

  const target = event.target
  if (target instanceof HTMLElement && (
    target.isContentEditable
    || target.closest('input, textarea, select, [contenteditable="true"]')
  )) return

  if (
    event.key === ' '
    && target instanceof HTMLElement
    && target.closest('button, a, [role="button"]')
  ) return

  recordTrustedDownwardScrollIntent()
}

const activateDockAfterDownwardScrollSettles = () => {
  if (scrollActivationTimer) {
    clearTimeout(scrollActivationTimer)
    scrollActivationTimer = null
  }

  if (mounted.value || !isMobileDockViewport()) return

  const currentScrollY = Math.max(window.scrollY, 0)
  const scrollDelta = currentScrollY - lastObservedScrollY
  lastObservedScrollY = currentScrollY

  const hasRecentTrustedDownwardScrollIntent = (
    lastTrustedDownwardScrollIntentAt > 0
    && performance.now() - lastTrustedDownwardScrollIntentAt <= DOWNWARD_SCROLL_INTENT_WINDOW_MS
  )
  if (scrollDelta <= 0 || currentScrollY < 96 || !hasRecentTrustedDownwardScrollIntent) return

  scrollActivationTimer = setTimeout(() => {
    scrollActivationTimer = null
    if (!mounted.value && isMobileDockViewport()) {
      void activateDock()
    }
  }, 220)
}

const openQuickBuyFromGlobalEvent = () => {
  requestQuickBuyOpen()
  void activateDock()
}

onMounted(() => {
  lastObservedScrollY = Math.max(window.scrollY, 0)
  activateDockForDesktopViewport()
  window.addEventListener('pointerdown', startPointerScrollGesture, { passive: true })
  window.addEventListener('pointermove', recordDownwardPointerScrollIntent, { passive: true })
  window.addEventListener('pointerup', clearPointerScrollGesture, { passive: true })
  window.addEventListener('pointercancel', clearPointerScrollGesture, { passive: true })
  window.addEventListener('touchstart', startTouchScrollGesture, { passive: true })
  window.addEventListener('touchmove', recordDownwardTouchScrollIntent, { passive: true })
  window.addEventListener('touchend', clearTouchScrollGesture, { passive: true })
  window.addEventListener('touchcancel', clearTouchScrollGesture, { passive: true })
  window.addEventListener('wheel', recordDownwardWheelIntent, { passive: true })
  window.addEventListener('keydown', markKeyboardScrollIntent)
  window.addEventListener('scroll', activateDockAfterDownwardScrollSettles, { passive: true })
  window.addEventListener('resize', activateDockForDesktopViewport)
  window.addEventListener('quickbuy:open-entry', openQuickBuyFromGlobalEvent)
})

onBeforeUnmount(() => {
  window.removeEventListener('pointerdown', startPointerScrollGesture)
  window.removeEventListener('pointermove', recordDownwardPointerScrollIntent)
  window.removeEventListener('pointerup', clearPointerScrollGesture)
  window.removeEventListener('pointercancel', clearPointerScrollGesture)
  window.removeEventListener('touchstart', startTouchScrollGesture)
  window.removeEventListener('touchmove', recordDownwardTouchScrollIntent)
  window.removeEventListener('touchend', clearTouchScrollGesture)
  window.removeEventListener('touchcancel', clearTouchScrollGesture)
  window.removeEventListener('wheel', recordDownwardWheelIntent)
  window.removeEventListener('keydown', markKeyboardScrollIntent)
  window.removeEventListener('scroll', activateDockAfterDownwardScrollSettles)
  window.removeEventListener('resize', activateDockForDesktopViewport)
  if (scrollActivationTimer) {
    clearTimeout(scrollActivationTimer)
    scrollActivationTimer = null
  }
  window.removeEventListener('quickbuy:open-entry', openQuickBuyFromGlobalEvent)
})
</script>

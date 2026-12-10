<template>
  <component
    :is="gradientDockMenuComponent"
    v-if="isStorefrontBottomDockActivated"
  />
</template>

<script setup lang="ts">
import { defineAsyncComponent, nextTick, onBeforeUnmount, onMounted } from 'vue'
import { useQuickBuyOpenRequestState } from '~/composables/useQuickBuyOpenRequestState'
import { useStorefrontBottomDockActivation } from '~/composables/useStorefrontBottomDockActivation'

const {
  isStorefrontBottomDockActivated,
  loadStorefrontBottomDockMenu,
  scheduleStorefrontBottomDockActivation,
} = useStorefrontBottomDockActivation()
const { requestOpen: requestQuickBuyOpen } = useQuickBuyOpenRequestState()
let lastObservedScrollY = 0
let lastTrustedScrollIntentAt = 0
let touchScrollGestureStartY: number | null = null
let pointerScrollGestureStart: { pointerId: number; clientY: number } | null = null

const TRUSTED_SCROLL_INTENT_WINDOW_MS = 1500
const SCROLL_GESTURE_THRESHOLD_PX = 8

const gradientDockMenuComponent = defineAsyncComponent(loadStorefrontBottomDockMenu)

const activateDock = async () => {
  if (isStorefrontBottomDockActivated.value) return
  try {
    await loadStorefrontBottomDockMenu()
    isStorefrontBottomDockActivated.value = true
    await nextTick()
  } catch {
    return
  }
}

const recordTrustedScrollIntent = () => {
  lastTrustedScrollIntentAt = performance.now()
}

const activateDockAfterTrustedClick = (event: MouseEvent) => {
  if (!event.isTrusted) return
  scheduleStorefrontBottomDockActivation()
}

const activateDockAfterTrustedKeyboardActivation = (event: KeyboardEvent) => {
  if (!event.isTrusted || !['Enter', ' '].includes(event.key)) return

  const target = event.target
  if (!(target instanceof HTMLElement) || !target.closest(
    'button, a, [role="button"], [role="link"], [role="menuitem"], [role="tab"], summary, input[type="button"], input[type="submit"]',
  )) return
  if (event.key === ' ' && target.closest('a, [role="link"]')) return

  scheduleStorefrontBottomDockActivation()
}

const recordTrustedWheelScrollIntent = (event: WheelEvent) => {
  if (!event.isTrusted || event.deltaY === 0) return
  recordTrustedScrollIntent()
}

const startTouchScrollGesture = (event: TouchEvent) => {
  if (!event.isTrusted || event.touches.length !== 1) {
    touchScrollGestureStartY = null
    return
  }

  touchScrollGestureStartY = event.touches[0]?.clientY ?? null
}

const recordTrustedTouchScrollIntent = (event: TouchEvent) => {
  if (!event.isTrusted || event.touches.length !== 1) return

  const currentTouchY = event.touches[0]?.clientY
  if (
    touchScrollGestureStartY === null
    || currentTouchY === undefined
    || Math.abs(touchScrollGestureStartY - currentTouchY) < SCROLL_GESTURE_THRESHOLD_PX
  ) {
    return
  }

  recordTrustedScrollIntent()
}

const startPointerScrollGesture = (event: PointerEvent) => {
  if (
    !event.isTrusted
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

const recordTrustedPointerScrollIntent = (event: PointerEvent) => {
  if (
    !event.isTrusted
    || !pointerScrollGestureStart
    || pointerScrollGestureStart.pointerId !== event.pointerId
    || (event.buttons & 1) === 0
    || Math.abs(pointerScrollGestureStart.clientY - event.clientY) < SCROLL_GESTURE_THRESHOLD_PX
  ) {
    return
  }

  recordTrustedScrollIntent()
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
    || !['ArrowDown', 'ArrowUp', 'PageDown', 'PageUp', ' ', 'Home', 'End'].includes(event.key)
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

  recordTrustedScrollIntent()
}

const activateDockAfterTrustedPageScroll = () => {
  if (isStorefrontBottomDockActivated.value) return

  const currentScrollY = Math.max(window.scrollY, 0)
  const scrollDelta = currentScrollY - lastObservedScrollY
  lastObservedScrollY = currentScrollY

  const hasRecentTrustedScrollIntent = (
    lastTrustedScrollIntentAt > 0
    && performance.now() - lastTrustedScrollIntentAt <= TRUSTED_SCROLL_INTENT_WINDOW_MS
  )
  if (scrollDelta === 0 || !hasRecentTrustedScrollIntent) return

  scheduleStorefrontBottomDockActivation()
}

const openQuickBuyFromGlobalEvent = () => {
  requestQuickBuyOpen()
  void activateDock()
}

onMounted(() => {
  lastObservedScrollY = Math.max(window.scrollY, 0)
  window.addEventListener('click', activateDockAfterTrustedClick, true)
  window.addEventListener('pointerdown', startPointerScrollGesture, { passive: true })
  window.addEventListener('pointermove', recordTrustedPointerScrollIntent, { passive: true })
  window.addEventListener('pointerup', clearPointerScrollGesture, { passive: true })
  window.addEventListener('pointercancel', clearPointerScrollGesture, { passive: true })
  window.addEventListener('touchstart', startTouchScrollGesture, { passive: true })
  window.addEventListener('touchmove', recordTrustedTouchScrollIntent, { passive: true })
  window.addEventListener('touchend', clearTouchScrollGesture, { passive: true })
  window.addEventListener('touchcancel', clearTouchScrollGesture, { passive: true })
  window.addEventListener('wheel', recordTrustedWheelScrollIntent, { passive: true })
  window.addEventListener('keydown', activateDockAfterTrustedKeyboardActivation, true)
  window.addEventListener('keydown', markKeyboardScrollIntent)
  window.addEventListener('scroll', activateDockAfterTrustedPageScroll, { passive: true })
  window.addEventListener('quickbuy:open-entry', openQuickBuyFromGlobalEvent)
})

onBeforeUnmount(() => {
  window.removeEventListener('click', activateDockAfterTrustedClick, true)
  window.removeEventListener('pointerdown', startPointerScrollGesture)
  window.removeEventListener('pointermove', recordTrustedPointerScrollIntent)
  window.removeEventListener('pointerup', clearPointerScrollGesture)
  window.removeEventListener('pointercancel', clearPointerScrollGesture)
  window.removeEventListener('touchstart', startTouchScrollGesture)
  window.removeEventListener('touchmove', recordTrustedTouchScrollIntent)
  window.removeEventListener('touchend', clearTouchScrollGesture)
  window.removeEventListener('touchcancel', clearTouchScrollGesture)
  window.removeEventListener('wheel', recordTrustedWheelScrollIntent)
  window.removeEventListener('keydown', activateDockAfterTrustedKeyboardActivation, true)
  window.removeEventListener('keydown', markKeyboardScrollIntent)
  window.removeEventListener('scroll', activateDockAfterTrustedPageScroll)
  window.removeEventListener('quickbuy:open-entry', openQuickBuyFromGlobalEvent)
})
</script>

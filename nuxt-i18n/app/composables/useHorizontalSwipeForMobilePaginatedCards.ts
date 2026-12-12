import { onScopeDispose } from 'vue'

type SwipeDirection = 'previous' | 'next'

interface TouchStartPosition {
  identifier: number
  x: number
  y: number
}

interface HorizontalSwipeEndPosition {
  x: number
  y: number
  timestamp: number
}

export function useHorizontalSwipeForMobilePaginatedCards(
  onSwipe: (direction: SwipeDirection) => void,
) {
  let touchStartPosition: TouchStartPosition | null = null
  let horizontalSwipeEndPosition: HorizontalSwipeEndPosition | null = null
  let clickSuppressionResetTimer: ReturnType<typeof setTimeout> | undefined

  const handleTouchStart = (event: TouchEvent): void => {
    horizontalSwipeEndPosition = null
    if (clickSuppressionResetTimer !== undefined) {
      clearTimeout(clickSuppressionResetTimer)
      clickSuppressionResetTimer = undefined
    }

    if (event.touches.length !== 1) {
      touchStartPosition = null
      return
    }

    const touch = event.touches[0]
    if (!touch) return

    touchStartPosition = {
      identifier: touch.identifier,
      x: touch.clientX,
      y: touch.clientY,
    }
  }

  const handleTouchEnd = (event: TouchEvent): void => {
    const startPosition = touchStartPosition
    touchStartPosition = null
    if (!startPosition) return

    const touch = Array.from(event.changedTouches).find(
      changedTouch => changedTouch.identifier === startPosition.identifier,
    )
    if (!touch) return

    const horizontalDistance = touch.clientX - startPosition.x
    const verticalDistance = touch.clientY - startPosition.y
    if (
      Math.abs(horizontalDistance) < 40
      || Math.abs(horizontalDistance) <= Math.abs(verticalDistance) * 1.25
    ) {
      return
    }

    horizontalSwipeEndPosition = {
      x: touch.clientX,
      y: touch.clientY,
      timestamp: Date.now(),
    }
    onSwipe(horizontalDistance < 0 ? 'next' : 'previous')

    if (clickSuppressionResetTimer !== undefined) {
      clearTimeout(clickSuppressionResetTimer)
    }
    clickSuppressionResetTimer = setTimeout(() => {
      horizontalSwipeEndPosition = null
      clickSuppressionResetTimer = undefined
    }, 500)
  }

  const handleTouchCancel = (): void => {
    touchStartPosition = null
  }

  const suppressClickAfterSwipe = (event: MouseEvent): void => {
    const swipeEndPosition = horizontalSwipeEndPosition
    if (!swipeEndPosition) return

    const clickDistance = Math.hypot(
      event.clientX - swipeEndPosition.x,
      event.clientY - swipeEndPosition.y,
    )
    if (Date.now() - swipeEndPosition.timestamp > 500 || clickDistance > 24) return

    event.preventDefault()
    event.stopPropagation()
    horizontalSwipeEndPosition = null

    if (clickSuppressionResetTimer !== undefined) {
      clearTimeout(clickSuppressionResetTimer)
      clickSuppressionResetTimer = undefined
    }
  }

  onScopeDispose(() => {
    if (clickSuppressionResetTimer !== undefined) {
      clearTimeout(clickSuppressionResetTimer)
    }
  })

  return {
    handleTouchStart,
    handleTouchEnd,
    handleTouchCancel,
    suppressClickAfterSwipe,
  }
}

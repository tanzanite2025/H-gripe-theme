import { onBeforeUnmount, onMounted, watch } from 'vue'
import { createOverlayInstanceId, useOverlayBackStack } from './useOverlayBackStack'

export const useVisibleOverlayBackRegistration = (
  overlayName: string,
  isOverlayVisible: () => boolean,
  closeOverlay: () => void,
) => {
  const overlayId = createOverlayInstanceId(overlayName)
  const overlayBackStack = useOverlayBackStack()

  onMounted(() => {
    watch(isOverlayVisible, (visible) => {
      if (visible) {
        overlayBackStack.open(overlayId, closeOverlay, { mode: 'push' })
      } else {
        overlayBackStack.unregisterClosedOverlay(overlayId)
      }
    }, { immediate: true, flush: 'sync' })
  })

  onBeforeUnmount(() => overlayBackStack.unregisterClosedOverlay(overlayId))
}

import { computed, ref } from 'vue'
import { useOverlayBackStack } from '~/composables/useOverlayBackStack'
import { activateStorefrontClientOverlays } from '~/utils/clientOverlays'

export interface GlobalProductDetailBottomSheetProductReference {
  id?: number | null
  variantId?: number | null
  slug: string
  title?: string
  thumbnail?: string
}

const isGlobalProductDetailBottomSheetOpen = ref(false)
const globalProductDetailBottomSheetProductReference = ref<GlobalProductDetailBottomSheetProductReference | null>(null)
const overlayBackStack = useOverlayBackStack()

export const useGlobalProductDetailBottomSheet = () => {
  const globalProductDetailBottomSheetProductSlug = computed(() =>
    globalProductDetailBottomSheetProductReference.value?.slug || '',
  )

  const closeGlobalProductDetailBottomSheetState = () => {
    isGlobalProductDetailBottomSheetOpen.value = false
    globalProductDetailBottomSheetProductReference.value = null
  }

  const openGlobalProductDetailBottomSheet = (
    product: GlobalProductDetailBottomSheetProductReference | string,
  ) => {
    const reference = typeof product === 'string'
      ? { slug: product }
      : product
    const slug = String(reference.slug || '').trim()
    if (!slug) return

    activateStorefrontClientOverlays()
    globalProductDetailBottomSheetProductReference.value = {
      id: reference.id ?? null,
      variantId: reference.variantId ?? null,
      slug,
      title: reference.title || '',
      thumbnail: reference.thumbnail || '',
    }
    isGlobalProductDetailBottomSheetOpen.value = true
    overlayBackStack.open('product-detail-sheet', closeGlobalProductDetailBottomSheetState, { mode: 'push' })
  }

  const closeGlobalProductDetailBottomSheet = () => {
    void overlayBackStack.close('product-detail-sheet')
    closeGlobalProductDetailBottomSheetState()
  }

  return {
    isGlobalProductDetailBottomSheetOpen,
    globalProductDetailBottomSheetProductReference,
    globalProductDetailBottomSheetProductSlug,
    openGlobalProductDetailBottomSheet,
    closeGlobalProductDetailBottomSheet,
  }
}

const MOBILE_VIEWPORT_QUERY = '(max-width: 767px)'
const OPEN_MODAL_SELECTOR = '[aria-modal="true"], dialog[open], [data-mobile-page-scroll-lock="true"]'
const BODY_SCROLL_LOCK_PROPERTIES = ['position', 'top', 'left', 'width'] as const

interface SavedBodyStyle {
  value: string
  priority: string
  lockedValue: string
}

export default defineNuxtPlugin(() => {
  const mobileViewport = window.matchMedia(MOBILE_VIEWPORT_QUERY)
  const savedBodyStyles = new Map<string, SavedBodyStyle>()
  let isPageScrollLocked = false
  let savedPageScrollX = 0
  let savedPageScrollY = 0

  const hasVisibleOpenModal = (): boolean => {
    if (!mobileViewport.matches) return false

    return Array.from(document.querySelectorAll<HTMLElement>(OPEN_MODAL_SELECTOR)).some((modal) => {
      if (modal.closest('[hidden], [aria-hidden="true"], [inert]')) return false

      const modalStyle = window.getComputedStyle(modal)
      return modalStyle.display !== 'none'
        && modalStyle.visibility !== 'hidden'
        && modal.getClientRects().length > 0
    })
  }

  const lockPageScrollBehindMobileModal = (): void => {
    if (isPageScrollLocked) return

    const body = document.body
    savedPageScrollX = window.scrollX
    savedPageScrollY = window.scrollY

    BODY_SCROLL_LOCK_PROPERTIES.forEach((property) => {
      const savedStyle: SavedBodyStyle = {
        value: body.style.getPropertyValue(property),
        priority: body.style.getPropertyPriority(property),
        lockedValue: '',
      }
      savedBodyStyles.set(property, savedStyle)
    })

    const lockedBodyStyles: Record<(typeof BODY_SCROLL_LOCK_PROPERTIES)[number], string> = {
      position: 'fixed',
      top: `${-savedPageScrollY}px`,
      left: `${-savedPageScrollX}px`,
      width: '100%',
    }

    BODY_SCROLL_LOCK_PROPERTIES.forEach((property) => {
      const lockedValue = lockedBodyStyles[property]
      body.style.setProperty(property, lockedValue)
      const savedStyle = savedBodyStyles.get(property)
      if (savedStyle) savedStyle.lockedValue = lockedValue
    })
    isPageScrollLocked = true
  }

  const restorePageScrollAfterMobileModalCloses = (): void => {
    if (!isPageScrollLocked) return

    const body = document.body
    BODY_SCROLL_LOCK_PROPERTIES.forEach((property) => {
      const savedStyle = savedBodyStyles.get(property)
      if (!savedStyle) return
      if (body.style.getPropertyValue(property) !== savedStyle.lockedValue) return
      if (body.style.getPropertyPriority(property) !== '') return

      if (savedStyle.value) {
        body.style.setProperty(property, savedStyle.value, savedStyle.priority)
      } else {
        body.style.removeProperty(property)
      }
    })

    savedBodyStyles.clear()
    isPageScrollLocked = false
    window.scrollTo(savedPageScrollX, savedPageScrollY)
  }

  const syncMobileModalPageScrollLock = (): void => {
    if (hasVisibleOpenModal()) {
      lockPageScrollBehindMobileModal()
      return
    }

    restorePageScrollAfterMobileModalCloses()
  }

  const modalObserver = new MutationObserver((mutations) => {
    const mutationCanChangeModalVisibility = mutations.some((mutation) => {
      if (mutation.type === 'attributes' && mutation.target instanceof Element) {
        const target = mutation.target
        if (mutation.attributeName === 'open' && target instanceof HTMLDialogElement) return true

        return target.matches(OPEN_MODAL_SELECTOR)
          || Boolean(target.closest(OPEN_MODAL_SELECTOR))
          || Boolean(target.querySelector(OPEN_MODAL_SELECTOR))
      }

      if (mutation.type !== 'childList') return false

      return Array.from(mutation.addedNodes).some((node) => (
        node instanceof Element
          && (
            node.matches(OPEN_MODAL_SELECTOR)
            || Boolean(node.querySelector(OPEN_MODAL_SELECTOR))
          )
      )) || Array.from(mutation.removedNodes).some((node) => (
        node instanceof Element
          && (
            node.matches(OPEN_MODAL_SELECTOR)
            || Boolean(node.querySelector(OPEN_MODAL_SELECTOR))
          )
      )) || Boolean((mutation.target as Element).closest?.(OPEN_MODAL_SELECTOR))
    })

    if (mutationCanChangeModalVisibility) syncMobileModalPageScrollLock()
  })
  modalObserver.observe(document.body, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['aria-modal', 'aria-hidden', 'class', 'style', 'open', 'hidden', 'inert'],
  })

  mobileViewport.addEventListener('change', syncMobileModalPageScrollLock)
  syncMobileModalPageScrollLock()
})

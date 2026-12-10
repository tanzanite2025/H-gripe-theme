const MOBILE_VIEWPORT_QUERY = '(max-width: 767px)'
const MOBILE_MODAL_ROOT_SELECTOR = [
  '[aria-modal="true"]',
  'dialog[open]',
  '[data-slot="dialog-overlay"]',
  '[data-slot="dialog-scroll-overlay"]',
  '[data-slot="sheet-overlay"]',
  '[data-slot="alert-dialog-overlay"]',
].join(', ')
const BODY_POSITION_LOCK_PROPERTIES = ['position', 'top', 'left', 'width'] as const

interface SavedBodyPositionStyle {
  value: string
  priority: string
  lockedValue: string
}

export const installMobileModalPageScrollLock = (): void => {
  const mobileViewport = window.matchMedia(MOBILE_VIEWPORT_QUERY)
  const savedBodyPositionStyles = new Map<string, SavedBodyPositionStyle>()
  let isPagePositionLocked = false
  let savedPageScrollX = 0
  let savedPageScrollY = 0

  const hasVisibleOpenModal = (): boolean => {
    if (!mobileViewport.matches) return false

    return Array.from(document.querySelectorAll<HTMLElement>(MOBILE_MODAL_ROOT_SELECTOR)).some((modal) => {
      if (modal.closest('[hidden], [aria-hidden="true"], [inert]')) return false

      const modalStyle = window.getComputedStyle(modal)
      return modalStyle.display !== 'none'
        && modalStyle.visibility !== 'hidden'
        && modal.getClientRects().length > 0
    })
  }

  const lockMobilePagePositionBehindModal = (): void => {
    if (isPagePositionLocked) return

    const body = document.body
    savedPageScrollX = window.scrollX
    savedPageScrollY = window.scrollY

    BODY_POSITION_LOCK_PROPERTIES.forEach((property) => {
      savedBodyPositionStyles.set(property, {
        value: body.style.getPropertyValue(property),
        priority: body.style.getPropertyPriority(property),
        lockedValue: '',
      })
    })

    const lockedBodyPositionStyles: Record<(typeof BODY_POSITION_LOCK_PROPERTIES)[number], string> = {
      position: 'fixed',
      top: `${-savedPageScrollY}px`,
      left: `${-savedPageScrollX}px`,
      width: '100%',
    }

    BODY_POSITION_LOCK_PROPERTIES.forEach((property) => {
      const lockedValue = lockedBodyPositionStyles[property]
      body.style.setProperty(property, lockedValue)
      const savedStyle = savedBodyPositionStyles.get(property)
      if (savedStyle) savedStyle.lockedValue = lockedValue
    })

    isPagePositionLocked = true
  }

  const restoreMobilePagePositionAfterModalCloses = (): void => {
    if (!isPagePositionLocked) return

    const body = document.body
    BODY_POSITION_LOCK_PROPERTIES.forEach((property) => {
      const savedStyle = savedBodyPositionStyles.get(property)
      if (!savedStyle) return
      if (body.style.getPropertyValue(property) !== savedStyle.lockedValue) return
      if (body.style.getPropertyPriority(property) !== '') return

      if (savedStyle.value) {
        body.style.setProperty(property, savedStyle.value, savedStyle.priority)
      } else {
        body.style.removeProperty(property)
      }
    })

    savedBodyPositionStyles.clear()
    isPagePositionLocked = false
    window.scrollTo(savedPageScrollX, savedPageScrollY)
  }

  const syncMobileModalPagePositionLock = (): void => {
    if (hasVisibleOpenModal()) {
      lockMobilePagePositionBehindModal()
      return
    }

    restoreMobilePagePositionAfterModalCloses()
  }

  const modalObserver = new MutationObserver((mutations) => {
    const mutationCanChangeModalVisibility = mutations.some((mutation) => {
      if (mutation.type === 'attributes' && mutation.target instanceof Element) {
        const target = mutation.target
        if (mutation.attributeName === 'aria-modal') return true
        if (mutation.attributeName === 'open' && target instanceof HTMLDialogElement) return true

        return target.matches(MOBILE_MODAL_ROOT_SELECTOR)
          || Boolean(target.closest(MOBILE_MODAL_ROOT_SELECTOR))
          || Boolean(target.querySelector(MOBILE_MODAL_ROOT_SELECTOR))
      }

      if (mutation.type !== 'childList') return false

      const addedOrRemovedModalRoot = [...mutation.addedNodes, ...mutation.removedNodes].some((node) => (
        node instanceof Element
          && (node.matches(MOBILE_MODAL_ROOT_SELECTOR) || Boolean(node.querySelector(MOBILE_MODAL_ROOT_SELECTOR)))
      ))

      return addedOrRemovedModalRoot
        || Boolean((mutation.target as Element).closest?.(MOBILE_MODAL_ROOT_SELECTOR))
    })

    if (mutationCanChangeModalVisibility) syncMobileModalPagePositionLock()
  })

  modalObserver.observe(document.body, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['aria-modal', 'aria-hidden', 'class', 'style', 'data-state', 'open', 'hidden', 'inert'],
  })

  mobileViewport.addEventListener('change', syncMobileModalPagePositionLock)
  syncMobileModalPagePositionLock()
}

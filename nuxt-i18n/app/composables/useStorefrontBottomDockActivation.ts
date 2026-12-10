import type { Component } from 'vue'
import { useState } from '#imports'
import { scheduleDeferredClientWork } from '~/utils/clientDeferredWork'

let storefrontBottomDockMenuModulePromise: Promise<{ default: Component }> | null = null
let storefrontBottomDockActivationScheduled = false

const loadStorefrontBottomDockMenu = () => {
  storefrontBottomDockMenuModulePromise ??= import('~/components/GradientDockMenu.vue').catch((error) => {
    storefrontBottomDockMenuModulePromise = null
    throw error
  })

  return storefrontBottomDockMenuModulePromise
}

export const useStorefrontBottomDockActivation = () => {
  const isStorefrontBottomDockActivated = useState(
    'storefront-bottom-dock-activated',
    () => false,
  )

  const scheduleStorefrontBottomDockActivation = () => {
    if (isStorefrontBottomDockActivated.value || storefrontBottomDockActivationScheduled) return

    storefrontBottomDockActivationScheduled = true
    scheduleDeferredClientWork(() => {
      void loadStorefrontBottomDockMenu()
        .then(() => {
          isStorefrontBottomDockActivated.value = true
        })
        .catch(() => {
          storefrontBottomDockActivationScheduled = false
        })
    }, { idleTimeoutMs: 700 })
  }

  return {
    isStorefrontBottomDockActivated,
    loadStorefrontBottomDockMenu,
    scheduleStorefrontBottomDockActivation,
  }
}

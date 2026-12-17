<template>
  <Teleport to="body">
    <Transition name="storefront-announcement-dialog">
      <div
        v-if="isAnnouncementDialogOpen"
        class="storefront-announcement-dialog__backdrop fixed inset-0 z-[13010] flex items-end justify-center p-0 md:items-center md:p-5"
        data-mobile-page-scroll-lock="true"
        @click.self="closeAnnouncementDialog"
      >
        <section
          ref="announcementDialogPanelRef"
          class="storefront-announcement-dialog__panel tz-mobile-dialog-surface"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="announcementDialogTitleId"
          tabindex="-1"
          @keydown.esc.stop.prevent="closeAnnouncementDialog"
        >
          <header class="storefront-announcement-dialog__header">
            <div class="storefront-announcement-dialog__heading">
              <span class="storefront-announcement-dialog__icon" aria-hidden="true">
                <Icon name="lucide:bell-ring" />
              </span>
              <h2 :id="announcementDialogTitleId">
                {{ t('dockMenu.announcementTitle') }}
              </h2>
            </div>
            <button
              ref="announcementDialogCloseButtonRef"
              class="storefront-announcement-dialog__close tz-global-close-btn"
              type="button"
              :aria-label="t('dockMenu.closeAnnouncements')"
              @click="closeAnnouncementDialog"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </header>

          <div class="storefront-announcement-dialog__list" role="list">
            <article
              v-for="announcement in storefrontAnnouncementCards"
              :key="announcement.id"
              class="storefront-announcement-dialog__card"
              :class="{
                'storefront-announcement-dialog__card--unread': !isAnnouncementRead(announcement.id),
              }"
              role="listitem"
            >
              <div class="storefront-announcement-dialog__card-heading">
                <h3>{{ announcement.title || t(announcement.titleKey || 'dockMenu.announcementTitle') }}</h3>
                <span
                  class="storefront-announcement-dialog__status"
                  :class="{
                    'storefront-announcement-dialog__status--unread': !isAnnouncementRead(announcement.id),
                  }"
                >
                  {{ t(isAnnouncementRead(announcement.id) ? 'dockMenu.announcementReadStatus' : 'dockMenu.announcementUnreadStatus') }}
                </span>
              </div>
              <p class="storefront-announcement-dialog__message">
                {{ announcement.description || t(announcement.descriptionKey || 'dockMenu.announcementDescription') }}
              </p>
              <NuxtLink
                v-if="isInternalAnnouncementLink(announcement.linkTo) && (announcement.linkLabel || announcement.linkLabelKey)"
                class="storefront-announcement-dialog__membership-link"
                :to="localePath(announcement.linkTo || '/')"
                @click="closeAnnouncementDialog"
              >
                {{ announcement.linkLabel || t(announcement.linkLabelKey || 'dockMenu.viewMembershipBenefits') }}
                <Icon name="lucide:arrow-up-right" aria-hidden="true" />
              </NuxtLink>
              <a
                v-else-if="isExternalAnnouncementLink(announcement.linkTo) && (announcement.linkLabel || announcement.linkLabelKey)"
                class="storefront-announcement-dialog__membership-link"
                :href="announcement.linkTo"
                target="_blank"
                rel="noopener noreferrer"
                @click="closeAnnouncementDialog"
              >
                {{ announcement.linkLabel || t(announcement.linkLabelKey || 'dockMenu.viewMembershipBenefits') }}
                <Icon name="lucide:arrow-up-right" aria-hidden="true" />
              </a>
              <button
                v-if="announcement.showRegistrationButton"
                class="storefront-announcement-dialog__register-button"
                type="button"
                @click="openRegistrationDialog"
              >
                {{ t('dockMenu.registerNow') }}
                <Icon name="lucide:user-plus" aria-hidden="true" />
              </button>
              <button
                v-if="!isAnnouncementRead(announcement.id)"
                class="storefront-announcement-dialog__read-button"
                type="button"
                @click="markAnnouncementAsRead(announcement.id)"
              >
                {{ t('dockMenu.markAnnouncementAsRead') }}
              </button>
            </article>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, nextTick, ref, watch } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import type { FocusTrap } from 'focus-trap'
import {
  useStorefrontAnnouncementReadAndDialogState,
} from '~/composables/useStorefrontAnnouncementReadAndDialogState'

const announcementDialogTitleId = 'storefront-announcement-dialog-title'
const announcementDialogPanelRef = ref<HTMLElement | null>(null)
const announcementDialogCloseButtonRef = ref<HTMLButtonElement | null>(null)
const { t } = useI18n()
const localePath = useLocalePath()
const {
  isAnnouncementDialogOpen,
  storefrontAnnouncementCards,
  closeAnnouncementDialog,
  isAnnouncementRead,
  markAnnouncementAsRead,
  openRegistrationDialog,
} = useStorefrontAnnouncementReadAndDialogState()

const isInternalAnnouncementLink = (value?: string) => Boolean(value?.startsWith('/') && !value.startsWith('//'))
const isExternalAnnouncementLink = (value?: string) => /^https?:\/\//i.test(value || '')

let announcementDialogFocusTrap: FocusTrap | null = null
let announcementDialogReturnFocusTarget: HTMLElement | null = null

watch(isAnnouncementDialogOpen, async (isOpen) => {
  if (!import.meta.client) return

  if (isOpen) {
    announcementDialogReturnFocusTarget = document.activeElement instanceof HTMLElement
      ? document.activeElement
      : null
    const { createFocusTrap } = await import('focus-trap')
    await nextTick()

    if (!isAnnouncementDialogOpen.value || !announcementDialogPanelRef.value || announcementDialogFocusTrap) return

    announcementDialogFocusTrap = createFocusTrap(announcementDialogPanelRef.value, {
      escapeDeactivates: false,
      returnFocusOnDeactivate: false,
      fallbackFocus: announcementDialogPanelRef.value,
    })
    announcementDialogFocusTrap.activate()
    announcementDialogCloseButtonRef.value?.focus({ preventScroll: true })
    return
  }

  announcementDialogFocusTrap?.deactivate()
  announcementDialogFocusTrap = null
  await nextTick()
  announcementDialogReturnFocusTarget?.focus({ preventScroll: true })
  announcementDialogReturnFocusTarget = null
})

onBeforeUnmount(() => {
  announcementDialogFocusTrap?.deactivate()
  announcementDialogFocusTrap = null
})
</script>

<style scoped>
.storefront-announcement-dialog__backdrop {
  background: rgba(15, 23, 42, 0.48);
  backdrop-filter: blur(3px);
}

.storefront-announcement-dialog__panel {
  width: min(100%, 32rem);
  max-height: 90vh;
  max-height: calc(100dvh - 1.5rem);
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1.2rem 1.2rem 0 0;
  background: var(--tz-card-surface);
  color: var(--tz-text-primary);
  box-shadow: 0 22px 70px rgba(15, 23, 42, 0.28);
}

.storefront-announcement-dialog__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1.1rem 1.25rem;
  border-bottom: 1px solid var(--tz-border-subtle);
}

.storefront-announcement-dialog__heading {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.7rem;
}

.storefront-announcement-dialog__icon {
  display: grid;
  width: 2.4rem;
  height: 2.4rem;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 9999px;
  background: var(--tz-site-accent-soft-surface);
  color: var(--tz-site-accent);
}

.storefront-announcement-dialog__heading h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 1.05rem;
  font-weight: 750;
  line-height: 1.3;
}

.storefront-announcement-dialog__content {
  padding: 1.1rem 1.25rem 1.25rem;
}

.storefront-announcement-dialog__list {
  display: grid;
  gap: 0.75rem;
  max-height: calc(100% - 4.7rem);
  overflow-y: auto;
  padding: 1rem 1.25rem calc(1rem + env(safe-area-inset-bottom, 0px));
}

.storefront-announcement-dialog__card {
  min-width: 0;
  padding: 0.9rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.85rem;
  background: var(--tz-card-surface);
}

.storefront-announcement-dialog__card--unread {
  border-color: #dc2626;
  background: rgba(185, 28, 28, 0.07);
}

.storefront-announcement-dialog__card-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.6rem;
}

.storefront-announcement-dialog__card-heading h3 {
  min-width: 0;
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 0.98rem;
  font-weight: 750;
  line-height: 1.4;
}

.storefront-announcement-dialog__status {
  flex: 0 0 auto;
  padding: 0.2rem 0.5rem;
  border-radius: 9999px;
  background: var(--tz-surface-muted);
  color: var(--tz-text-muted);
  font-size: 0.72rem;
  font-weight: 700;
  line-height: 1.3;
}

.storefront-announcement-dialog__status--unread {
  background: #fee2e2;
  color: #b91c1c;
}

.storefront-announcement-dialog__message {
  margin: 0.65rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.92rem;
  line-height: 1.65;
}

.storefront-announcement-dialog__membership-link {
  display: inline-flex;
  min-height: 2.75rem;
  align-items: center;
  gap: 0.4rem;
  margin-top: 1rem;
  color: var(--tz-site-accent);
  font-size: 0.9rem;
  font-weight: 700;
  text-decoration: underline;
  text-underline-offset: 0.2em;
}

.storefront-announcement-dialog__register-button {
  display: inline-flex;
  min-height: 2.45rem;
  align-items: center;
  gap: 0.4rem;
  margin-top: 0.65rem;
  padding: 0.55rem 0.85rem;
  border: 0;
  border-radius: 9999px;
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
  font: inherit;
  font-size: 0.84rem;
  font-weight: 750;
  cursor: pointer;
}

.storefront-announcement-dialog__membership-link svg {
  width: 1rem;
  height: 1rem;
}

.storefront-announcement-dialog__footer {
  padding: 0 1.25rem 1.25rem;
}

.storefront-announcement-dialog__read-button {
  display: inline-flex;
  min-height: 2.45rem;
  align-items: center;
  justify-content: center;
  margin-top: 0.85rem;
  padding: 0.55rem 0.85rem;
  border: 1px solid #dc2626;
  border-radius: 9999px;
  background: #fff;
  color: #b91c1c;
  font: inherit;
  font-size: 0.9rem;
  font-weight: 750;
  cursor: pointer;
}

.storefront-announcement-dialog-enter-active,
.storefront-announcement-dialog-leave-active {
  transition: opacity 180ms ease;
}

.storefront-announcement-dialog-enter-from,
.storefront-announcement-dialog-leave-to {
  opacity: 0;
}

@media (min-width: 768px) {
  .storefront-announcement-dialog__panel {
    border-radius: 1.2rem;
  }

  .storefront-announcement-dialog__list {
    max-height: min(70vh, 34rem);
  }
}

@media (prefers-reduced-motion: reduce) {
  .storefront-announcement-dialog-enter-active,
  .storefront-announcement-dialog-leave-active {
    transition-duration: 0.01ms;
  }
}
</style>

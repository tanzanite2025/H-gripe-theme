<template>
  <div class="storefront-customer-service-chat-loading" aria-hidden="true">
    <div class="storefront-customer-service-chat-loading__backdrop" @click="closeChat" />
    <div class="storefront-customer-service-chat-loading__stage">
      <section class="storefront-customer-service-chat-loading__panel">
        <div class="storefront-customer-service-chat-loading__toolbar">
          <span class="storefront-customer-service-chat-loading__close-placeholder" />
        </div>
        <div class="storefront-customer-service-chat-loading__agent">
          <span class="storefront-customer-service-chat-loading__avatar" />
          <span class="storefront-customer-service-chat-loading__agent-copy">
            <span class="storefront-customer-service-chat-loading__line storefront-customer-service-chat-loading__line--name" />
            <span class="storefront-customer-service-chat-loading__line storefront-customer-service-chat-loading__line--detail" />
          </span>
        </div>
        <div class="storefront-customer-service-chat-loading__body">
          <span class="storefront-customer-service-chat-loading__spinner" />
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useChatWidget } from '~/composables/useChatWidget'

const { closeChat } = useChatWidget()
</script>

<style scoped>
.storefront-customer-service-chat-loading {
  position: fixed;
  z-index: 10050;
  inset: 0;
  display: flex;
  box-sizing: border-box;
  justify-content: flex-end;
  padding: var(--tz-safe-area-top, 0px) var(--tz-safe-area-right, 0px)
    var(--tz-safe-area-bottom, 0px) var(--tz-safe-area-left, 0px);
  pointer-events: none;
}

.storefront-customer-service-chat-loading__backdrop {
  position: absolute;
  inset: 0;
  background: rgba(15, 23, 42, 0.24);
  backdrop-filter: blur(2px);
  pointer-events: auto;
}

.storefront-customer-service-chat-loading__stage {
  position: relative;
  display: flex;
  width: clamp(22.5rem, 42vw, 47.5rem);
  max-width: min(47.5rem, calc(100vw - 2.5rem));
  height: 100%;
  min-height: 0;
  pointer-events: auto;
}

.storefront-customer-service-chat-loading__panel {
  display: flex;
  width: 100%;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--tz-border-subtle);
  border-right: 0;
  border-radius: 1.25rem 0 0 1.25rem;
  background: var(--tz-card-surface);
  box-shadow: -12px 0 32px rgba(15, 23, 42, 0.2);
}

.storefront-customer-service-chat-loading__toolbar {
  display: flex;
  height: 3.25rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: flex-end;
  border-bottom: 1px solid var(--tz-border-subtle);
  background: rgba(241, 245, 249, 0.72);
  padding: 0 0.75rem;
}

.storefront-customer-service-chat-loading__close-placeholder,
.storefront-customer-service-chat-loading__avatar,
.storefront-customer-service-chat-loading__line {
  background: var(--tz-surface-subtle);
}

.storefront-customer-service-chat-loading__close-placeholder {
  width: 2rem;
  height: 2rem;
  border-radius: 9999px;
}

.storefront-customer-service-chat-loading__agent {
  display: flex;
  min-height: 5rem;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.75rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  padding: 0.75rem 1rem;
}

.storefront-customer-service-chat-loading__avatar {
  width: 2.5rem;
  height: 2.5rem;
  flex: 0 0 auto;
  border-radius: 9999px;
}

.storefront-customer-service-chat-loading__agent-copy {
  display: grid;
  width: min(14rem, 65%);
  gap: 0.5rem;
}

.storefront-customer-service-chat-loading__line {
  display: block;
  height: 0.55rem;
  border-radius: 9999px;
}

.storefront-customer-service-chat-loading__line--name {
  width: 72%;
}

.storefront-customer-service-chat-loading__line--detail {
  width: 48%;
  opacity: 0.65;
}

.storefront-customer-service-chat-loading__body {
  display: grid;
  min-height: 0;
  flex: 1 1 auto;
  place-items: center;
}

.storefront-customer-service-chat-loading__spinner {
  width: 1.5rem;
  height: 1.5rem;
  border: 2px solid rgba(5, 150, 105, 0.2);
  border-top-color: #059669;
  border-radius: 9999px;
  animation: storefront-customer-service-chat-spin 800ms linear infinite;
}

@keyframes storefront-customer-service-chat-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 767px) {
  .storefront-customer-service-chat-loading__stage {
    width: 100%;
    max-width: 100%;
  }

  .storefront-customer-service-chat-loading__panel {
    border-radius: 1rem 0 0 1rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .storefront-customer-service-chat-loading__spinner {
    animation: none;
  }
}
</style>

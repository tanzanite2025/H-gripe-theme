<template>
  <div class="account-login-prompt">
    <div class="account-login-prompt__actions">
      <button type="button" class="account-login-prompt__primary" @click="$emit('login')">
        {{ t('authModal.actions.signIn', 'Sign in') }}
      </button>
      <button type="button" class="account-login-prompt__secondary" @click="$emit('register')">
        {{ t('authModal.actions.signUp', 'Create account') }}
      </button>
    </div>

    <div
      class="account-login-prompt__preview"
      :aria-label="t('accountSidebar.loginPrompt.featuresLabel', 'Account features')"
    >
      <div v-for="feature in features" :key="feature.id" class="account-login-prompt__feature">
        <Icon :name="feature.icon" />
        <div>
          <strong>{{ t(feature.titleKey, feature.title) }}</strong>
          <span>{{ t(feature.descKey, feature.desc) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'

defineEmits<{
  (event: 'login'): void
  (event: 'register'): void
}>()

const { t } = useI18n()

const features = [
  {
    id: 'points',
    icon: 'lucide:gem',
    titleKey: 'accountSidebar.features.points.title',
    title: 'Points',
    descKey: 'accountSidebar.features.points.desc',
    desc: 'Membership level and points balance',
  },
  {
    id: 'wishlist',
    icon: 'lucide:heart',
    titleKey: 'accountSidebar.features.wishlist.title',
    title: 'Wishlist',
    descKey: 'accountSidebar.features.wishlist.desc',
    desc: 'Saved products and quick add-to-cart',
  },
  {
    id: 'cart',
    icon: 'lucide:shopping-cart',
    titleKey: 'accountSidebar.features.cart.title',
    title: 'Cart',
    descKey: 'accountSidebar.features.cart.desc',
    desc: 'Review products and checkout faster',
  },
  {
    id: 'addresses',
    icon: 'lucide:map-pin',
    titleKey: 'accountSidebar.features.addresses.title',
    title: 'Addresses',
    descKey: 'accountSidebar.features.addresses.desc',
    desc: 'Prepare shipping details for checkout',
  },
]
</script>

<style scoped>
.account-login-prompt {
  display: flex;
  min-height: 0;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 1rem;
}

.account-login-prompt__actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.7rem;
}

.account-login-prompt__primary,
.account-login-prompt__secondary {
  min-height: var(--tz-pill-button-min-height);
  border-radius: 999px;
  font-size: 14px;
  font-weight: 800;
  transition: transform 0.18s ease, filter 0.18s ease, background 0.18s ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  line-height: var(--tz-pill-button-line-height);
  padding-block: var(--tz-pill-button-padding-block);
}

.account-login-prompt__primary {
  border: 1px solid var(--tz-border-strong);
  background: #ffffff;
  color: var(--tz-text-primary);
}

.account-login-prompt__secondary {
  border: 1px solid var(--tz-border-subtle);
  background: var(--tz-surface-subtle);
  color: var(--tz-text-primary);
}

.account-login-prompt__primary:hover,
.account-login-prompt__secondary:hover {
  transform: translateY(-1px);
  filter: brightness(1.05);
}

.account-login-prompt__preview {
  display: grid;
  grid-template-columns: 1fr;
  gap: 0.7rem;
}

.account-login-prompt__feature {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.75rem;
  align-items: center;
  border-radius: 1.1rem;
  background: var(--tz-surface-subtle);
  padding: 0.8rem;
}

.account-login-prompt__feature :deep(svg) {
  width: 1.1rem;
  height: 1.1rem;
  color: #059669;
}

.account-login-prompt__feature strong,
.account-login-prompt__feature span {
  display: block;
}

.account-login-prompt__feature strong {
  color: var(--tz-text-primary);
  font-size: 14px;
}

.account-login-prompt__feature span {
  margin-top: 0.1rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.4;
}
</style>


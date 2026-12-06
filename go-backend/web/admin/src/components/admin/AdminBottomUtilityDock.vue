<template>
  <footer class="admin-bottom-utility-dock">
    <nav class="admin-bottom-utility-dock__menu" :aria-label="t('layout.utilityDock')">
      <slot />
    </nav>
  </footer>
</template>

<script setup lang="ts">
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
</script>

<style scoped>
.admin-bottom-utility-dock {
  position: fixed;
  right: max(1rem, env(safe-area-inset-right));
  bottom: max(1rem, env(safe-area-inset-bottom));
  z-index: 30;
  display: flex;
  justify-content: flex-end;
  padding: 0;
  pointer-events: none;
}

.admin-bottom-utility-dock__menu {
  display: flex;
  max-width: 100%;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 0.75rem;
  pointer-events: auto;
}
</style>

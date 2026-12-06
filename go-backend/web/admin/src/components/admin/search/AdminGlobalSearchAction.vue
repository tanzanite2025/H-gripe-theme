<template>
  <Dialog v-model:open="globalSearchOpen">
    <div class="inline-flex items-center justify-center rounded-full border border-border/80 bg-background/80 p-1 shadow-sm">
      <Tooltip>
        <TooltipTrigger as-child>
          <DialogTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="size-8 rounded-full"
              :aria-label="t('adminGlobalSearch.open')"
            >
              <Search class="size-5" aria-hidden="true" />
            </Button>
          </DialogTrigger>
        </TooltipTrigger>
        <TooltipContent side="bottom" :side-offset="8">
          {{ t('adminGlobalSearch.title') }}
        </TooltipContent>
      </Tooltip>
    </div>

    <AdminGlobalSearchDialog
      v-if="globalSearchOpen"
      :navigation-items="navigationItems"
      @request-close="globalSearchOpen = false"
    />
  </Dialog>
</template>

<script setup lang="ts">
import { defineAsyncComponent, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Search } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogTrigger } from '@/components/ui/dialog'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import type { AdminNavigationItem } from '@/lib/adminNavigation'
import { useAdminI18n } from '@/i18n'

defineProps<{ navigationItems: AdminNavigationItem[] }>()

const AdminGlobalSearchDialog = defineAsyncComponent(
  () => import('@/components/admin/search/AdminGlobalSearchDialog.vue'),
)
const { t } = useAdminI18n()
const route = useRoute()
const globalSearchOpen = ref(false)

watch(() => route.fullPath, () => { globalSearchOpen.value = false })
</script>

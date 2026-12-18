<template>
  <header class="uds-header-box px-4 py-3 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
    <div class="relative z-10">
      <span class="text-[14px] font-black uppercase tracking-widest text-muted-foreground/60 block">{{ t('dashboard.overview') }}</span>
      <h1 class="text-lg font-black tracking-tighter uppercase text-foreground">{{ t('dashboard.title') }}</h1>
    </div>
    <div class="relative z-10 flex items-center gap-1.5 text-[14px] font-mono font-bold text-muted-foreground/75 bg-background/70 backdrop-blur-xs px-3 py-1 rounded-full border border-dashed border-border/80">
      <CalendarDays class="size-3.5 text-primary" />
      <span>{{ currentDate }}</span>
    </div>
  </header>
</template>

<script setup lang="ts">
import { CalendarDays } from '@lucide/vue'
import { useAdminI18n } from '@/i18n'

defineProps<{
  currentDate: string
}>()

const { t } = useAdminI18n()
</script>

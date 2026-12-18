<template>
  <section class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4" :aria-label="t('dashboard.metricSection')">
    <button
      v-for="metric in metricCards"
      :key="metric.key"
      type="button"
      class="group relative flex min-h-31 flex-col justify-between rounded-[24px] border border-dashed border-border/80 bg-card p-4 text-left text-card-foreground overflow-hidden shadow-xs transition-all hover:-translate-y-px hover:border-primary/40 focus-visible:outline-none"
      @click="emit('navigate', metric.path)"
    >
      <div class="relative z-10 flex items-start justify-between gap-3">
        <div class="min-w-0">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/60">{{ metric.label }}</span>
          <strong class="mt-1 block truncate text-2xl font-black tracking-tighter tabular-nums text-foreground">{{ metric.value }}</strong>
        </div>
        <span class="flex size-9 shrink-0 items-center justify-center rounded-full" :class="metricToneClass(metric.tone)">
          <component :is="metric.icon" class="size-4" />
        </span>
      </div>
      <div class="relative z-10 flex items-center justify-between gap-2 text-[14px] font-mono text-muted-foreground/75">
        <span class="uppercase tracking-widest font-black text-[14px] opacity-60">{{ metric.detailLabel }}</span>
        <strong class="font-bold tabular-nums text-foreground/80">{{ metric.detailValue }}</strong>
      </div>
    </button>
  </section>
</template>

<script setup lang="ts">
import type { DashboardMetricCard, DashboardMetricToneClass } from '@/modules/dashboard/dashboardTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  metricCards?: DashboardMetricCard[]
  metricToneClass: DashboardMetricToneClass
}>(), {
  metricCards: () => []
})

const emit = defineEmits<{
  (event: 'navigate', path: string): void
}>()
</script>


<template>
  <section
    :class="[
      'grid gap-2 sm:grid-cols-2',
      twoColumnMobileLayout ? 'grid-cols-2' : 'grid-cols-1',
      compact
        ? 'xl:grid-cols-[repeat(8,minmax(0,1fr))]'
        : 'xl:grid-cols-[repeat(auto-fit,minmax(170px,1fr))]'
    ]"
    :aria-label="t('common.pageStatistics')"
  >
    <component
      v-for="item in items"
      :key="item.key || item.label"
      :is="item.onClick ? 'button' : 'div'"
      :type="item.onClick ? 'button' : undefined"
      :disabled="item.onClick ? item.disabled : undefined"
      :aria-label="item.onClick ? t('common.statActionLabel', { label: item.label, value: item.value, action: item.actionLabel || t('common.clickToView') }) : undefined"
      :title="item.onClick ? item.actionLabel : undefined"
      :class="[
        'group relative flex min-h-14 items-center justify-between overflow-hidden rounded-lg border border-dashed border-border/80 bg-card text-card-foreground text-left shadow-xs transition-all hover:border-primary/40',
        compact ? 'gap-2 px-2.5 py-2' : 'gap-3 px-3 py-2.5',
        twoColumnMobileLayout && 'max-sm:items-start max-sm:px-2.5 max-sm:py-2',
        item.onClick && 'cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2',
        item.onClick && item.disabled && 'cursor-wait opacity-60'
      ]"
      @click="item.onClick?.()"
    >
      <div :class="['relative z-10 flex min-w-0 flex-1 items-baseline', compact ? 'gap-1.5' : 'gap-2', twoColumnMobileLayout && 'max-sm:flex-col max-sm:items-stretch max-sm:gap-1']">
        <span :class="['min-w-0 truncate text-[14px] font-black uppercase tracking-widest text-muted-foreground/60', twoColumnMobileLayout && 'max-sm:whitespace-normal max-sm:pe-7 max-sm:tracking-normal']">{{ item.label }}</span>
        <strong :class="['shrink-0 truncate font-black tabular-nums text-foreground', compact ? 'text-lg' : 'text-xl', twoColumnMobileLayout && 'max-sm:whitespace-normal max-sm:break-all']">{{ item.value }}</strong>
      </div>
      <span
        v-if="item.icon"
        aria-hidden="true"
        :class="[
          'relative z-10 flex shrink-0 items-center justify-center rounded-full',
          compact ? 'size-7' : 'size-8',
          toneClass(item.tone),
          twoColumnMobileLayout && 'max-sm:absolute max-sm:end-2.5 max-sm:top-2 max-sm:size-6'
        ]"
      >
        <component :is="item.icon" :class="compact ? 'size-3.5' : 'size-4'" />
      </span>
    </component>
  </section>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

type AdminStatTone = 'blue' | 'green' | 'amber' | 'coral' | 'gray'

interface AdminStatItem {
  key?: string
  label: string
  value: string | number
  icon?: Component
  tone?: string
  onClick?: () => void
  disabled?: boolean
  actionLabel?: string
}

defineProps<{
  items: AdminStatItem[]
  compact?: boolean
  twoColumnMobileLayout?: boolean
}>()

const toneClass = (tone?: string) => {
  const tones: Record<AdminStatTone, string> = {
    blue: 'bg-blue-50 text-blue-700',
    green: 'bg-emerald-50 text-emerald-700',
    amber: 'bg-amber-50 text-amber-700',
    coral: 'bg-rose-50 text-rose-700',
    gray: 'bg-muted text-muted-foreground'
  }
  return tone && tone in tones ? tones[tone as AdminStatTone] : tones.gray
}
</script>

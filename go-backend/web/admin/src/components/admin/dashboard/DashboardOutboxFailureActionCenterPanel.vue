<template>
  <Card class="gap-0 rounded-[24px] border-dashed border-border/80 py-0 shadow-none" :aria-busy="state.loading">
    <CardHeader class="flex flex-col gap-3 border-b border-dashed border-border/70 py-4 sm:flex-row sm:items-center sm:justify-between">
      <div class="space-y-1">
        <CardTitle class="flex items-center gap-2 text-base font-bold"><ShieldAlert class="size-4 text-amber-600" />{{ t('dashboard.followUp.title') }}</CardTitle>
        <CardDescription class="max-w-3xl text-sm leading-relaxed">{{ t('dashboard.followUp.description') }}</CardDescription>
      </div>
      <div class="flex shrink-0 flex-wrap items-center gap-2">
        <Button variant="outline" size="sm" :disabled="state.loading" @click="emit('refresh')"><RefreshCw :class="['size-3.5', state.loading ? 'animate-spin' : '']" />{{ t('dashboard.followUp.refresh') }}</Button>
        <Button v-if="!listMode" variant="ghost" size="sm" @click="emit('open-follow-up-list')">{{ t('dashboard.followUp.openList') }}<ArrowRight class="size-3.5" /></Button>
      </div>
    </CardHeader>
    <CardContent class="space-y-4 p-4">
      <details class="rounded-xl bg-muted/40 p-3 text-sm leading-relaxed" :open="listMode">
        <summary class="cursor-pointer font-bold">{{ t('dashboard.followUp.guideSummary') }}</summary>
        <ol class="mt-3 list-decimal space-y-2 pl-5">
          <li>{{ t('dashboard.followUp.guideStepOne') }}</li>
          <li>{{ t('dashboard.followUp.guideStepTwo') }}</li>
          <li>{{ t('dashboard.followUp.guideStepThree') }}</li>
          <li>{{ t('dashboard.followUp.guideStepFour') }}</li>
        </ol>
        <p class="mt-3 text-[14px] text-muted-foreground">{{ t('dashboard.followUp.coverageNote') }}</p>
      </details>
      <p v-if="state.loading" role="status" class="py-3 text-sm text-muted-foreground">{{ t('dashboard.followUp.loading') }}</p>
      <div v-else-if="state.loadError || !state.outboxFailures || state.outboxFailures.status === 'unavailable'" role="alert" class="rounded-xl border border-amber-500/40 bg-amber-500/10 p-4 text-sm text-amber-700 dark:text-amber-400">
        <p class="font-bold">{{ t('dashboard.followUp.unavailableTitle') }}</p><p class="mt-1">{{ t('dashboard.followUp.unavailableDescription') }}</p>
      </div>
      <template v-else>
        <div class="flex flex-wrap items-center gap-3 text-sm">
          <span class="rounded-full bg-muted px-3 py-1 font-bold">{{ t('dashboard.followUp.totalCount', { count: state.outboxFailures.total_count }) }}</span>
          <span class="text-rose-700 dark:text-rose-400">{{ t('dashboard.followUp.manualAttentionCount', { count: state.outboxFailures.manual_attention_count }) }}</span>
          <span class="text-amber-700 dark:text-amber-400">{{ t('dashboard.followUp.automaticRetryCount', { count: state.outboxFailures.automatic_retry_count }) }}</span>
        </div>
        <p class="text-[14px] text-muted-foreground">{{ t('dashboard.followUp.visibilityNote') }} <template v-if="state.lastSuccessfulTimestamp">{{ t('dashboard.followUp.snapshotTime', { time: formatBusinessFollowUpSnapshotTime(state.lastSuccessfulTimestamp) }) }}</template></p>
        <p v-if="state.selectedEventNotice" role="status" class="rounded-xl bg-amber-500/10 p-3 text-sm text-amber-700 dark:text-amber-400">{{ state.selectedEventNotice }}</p>
        <p v-if="state.outboxFailures.total_count === 0 && !state.selectedEventOutsidePreview" class="py-3 text-sm text-muted-foreground">{{ t('dashboard.followUp.noVisibleFailures') }}</p>
        <template v-else>
          <div v-if="listMode" class="flex flex-wrap gap-2" :aria-label="t('dashboard.followUp.filterLoadedItems')">
            <Button v-for="filter in processingStateFilters" :key="filter.value" size="sm" :variant="state.selectedProcessingState === filter.value ? 'default' : 'outline'" :aria-pressed="state.selectedProcessingState === filter.value" @click="emit('update-processing-state', filter.value)">{{ filter.label }}</Button>
          </div>
          <div class="space-y-4">
            <DashboardBusinessFollowUpImpactAndNextStepsCard v-for="item in state.visibleBusinessFollowUps" :key="item.id" :item="item" :highlighted="listMode && item.id === state.selectedEventId" :show-follow-up-detail-link="!listMode" />
          </div>
          <p v-if="state.visibleBusinessFollowUps.length === 0" class="text-sm text-muted-foreground">{{ t('dashboard.followUp.noMatchingItems') }}</p>
          <p class="text-[14px] leading-relaxed text-muted-foreground">{{ t('dashboard.followUp.sortNote') }}</p>
          <p class="text-[14px] leading-relaxed text-muted-foreground">
            {{ listMode ? t('dashboard.followUp.listLimitNote', { count: state.outboxFailures.items.length }) : t('dashboard.followUp.homeLimitNote') }}
            <template v-if="state.selectedEventOutsidePreview"> {{ t('dashboard.followUp.selectedOutsidePreviewNote') }}</template>
          </p>
        </template>
      </template>
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight, RefreshCw, ShieldAlert } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import DashboardBusinessFollowUpImpactAndNextStepsCard from './DashboardBusinessFollowUpImpactAndNextStepsCard.vue'
import type { DashboardBusinessFollowUpPanelState } from '@/modules/dashboard/dashboardBusinessFollowUpPresentationTypes'
import { useAdminI18n } from '@/i18n'

withDefaults(defineProps<{ listMode?: boolean; state: DashboardBusinessFollowUpPanelState }>(), { listMode: false })
const { locale, t } = useAdminI18n()
const emit = defineEmits<{
  refresh: []
  'open-follow-up-list': []
  'update-processing-state': [value: string]
}>()
const processingStateFilters = computed(() => [
  { value: 'all', label: t('dashboard.followUp.filterAll') },
  { value: 'manual_attention', label: t('dashboard.followUp.filterManualAttention') },
  { value: 'automatic_retry_scheduled', label: t('dashboard.followUp.filterAutomaticRetry') },
])
function formatBusinessFollowUpSnapshotTime(timestamp: string): string {
  return new Date(timestamp).toLocaleString(locale.value, { hour12: false })
}
</script>

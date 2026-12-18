<template>
  <article :id="`business-follow-up-${item.id}`" class="min-w-0 space-y-4 rounded-2xl border border-border/80 bg-background p-4" :class="highlighted ? 'ring-2 ring-primary' : ''">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0 space-y-1">
        <p class="text-[14px] text-muted-foreground">{{ item.category }} · {{ t('dashboard.followUp.itemNumber', { id: item.id }) }}</p>
        <h3 class="break-words text-sm font-bold">{{ item.title }}</h3>
        <p v-if="item.related_record" class="break-words text-sm text-muted-foreground">{{ item.related_record.label }}</p>
      </div>
      <span class="rounded-full px-3 py-1 text-[14px] font-bold" :class="isManualAttention ? 'bg-rose-500/10 text-rose-700 dark:text-rose-400' : 'bg-amber-500/10 text-amber-700 dark:text-amber-400'">
        {{ isManualAttention ? t('dashboard.followUp.manualAttention') : t('dashboard.followUp.automaticRetryScheduled') }}
      </span>
    </div>
    <div class="space-y-1 text-sm leading-relaxed">
      <p class="font-bold">{{ t('dashboard.followUp.businessImpact') }}</p>
      <p>{{ item.business_impact }}</p>
    </div>
    <div class="rounded-xl bg-muted/50 p-3 text-[14px] leading-relaxed text-muted-foreground">
      <p><span class="font-bold text-foreground">{{ t('dashboard.followUp.currentStatus') }}</span>{{ item.reason_summary }}</p>
      <p class="mt-1">{{ t('dashboard.followUp.attemptCount', { attempts: item.attempts, maxAttempts: item.max_attempts, nextStep: isManualAttention ? t('dashboard.followUp.manualAttentionNext') : t('dashboard.followUp.automaticRetryNext') }) }}</p>
      <p v-if="item.next_retry_at" class="mt-1">
        {{ t('dashboard.followUp.nextRetryAt', { time: formatBusinessFollowUpTimestamp(item.next_retry_at) }) }}
        <span v-if="new Date(item.next_retry_at).getTime() <= Date.now()">{{ t('dashboard.followUp.retryTimeReached') }}</span>
      </p>
      <p class="mt-1">{{ t('dashboard.followUp.taskCreatedAt', { time: formatBusinessFollowUpTimestamp(item.created_at) }) }} · {{ t('dashboard.followUp.lastAttemptAt', { time: item.last_attempt_at ? formatBusinessFollowUpTimestamp(item.last_attempt_at) : t('dashboard.followUp.noAttemptTime') }) }}</p>
      <p class="mt-1">{{ t('dashboard.followUp.taskCreatedTimeNote') }}</p>
    </div>
    <div class="space-y-2 text-sm leading-relaxed">
      <p class="font-bold">{{ t('dashboard.followUp.nextSteps') }}</p>
      <ol class="list-decimal space-y-1 pl-5">
        <li v-for="step in item.sales_next_steps" :key="step">{{ step }}</li>
      </ol>
      <p><span class="font-bold">{{ t('dashboard.followUp.contactTeam') }}</span>{{ item.responsible_team }}</p>
      <p v-if="item.related_record_notice" class="text-[14px] text-amber-700 dark:text-amber-400">{{ item.related_record_notice }}</p>
    </div>
    <div class="flex flex-wrap gap-2">
      <Button v-if="item.related_record?.path && authStore.hasPermission(item.related_record.required_permission)" variant="outline" size="sm" @click="router.push(item.related_record.path)">{{ relatedRecordActionLabel }}</Button>
      <Button variant="outline" size="sm" @click="copyBusinessFollowUpExplanation">{{ t('dashboard.followUp.copyExplanation') }}</Button>
      <Button v-if="showFollowUpDetailLink" variant="ghost" size="sm" @click="router.push({ path: '/dashboard/business-follow-ups', query: { event_id: String(item.id) } })">{{ t('dashboard.followUp.viewFollowUpDetails') }}</Button>
      <Button v-if="authStore.hasPermission('ops:view')" variant="ghost" size="sm" @click="router.push({ path: '/ops/outbox-failures', query: { event_id: String(item.id) } })">{{ t('dashboard.followUp.viewTechnicalDetails') }}</Button>
    </div>
    <p class="text-[14px] text-muted-foreground">{{ t('dashboard.followUp.copyNotice') }}</p>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import type { DashboardBusinessFollowUpItem } from '@/api/dashboardCommandCenterOutboxFailures'
import { useAdminI18n } from '@/i18n'

const props = withDefaults(defineProps<{ item: DashboardBusinessFollowUpItem; highlighted?: boolean; showFollowUpDetailLink?: boolean }>(), { highlighted: false, showFollowUpDetailLink: false })
const authStore = useAuthStore()
const router = useRouter()
const { locale, t } = useAdminI18n()
const isManualAttention = computed(() => props.item.processing_state === 'manual_attention')
const relatedRecordActionLabel = computed(() => {
  const path = props.item.related_record?.path || ''
  if (path.startsWith('/orders/')) return t('dashboard.followUp.relatedOrder')
  if (path.startsWith('/support/')) return t('dashboard.followUp.customerConversation')
  if (path.startsWith('/google-merchant')) return t('dashboard.followUp.merchantProducts')
  return t('dashboard.followUp.products')
})

function formatBusinessFollowUpTimestamp(timestamp: string): string {
  return new Date(timestamp).toLocaleString(locale.value, { hour12: false })
}

async function copyBusinessFollowUpExplanation(): Promise<void> {
  const item = props.item
  const explanation = [
    t('dashboard.followUp.copiedItemHeading', { id: item.id, title: item.title }),
    t('dashboard.followUp.copiedRelatedBusiness', { label: item.related_record?.label || item.related_record_notice }),
    t('dashboard.followUp.copiedBusinessImpact', { impact: item.business_impact }),
    t('dashboard.followUp.copiedCurrentStatus', { status: item.reason_summary }),
    t('dashboard.followUp.copiedProcessingState', { state: isManualAttention.value ? t('dashboard.followUp.manualAttentionNext') : t('dashboard.followUp.automaticRetryNext') }),
    t('dashboard.followUp.copiedAttemptCount', { attempts: item.attempts, maxAttempts: item.max_attempts }),
    ...(item.next_retry_at ? [t('dashboard.followUp.nextRetryAt', { time: formatBusinessFollowUpTimestamp(item.next_retry_at) })] : []),
    t('dashboard.followUp.taskCreatedAt', { time: formatBusinessFollowUpTimestamp(item.created_at) }),
    t('dashboard.followUp.lastAttemptAt', { time: item.last_attempt_at ? formatBusinessFollowUpTimestamp(item.last_attempt_at) : t('dashboard.followUp.noAttemptTime') }),
    t('dashboard.followUp.contactTeam') + item.responsible_team,
    t('dashboard.followUp.nextSteps'), ...item.sales_next_steps.map((step, index) => `${index + 1}. ${step}`),
    t('dashboard.followUp.copiedResolutionNote'),
  ].join('\n')
  try {
    await navigator.clipboard.writeText(explanation)
    toast.success(t('dashboard.followUp.copySuccess'))
  } catch {
    toast.error(t('dashboard.followUp.copyFailed'))
  }
}
</script>

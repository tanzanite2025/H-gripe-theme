<template>
  <section class="membership-daily-check-in" :aria-label="t('accountSidebar.points.checkInTitle', 'Daily check-in')">
    <div class="membership-daily-check-in__copy">
      <strong>{{ t('accountSidebar.points.checkInTitle', 'Daily check-in') }}</strong>
      <p v-if="props.basePoints > 0">
        {{ t('accountSidebar.points.checkInDescription', { points: props.basePoints }) }}
      </p>
    </div>
    <button type="button" :disabled="checkInLoading || checkInCompleted" @click="submitDailyCheckIn">
      <Icon name="lucide:calendar-check" aria-hidden="true" />
      {{ checkInButtonLabel }}
    </button>
    <p v-if="checkInStatus" class="membership-daily-check-in__status" aria-live="polite">
      {{ checkInStatus }}
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from '#imports'
import { useAuth } from '~/composables/useAuth'
import { ApiRequestError } from '~/composables/useApiRequest'

const props = withDefaults(defineProps<{
  basePoints?: number
}>(), {
  basePoints: 0,
})

const emit = defineEmits<{
  (event: 'check-in-complete'): void
}>()

const { t } = useI18n()
const auth = useAuth()
const checkInLoading = ref(false)
const checkInCompleted = ref(false)
const checkInStatus = ref('')

const checkInButtonLabel = computed(() => {
  if (checkInLoading.value) return t('accountSidebar.points.checkInPending', 'Checking in…')
  if (checkInCompleted.value) return t('accountSidebar.points.checkInDoneLabel', 'Checked in today')
  return t('accountSidebar.points.checkInButton', 'Check in')
})

const submitDailyCheckIn = async () => {
  if (checkInLoading.value || checkInCompleted.value) return

  checkInLoading.value = true
  checkInStatus.value = ''
  try {
    const response = await auth.request<{
      points?: number
      data?: { points?: number }
    }>('/marketing/loyalty/checkin', { method: 'POST' })
    const result = response && typeof response === 'object' && response.data
      ? response.data
      : response
    const earnedPoints = Number(result?.points ?? 0)

    checkInCompleted.value = true
    checkInStatus.value = t('accountSidebar.points.checkInReward', {
      points: earnedPoints,
    })
    emit('check-in-complete')
  } catch (error) {
    const backendError = error instanceof ApiRequestError && error.payload && typeof error.payload === 'object'
      ? error.payload.error
      : null
    const message = String(backendError || (error instanceof Error ? error.message : '')).toLowerCase()
    if (message.includes('already checked in today')) {
      checkInCompleted.value = true
      checkInStatus.value = t('accountSidebar.points.checkInAlreadyDone', 'You have already checked in today.')
    } else {
      checkInStatus.value = t('accountSidebar.points.checkInFailed', 'Check-in failed. Please try again later.')
    }
  } finally {
    checkInLoading.value = false
  }
}
</script>

<style scoped>
.membership-daily-check-in {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.6rem 0.9rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1rem;
  background: var(--tz-input-surface);
  padding: 0.85rem;
}

.membership-daily-check-in__copy strong {
  color: var(--tz-text-primary);
  font-size: 0.95rem;
  font-weight: 850;
}

.membership-daily-check-in__copy p,
.membership-daily-check-in__status {
  margin: 0.25rem 0 0;
  color: var(--tz-text-secondary);
  font-size: var(--tz-type-micro-label);
  line-height: 1.4;
}

.membership-daily-check-in button {
  display: inline-flex;
  min-height: 2.65rem;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  border-radius: 999px;
  background: var(--tz-site-accent);
  color: #fff;
  padding: 0 1rem;
  font-size: 14px;
  font-weight: 850;
  white-space: nowrap;
}

.membership-daily-check-in button:disabled {
  cursor: default;
  opacity: 0.65;
}

.membership-daily-check-in button :deep(svg) {
  width: 1rem;
  height: 1rem;
}

.membership-daily-check-in__status {
  grid-column: 1 / -1;
}

@media (max-width: 380px) {
  .membership-daily-check-in {
    grid-template-columns: minmax(0, 1fr);
  }

  .membership-daily-check-in button {
    width: 100%;
  }
}
</style>

<template>
  <form class="subscription-opt-in space-y-2" novalidate @submit.prevent="handleSubmit">
    <HoneypotField
      v-model="corporateTaxNumber"
      name="corporate_tax_number"
      label="Corporate tax number"
    />
    <label v-if="label" class="block text-[14px] font-medium tz-text-secondary mb-2 tracking-wide uppercase text-center">
      {{ label }}
    </label>
    <div class="subscription-opt-in__control">
      <input
        type="email"
        v-model="email"
        :placeholder="placeholder || t('footer.subscription.placeholder')"
        :aria-label="t('footer.subscription.emailLabel')"
        :aria-invalid="errorMessage === 'footer.subscription.invalidEmail' || undefined"
        class="subscription-opt-in__input rounded-full bg-[var(--tz-input-surface)] border-none tz-text-primary placeholder:tz-text-muted text-sm shadow-md focus:shadow-md focus:outline-none transition-all"
        :disabled="loading"
        required
        autocomplete="email"
      />
      <button
        type="submit"
        class="subscription-opt-in__button flex shrink-0 items-center justify-center rounded-full bg-white text-sm font-semibold text-[#0b1020] shadow-md transition-all hover:shadow-md active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-70"
        :disabled="loading"
      >
        <span v-if="loading" class="flex items-center gap-1.5">
          <svg class="animate-spin h-3.5 w-3.5 text-[#0b1020]" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
          </svg>
          {{ loadingText || t('footer.subscription.loading') }}
        </span>
        <span v-else>{{ buttonLabel || t('footer.subscription.button') }}</span>
      </button>
    </div>

    <p
      v-if="successMessage"
      role="status"
      class="text-[14px] text-emerald-600 text-center mt-2 font-medium"
    >
      {{ t(successMessage) }}
    </p>

    <p
      v-if="errorMessage"
      role="alert"
      class="text-[14px] text-red-400 text-center mt-2"
    >
      {{ t(errorMessage) }}
    </p>
  </form>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import HoneypotField from '~/components/security/HoneypotField.vue'

interface SubscriptionSubmitResponse {
  message?: string
  data?: unknown
  error?: string
  success?: boolean
}

interface FormTimingTokenResponse {
  token?: string
  expires_in?: number
}

const props = withDefaults(
  defineProps<{
    label?: string
    placeholder?: string
    buttonLabel?: string
    loadingText?: string
    endpointPath?: string
  }>(),
  {
    label: '',
    placeholder: '',
    buttonLabel: '',
    loadingText: '',
    endpointPath: '/subscriptions',
  }
)

const emit = defineEmits<{
  (e: 'subscribed', payload: SubscriptionSubmitResponse): void
}>()

const { locale, t } = useI18n()
const { request } = useApiRequest()

const email = ref('')
const corporateTaxNumber = ref('')
const loading = ref(false)
const successMessage = ref('')
const errorMessage = ref('')
const timingToken = ref('')

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

const loadTimingToken = async () => {
  try {
    const data = await request<FormTimingTokenResponse>('/subscriptions/timing-token', {
      method: 'GET',
      headers: { accept: 'application/json' },
    }, 'Form timing service is unavailable')
    timingToken.value = String(data?.token || '').trim()
  } catch {
    // Timing is observation-only. A token outage must never block a real user.
    timingToken.value = ''
  }
}

onMounted(() => {
    void loadTimingToken()
})

async function handleSubmit() {
  successMessage.value = ''
  errorMessage.value = ''

  const value = email.value.trim()
  if (!value || !emailPattern.test(value)) {
    errorMessage.value = 'footer.subscription.invalidEmail'
    return
  }

  loading.value = true

  try {
    const data = await request<SubscriptionSubmitResponse>(props.endpointPath, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        accept: 'application/json',
      },
      body: JSON.stringify({
        email: value,
        corporate_tax_number: corporateTaxNumber.value,
        source: 'website',
        locale: locale.value,
        timing_token: timingToken.value,
      }),
    }, t('footer.subscription.failed'))

    if (data && data.success === false) {
      throw new Error(data?.message || data?.error || 'footer.subscription.failed')
    }

    successMessage.value = 'footer.subscription.success'
    email.value = ''
    corporateTaxNumber.value = ''
    void loadTimingToken()

    emit('subscribed', data)
  } catch (error: unknown) {
    console.error('Subscription failed', error)
    errorMessage.value = 'footer.subscription.failed'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.subscription-opt-in {
  min-width: 0;
}

.subscription-opt-in__control {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 0.5rem;
}

.subscription-opt-in__input,
.subscription-opt-in__button {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  height: 2.25rem;
}

.subscription-opt-in__input {
  display: block;
  padding: 0 1rem;
}

.subscription-opt-in__button {
  padding: 0 1.25rem;
  white-space: nowrap;
}

@media (min-width: 640px) {
  .subscription-opt-in__control {
    flex-direction: row;
  }

  .subscription-opt-in__input {
    flex: 1 1 auto;
  }

  .subscription-opt-in__button {
    width: auto;
  }
}
</style>

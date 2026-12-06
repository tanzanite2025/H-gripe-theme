<template>
  <section id="submit-warranty" class="support-section">
    <h2 class="support-section__title text-center mb-6 tz-text-primary">
      {{ t('warrantySubmitClaim.title') }}
    </h2>
    
    <div class="w-full max-w-none">
      <div v-if="submitMessage" :class="['p-4 rounded mb-6 text-center', submitStatus === 'success' ? 'bg-green-500/20 text-green-200 border border-green-500/30' : 'bg-red-500/20 text-red-200 border border-red-500/30']">
        {{ submitMessage }}
      </div>

      <div v-if="claimAccess" class="mb-6 rounded border border-emerald-500/30 bg-emerald-500/10 p-4 tz-text-primary">
        <div class="flex items-center justify-between gap-3">
          <h3 class="font-bold">{{ t('warrantySubmitClaim.claimStatus.title') }}</h3>
          <button
            type="button"
            class="text-sm font-semibold text-emerald-600 hover:text-emerald-700 disabled:opacity-50"
            :disabled="claimStatusLoading"
            @click="loadClaimStatus"
          >
            {{ claimStatusLoading ? t('warrantySubmitClaim.claimStatus.refreshing') : t('warrantySubmitClaim.claimStatus.refresh') }}
          </button>
        </div>
        <p class="mt-1 text-sm tz-text-secondary">
          {{ t('warrantySubmitClaim.claimStatus.claimId', { id: claimAccess.id }) }}
        </p>
        <p v-if="claimStatusError" class="mt-3 text-sm text-red-600">{{ claimStatusError }}</p>
        <div v-else-if="claimStatus" class="mt-3 space-y-2 text-sm">
          <p>
            <span class="font-semibold">{{ t('warrantySubmitClaim.claimStatus.status') }}:</span>
            {{ claimStatus.status || '-' }}
          </p>
          <p>
            <span class="font-semibold">{{ t('warrantySubmitClaim.claimStatus.resolution') }}:</span>
            {{ claimStatus.resolution || t('warrantySubmitClaim.claimStatus.noResolution') }}
          </p>
          <AuthorizedPrivateOrderAttachmentPreviewAndDownload v-for="(path, index) in authorizedClaimImagePaths" :key="path" :path="path" :claim-token="claimAccess.token" :label="t('privateOrderAttachments.image', 'Image') + ' ' + (index + 1)" :filename="`claim-${claimAccess.id}-image-${index + 1}`" />
          <AuthorizedPrivateOrderAttachmentPreviewAndDownload v-if="claimStatus.video_url" :path="claimStatus.video_url" :claim-token="claimAccess.token" :label="t('privateOrderAttachments.video', 'Video')" :filename="`claim-${claimAccess.id}-video`" />
        </div>
      </div>

      <form @submit.prevent="submitClaim" class="space-y-4">
        <HoneypotField
          v-model="form.secondary_phone"
          name="secondary_phone"
          label="Secondary phone"
        />
        <TurnstileChallenge ref="turnstileChallenge" action="warranty" />
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block tz-text-primary text-sm font-bold mb-1">
              {{ t('warrantySubmitClaim.fields.orderNumber.label') }}
            </label>
            <input 
              v-model="form.order_number" 
              type="text" 
              required
              :disabled="!isFormLocked"
              class="w-full tz-surface-panel border tz-border-subtle rounded px-3 py-2 tz-text-primary focus:outline-none focus:border-emerald-500 transition-colors disabled:opacity-50"
              :placeholder="t('warrantySubmitClaim.fields.orderNumber.placeholder')"
            />
          </div>

          <div>
            <label class="block tz-text-primary text-sm font-bold mb-1">
              {{ t('warrantySubmitClaim.fields.email.label') }}
            </label>
            <input 
              v-model="form.email" 
              type="email" 
              required
              :disabled="!isFormLocked"
              class="w-full tz-surface-panel border tz-border-subtle rounded px-3 py-2 tz-text-primary focus:outline-none focus:border-emerald-500 transition-colors disabled:opacity-50"
              :placeholder="t('warrantySubmitClaim.fields.email.placeholder')"
            />
          </div>
        </div>

        <div v-if="isFormLocked" class="flex justify-end">
          <button 
            type="button"
            @click="verifyOrder"
            :disabled="isVerifying || !form.order_number || !form.email"
            class="bg-[var(--tz-action-primary)] hover:bg-[var(--tz-action-primary-hover)] text-white font-bold py-2 px-6 rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="isVerifying" class="flex items-center gap-2">
              <svg class="animate-spin h-4 w-4 text-white" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              {{ t('warrantySubmitClaim.actions.verifying') }}
            </span>
            <span v-else>{{ t('warrantySubmitClaim.actions.verifyOrder') }}</span>
          </button>
        </div>

        <div v-if="!isFormLocked" class="bg-green-500/10 border border-green-500/20 text-green-400 px-4 py-2 rounded text-sm flex items-center gap-2">
           <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
           {{ t('warrantySubmitClaim.verified') }}
        </div>

        <div :class="['space-y-4 transition-all duration-500', isFormLocked ? 'opacity-40 grayscale pointer-events-none select-none filter blur-[1px]' : 'opacity-100']">
        
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label class="block tz-text-primary text-sm font-bold mb-1">
              {{ t('warrantySubmitClaim.fields.tirePressure.label') }}
            </label>
            <input 
              v-model="form.tire_pressure" 
              type="text" 
              class="w-full tz-surface-panel border tz-border-subtle rounded px-3 py-2 tz-text-primary focus:outline-none focus:border-emerald-500 transition-colors"
              :placeholder="t('warrantySubmitClaim.fields.tirePressure.placeholder')"
            />
          </div>

          <div>
            <label class="block tz-text-primary text-sm font-bold mb-1">
              {{ t('warrantySubmitClaim.fields.tubeless.label') }}
            </label>
            <div class="flex items-center space-x-6 mt-2">
               <label class="flex items-center cursor-pointer">
                 <input type="radio" v-model="form.is_tubeless" value="yes" class="form-radio text-emerald-600 tz-surface-panel tz-border-subtle focus:ring-emerald-600/30">
                 <span class="ml-2 tz-text-secondary">{{ t('warrantySubmitClaim.fields.tubeless.yes') }}</span>
               </label>
               <label class="flex items-center cursor-pointer">
                 <input type="radio" v-model="form.is_tubeless" value="no" class="form-radio text-emerald-600 tz-surface-panel tz-border-subtle focus:ring-emerald-600/30">
                 <span class="ml-2 tz-text-secondary">{{ t('warrantySubmitClaim.fields.tubeless.no') }}</span>
               </label>
            </div>
          </div>
        </div>

        <div>
          <label class="block tz-text-primary text-sm font-bold mb-1">
            {{ t('warrantySubmitClaim.fields.issueDescription.label') }}
          </label>
          <textarea 
            v-model="form.issue_description" 
            rows="4"
            required
            class="w-full tz-surface-panel border tz-border-subtle rounded px-3 py-2 tz-text-primary focus:outline-none focus:border-emerald-500 transition-colors"
            :placeholder="t('warrantySubmitClaim.fields.issueDescription.placeholder')"
          ></textarea>
        </div>

        <div>
          <label class="block tz-text-primary text-sm font-bold mb-1">
            {{ t('warrantySubmitClaim.uploads.images.label') }}
          </label>
          <div class="flex items-center gap-3">
            <button 
              type="button" 
              @click="triggerImageUpload"
              class="tz-surface-panel hover:tz-surface-subtle text-emerald-600 font-semibold py-1.5 px-4 rounded text-sm transition-colors"
            >
              {{ t('warrantySubmitClaim.uploads.images.chooseFiles') }}
            </button>
            <span class="tz-text-muted text-sm">
              {{ imageFiles.length > 0
                ? t('warrantySubmitClaim.uploads.images.selected', { count: imageFiles.length })
                : t('warrantySubmitClaim.uploads.images.none') }}
            </span>
          </div>
          <input 
            ref="imageInput"
            type="file" 
            multiple 
            :accept="uploadSpecAccept('warranty_evidence')"
            @change="handleImages"
            class="hidden"
          />
          <p class="mt-1 text-[14px] tz-text-muted">{{ uploadSpecHint('warranty_evidence') }}</p>
        </div>

        <div>
          <label class="block tz-text-primary text-sm font-bold mb-1">
            {{ t('warrantySubmitClaim.uploads.video.label') }}
          </label>
          <div class="flex items-center gap-3">
            <button 
              type="button" 
              @click="triggerVideoUpload"
              class="tz-surface-panel hover:tz-surface-subtle text-emerald-600 font-semibold py-1.5 px-4 rounded text-sm transition-colors"
            >
              {{ t('warrantySubmitClaim.uploads.video.chooseFile') }}
            </button>
            <span class="tz-text-muted text-sm">
              {{ videoFile ? videoFile.name : t('warrantySubmitClaim.uploads.video.none') }}
            </span>
          </div>
          <input 
            ref="videoInput"
            type="file" 
            accept=".mp4,.mov,.webm,video/mp4,video/quicktime,video/webm" 
            @change="handleVideo"
            class="hidden"
          />
          <p class="mt-1 text-[14px] tz-text-muted">{{ t('warrantySubmitClaim.uploads.video.hint') }}</p>
        </div>

        <div class="pt-2">
          <button 
            type="submit" 
            :disabled="isSubmitting || isFormLocked"
            class="w-full bg-[var(--tz-action-primary)] hover:bg-[var(--tz-action-primary-hover)] text-white font-bold py-2.5 px-4 rounded transition-colors disabled:opacity-50 disabled:cursor-not-allowed shadow-lg shadow-slate-900/20"
          >
            <span v-if="isSubmitting" class="flex items-center justify-center gap-2">
              <svg class="animate-spin h-5 w-5 text-white" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l-3-2.647z"></path></svg>
              {{ t('warrantySubmitClaim.actions.processing') }}
            </span>
            <span v-else>{{ t('warrantySubmitClaim.actions.submitClaim') }}</span>
          </button>
        </div>
        </div> <!-- End Locked Section -->
      </form>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import AuthorizedPrivateOrderAttachmentPreviewAndDownload from '~/components/AuthorizedPrivateOrderAttachmentPreviewAndDownload.vue'
import { useI18n, useRoute } from '#imports'
import { useAuth } from '~/composables/useAuth'
import { usePageMessages } from '~/composables/usePageMessages'
import HoneypotField from '~/components/security/HoneypotField.vue'
import {
  uploadSpecAccept,
  uploadSpecHint,
  validateStorefrontUploadFiles,
} from '~/utils/uploadSpecs'

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('warrantySubmitClaim')

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})

const auth = useAuth()

const form = ref({
  order_number: '',
  email: '',
  verification_token: '',
  secondary_phone: '',
  tire_pressure: '',
  is_tubeless: 'no',
  issue_description: '',
})

const imageFiles = ref<File[]>([])
const videoFile = ref<File | null>(null)
const imageInput = ref<HTMLInputElement | null>(null)
const videoInput = ref<HTMLInputElement | null>(null)
const isSubmitting = ref(false)
const isVerifying = ref(false)
const isFormLocked = ref(true)
const submitMessage = ref('')
const submitStatus = ref<'success' | 'error' | ''>('')
interface WarrantyClaimStatus {
  status?: string
  resolution?: string
  images?: string
  video_url?: string
}

interface WarrantyClaimAccess {
  id: number
  token: string
}

const claimAccess = ref<WarrantyClaimAccess | null>(null)
const claimStatus = ref<WarrantyClaimStatus | null>(null)
const authorizedClaimImagePaths = computed<string[]>(() => {
  try { const paths = JSON.parse(claimStatus.value?.images || '[]'); return Array.isArray(paths) ? paths.filter((path): path is string => typeof path === 'string') : [] } catch { return [] }
})
const claimStatusLoading = ref(false)
const claimStatusError = ref('')
const route = useRoute()
const turnstileChallenge = ref<{ execute: () => Promise<string> } | null>(null)

const claimAccessStorageKey = 'tanzanite:warranty-claim-access'

const MAX_IMAGE_FILES = 10
const MAX_VIDEO_SIZE = 50 * 1024 * 1024
const ALLOWED_VIDEO_EXTENSIONS = ['.mp4', '.mov', '.webm']

const formatUploadSize = (bytes: number) => `${Math.round(bytes / 1024 / 1024)}MB`

const fileExtension = (file: File) => {
  const name = file.name || ''
  const dotIndex = name.lastIndexOf('.')
  return dotIndex >= 0 ? name.slice(dotIndex).toLowerCase() : ''
}

const hasAllowedExtension = (file: File, extensions: string[]) => extensions.includes(fileExtension(file))

const setUploadError = (message: string) => {
  submitStatus.value = 'error'
  submitMessage.value = message
}

const clearUploadError = () => {
  if (submitStatus.value === 'error') {
    submitStatus.value = ''
    submitMessage.value = ''
  }
}

const validateImages = async (files: File[]) => {
  const result = await validateStorefrontUploadFiles(files, 'warranty_evidence')
  return result.ok
    ? ''
    : result.error || t('warrantySubmitClaim.errors.imagesFallback', { count: MAX_IMAGE_FILES })
}

const validateVideo = (file: File | null) => {
  if (!file) return ''
  if (!hasAllowedExtension(file, ALLOWED_VIDEO_EXTENSIONS)) {
    return t('warrantySubmitClaim.errors.videoUnsupported', {
      file: file.name,
    })
  }
  if (file.size > MAX_VIDEO_SIZE) {
    return t('warrantySubmitClaim.errors.videoTooLarge', {
      file: file.name,
      size: formatUploadSize(MAX_VIDEO_SIZE),
    })
  }
  return ''
}

const validateUploads = async () => (await validateImages(imageFiles.value)) || validateVideo(videoFile.value)

const verifyEmailToken = async (token: string) => {
  const normalizedToken = token.trim()
  if (!normalizedToken) return

  isVerifying.value = true
  submitMessage.value = ''
  submitStatus.value = ''

  try {
    await auth.request<{ verified: boolean }>(
      `/warranty/verify/${encodeURIComponent(normalizedToken)}`,
      {
        method: 'GET',
        headers: {
          accept: 'application/json',
        },
      },
      t('warrantySubmitClaim.errors.emailVerificationFailed')
    )

    form.value.verification_token = normalizedToken
    isFormLocked.value = false
    submitStatus.value = 'success'
    submitMessage.value = t('warrantySubmitClaim.messages.emailVerified')
  } catch (err: unknown) {
    console.error(err)
    submitStatus.value = 'error'
    submitMessage.value = err instanceof Error
      ? err.message
      : t('warrantySubmitClaim.messages.verificationExpired')
  } finally {
    isVerifying.value = false
  }
}

const verifyOrder = async () => {
  isVerifying.value = true
  submitMessage.value = ''
  submitStatus.value = ''

  try {
    const captchaToken = await turnstileChallenge.value?.execute()
    await auth.request<{ success: boolean; message?: string }>(
      '/warranty/verify-order',
      {
        method: 'POST',
        headers: {
          accept: 'application/json',
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          order_number: form.value.order_number,
          email: form.value.email,
          secondary_phone: form.value.secondary_phone,
          captcha_token: captchaToken || '',
        }),
      },
      t('warrantySubmitClaim.errors.orderVerificationFailedRequest')
    )

    submitStatus.value = 'success'
    submitMessage.value = t('warrantySubmitClaim.messages.verificationLinkSent')

  } catch (err: unknown) {
    console.error(err)
    submitStatus.value = 'error'
    submitMessage.value = err instanceof Error
      ? err.message
      : t('warrantySubmitClaim.messages.orderVerificationFailed')
  } finally {
    isVerifying.value = false
  }
}

const triggerImageUpload = () => {
  imageInput.value?.click()
}

const triggerVideoUpload = () => {
  videoInput.value?.click()
}

const handleImages = async (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files) {
    const files = Array.from(target.files)
    const error = await validateImages(files)
    if (error) {
      imageFiles.value = []
      target.value = ''
      setUploadError(error)
      return
    }

    imageFiles.value = files
    clearUploadError()
  }
}

const readVerificationToken = () => {
  const rawToken = route.query.verification_token
  const token = Array.isArray(rawToken) ? rawToken[0] : rawToken
  if (typeof token === 'string' && token.trim()) {
    void verifyEmailToken(token)
  }
}

const handleVideo = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    const file = target.files.item(0)
    if (!file) return
    const error = validateVideo(file)
    if (error) {
      videoFile.value = null
      target.value = ''
      setUploadError(error)
      return
    }

    videoFile.value = file
    clearUploadError()
  }
}

const loadClaimStatus = async () => {
  const access = claimAccess.value
  if (!access) return

  claimStatusLoading.value = true
  claimStatusError.value = ''
  try {
    const response = await auth.request<{ data?: WarrantyClaimStatus } | WarrantyClaimStatus>(
      `/warranty/claims/${encodeURIComponent(String(access.id))}`,
      {
        headers: {
          accept: 'application/json',
          'X-Warranty-Claim-Token': access.token,
        },
      },
      t('warrantySubmitClaim.claimStatus.loadFailed')
    )
    const wrappedResponse = response as { data?: WarrantyClaimStatus }
    const directResponse = response as WarrantyClaimStatus
    claimStatus.value = wrappedResponse.data ?? directResponse
  } catch (err: unknown) {
    claimStatus.value = null
    claimStatusError.value = err instanceof Error
      ? err.message
      : t('warrantySubmitClaim.claimStatus.loadFailed')
  } finally {
    claimStatusLoading.value = false
  }
}

const restoreClaimAccess = () => {
  if (!import.meta.client) return
  try {
    const raw = localStorage.getItem(claimAccessStorageKey)
    if (!raw) return
    const parsed = JSON.parse(raw) as Partial<WarrantyClaimAccess>
    if (typeof parsed.id !== 'number' || parsed.id <= 0 || typeof parsed.token !== 'string' || !parsed.token.trim()) return
    claimAccess.value = { id: parsed.id, token: parsed.token }
    void loadClaimStatus()
  } catch {
    localStorage.removeItem(claimAccessStorageKey)
  }
}

const submitClaim = async () => {
  isSubmitting.value = true
  submitMessage.value = ''
  submitStatus.value = ''

  try {
    const captchaToken = await turnstileChallenge.value?.execute()
    const uploadError = await validateUploads()
    if (uploadError) {
      setUploadError(uploadError)
      return
    }

    const formData = new FormData()
    formData.append('order_number', form.value.order_number)
    formData.append('email', form.value.email)
    formData.append('verification_token', form.value.verification_token)
    formData.append('secondary_phone', form.value.secondary_phone)
    formData.append('captcha_token', captchaToken || '')
    formData.append('tire_pressure', form.value.tire_pressure)
    formData.append('is_tubeless', form.value.is_tubeless === 'yes' ? 'yes' : 'no')
    formData.append('issue_description', form.value.issue_description)

    imageFiles.value.forEach((file) => {
      formData.append('images[]', file)
    })

    if (videoFile.value) {
      formData.append('video', videoFile.value)
    }

    const response = await auth.request<{
      message?: string
      data?: { success?: boolean; message?: string; id?: number; claim_access_token?: string }
      success?: boolean
      id?: number
      claim_access_token?: string
    }>(
      '/warranty/claim',
      {
        method: 'POST',
        body: formData,
      },
      t('warrantySubmitClaim.errors.submissionFailed')
    )

    const responseData = response.data || response
    submitStatus.value = 'success'
    submitMessage.value = responseData.message || response.message || t('warrantySubmitClaim.messages.submitted')

    if (responseData.id && responseData.claim_access_token) {
      claimAccess.value = {
        id: responseData.id,
        token: responseData.claim_access_token,
      }
      claimStatus.value = null
      if (import.meta.client) {
        localStorage.setItem(claimAccessStorageKey, JSON.stringify(claimAccess.value))
      }
      await loadClaimStatus()
    }
    
    form.value = {
      order_number: '',
      email: '',
      verification_token: '',
      secondary_phone: '',
      tire_pressure: '',
      is_tubeless: 'no',
      issue_description: '',
    }
    imageFiles.value = []
    videoFile.value = null
    isFormLocked.value = true
    if (imageInput.value) imageInput.value.value = ''
    if (videoInput.value) videoInput.value.value = ''

  } catch (err: unknown) {
    console.error(err)
    submitStatus.value = 'error'
    submitMessage.value = err instanceof Error
      ? err.message
      : t('warrantySubmitClaim.messages.genericError')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  readVerificationToken()
  restoreClaimAccess()
})

watch(
  () => route.query.verification_token,
  () => readVerificationToken()
)
</script>

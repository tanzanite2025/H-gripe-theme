<template>
  <section class="space-y-4 border-t pt-4">
    <div class="flex items-center justify-between gap-3">
      <h3 class="text-sm font-semibold">{{ t('fitmentCatalog.evidence.title') }}</h3>
      <Button type="button" variant="ghost" size="icon" :disabled="loading" :aria-label="t('fitmentCatalog.evidence.refresh')" @click="loadRelations">
        <RefreshCw class="size-4" :class="loading ? 'animate-spin' : ''" />
      </Button>
    </div>

    <div v-if="loading" class="py-3 text-[14px] text-muted-foreground">{{ t('fitmentCatalog.evidence.loading') }}</div>
    <div v-else-if="relations.length === 0" class="py-3 text-[14px] text-muted-foreground">{{ t('fitmentCatalog.evidence.noRelations') }}</div>

    <article v-for="relation in relations" :key="relation.relation_id" class="space-y-3 border-b pb-4 last:border-b-0">
      <header class="flex flex-wrap items-center justify-between gap-2">
        <div class="min-w-0">
          <p class="truncate text-[14px] font-semibold">{{ relation.display_name }}</p>
          <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ relation.standard_code }}</p>
        </div>
        <span class="text-[14px] font-medium" :class="relation.is_active ? 'text-emerald-700 dark:text-emerald-300' : 'text-muted-foreground'">
          {{ relation.is_active ? t('fitmentCatalog.evidence.activeRelation') : t('fitmentCatalog.evidence.inactiveRelation') }}
        </span>
      </header>

      <div v-if="relation.evidence.length === 0" class="text-[14px] text-muted-foreground">{{ t('fitmentCatalog.evidence.noSources') }}</div>
      <div v-for="source in relation.evidence" :key="source.id" class="space-y-3 rounded-md border p-3">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0">
            <p class="break-words text-[14px] font-medium">{{ source.document_title }}</p>
            <p class="mt-1 text-[14px] text-muted-foreground">{{ source.publisher_name }} · {{ source.document_identifier || source.page_reference || t('fitmentCatalog.evidence.noIdentifier') }}</p>
          </div>
          <span class="shrink-0 rounded px-2 py-1 text-[14px] font-semibold" :class="statusClass(source.review_status)">
            {{ statusLabel(source.review_status) }}
          </span>
        </div>
        <a v-if="source.source_url" :href="source.source_url" target="_blank" rel="noopener noreferrer" class="inline-flex max-w-full items-center gap-1 break-all text-[14px] text-primary underline underline-offset-2">
          <span>{{ source.source_url }}</span><ExternalLink class="size-3 shrink-0" />
        </a>
        <dl class="grid gap-2 text-[14px] text-muted-foreground sm:grid-cols-3">
          <div>
            <dt class="font-semibold">{{ t('fitmentCatalog.evidence.publishedAt') }}</dt>
            <dd>{{ formatDate(source.published_at) }}</dd>
          </div>
          <div>
            <dt class="font-semibold">{{ t('fitmentCatalog.evidence.recordedAt') }}</dt>
            <dd>{{ formatDate(source.created_at) }}</dd>
          </div>
          <div>
            <dt class="font-semibold">{{ t('fitmentCatalog.evidence.verifiedAt') }}</dt>
            <dd>{{ formatDate(source.verified_at) }}</dd>
          </div>
        </dl>
        <p class="break-words text-[14px] text-muted-foreground">{{ source.applicability_scope }}</p>

        <div v-if="source.review_events.length" class="space-y-1 border-t pt-2">
          <p class="text-[14px] font-semibold text-muted-foreground">{{ t('fitmentCatalog.evidence.reviewHistory') }}</p>
          <div v-for="event in source.review_events" :key="event.id" class="flex flex-wrap gap-x-2 text-[14px] text-muted-foreground">
            <span>{{ statusLabel(event.previous_status) }} → {{ statusLabel(event.new_status) }}</span>
            <span>{{ t('fitmentCatalog.evidence.reviewer') }} #{{ event.reviewer_user_id }}</span>
            <span>{{ formatDate(event.created_at) }}</span>
            <span v-if="event.review_notes">{{ event.review_notes }}</span>
          </div>
        </div>

        <div v-if="canEdit && source.review_status === 'submitted'" class="space-y-2 border-t pt-3">
          <p class="text-[14px] font-semibold">{{ t('fitmentCatalog.evidence.confirmFields') }}</p>
          <label v-for="field in requiredFieldsForSource(source)" :key="field.value" class="flex items-start gap-2 text-[14px]">
            <input v-model="reviewFields[source.id]" class="mt-0.5 size-3.5 accent-primary" type="checkbox" :value="field.value">
            <span>{{ t(field.label) }}</span>
          </label>
          <Input v-model="reviewNotes[source.id]" :placeholder="t('fitmentCatalog.evidence.reviewNotes')" />
          <div class="flex flex-wrap gap-2">
            <Button type="button" size="sm" :disabled="busy || !canVerify(source.id)" @click="reviewSource(source, 'verified')">
              <Check class="size-3.5" />{{ t('fitmentCatalog.evidence.verify') }}
            </Button>
            <Button type="button" size="sm" variant="outline" :disabled="busy || !reviewNotes[source.id]?.trim()" @click="reviewSource(source, 'rejected')">
              <X class="size-3.5" />{{ t('fitmentCatalog.evidence.reject') }}
            </Button>
          </div>
        </div>
        <div v-else-if="canEdit && (source.review_status === 'verified' || source.review_status === 'rejected')" class="flex items-center gap-2 border-t pt-3">
          <Input v-model="reviewNotes[source.id]" :placeholder="t('fitmentCatalog.evidence.withdrawNotes')" />
          <Button type="button" size="sm" variant="outline" :disabled="busy || !reviewNotes[source.id]?.trim()" @click="reviewSource(source, 'withdrawn')">
            <Undo2 class="size-3.5" />{{ t('fitmentCatalog.evidence.withdraw') }}
          </Button>
        </div>
      </div>

      <div v-if="canEdit && relation.is_active" class="space-y-3 border-t pt-3">
        <p class="text-[14px] font-semibold">{{ t('fitmentCatalog.evidence.addSource') }}</p>
        <div class="grid gap-2 md:grid-cols-2">
          <label class="space-y-1 text-[14px] text-muted-foreground">
            <span>{{ t('fitmentCatalog.evidence.sourceType') }}</span>
            <select v-model="draftFor(relation.relation_id).source_type" class="h-9 w-full rounded-md border bg-background px-2 text-[14px] text-foreground">
              <option value="manufacturer_document">{{ t('fitmentCatalog.evidence.types.manufacturer_document') }}</option>
              <option value="manufacturer_product_page">{{ t('fitmentCatalog.evidence.types.manufacturer_product_page') }}</option>
            </select>
          </label>
          <Input v-model="draftFor(relation.relation_id).publisher_name" :placeholder="t('fitmentCatalog.evidence.publisher')" />
          <Input v-model="draftFor(relation.relation_id).document_title" :placeholder="t('fitmentCatalog.evidence.documentTitle')" />
          <Input v-model="draftFor(relation.relation_id).source_url" :placeholder="t('fitmentCatalog.evidence.sourceUrl')" />
          <Input v-model="draftFor(relation.relation_id).document_identifier" :placeholder="t('fitmentCatalog.evidence.documentIdentifier')" />
          <Input v-model="draftFor(relation.relation_id).page_reference" :placeholder="t('fitmentCatalog.evidence.pageReference')" />
          <Input v-model="draftFor(relation.relation_id).published_at" :disabled="busy" type="date" :aria-label="t('fitmentCatalog.evidence.publishedAt')" />
          <Input v-model="draftFor(relation.relation_id).source_version" :placeholder="t('fitmentCatalog.evidence.sourceVersion')" />
          <Textarea v-model="draftFor(relation.relation_id).applicability_scope" class="min-h-16 md:col-span-2" :placeholder="t('fitmentCatalog.evidence.applicabilityScope')" />
        </div>
        <Button type="button" size="sm" variant="outline" :disabled="busy || !canSubmit(relation.relation_id)" @click="createSource(relation.relation_id)">
          <Plus class="size-3.5" />{{ t('fitmentCatalog.evidence.submit') }}
        </Button>
      </div>
    </article>
  </section>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { Check, ExternalLink, Plus, RefreshCw, Undo2, X } from '@lucide/vue'
import { fitmentAxleInterfaceStandardEvidenceApi } from '@/api/fitmentCatalog/axleInterfaceStandardEvidence'
import type {
  FitmentAxleInterfaceEvidenceRelation,
  FitmentAxleInterfaceSourceEvidence,
  FitmentEntryType,
  FitmentEvidenceReviewPayload,
  FitmentEvidenceReviewStatus,
  FitmentSourceEvidencePayload,
} from '@/api/fitmentCatalog/axleInterfaceStandardEvidence'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'

const props = defineProps<{ entryId: number; entryType: FitmentEntryType; canEdit: boolean }>()
const { t, locale } = useAdminI18n()
const relations = ref<FitmentAxleInterfaceEvidenceRelation[]>([])
const loading = ref(false)
const busy = ref(false)
const drafts = reactive<Record<number, FitmentSourceEvidencePayload>>({})
const reviewFields = reactive<Record<number, string[]>>({})
const reviewNotes = reactive<Record<number, string>>({})

const requiredFields = [
  { value: 'brand_model_identity', label: 'fitmentCatalog.evidence.reviewedFields.brandModel' },
  { value: 'model_year_scope', label: 'fitmentCatalog.evidence.reviewedFields.year' },
  { value: 'market_scope', label: 'fitmentCatalog.evidence.reviewedFields.market' },
  { value: 'axle_interface_standard', label: 'fitmentCatalog.evidence.reviewedFields.standard' },
]

const createEmptyDraft = (): FitmentSourceEvidencePayload => ({
  source_type: 'manufacturer_document',
  publisher_name: '',
  document_title: '',
  source_url: '',
  document_identifier: '',
  page_reference: '',
  published_at: null,
  source_version: '',
  applicability_scope: '',
})

const draftFor = (relationId: number): FitmentSourceEvidencePayload => {
  if (!drafts[relationId]) drafts[relationId] = createEmptyDraft()
  return drafts[relationId]
}

const loadRelations = async () => {
  loading.value = true
  try {
    relations.value = await fitmentAxleInterfaceStandardEvidenceApi.list(props.entryType, props.entryId)
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('fitmentCatalog.evidence.loadFailed'))
  } finally {
    loading.value = false
  }
}

const canSubmit = (relationId: number) => {
  const draft = draftFor(relationId)
  return Boolean(draft.publisher_name.trim() && draft.document_title.trim() && (draft.source_url.trim() || draft.document_identifier.trim()) && draft.applicability_scope.trim())
}

const requiredFieldsForSource = (source: FitmentAxleInterfaceSourceEvidence) => (
  source.applicability_snapshot.wheel_size
    ? [...requiredFields, { value: 'wheel_size', label: 'fitmentCatalog.evidence.reviewedFields.wheelSize' }]
    : requiredFields
)

const canVerify = (evidenceId: number) => {
  const source = relations.value.flatMap((relation) => relation.evidence).find((item) => item.id === evidenceId)
  return Boolean(source && requiredFieldsForSource(source).every((field) => reviewFields[evidenceId]?.includes(field.value)))
}

const createSource = async (relationId: number) => {
  if (!canSubmit(relationId)) return
  busy.value = true
  try {
    const draft = draftFor(relationId)
    await fitmentAxleInterfaceStandardEvidenceApi.create(props.entryType, props.entryId, relationId, {
      ...draft,
      published_at: draft.published_at ? `${draft.published_at}T00:00:00Z` : null,
    })
    drafts[relationId] = createEmptyDraft()
    toast.success(t('fitmentCatalog.evidence.submitted'))
    await loadRelations()
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('fitmentCatalog.evidence.submitFailed'))
  } finally {
    busy.value = false
  }
}

const reviewSource = async (source: FitmentAxleInterfaceSourceEvidence, status: Extract<FitmentEvidenceReviewStatus, 'verified' | 'rejected' | 'withdrawn'>) => {
  const payload: FitmentEvidenceReviewPayload = {
    review_status: status,
    reviewed_fields: status === 'verified' ? [...(reviewFields[source.id] || [])] : [],
    review_notes: reviewNotes[source.id]?.trim() || '',
  }
  busy.value = true
  try {
    await fitmentAxleInterfaceStandardEvidenceApi.review(props.entryType, props.entryId, source.id, payload)
    reviewFields[source.id] = []
    reviewNotes[source.id] = ''
    toast.success(t(`fitmentCatalog.evidence.reviewed.${status}`))
    await loadRelations()
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('fitmentCatalog.evidence.reviewFailed'))
  } finally {
    busy.value = false
  }
}

const statusLabel = (status: FitmentEvidenceReviewStatus) => t(`fitmentCatalog.evidence.status.${status}`)

const statusClass = (status: FitmentEvidenceReviewStatus) => ({
  'bg-amber-500/10 text-amber-800 dark:text-amber-300': status === 'submitted',
  'bg-emerald-500/10 text-emerald-800 dark:text-emerald-300': status === 'verified',
  'bg-rose-500/10 text-rose-800 dark:text-rose-300': status === 'rejected',
  'bg-muted text-muted-foreground': status === 'withdrawn',
})

const formatDate = (value?: string | null) => {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString(locale.value, { dateStyle: 'medium', timeStyle: 'short' })
}

onMounted(() => void loadRelations())
watch(() => [props.entryType, props.entryId], () => void loadRelations())
</script>

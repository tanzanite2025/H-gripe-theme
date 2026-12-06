<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('fitmentCatalog.axleStandards.title')" :description="t('fitmentCatalog.axleStandards.description')">
      <template #actions>
        <Button v-if="canCreate" @click="openCreate">
          <Plus class="size-4" />
          {{ t('fitmentCatalog.axleStandards.create') }}
        </Button>
      </template>
    </AdminPageHeader>

    <AdminFilterPanel>
      <form class="grid gap-3 md:grid-cols-[minmax(220px,1fr)_minmax(140px,0.5fr)_minmax(150px,0.6fr)_auto]" @submit.prevent="applyFilters">
        <AdminFormField :label="t('fitmentCatalog.searchLabel')">
          <div class="relative">
            <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
            <Input v-model="filters.search" class="h-9 pl-9" :placeholder="t('fitmentCatalog.axleStandards.searchPlaceholder')" />
          </div>
        </AdminFormField>
        <AdminFormField :label="t('fitmentCatalog.positionLabel')">
          <Select v-model="filters.position">
            <SelectTrigger class="h-9"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('fitmentCatalog.axleStandards.positionOptions.all') }}</SelectItem>
              <SelectItem value="front">{{ t('fitmentCatalog.axleStandards.positionOptions.front') }}</SelectItem>
              <SelectItem value="rear">{{ t('fitmentCatalog.axleStandards.positionOptions.rear') }}</SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <AdminFormField :label="t('fitmentCatalog.statusLabel')">
          <Select v-model="filters.lifecycle_status">
            <SelectTrigger class="h-9"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ t('fitmentCatalog.allStatuses') }}</SelectItem>
              <SelectItem v-for="status in lifecycleStatuses" :key="status" :value="status">
                {{ t(`fitmentCatalog.axleStandards.statuses.${status}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </AdminFormField>
        <div class="flex items-end gap-2">
          <Button type="submit" class="h-9 px-4 text-[14px] font-bold">
            <Search class="size-3.5" />
            {{ t('fitmentCatalog.search') }}
          </Button>
          <Button type="button" variant="outline" class="h-9 px-3 text-[14px]" @click="resetFilters">
            <RotateCcw class="size-3.5" />
            {{ t('fitmentCatalog.reset') }}
          </Button>
        </div>
      </form>
    </AdminFilterPanel>

    <AdminTablePanel :loading="loading">
      <Table class="min-w-[1120px]">
        <TableHeader>
          <TableRow>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.standard') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.position') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.interface') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.spacing') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.status') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.evidence') }}</TableHead>
            <TableHead>{{ t('fitmentCatalog.axleStandards.columns.updatedAt') }}</TableHead>
            <TableHead class="text-right">{{ t('fitmentCatalog.axleStandards.columns.actions') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableEmpty v-if="standards.length === 0" :colspan="8">
            <div class="flex items-center justify-center gap-2 text-[14px] text-muted-foreground">
              <Database class="size-4" />
              {{ t('fitmentCatalog.axleStandards.empty') }}
            </div>
          </TableEmpty>
          <TableRow v-for="standard in standards" :key="standard.id">
            <TableCell>
              <div class="min-w-0">
                <p class="truncate text-[14px] font-bold">{{ standard.display_name }}</p>
                <p class="mt-1 truncate font-mono text-[14px] text-muted-foreground">{{ standard.standard_code }}</p>
              </div>
            </TableCell>
            <TableCell>{{ t(`fitmentCatalog.axleStandards.positionOptions.${standard.position}`) }}</TableCell>
            <TableCell>
              <div class="text-[14px]">{{ t(`fitmentCatalog.axleStandards.axleTypes.${standard.axle_type}`) }}</div>
              <div class="text-[14px] text-muted-foreground">
                {{ standard.dropout_interface_diameter_mm === null ? '—' : `${standard.dropout_interface_diameter_mm} mm` }}
                <span v-if="standard.interface_variant">· {{ standard.interface_variant }}</span>
              </div>
            </TableCell>
            <TableCell class="font-mono text-[14px]">{{ standard.hub_over_locknut_dimension_mm }} mm</TableCell>
            <TableCell>
              <span class="inline-flex rounded-full px-2 py-1 text-[14px] font-bold" :class="statusClass(standard.lifecycle_status)">
                {{ t(`fitmentCatalog.axleStandards.statuses.${standard.lifecycle_status}`) }}
              </span>
            </TableCell>
            <TableCell class="text-[14px]">
              {{ verifiedSourceCount(standard) }} / {{ standard.sources.length }}
            </TableCell>
            <TableCell class="font-mono text-[14px] text-muted-foreground">{{ formatDate(standard.updated_at) }}</TableCell>
            <TableCell class="text-right">
              <Button variant="ghost" size="sm" @click="openEdit(standard)">
                <Pencil class="size-3.5" />
                {{ t('fitmentCatalog.edit') }}
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <template #footer>
        <AdminPagination
          :page="pagination.page"
          :page-size="pagination.page_size"
          :total="pagination.total"
          @update:page="updatePage"
          @update:page-size="updatePageSize"
        />
      </template>
    </AdminTablePanel>

    <Dialog v-model:open="dialogOpen">
      <DialogContent size="xl">
        <DialogHeader>
          <DialogTitle>{{ form.id ? t('fitmentCatalog.axleStandards.edit') : t('fitmentCatalog.axleStandards.create') }}</DialogTitle>
          <DialogDescription>{{ t('fitmentCatalog.axleStandards.description') }}</DialogDescription>
        </DialogHeader>

        <form class="space-y-5" @submit.prevent="saveStandard">
          <div class="grid gap-3 md:grid-cols-2">
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.code')" required :description="t('fitmentCatalog.axleStandards.descriptions.code')">
              <Input v-model="form.standard_code" :disabled="saving || !canEditFacts" maxlength="80" />
            </AdminFormField>
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.name')" required>
              <Input v-model="form.display_name" :disabled="saving || !canEditFacts" maxlength="160" />
            </AdminFormField>
          </div>
          <div class="grid gap-3 md:grid-cols-3">
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.position')" required>
              <Select v-model="form.position" :disabled="saving || !canEditFacts">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="front">{{ t('fitmentCatalog.axleStandards.positionOptions.front') }}</SelectItem>
                  <SelectItem value="rear">{{ t('fitmentCatalog.axleStandards.positionOptions.rear') }}</SelectItem>
                </SelectContent>
              </Select>
            </AdminFormField>
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.axleType')" required>
              <Select v-model="form.axle_type" :disabled="saving || !canEditFacts">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="axleType in axleTypes" :key="axleType" :value="axleType">
                    {{ t(`fitmentCatalog.axleStandards.axleTypes.${axleType}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </AdminFormField>
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.spacing')" required>
              <Input v-model.number="form.hub_over_locknut_dimension_mm" :disabled="saving || !canEditFacts" type="number" min="1" max="250" step="1" />
            </AdminFormField>
          </div>
          <div class="grid gap-3 md:grid-cols-3">
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.diameter')" :description="t('fitmentCatalog.axleStandards.descriptions.diameter')">
              <Input v-model="form.dropout_interface_diameter_mm" :disabled="saving || !canEditFacts" type="number" min="1" max="60" step="0.1" />
            </AdminFormField>
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.variant')" :description="t('fitmentCatalog.axleStandards.descriptions.variant')">
              <Input v-model="form.interface_variant" :disabled="saving || !canEditFacts" maxlength="120" />
            </AdminFormField>
            <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.sortOrder')">
              <Input v-model.number="form.sort_order" :disabled="saving || !canEditFacts" type="number" min="0" step="1" />
            </AdminFormField>
          </div>
          <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.notes')">
            <Textarea v-model="form.notes" :disabled="saving || !canEditFacts" class="min-h-16" />
          </AdminFormField>

          <section v-if="form.id" class="space-y-3 border-t pt-4">
            <div class="flex items-center justify-between gap-3">
              <div>
                <h3 class="text-[14px] font-bold">{{ t('fitmentCatalog.axleStandards.sourceEvidence') }}</h3>
                <p v-if="!form.sources.length" class="mt-1 text-[14px] text-muted-foreground">{{ t('fitmentCatalog.axleStandards.addEvidenceFirst') }}</p>
              </div>
            </div>
            <div v-for="source in form.sources" :key="source.id" class="space-y-3 border-l-2 pl-3" :class="source.review_status === 'verified' ? 'border-emerald-500' : 'border-muted-foreground/30'">
              <div class="flex flex-wrap items-start justify-between gap-2">
                <div class="min-w-0">
                  <p class="text-[14px] font-semibold">{{ source.document_title }}</p>
                  <p class="text-[14px] text-muted-foreground">{{ source.publisher_name }} · {{ t(`fitmentCatalog.axleStandards.reviewStatuses.${source.review_status}`) }}</p>
                  <a v-if="source.source_url" :href="source.source_url" target="_blank" rel="noreferrer" class="break-all text-[14px] text-primary underline">{{ source.source_url }}</a>
                  <p v-else class="text-[14px] text-muted-foreground">{{ source.document_identifier }} {{ source.page_reference }}</p>
                </div>
                <span v-if="source.review_status === 'verified'" class="text-[14px] text-emerald-700">{{ source.verified_at ? formatDate(source.verified_at) : '' }}</span>
              </div>
              <div v-if="source.review_status === 'submitted'" class="space-y-2 rounded border p-3">
                <p class="text-[14px] text-muted-foreground">{{ t('fitmentCatalog.axleStandards.descriptions.verifiedFields') }}</p>
                <label v-for="field in verifiedFieldOptions" :key="field" class="flex items-center gap-2 text-[14px]">
                  <input v-model="reviewedFieldsBySource[source.id]" type="checkbox" :value="field" :disabled="saving" class="size-4 accent-primary" />
                  {{ t(`fitmentCatalog.axleStandards.requiredFacts.${field}`) }}
                </label>
                <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.reviewNotes')">
                  <Textarea v-model="reviewNotesBySource[source.id]" :disabled="saving" class="min-h-14" />
                </AdminFormField>
                <div class="flex flex-wrap gap-2">
                  <Button type="button" size="sm" :disabled="saving || !canVerifySource(source.id)" @click="reviewSource(source, 'verified')">
                    <ShieldCheck class="size-3.5" />
                    {{ t('fitmentCatalog.axleStandards.verifySource') }}
                  </Button>
                  <Button type="button" size="sm" variant="outline" :disabled="saving || !(reviewNotesBySource[source.id] || '').trim()" @click="reviewSource(source, 'rejected')">
                    <ShieldX class="size-3.5" />
                    {{ t('fitmentCatalog.axleStandards.rejectSource') }}
                  </Button>
                </div>
              </div>
            </div>

            <div class="grid gap-3 rounded border bg-muted/20 p-3 md:grid-cols-2">
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.sourceType')" required>
                <Select v-model="sourceForm.source_type" :disabled="saving">
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="sourceType in sourceTypes" :key="sourceType" :value="sourceType">
                      {{ t(`fitmentCatalog.axleStandards.sourceTypes.${sourceType}`) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.publisher')" required>
                <Input v-model="sourceForm.publisher_name" :disabled="saving" maxlength="180" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.documentTitle')" required>
                <Input v-model="sourceForm.document_title" :disabled="saving" maxlength="240" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.sourceURL')">
                <Input v-model="sourceForm.source_url" :disabled="saving" type="url" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.documentID')">
                <Input v-model="sourceForm.document_identifier" :disabled="saving" maxlength="160" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.page')">
                <Input v-model="sourceForm.page_reference" :disabled="saving" maxlength="80" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.version')">
                <Input v-model="sourceForm.source_version" :disabled="saving" maxlength="120" />
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.publishedAt')">
                <Input v-model="sourceForm.published_at" :disabled="saving" type="date" />
              </AdminFormField>
              <div class="flex items-end">
                <Button type="button" variant="outline" :disabled="saving || !canAddSource" @click="addSource">
                  <Plus class="size-3.5" />
                  {{ t('fitmentCatalog.axleStandards.addSource') }}
                </Button>
              </div>
            </div>
          </section>

          <section v-if="form.id && lifecycleTargets.length" class="space-y-3 border-t pt-4">
            <h3 class="text-[14px] font-bold">{{ t('fitmentCatalog.axleStandards.lifecycleAction') }}</h3>
            <div class="grid gap-3 md:grid-cols-[minmax(180px,0.5fr)_minmax(0,1fr)_auto] md:items-end">
              <AdminFormField :label="t('fitmentCatalog.statusLabel')">
                <Select v-model="nextLifecycleStatus" :disabled="saving">
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="status in lifecycleTargets" :key="status" :value="status">
                      {{ t(`fitmentCatalog.axleStandards.statuses.${status}`) }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </AdminFormField>
              <AdminFormField :label="t('fitmentCatalog.axleStandards.fields.lifecycleReason')" required>
                <Input v-model="lifecycleReason" :disabled="saving" />
              </AdminFormField>
              <Button type="button" variant="outline" :disabled="saving || !lifecycleReason.trim()" @click="changeLifecycle">
                <Power class="size-3.5" />
                {{ t('fitmentCatalog.axleStandards.lifecycleAction') }}
              </Button>
            </div>
            <p v-if="nextLifecycleStatus === 'active' && !hasCompleteVerifiedSource(form.sources)" class="text-[14px] text-amber-700">
              {{ t('fitmentCatalog.axleStandards.sourceRequired') }}
            </p>
          </section>

          <DialogFooter>
            <Button type="button" variant="outline" :disabled="saving" @click="dialogOpen = false">{{ t('fitmentCatalog.axleStandards.cancel') }}</Button>
            <Button v-if="!form.id || canEditFacts" type="submit" :disabled="saving || !canSaveStandard">
              <LoaderCircle v-if="saving" class="size-4 animate-spin" />
              {{ t('fitmentCatalog.axleStandards.save') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Database, LoaderCircle, Pencil, Plus, Power, RotateCcw, Search, ShieldCheck, ShieldX } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Textarea } from '@/components/ui/textarea'
import { useAdminI18n } from '@/i18n'
import { useAuthStore } from '@/stores/auth'
import {
  bicycleAxleInterfaceStandardsApi,
  type BicycleAxleInterfacePosition,
  type BicycleAxleInterfaceLifecycleStatus,
  type BicycleAxleInterfaceSourceEvidence,
  type BicycleAxleInterfaceSourcePayload,
  type BicycleAxleInterfaceSourceReviewStatus,
  type BicycleAxleInterfaceSourceType,
  type BicycleAxleInterfaceStandard,
  type BicycleAxleInterfaceStandardPayload,
} from '@/api/bicycleAxleInterfaceStandards'

type PositionFilter = 'all' | BicycleAxleInterfacePosition
type LifecycleFilter = 'all' | BicycleAxleInterfaceLifecycleStatus

interface StandardForm {
  id?: number
  standard_code: string
  display_name: string
  position: BicycleAxleInterfacePosition
  axle_type: typeof axleTypes[number]
  hub_over_locknut_dimension_mm: string | number
  dropout_interface_diameter_mm: string | number | null
  interface_variant: string
  lifecycle_status: BicycleAxleInterfaceLifecycleStatus
  notes: string
  sort_order: string | number
  sources: BicycleAxleInterfaceStandard['sources']
}

const requiredVerifiedFields = ['position', 'axle_type', 'hub_over_locknut_dimension_mm', 'dropout_interface_diameter_mm'] as const
const verifiedFieldOptions = computed(() => form.interface_variant.trim()
  ? [...requiredVerifiedFields, 'interface_variant']
  : [...requiredVerifiedFields])
const lifecycleStatuses: BicycleAxleInterfaceLifecycleStatus[] = ['draft', 'active', 'retired', 'withdrawn']
const axleTypes = ['quick_release', 'thru_axle', 'bolt_on', 'other'] as const
const sourceTypes: BicycleAxleInterfaceSourceType[] = ['manufacturer_document', 'formal_standard', 'manufacturer_product_page', 'other']

const authStore = useAuthStore()
const { t, locale } = useAdminI18n()
const canCreate = computed(() => authStore.hasPermission('fitment_catalog:create'))
const canEdit = computed(() => authStore.hasPermission('fitment_catalog:edit'))
const standards = ref<BicycleAxleInterfaceStandard[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogOpen = ref(false)
const filters = reactive<{ search: string; position: PositionFilter; lifecycle_status: LifecycleFilter }>({
  search: '',
  position: 'all',
  lifecycle_status: 'all',
})
const pagination = reactive({ page: 1, page_size: 20, total: 0, total_pages: 1 })
const form = reactive<StandardForm>(emptyStandardForm())
const sourceForm = reactive(emptySourceForm())
const reviewedFieldsBySource = reactive<Record<number, string[]>>({})
const reviewNotesBySource = reactive<Record<number, string>>({})
const nextLifecycleStatus = ref<BicycleAxleInterfaceLifecycleStatus>('active')
const lifecycleReason = ref('')

const canEditFacts = computed(() => canEdit.value && (!form.id || (form.sources.every((source) => source.review_status !== 'verified') && form.lifecycle_status === 'draft')))
const canSaveStandard = computed(() => form.standard_code.trim() !== '' && form.display_name.trim() !== '' && Number(form.hub_over_locknut_dimension_mm) > 0)
const canAddSource = computed(() => sourceForm.publisher_name.trim() !== '' && sourceForm.document_title.trim() !== '' && (sourceForm.source_url.trim() !== '' || sourceForm.document_identifier.trim() !== ''))
const lifecycleTargets = computed(() => {
  if (form.lifecycle_status === 'draft') return ['active', 'withdrawn'] as BicycleAxleInterfaceLifecycleStatus[]
  if (form.lifecycle_status === 'active') return ['retired', 'withdrawn'] as BicycleAxleInterfaceLifecycleStatus[]
  if (form.lifecycle_status === 'retired') return ['active', 'withdrawn'] as BicycleAxleInterfaceLifecycleStatus[]
  return []
})

function emptyStandardForm(): StandardForm {
  return {
    standard_code: '',
    display_name: '',
    position: 'rear',
    axle_type: 'thru_axle',
    hub_over_locknut_dimension_mm: 142,
    dropout_interface_diameter_mm: null,
    interface_variant: '',
    lifecycle_status: 'draft',
    notes: '',
    sort_order: 0,
    sources: [],
  }
}

function emptySourceForm(): BicycleAxleInterfaceSourcePayload {
  return {
    source_type: 'manufacturer_document',
    publisher_name: '',
    document_title: '',
    source_url: '',
    document_identifier: '',
    page_reference: '',
    published_at: null,
    source_version: '',
  }
}

async function loadStandards() {
  loading.value = true
  try {
    const result = await bicycleAxleInterfaceStandardsApi.list({
      page: pagination.page,
      page_size: pagination.page_size,
      search: filters.search.trim() || undefined,
      position: filters.position === 'all' ? undefined : filters.position,
      lifecycle_status: filters.lifecycle_status === 'all' ? undefined : filters.lifecycle_status,
    })
    standards.value = result.standards
    Object.assign(pagination, result.pagination)
  } catch (error) {
    console.error(error)
    toast.error(t('fitmentCatalog.axleStandards.toast.loadFailed'))
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  pagination.page = 1
  void loadStandards()
}

function resetFilters() {
  filters.search = ''
  filters.position = 'all'
  filters.lifecycle_status = 'all'
  applyFilters()
}

function updatePage(page: number) {
  pagination.page = page
  void loadStandards()
}

function updatePageSize(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  void loadStandards()
}

function openCreate() {
  Object.assign(form, emptyStandardForm())
  Object.assign(sourceForm, emptySourceForm())
  nextLifecycleStatus.value = 'active'
  lifecycleReason.value = ''
  dialogOpen.value = true
}

function openEdit(standard: BicycleAxleInterfaceStandard) {
  Object.assign(form, {
    id: standard.id,
    standard_code: standard.standard_code,
    display_name: standard.display_name,
    position: standard.position,
    axle_type: standard.axle_type,
    hub_over_locknut_dimension_mm: standard.hub_over_locknut_dimension_mm,
    dropout_interface_diameter_mm: standard.dropout_interface_diameter_mm,
    interface_variant: standard.interface_variant,
    lifecycle_status: standard.lifecycle_status,
    notes: standard.notes,
    sort_order: standard.sort_order,
    sources: standard.sources,
  })
  Object.keys(reviewedFieldsBySource).forEach((id) => delete reviewedFieldsBySource[Number(id)])
  Object.keys(reviewNotesBySource).forEach((id) => delete reviewNotesBySource[Number(id)])
  Object.assign(sourceForm, emptySourceForm())
  nextLifecycleStatus.value = standard.lifecycle_status === 'draft' || standard.lifecycle_status === 'retired' ? 'active' : 'retired'
  lifecycleReason.value = ''
  dialogOpen.value = true
}

function standardPayload(): BicycleAxleInterfaceStandardPayload {
  return {
    standard_code: form.standard_code.trim().toLowerCase(),
    display_name: form.display_name.trim(),
    position: form.position,
    axle_type: form.axle_type,
    hub_over_locknut_dimension_mm: Number(form.hub_over_locknut_dimension_mm),
    dropout_interface_diameter_mm: form.dropout_interface_diameter_mm === null || form.dropout_interface_diameter_mm === ''
      ? null
      : Number(form.dropout_interface_diameter_mm),
    interface_variant: form.interface_variant.trim(),
    notes: form.notes.trim(),
    sort_order: Number(form.sort_order),
  }
}

async function saveStandard() {
  if (!canSaveStandard.value || (!form.id && !canCreate.value) || (form.id && !canEditFacts.value)) return
  saving.value = true
  try {
    const saved = form.id
      ? await bicycleAxleInterfaceStandardsApi.updateDraft(form.id, standardPayload())
      : await bicycleAxleInterfaceStandardsApi.create(standardPayload())
    if (!form.id) {
      toast.success(t('fitmentCatalog.axleStandards.toast.created'))
      dialogOpen.value = false
    } else {
      setFormStandard(saved)
      toast.success(t('fitmentCatalog.axleStandards.toast.saved'))
    }
    await loadStandards()
  } catch (error) {
    console.error(error)
    toast.error(t(form.id ? 'fitmentCatalog.axleStandards.toast.saveFailed' : 'fitmentCatalog.axleStandards.toast.createFailed'))
  } finally {
    saving.value = false
  }
}

async function addSource() {
  if (!form.id || !canAddSource.value) return
  saving.value = true
  try {
    const saved = await bicycleAxleInterfaceStandardsApi.addSource(form.id, {
      ...sourceForm,
      publisher_name: sourceForm.publisher_name.trim(),
      document_title: sourceForm.document_title.trim(),
      source_url: sourceForm.source_url.trim(),
      document_identifier: sourceForm.document_identifier.trim(),
      page_reference: sourceForm.page_reference.trim(),
      source_version: sourceForm.source_version.trim(),
      published_at: sourceForm.published_at ? `${sourceForm.published_at}T00:00:00Z` : null,
    })
    setFormStandard(saved)
    Object.assign(sourceForm, emptySourceForm())
    toast.success(t('fitmentCatalog.axleStandards.toast.sourceAdded'))
    await loadStandards()
  } catch (error) {
    console.error(error)
    toast.error(t('fitmentCatalog.axleStandards.toast.sourceAddFailed'))
  } finally {
    saving.value = false
  }
}

function canVerifySource(sourceID: number) {
  const reviewed = reviewedFieldsBySource[sourceID] || []
  return requiredVerifiedFields.every((field) => reviewed.includes(field)) &&
    (!form.interface_variant.trim() || reviewed.includes('interface_variant'))
}

async function reviewSource(source: BicycleAxleInterfaceSourceEvidence, status: BicycleAxleInterfaceSourceReviewStatus) {
  if (!form.id) return
  saving.value = true
  try {
    const saved = await bicycleAxleInterfaceStandardsApi.reviewSource(form.id, source.id, {
      review_status: status,
      reviewed_fields: status === 'verified' ? (reviewedFieldsBySource[source.id] || []) : [],
      review_notes: (reviewNotesBySource[source.id] || '').trim(),
    })
    setFormStandard(saved)
    toast.success(t('fitmentCatalog.axleStandards.toast.sourceReviewed'))
    await loadStandards()
  } catch (error) {
    console.error(error)
    toast.error(t('fitmentCatalog.axleStandards.toast.sourceReviewFailed'))
  } finally {
    saving.value = false
  }
}

async function changeLifecycle() {
  if (!form.id || !lifecycleReason.value.trim()) {
    toast.error(t('fitmentCatalog.axleStandards.reasonRequired'))
    return
  }
  saving.value = true
  try {
    const saved = await bicycleAxleInterfaceStandardsApi.updateStatus(form.id, {
      lifecycle_status: nextLifecycleStatus.value,
      reason: lifecycleReason.value.trim(),
    })
    setFormStandard(saved)
    lifecycleReason.value = ''
    nextLifecycleStatus.value = saved.lifecycle_status === 'draft' || saved.lifecycle_status === 'retired' ? 'active' : 'retired'
    toast.success(t('fitmentCatalog.axleStandards.toast.statusChanged'))
    await loadStandards()
  } catch (error) {
    console.error(error)
    toast.error(t('fitmentCatalog.axleStandards.toast.statusFailed'))
  } finally {
    saving.value = false
  }
}

function setFormStandard(standard: BicycleAxleInterfaceStandard) {
  Object.assign(form, {
    ...standard,
    sources: standard.sources,
  })
}

function hasCompleteVerifiedSource(sources: BicycleAxleInterfaceSourceEvidence[]) {
  return sources.some((source) => source.review_status === 'verified' &&
    requiredVerifiedFields.every((field) => source.reviewed_fields.includes(field)) &&
    (!form.interface_variant.trim() || source.reviewed_fields.includes('interface_variant')))
}

function verifiedSourceCount(standard: BicycleAxleInterfaceStandard) {
  return standard.sources.filter((source) => source.review_status === 'verified').length
}

function statusClass(status: BicycleAxleInterfaceLifecycleStatus) {
  if (status === 'active') return 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
  if (status === 'withdrawn') return 'bg-destructive/10 text-destructive'
  if (status === 'retired') return 'bg-amber-500/10 text-amber-700 dark:text-amber-300'
  return 'bg-muted text-muted-foreground'
}

function formatDate(value: string | null | undefined) {
  if (!value) return '—'
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium' }).format(new Date(value))
}

onMounted(() => void loadStandards())
</script>

<template>
  <div v-if="mode === 'manage'" class="space-y-4">
    <Card>
      <CardHeader class="border-b">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <CardTitle>{{ title }}</CardTitle>
            <CardDescription>{{ description }}</CardDescription>
          </div>
            <Button v-if="canCreate" size="sm" @click="openCreate">
            <Plus class="size-3.5" />
            {{ t('productBrands.addBrand') }}
          </Button>
        </div>
      </CardHeader>
      <CardContent class="p-0">
        <div v-if="loading" class="p-6 text-center text-sm text-muted-foreground">{{ t('common.loading') }}…</div>
        <div v-else-if="brands.length" class="divide-y">
          <div v-for="brand in brands" :key="brand.id" class="flex items-start justify-between gap-4 p-4">
            <div class="flex min-w-0 items-start gap-3">
              <div class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md border bg-muted/20">
                <img v-if="brand.logo_url" :src="brand.logo_url" :alt="brand.name" class="size-full object-contain" loading="lazy">
                <Tag v-else class="size-4 text-muted-foreground" />
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="font-semibold">{{ brand.name }}</p>
                  <span
                    class="rounded-full px-2 py-0.5 text-[14px]"
                    :class="brand.is_enabled ? 'bg-emerald-500/10 text-emerald-700' : 'bg-muted text-muted-foreground'"
                  >
                    {{ brand.is_enabled ? t('common.enabled') : t('common.disabled') }}
                  </span>
                </div>
                <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ brand.slug }}</p>
                <p v-if="brand.website_url" class="mt-1 truncate text-[14px] text-muted-foreground">{{ brand.website_url }}</p>
                <p v-if="brand.description" class="mt-2 line-clamp-2 text-sm text-muted-foreground">{{ brand.description }}</p>
              </div>
            </div>
            <div class="flex shrink-0 items-center gap-1">
              <Button v-if="canEdit" variant="ghost" size="icon" :aria-label="t('productBrands.editBrand')" @click="openEdit(brand)">
                <Pencil class="size-4" />
              </Button>
              <Button v-if="canDelete" variant="ghost" size="icon" :aria-label="t('productBrands.deleteBrand')" @click="removeBrand(brand)">
                <Trash2 class="size-4 text-destructive" />
              </Button>
            </div>
          </div>
        </div>
        <p v-else class="p-6 text-center text-sm text-muted-foreground">{{ t('productBrands.empty') }}</p>
      </CardContent>
    </Card>
  </div>

  <Dialog v-model:open="dialogOpen">
    <DialogContent size="sm" class="max-h-[90dvh]">
      <template v-if="mode === 'picker' && dialogMode === 'select'">
        <DialogHeader>
          <DialogTitle>{{ t('productBrands.selectTitle') }}</DialogTitle>
          <DialogDescription>{{ t('productBrands.selectDescription') }}</DialogDescription>
        </DialogHeader>
        <div class="space-y-4 pt-1">
          <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">{{ t('productBrands.loadingBrands') }}</div>
          <template v-else>
            <AdminFormField v-if="availableBrands.length" :label="t('productBrands.brand')" required>
              <Select v-model="selectedBrandSlug">
                <SelectTrigger class="w-full">
                  <SelectValue :placeholder="t('productBrands.chooseBrand')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="brand in availableBrands"
                    :key="brand.id"
                    :value="brand.slug"
                  >
                    {{ brand.name }} · {{ brand.slug }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </AdminFormField>
            <p v-else class="rounded-lg border border-dashed p-4 text-center text-sm font-bold text-muted-foreground">
              {{ t('productBrands.noAvailableBrands') }}
            </p>
          </template>
        </div>
        <DialogFooter>
          <Button v-if="canCreate" type="button" variant="outline" @click="openCreate">
            <Plus class="size-3.5" />
            {{ t('productBrands.addBrand') }}
          </Button>
          <Button type="button" :disabled="!selectedBrandSlug || !availableBrands.length" @click="confirmSelection">
            {{ t('productBrands.useBrand') }}
          </Button>
        </DialogFooter>
      </template>

      <template v-else>
        <DialogHeader>
          <DialogTitle>{{ form.id ? t('productBrands.editTitle') : t('productBrands.addTitle') }}</DialogTitle>
          <DialogDescription>{{ t('productBrands.formDescription') }}</DialogDescription>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="save">
          <div class="grid gap-4 sm:grid-cols-2">
            <AdminFormField :label="t('productBrands.brandName')" required>
              <Input v-model="form.name" :placeholder="t('productBrands.brandNamePlaceholder')" />
            </AdminFormField>
            <AdminFormField :label="t('productBrands.slug')" required :description="t('productBrands.slugDescription')">
              <Input v-model="form.slug" class="font-mono" :placeholder="t('productBrands.slugPlaceholder')" />
            </AdminFormField>
            <AdminFormField :label="t('productBrands.logoUrl')">
              <Input v-model="form.logo_url" type="url" placeholder="https://…" />
            </AdminFormField>
            <AdminFormField :label="t('productBrands.websiteUrl')">
              <Input v-model="form.website_url" type="url" placeholder="https://…" />
            </AdminFormField>
            <AdminFormField :label="t('productBrands.sortOrder')">
              <Input v-model.number="form.sort_order" type="number" min="0" />
            </AdminFormField>
            <div class="flex items-center justify-between gap-4 rounded-lg border px-3 py-2.5 sm:mt-6">
              <span class="text-sm">{{ t('productBrands.enableBrand') }}</span>
              <Switch v-model="form.is_enabled" />
            </div>
          </div>
          <AdminFormField :label="t('productBrands.descriptionLabel')">
            <Textarea v-model="form.description" class="min-h-24" :placeholder="t('productBrands.descriptionPlaceholder')" />
          </AdminFormField>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">{{ t('common.cancel') }}</Button>
            <Button type="submit" :disabled="saving">
              <LoaderCircle v-if="saving" class="size-4 animate-spin" />
              {{ t('common.save') }}
            </Button>
          </DialogFooter>
        </form>
      </template>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { LoaderCircle, Pencil, Plus, Tag, Trash2 } from '@lucide/vue'
import { productBrandApi, type ProductBrandRecord } from '@/api/products'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'

type ProductBrandManagerMode = 'manage' | 'picker'
type ProductBrandDialogMode = 'select' | 'create' | 'edit'

const props = withDefaults(defineProps<{
  mode?: ProductBrandManagerMode
  open?: boolean
  excludedSlugs?: string[]
  title?: string
  description?: string
}>(), {
  mode: 'manage',
  open: false,
  excludedSlugs: () => [],
  title: '',
  description: '',
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'select', brand: ProductBrandRecord): void
  (event: 'brands-loaded', brands: ProductBrandRecord[]): void
}>()

const authStore = useAuthStore()
const { t } = useAdminI18n()
const title = computed(() => props.title || t('productBrands.catalogTitle'))
const description = computed(() => props.description || t('productBrands.catalogDescription'))
const brands = ref<ProductBrandRecord[]>([])
const loading = ref(false)
const saving = ref(false)
const internalDialogOpen = ref(false)
const dialogMode = ref<ProductBrandDialogMode>(props.mode === 'picker' ? 'select' : 'create')
const selectedBrandSlug = ref('')
const form = reactive<Partial<ProductBrandRecord>>({})

const canCreate = computed(() => authStore.hasPermission('product:create'))
const canEdit = computed(() => authStore.hasPermission('product:edit'))
const canDelete = computed(() => authStore.hasPermission('product:delete'))
const dialogOpen = computed({
  get: () => props.mode === 'picker' ? props.open : internalDialogOpen.value,
  set: (value: boolean) => {
    if (props.mode === 'picker') {
      emit('update:open', value)
    } else {
      internalDialogOpen.value = value
    }
    if (!value) dialogMode.value = props.mode === 'picker' ? 'select' : 'create'
  },
})

const normalizedSlug = (value: string) => value.trim().toLowerCase()

const availableBrands = computed(() => {
  const excluded = new Set(props.excludedSlugs.map(normalizedSlug))
  return brands.value.filter((brand) => (
    brand.is_enabled !== false &&
    !excluded.has(normalizedSlug(brand.slug))
  ))
})

const resetForm = () => Object.assign(form, {
  id: undefined,
  name: '',
  slug: '',
  description: '',
  logo_url: '',
  website_url: '',
  is_enabled: true,
  sort_order: 0,
})

const fetchBrands = async () => {
  loading.value = true
  try {
    brands.value = await productBrandApi.list({ include_disabled: true })
    emit('brands-loaded', brands.value)
    if (!availableBrands.value.some((brand) => normalizedSlug(brand.slug) === normalizedSlug(selectedBrandSlug.value))) {
      selectedBrandSlug.value = availableBrands.value[0]?.slug || ''
    }
  } catch (error) {
    console.error('Failed to fetch product brands:', error)
    toast.error(t('productBrands.loadFailed'))
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  if (!canCreate.value) return
  resetForm()
  dialogMode.value = 'create'
  dialogOpen.value = true
}

const openEdit = (brand: ProductBrandRecord) => {
  if (!canEdit.value) return
  Object.assign(form, brand)
  dialogMode.value = 'edit'
  dialogOpen.value = true
}

const closeDialog = () => {
  if (props.mode === 'picker' && dialogMode.value !== 'select') {
    dialogMode.value = 'select'
    return
  }
  dialogOpen.value = false
}

const save = async () => {
  if (!form.name?.trim() || !form.slug?.trim()) {
    toast.error(t('productBrands.requiredNameAndSlug'))
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      slug: form.slug.trim(),
      description: form.description?.trim() || '',
      logo_url: form.logo_url?.trim() || '',
      website_url: form.website_url?.trim() || '',
      is_enabled: form.is_enabled !== false,
      sort_order: Number(form.sort_order || 0),
    }
    const savedBrand = form.id
      ? await productBrandApi.update(form.id, payload)
      : await productBrandApi.create(payload)
    await fetchBrands()
    const nextBrand = brands.value.find((brand) => brand.id === Number(savedBrand.id))
      || brands.value.find((brand) => normalizedSlug(brand.slug) === normalizedSlug(payload.slug))

    if (props.mode === 'picker' && dialogMode.value === 'create' && nextBrand) {
      emit('select', nextBrand)
      dialogOpen.value = false
    } else {
      dialogOpen.value = false
    }
    toast.success(t('productBrands.saved'))
  } catch (error) {
    console.error('Failed to save product brand:', error)
  } finally {
    saving.value = false
  }
}

const removeBrand = async (brand: ProductBrandRecord) => {
  if (!canDelete.value || !window.confirm(t('productBrands.deleteConfirm', { name: brand.name }))) return
  try {
    await productBrandApi.remove(brand.id)
    toast.success(t('productBrands.deleted'))
    await fetchBrands()
  } catch (error) {
    console.error('Failed to delete product brand:', error)
  }
}

const confirmSelection = () => {
  const selected = availableBrands.value.find((brand) => normalizedSlug(brand.slug) === normalizedSlug(selectedBrandSlug.value))
  if (!selected) {
    toast.error(t('productBrands.validSelectionRequired'))
    return
  }
  emit('select', selected)
  dialogOpen.value = false
}

watch(() => props.open, (open) => {
  if (open && props.mode === 'picker') {
    dialogMode.value = 'select'
    selectedBrandSlug.value = availableBrands.value[0]?.slug || ''
  }
})

watch(availableBrands, (nextBrands) => {
  if (!nextBrands.some((brand) => normalizedSlug(brand.slug) === normalizedSlug(selectedBrandSlug.value))) {
    selectedBrandSlug.value = nextBrands[0]?.slug || ''
  }
})

onMounted(() => {
  void fetchBrands()
})

defineExpose({
  refresh: fetchBrands,
  openCreate,
  openEdit,
  getBrands: () => brands.value,
})
</script>

<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('productInformationTemplates.pageTitle')" :description="t('productInformationTemplates.pageDescription')">
      <template #actions>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/products">{{ t('productInformationTemplates.productsLink') }}</RouterLink>
        </Button>
        <Button v-if="hasPermission('product:create')" @click="openCreate">
          <Plus class="size-4" />
          {{ t('productInformationTemplates.addTemplate') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div class="grid gap-4 xl:grid-cols-2">
      <Card v-for="group in groups" :key="group.kind" class="overflow-hidden">
        <CardHeader class="border-b">
          <CardTitle>{{ group.label }}</CardTitle>
          <CardDescription>{{ group.description }}</CardDescription>
        </CardHeader>
        <CardContent class="p-0">
          <div v-if="group.items.length" class="divide-y">
            <div v-for="item in group.items" :key="item.id" class="flex items-start justify-between gap-3 p-4">
              <div class="min-w-0">
                <p class="font-semibold">{{ item.name }}</p>
                <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ item.slug }} · {{ localeName(item.locale) }}</p>
                <p class="mt-2 line-clamp-2 text-sm text-muted-foreground" v-html="item.content || t('productInformationTemplates.noContent')" />
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <Button v-if="hasPermission('product:edit')" variant="ghost" size="icon" :aria-label="t('productInformationTemplates.editTemplate')" @click="openEdit(item)">
                  <Pencil class="size-4" />
                </Button>
                <Button v-if="hasPermission('product:delete')" variant="ghost" size="icon" :aria-label="t('productInformationTemplates.deleteTemplate')" @click="remove(item)">
                  <Trash2 class="size-4 text-destructive" />
                </Button>
              </div>
            </div>
          </div>
          <p v-else class="p-6 text-center text-sm text-muted-foreground">{{ t('productInformationTemplates.noTemplates') }}</p>
        </CardContent>
      </Card>
    </div>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="max-w-2xl">
        <DialogHeader>
          <DialogTitle>{{ form.id ? t('productInformationTemplates.editTitle') : t('productInformationTemplates.addTitle') }}</DialogTitle>
          <DialogDescription>{{ t('productInformationTemplates.formDescription') }}</DialogDescription>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="save">
          <div class="grid gap-4 sm:grid-cols-2">
            <AdminFormField :label="t('productInformationTemplates.kind')" required>
              <Select v-model="form.kind" :disabled="Boolean(form.id)">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="after_sales">{{ t('productInformationTemplates.afterSales') }}</SelectItem>
                  <SelectItem value="packaging">{{ t('productInformationTemplates.packaging') }}</SelectItem>
                </SelectContent>
              </Select>
            </AdminFormField>
            <AdminFormField
              :label="t('productInformationTemplates.language')"
              required
              :description="form.id ? t('productInformationTemplates.languageLockedDescription') : t('productInformationTemplates.languageDescription')"
            >
              <StorefrontLocaleSelect
                v-model="form.locale"
                :language-options="languageOptions"
                :loading="languageLoading"
                :disabled="Boolean(form.id)"
                :locked="Boolean(form.id)"
                :locked-title="t('productInformationTemplates.languageLocked')"
              />
            </AdminFormField>
            <AdminFormField :label="t('productInformationTemplates.name')" required>
              <Input v-model="form.name" />
            </AdminFormField>
            <AdminFormField :label="t('productInformationTemplates.slug')" required>
              <Input v-model="form.slug" class="font-mono" />
            </AdminFormField>
          </div>
          <AdminFormField :label="t('productInformationTemplates.htmlContent')" :description="t('productInformationTemplates.htmlDescription')">
            <ProductDescriptionEditor v-model="form.content" />
          </AdminFormField>
          <div class="flex items-center justify-between gap-4 rounded-lg border px-3 py-2.5">
            <span class="text-sm">{{ t('productInformationTemplates.enableTemplate') }}</span>
            <Switch v-model="form.is_enabled" />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="dialogOpen = false">{{ t('common.cancel') }}</Button>
            <Button type="submit" :disabled="saving">
              <LoaderCircle v-if="saving" class="size-4 animate-spin" />
              {{ t('common.save') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { LoaderCircle, Pencil, Plus, Trash2 } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import StorefrontLocaleSelect from '@/components/admin/StorefrontLocaleSelect.vue'
import ProductDescriptionEditor from '@/components/admin/product/ProductDescriptionEditor.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { productInformationTemplateApi } from '@/api/products'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { normalizeLocaleCode } from '@/lib/languages'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'

interface TemplateRecord {
  id: number
  kind: 'after_sales' | 'packaging'
  name: string
  slug: string
  content: string
  locale: string
  is_enabled: boolean
  sort_order: number
}

const authStore = useAuthStore()
const { t } = useAdminI18n()
const supportedLanguages = useSupportedLanguages()
const loading = ref(false)
const saving = ref(false)
const dialogOpen = ref(false)
const items = ref<TemplateRecord[]>([])
const form = reactive<Partial<TemplateRecord>>({
  id: undefined,
  kind: 'after_sales',
  name: '',
  slug: '',
  content: '',
  locale: 'en',
  is_enabled: true,
  sort_order: 0
})

const languageOptions = supportedLanguages.languageOptions
const languageLoading = supportedLanguages.loading
const localeName = supportedLanguages.localeName
const supportedLocaleCodes = computed(() => new Set(languageOptions.value.map((language) => language.value)))
const defaultTemplateLocale = computed(() => supportedLocaleCodes.value.has('en')
  ? 'en'
  : languageOptions.value[0]?.value || 'en')

const hasPermission = (permission: string) => authStore.hasPermission(permission)
const groups = computed(() => [
  {
    kind: 'after_sales',
    label: t('productInformationTemplates.afterSales'),
    description: t('productInformationTemplates.afterSalesDescription'),
    items: items.value.filter((item) => item.kind === 'after_sales')
  },
  {
    kind: 'packaging',
    label: t('productInformationTemplates.packaging'),
    description: t('productInformationTemplates.packagingDescription'),
    items: items.value.filter((item) => item.kind === 'packaging')
  }
])

const resetForm = () => Object.assign(form, {
  id: undefined,
  kind: 'after_sales',
  name: '',
  slug: '',
  content: '',
  locale: defaultTemplateLocale.value,
  is_enabled: true,
  sort_order: 0
})

const normalizeTemplateLocale = (locale?: string | null) => {
  const normalized = normalizeLocaleCode(locale)
  return supportedLocaleCodes.value.has(normalized) ? normalized : ''
}

const openCreate = () => {
  resetForm()
  dialogOpen.value = true
}

const openEdit = (item: TemplateRecord) => {
  Object.assign(form, {
    ...item,
    locale: normalizeTemplateLocale(item.locale) || ''
  })
  dialogOpen.value = true
}

const fetchItems = async () => {
  loading.value = true
  try {
    items.value = await productInformationTemplateApi.list({ include_disabled: true })
  } catch (error) {
    console.error('Failed to fetch product information templates:', error)
    toast.error(t('productInformationTemplates.loadFailed'))
  } finally {
    loading.value = false
  }
}

const save = async () => {
  if (!form.name?.trim() || !form.slug?.trim()) {
    toast.error(t('productInformationTemplates.requiredNameAndSlug'))
    return
  }
  const locale = normalizeTemplateLocale(form.locale)
  if (!locale) {
    toast.error(t('productInformationTemplates.localeRequired'))
    return
  }
  saving.value = true
  try {
    const payload = {
      kind: form.kind,
      name: form.name,
      slug: form.slug,
      content: form.content || '',
      locale,
      is_enabled: form.is_enabled !== false,
      sort_order: Number(form.sort_order || 0)
    }
    if (form.id) {
      await productInformationTemplateApi.update(form.id, payload)
    } else {
      await productInformationTemplateApi.create(payload)
    }
    dialogOpen.value = false
    toast.success(t('productInformationTemplates.saved'))
    await fetchItems()
  } catch (error) {
    console.error('Failed to save product information template:', error)
  } finally {
    saving.value = false
  }
}

const remove = async (item: TemplateRecord) => {
  if (!window.confirm(t('productInformationTemplates.deleteConfirm', { name: item.name }))) return
  try {
    await productInformationTemplateApi.remove(item.id)
    toast.success(t('productInformationTemplates.deleted'))
    await fetchItems()
  } catch (error) {
    console.error('Failed to delete product information template:', error)
  }
}

onMounted(() => {
  void Promise.all([supportedLanguages.fetchLanguages(), fetchItems()])
})
</script>

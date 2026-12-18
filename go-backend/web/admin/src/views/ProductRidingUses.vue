<template>
  <div class="space-y-4">
    <AdminPageHeader
      :title="t('productRidingUses.pageTitle')"
      :description="t('productRidingUses.pageDescription')"
    >
      <template #actions>
        <Button v-if="hasPermission('product:create')" @click="openCreate">
          <Plus class="size-4" />
          {{ t('productRidingUses.addUse') }}
        </Button>
      </template>
    </AdminPageHeader>

    <Card>
      <CardContent class="p-0">
        <div v-if="loading" class="p-8 text-center text-sm text-muted-foreground">{{ t('productRidingUses.loading') }}…</div>
        <div v-else-if="items.length" class="overflow-x-auto">
          <table class="w-full min-w-[760px] text-sm">
            <thead class="border-b bg-muted/40 text-left text-muted-foreground">
              <tr>
                <th class="px-4 py-3 font-medium">{{ t('productRidingUses.columns.sortOrder') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('productRidingUses.columns.code') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('productRidingUses.columns.nameZh') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('productRidingUses.columns.nameEn') }}</th>
                <th class="px-4 py-3 font-medium">{{ t('productRidingUses.columns.status') }}</th>
                <th class="px-4 py-3 text-right font-medium">{{ t('productRidingUses.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody class="divide-y">
              <tr v-for="item in items" :key="item.id" class="hover:bg-muted/30">
                <td class="px-4 py-3 tabular-nums">{{ item.sort_order }}</td>
                <td class="px-4 py-3 font-mono">{{ item.code }}</td>
                <td class="px-4 py-3">{{ item.name_zh }}</td>
                <td class="px-4 py-3">{{ item.name_en }}</td>
                <td class="px-4 py-3">
                  <span :class="item.is_enabled ? 'text-emerald-700' : 'text-muted-foreground'">
                    {{ item.is_enabled ? t('common.enabled') : t('common.disabled') }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right">
                  <Button v-if="hasPermission('product:edit')" variant="ghost" size="sm" @click="openEdit(item)">
                    <Pencil class="size-4" />
                    {{ t('productRidingUses.edit') }}
                  </Button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="p-8 text-center text-sm text-muted-foreground">{{ t('productRidingUses.empty') }}</p>
      </CardContent>
    </Card>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="max-w-xl">
        <DialogHeader>
          <DialogTitle>{{ form.id ? t('productRidingUses.editTitle') : t('productRidingUses.addTitle') }}</DialogTitle>
          <DialogDescription>{{ t('productRidingUses.formDescription') }}</DialogDescription>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="save">
          <div class="grid gap-4 sm:grid-cols-2">
            <AdminFormField :label="t('productRidingUses.code')" required :description="t('productRidingUses.codeDescription')">
              <Input v-model="form.code" class="font-mono" :disabled="Boolean(form.id)" maxlength="80" />
            </AdminFormField>
            <AdminFormField :label="t('productRidingUses.sortOrder')" required>
              <Input v-model.number="form.sort_order" type="number" min="0" step="1" />
            </AdminFormField>
            <AdminFormField :label="t('productRidingUses.nameZh')" required>
              <Input v-model="form.name_zh" maxlength="120" />
            </AdminFormField>
            <AdminFormField :label="t('productRidingUses.nameEn')" required>
              <Input v-model="form.name_en" maxlength="120" />
            </AdminFormField>
          </div>
          <div class="flex items-center justify-between rounded-lg border px-3 py-2.5">
            <span class="text-sm">{{ t('productRidingUses.enable') }}</span>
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
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { LoaderCircle, Pencil, Plus } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { productRidingUseApi, type ProductRidingUseRecord } from '@/api/productRidingUses'
import { refreshProductRidingUseChoices } from '@/modules/product/productRidingUseCatalog'
import { useAuthStore } from '@/stores/auth'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const authStore = useAuthStore()
const hasPermission = (permission: string) => authStore.hasPermission(permission)
const items = ref<ProductRidingUseRecord[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogOpen = ref(false)
const form = reactive({
  id: undefined as number | undefined,
  code: '',
  name_zh: '',
  name_en: '',
  is_enabled: true,
  sort_order: 0,
})

const fetchItems = async () => {
  loading.value = true
  try {
    items.value = await productRidingUseApi.list(true)
  } catch (error) {
    console.error('Failed to fetch product riding-use catalog:', error)
    toast.error(t('productRidingUses.loadFailed'))
  } finally {
    loading.value = false
  }
}

const resetForm = () => Object.assign(form, {
  id: undefined,
  code: '',
  name_zh: '',
  name_en: '',
  is_enabled: true,
  sort_order: items.value.length ? Math.max(...items.value.map(item => item.sort_order)) + 10 : 10,
})

const openCreate = () => {
  resetForm()
  dialogOpen.value = true
}

const openEdit = (item: ProductRidingUseRecord) => {
  Object.assign(form, item)
  dialogOpen.value = true
}

const save = async () => {
  const code = form.code.trim()
  if (!/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(code)) {
    toast.error(t('productRidingUses.invalidCode'))
    return
  }
  if (!form.name_zh.trim() || !form.name_en.trim() || !Number.isInteger(form.sort_order) || form.sort_order < 0) {
    toast.error(t('productRidingUses.requiredFields'))
    return
  }
  saving.value = true
  try {
    const payload = {
      code,
      name_zh: form.name_zh.trim(),
      name_en: form.name_en.trim(),
      is_enabled: form.is_enabled,
      sort_order: form.sort_order,
    }
    if (form.id) await productRidingUseApi.update(form.id, payload)
    else await productRidingUseApi.create(payload)
    dialogOpen.value = false
    toast.success(t('productRidingUses.saved'))
    await fetchItems()
    await refreshProductRidingUseChoices().catch((refreshError) => {
      console.error('Failed to refresh product riding-use options:', refreshError)
    })
  } catch (error) {
    console.error('Failed to save product riding-use catalog:', error)
    toast.error(t('productRidingUses.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => { void fetchItems() })
</script>

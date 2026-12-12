<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="适用骑行场景"
      description="轮组、车圈和花鼓共用此选项目录。轮径标准独立于骑行场景维护。"
    >
      <template #actions>
        <Button v-if="hasPermission('product:create')" @click="openCreate">
          <Plus class="size-4" />
          添加场景
        </Button>
      </template>
    </AdminPageHeader>

    <Card>
      <CardContent class="p-0">
        <div v-if="loading" class="p-8 text-center text-sm text-muted-foreground">正在加载骑行场景…</div>
        <div v-else-if="items.length" class="overflow-x-auto">
          <table class="w-full min-w-[760px] text-sm">
            <thead class="border-b bg-muted/40 text-left text-muted-foreground">
              <tr>
                <th class="px-4 py-3 font-medium">排序</th>
                <th class="px-4 py-3 font-medium">标识</th>
                <th class="px-4 py-3 font-medium">中文名称</th>
                <th class="px-4 py-3 font-medium">英文名称</th>
                <th class="px-4 py-3 font-medium">状态</th>
                <th class="px-4 py-3 text-right font-medium">操作</th>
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
                    {{ item.is_enabled ? '启用' : '停用' }}
                  </span>
                </td>
                <td class="px-4 py-3 text-right">
                  <Button v-if="hasPermission('product:edit')" variant="ghost" size="sm" @click="openEdit(item)">
                    <Pencil class="size-4" />
                    编辑
                  </Button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="p-8 text-center text-sm text-muted-foreground">还没有适用骑行场景</p>
      </CardContent>
    </Card>

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="max-w-xl">
        <DialogHeader>
          <DialogTitle>{{ form.id ? '编辑骑行场景' : '添加骑行场景' }}</DialogTitle>
          <DialogDescription>标识用于商品规格数据，保存后不可更改。停用会阻止新商品选择此项，已有商品仍保留原值。</DialogDescription>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="save">
          <div class="grid gap-4 sm:grid-cols-2">
            <AdminFormField label="稳定标识" required description="使用小写英文字母、数字和短横线，例如 snow-fat-bike。">
              <Input v-model="form.code" class="font-mono" :disabled="Boolean(form.id)" maxlength="80" />
            </AdminFormField>
            <AdminFormField label="排序" required>
              <Input v-model.number="form.sort_order" type="number" min="0" step="1" />
            </AdminFormField>
            <AdminFormField label="中文名称" required>
              <Input v-model="form.name_zh" maxlength="120" />
            </AdminFormField>
            <AdminFormField label="英文名称" required>
              <Input v-model="form.name_en" maxlength="120" />
            </AdminFormField>
          </div>
          <div class="flex items-center justify-between rounded-lg border px-3 py-2.5">
            <span class="text-sm">启用此选项</span>
            <Switch v-model="form.is_enabled" />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="dialogOpen = false">取消</Button>
            <Button type="submit" :disabled="saving">
              <LoaderCircle v-if="saving" class="size-4 animate-spin" />
              保存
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
    toast.error('骑行场景加载失败')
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
    toast.error('标识只能使用小写英文字母、数字和短横线')
    return
  }
  if (!form.name_zh.trim() || !form.name_en.trim() || !Number.isInteger(form.sort_order) || form.sort_order < 0) {
    toast.error('请填写中英文名称和有效排序')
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
    toast.success('骑行场景已保存')
    await fetchItems()
    await refreshProductRidingUseChoices().catch((refreshError) => {
      console.error('Failed to refresh product riding-use options:', refreshError)
    })
  } catch (error) {
    console.error('Failed to save product riding-use catalog:', error)
    toast.error('骑行场景保存失败，请检查标识是否重复')
  } finally {
    saving.value = false
  }
}

onMounted(() => { void fetchItems() })
</script>

<template>
  <div class="space-y-4">
    <AdminPageHeader
      :title="t('productFulfillmentRequirements.pageTitle')"
      :description="t('productFulfillmentRequirements.pageDescription')"
    >
      <template #actions>
        <Button variant="outline" size="icon" :aria-label="t('productFulfillmentRequirements.refresh')" :title="t('productFulfillmentRequirements.refresh')" :disabled="loading" @click="fetchProducts">
          <RefreshCw :class="['size-4', loading ? 'animate-spin' : '']" />
        </Button>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/products">
            <Package class="size-4" />
            {{ t('productFulfillmentRequirements.productsLink') }}
          </RouterLink>
        </Button>
      </template>
    </AdminPageHeader>

    <div class="rounded-lg border border-blue-500/20 bg-blue-500/5 px-4 py-3">
      <div class="flex items-start gap-2">
        <ShieldCheck class="mt-0.5 size-4 shrink-0 text-blue-600 dark:text-blue-400" />
        <div class="min-w-0 text-[14px] leading-5">
          <p class="font-bold">{{ t('productFulfillmentRequirements.noticeTitle') }}</p>
          <p class="mt-1 text-muted-foreground">
            {{ t('productFulfillmentRequirements.noticeDescription') }}
          </p>
        </div>
      </div>
    </div>

    <AdminFilterPanel>
      <form class="grid gap-3 md:grid-cols-[minmax(260px,1.5fr)_180px_auto]" @submit.prevent="applyFilters">
        <label class="block space-y-1">
          <span class="block text-[14px] font-black uppercase tracking-widest text-muted-foreground/70">{{ t('productFulfillmentRequirements.searchLabel') }}</span>
          <div class="relative">
            <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
            <Input v-model="filters.search" class="h-9 pl-9" :placeholder="t('productManagement.filters.searchPlaceholder')" />
          </div>
        </label>

        <AdminFilterSelect v-model="filters.status" :label="t('productFulfillmentRequirements.productStatus')" :options="statusOptions" />

        <div class="flex items-end gap-2">
          <Button type="submit" class="h-9 rounded-full px-4 text-[14px] font-black uppercase tracking-wider">
            <Search class="size-3.5" />
            {{ t('productManagement.filters.apply') }}
          </Button>
          <Button type="button" variant="outline" class="h-9 rounded-full px-3 text-[14px] font-black uppercase tracking-wider" @click="resetFilters">
            <RotateCcw class="size-3.5" />
            {{ t('productManagement.filters.reset') }}
          </Button>
        </div>
      </form>
    </AdminFilterPanel>

    <AdminTablePanel :loading="loading">
      <Table class="min-w-[980px]">
        <TableHeader>
          <TableRow>
            <TableHead class="w-16">ID</TableHead>
            <TableHead class="w-72">{{ t('productFulfillmentRequirements.columns.product') }}</TableHead>
            <TableHead class="w-64">{{ t('productFulfillmentRequirements.columns.skuVariant') }}</TableHead>
            <TableHead class="w-28">{{ t('productFulfillmentRequirements.columns.productStatus') }}</TableHead>
            <TableHead class="w-32">{{ t('productFulfillmentRequirements.columns.scope') }}</TableHead>
            <TableHead class="w-24 text-right">{{ t('productFulfillmentRequirements.columns.actions') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableEmpty v-if="products.length === 0" :colspan="6">
            <div class="flex flex-col items-center text-muted-foreground">
              <ShieldCheck class="mb-2 size-7 opacity-55" />
              <span class="text-[14px]">{{ t('productFulfillmentRequirements.empty') }}</span>
            </div>
          </TableEmpty>

          <TableRow v-for="product in products" :key="String(product.id)">
            <TableCell class="font-mono text-[14px] font-bold text-muted-foreground">{{ product.id }}</TableCell>
            <TableCell>
              <div class="min-w-0">
                <p class="truncate text-[14px] font-black">{{ product.name || t('productFulfillmentRequirements.productFallback', { id: product.id }) }}</p>
                <p class="mt-1 truncate text-[14px] text-muted-foreground">{{ product.short_description || t('productFulfillmentRequirements.shortDescriptionFallback') }}</p>
              </div>
            </TableCell>
            <TableCell>
              <div class="min-w-0">
                <p class="truncate font-mono text-[14px] font-bold">{{ primarySku(product) }}</p>
                <p class="mt-1 text-[14px] text-muted-foreground">{{ t('productFulfillmentRequirements.variantCount', { count: variantCount(product) }) }}</p>
              </div>
            </TableCell>
            <TableCell>
              <AdminStatusBadge :tone="statusTone(product.status)">{{ statusName(product.status) }}</AdminStatusBadge>
            </TableCell>
            <TableCell>
              <span class="text-[14px] font-bold">{{ t('productFulfillmentRequirements.scopeValue') }}</span>
              <span class="mt-1 block text-[14px] text-muted-foreground">{{ t('productFulfillmentRequirements.scopeHelp') }}</span>
            </TableCell>
            <TableCell class="text-right">
              <Button
                v-if="canView"
                variant="outline"
                size="icon"
                class="size-8 rounded-full"
                :aria-label="t('productFulfillmentRequirements.configureAriaLabel', { product: product.name || t('productFulfillmentRequirements.productFallback', { id: product.id }) })"
                :title="t('productFulfillmentRequirements.configure')"
                @click="openProduct(product)"
              >
                <Settings2 class="size-3.5" />
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <template #footer>
        <AdminPagination
          :page="pagination.page"
          :page-size="pagination.pageSize"
          :total="pagination.total"
          @update:page="updatePage"
          @update:page-size="updatePageSize"
        />
      </template>
    </AdminTablePanel>

    <ProductFulfillmentRequirementDialog
      v-model:open="dialogOpen"
      :product="selectedProduct"
      :can-edit="canEdit"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { Package, RefreshCw, RotateCcw, Search, Settings2, ShieldCheck } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminFilterSelect from '@/components/admin/AdminFilterSelect.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import AdminStatusBadge, { type AdminStatusTone } from '@/components/admin/AdminStatusBadge.vue'
import AdminTablePanel from '@/components/admin/AdminTablePanel.vue'
import ProductFulfillmentRequirementDialog from '@/components/admin/product/ProductFulfillmentRequirementDialog.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableEmpty, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import productApi from '@/api/products'
import { useAuthStore } from '@/stores/auth'
import type { ProductRecord } from '@/modules/product/productEditorTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const authStore = useAuthStore()
const loading = ref(false)
const dialogOpen = ref(false)
const selectedProduct = ref<ProductRecord | null>(null)
const products = ref<ProductRecord[]>([])
const requestSequence = ref(0)
const filters = reactive({
  search: '',
  status: 'all',
})
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const statusOptions = [
  { label: t('productManagement.filters.statusAll'), value: 'all' },
  { label: t('productManagement.filters.statusListed'), value: 'active' },
  { label: t('productManagement.filters.statusUnlisted'), value: 'inactive' },
  { label: t('productManagement.filters.statusOutOfStock'), value: 'out_of_stock' },
]
const canView = computed(() => authStore.hasPermission('product:view'))
const canEdit = computed(() => authStore.hasPermission('product:edit'))

const errorMessage = (error: unknown, fallback: string): string => {
  const responseError = (error as { response?: { data?: { error?: unknown } } })?.response?.data?.error
  return typeof responseError === 'string' && responseError.trim() ? responseError : fallback
}

const primarySku = (product: ProductRecord): string => {
  const variants = Array.isArray(product.variants) ? product.variants : []
  const defaultVariant = variants.find((variant) => variant?.is_default)
  return String(defaultVariant?.sku || product.sku || t('productFulfillmentRequirements.skuFallback'))
}

const variantCount = (product: ProductRecord): number => (
  Array.isArray(product.variants) ? product.variants.filter((variant) => variant?.id != null).length : 0
)

const statusName = (status?: string): string => ({
  active: t('productManagement.filters.statusListed'),
  inactive: t('productManagement.filters.statusUnlisted'),
  out_of_stock: t('productManagement.filters.statusOutOfStock'),
}[status || ''] || status || t('common.unknown'))

const statusTone = (status?: string): AdminStatusTone => ({
  active: 'green',
  inactive: 'gray',
  out_of_stock: 'coral',
} as Record<string, AdminStatusTone>)[status || ''] || 'gray'

const fetchProducts = async (): Promise<void> => {
  const sequence = requestSequence.value + 1
  requestSequence.value = sequence
  loading.value = true
  try {
    const payload = await productApi.list({
      page: pagination.page,
      page_size: pagination.pageSize,
      ...(filters.search.trim() ? { search: filters.search.trim() } : {}),
      ...(filters.status !== 'all' ? { status: filters.status } : {}),
    })
    if (sequence !== requestSequence.value) return
    products.value = payload.products as ProductRecord[]
    const page = payload.pagination as { page: number; page_size: number; total: number }
    pagination.page = page.page
    pagination.pageSize = page.page_size
    pagination.total = page.total
  } catch (error) {
    if (sequence === requestSequence.value) toast.error(errorMessage(error, t('productFulfillmentRequirements.loadFailed')))
  } finally {
    if (sequence === requestSequence.value) loading.value = false
  }
}

const applyFilters = (): void => {
  pagination.page = 1
  void fetchProducts()
}

const resetFilters = (): void => {
  Object.assign(filters, { search: '', status: 'all' })
  pagination.page = 1
  void fetchProducts()
}

const updatePage = (page: number): void => {
  pagination.page = page
  void fetchProducts()
}

const updatePageSize = (pageSize: number): void => {
  pagination.pageSize = pageSize
  pagination.page = 1
  void fetchProducts()
}

const openProduct = (product: ProductRecord): void => {
  if (!product.id) return
  selectedProduct.value = product
  dialogOpen.value = true
}

onMounted(() => {
  void fetchProducts()
})
</script>

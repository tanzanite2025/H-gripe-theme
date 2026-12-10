<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="full" mobile-height="available" class="flex h-[min(94dvh,64rem)] max-h-[calc(100dvh-2rem)] flex-col gap-0 overflow-hidden p-0" @open-auto-focus.prevent>
      <DialogHeader class="shrink-0 border-b px-5 py-4 pr-12">
        <DialogTitle>选择分类和产品</DialogTitle>
        <DialogDescription>选择商品分类，再为这个首页入口指定一个产品。</DialogDescription>
      </DialogHeader>

      <div class="min-h-0 min-w-0 flex-1 overflow-hidden p-3 sm:p-4">
        <div class="grid h-full min-h-0 grid-cols-1 grid-rows-[minmax(0,0.8fr)_minmax(0,1.2fr)] gap-4 sm:grid-cols-[minmax(16rem,0.7fr)_minmax(0,1.3fr)] sm:grid-rows-1">
          <section class="flex min-h-0 min-w-0 flex-col gap-2">
            <div class="shrink-0">
              <p class="text-[14px] font-black text-foreground">商品分类</p>
              <p class="mt-1 text-[14px] text-muted-foreground">分类会生成首页入口的前台路径。</p>
            </div>
            <Input v-model="categorySearch" class="shrink-0" placeholder="搜索分类" />
            <div class="min-h-0 flex-1 space-y-1 overflow-y-auto rounded-xl border border-border/70 p-1.5">
              <template v-if="loadingCategories">
                <p class="px-2.5 py-3 text-[14px] text-muted-foreground">正在加载分类</p>
              </template>
              <template v-else>
                <button
                  v-for="category in filteredCategories"
                  :key="category.id"
                  type="button"
                  class="flex w-full items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-[14px] font-bold transition hover:bg-muted"
                  :class="String(category.id) === selectedCategoryId ? 'bg-primary text-primary-foreground hover:bg-primary' : 'text-foreground'"
                  @click="selectCategory(category)"
                >
                  <span class="min-w-0 truncate" :style="{ paddingLeft: `${Math.max(0, category.depth - 1) * 0.75}rem` }">
                    {{ category.name }}
                  </span>
                  <span class="shrink-0 font-mono text-[12px] opacity-70">{{ category.slug }}</span>
                </button>
                <p v-if="!filteredCategories.length" class="px-2.5 py-3 text-[14px] text-muted-foreground">暂无匹配分类</p>
              </template>
            </div>
          </section>

          <section class="flex min-h-0 min-w-0 flex-col gap-2">
            <div class="flex shrink-0 items-start justify-between gap-3">
              <div class="min-w-0">
                <p class="text-[14px] font-black text-foreground">产品</p>
                <p class="mt-1 text-[14px] text-muted-foreground">{{ selectedProductId ? '已选择 1 个产品' : '请选择一个产品' }}</p>
              </div>
              <Button variant="outline" size="sm" :disabled="loadingProducts || !selectedCategoryId" @click="reloadProducts">
                <RefreshCw :class="['size-3.5', { 'animate-spin': loadingProducts }]" />
                刷新
              </Button>
            </div>
            <Input v-model="productSearch" class="shrink-0" placeholder="搜索产品名称、SKU 或 Slug" @keyup.enter="reloadProducts" />

            <div v-if="!selectedCategoryId" class="flex min-h-0 flex-1 items-center justify-center rounded-xl border border-dashed border-border/80 text-[14px] font-bold text-muted-foreground">
              请先选择分类
            </div>
            <div v-else-if="loadingProducts" class="flex min-h-0 flex-1 items-center justify-center rounded-xl border border-border/70 text-[14px] font-bold text-muted-foreground">
              正在加载产品
            </div>
            <div v-else-if="!products.length" class="flex min-h-0 flex-1 items-center justify-center rounded-xl border border-dashed border-border/80 text-[14px] font-bold text-muted-foreground">
              这个分类下暂无可选产品
            </div>
            <div v-else class="min-h-0 flex-1 space-y-1.5 overflow-y-auto rounded-xl border border-border/70 p-2">
              <button
              v-for="entry in productsWithMainImages"
                :key="String(entry.product.id)"
                type="button"
                class="flex w-full items-center gap-3 rounded-lg border border-transparent px-2.5 py-2 text-left transition hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                :class="isProductSelected(entry.product.id) ? 'border-primary/40 bg-primary/5' : ''"
                :aria-pressed="isProductSelected(entry.product.id)"
                :disabled="!entry.selectionContent"
                @click="selectProduct(entry.product)"
              >
                <span
                  class="flex size-4 shrink-0 items-center justify-center rounded-full border"
                  :class="isProductSelected(entry.product.id) ? 'border-primary bg-primary text-primary-foreground' : 'border-muted-foreground/40'"
                >
                  <Check v-if="isProductSelected(entry.product.id)" class="size-3" />
                </span>
                <img
                  v-if="entry.selectionContent"
                  :src="entry.selectionContent.mainImageUrl"
                  :alt="entry.selectionContent.altText"
                  class="size-12 shrink-0 rounded-lg bg-muted object-contain"
                />
                <span v-else class="flex size-12 shrink-0 items-center justify-center rounded-lg bg-muted text-[11px] text-muted-foreground">
                  无主图
                </span>
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-[14px] font-black text-foreground">{{ entry.product.name || '-' }}</span>
                  <span class="mt-0.5 block truncate font-mono text-[12px] text-muted-foreground">
                    #{{ entry.product.id }} · {{ entry.product.sku || '-' }} · {{ entry.product.slug || '-' }}
                  </span>
                </span>
                <span class="shrink-0 text-[12px] font-bold text-primary">
                  {{ !entry.selectionContent ? '缺少主图' : isProductSelected(entry.product.id) ? '已选择' : '选择' }}
                </span>
              </button>
            </div>

            <div class="flex shrink-0 items-center justify-between gap-3 text-[14px] text-muted-foreground">
              <span>当前页 {{ products.length }} 个产品</span>
              <div class="flex items-center gap-2">
                <Button variant="ghost" size="sm" :disabled="pagination.page <= 1 || loadingProducts" @click="changePage(pagination.page - 1)">上一页</Button>
                <span class="font-mono text-[12px]">{{ pagination.page }} / {{ Math.max(1, pagination.totalPages) }}</span>
                <Button variant="ghost" size="sm" :disabled="pagination.page >= pagination.totalPages || loadingProducts" @click="changePage(pagination.page + 1)">下一页</Button>
              </div>
            </div>
          </section>
        </div>
      </div>

      <DialogFooter class="mx-0 mb-0 shrink-0 px-5">
        <Button type="button" variant="outline" @click="emit('update:open', false)">取消</Button>
        <Button type="button" :disabled="!selectedCategoryId || !selectedProductId" @click="applySelection">应用选择</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Check, RefreshCw } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { productApi } from '@/api/products'
import { productCategoryApi, type ProductCategoryRecord } from '@/api/productCategories'
import type { ProductRecord } from '@/modules/product/productEditorTypes'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'

interface HomeMainProductCategoryTargetSelection {
  targetUrl: string
  imageUrl: string
  altText: string
  title: string
  caption: string
}

interface ProductMainImageMediaRecord {
  media_type?: string
  is_primary?: boolean
  is_visible?: boolean
  url?: string
  alt?: string
  title?: string
}

interface HomeMainProductSelectionContent {
  mainImageUrl: string
  altText: string
  title: string
  caption: string
}

const props = withDefaults(defineProps<{
  open?: boolean
  initialTargetUrl?: string
  productLocale?: string
}>(), {
  open: false,
  initialTargetUrl: '',
  productLocale: 'en',
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'apply', value: HomeMainProductCategoryTargetSelection): void
}>()

const categories = ref<ProductCategoryRecord[]>([])
const products = ref<ProductRecord[]>([])
const selectedCategoryId = ref('')
const selectedProductId = ref<number | null>(null)
const selectedProductContent = ref<HomeMainProductSelectionContent | null>(null)
const categorySearch = ref('')
const productSearch = ref('')
const loadingCategories = ref(false)
const loadingProducts = ref(false)
const loadedCategories = ref(false)
const pagination = ref({ page: 1, pageSize: 20, total: 0, totalPages: 1 })

const flattenProductCategories = (items: ProductCategoryRecord[]): ProductCategoryRecord[] => {
  const result: ProductCategoryRecord[] = []
  const visit = (nodes: ProductCategoryRecord[]) => {
    nodes.forEach((node) => {
      result.push(node)
      visit(Array.isArray(node.children) ? node.children : [])
    })
  }
  visit(items)
  return result
}

const filteredCategories = computed(() => {
  const keyword = categorySearch.value.trim().toLowerCase()
  if (!keyword) return categories.value
  return categories.value.filter((category) => `${category.name} ${category.slug}`.toLowerCase().includes(keyword))
})

const homeMainProductSelectionContentFromProduct = (product: ProductRecord): HomeMainProductSelectionContent | null => {
  const media = Array.isArray(product.media) ? product.media as ProductMainImageMediaRecord[] : []
  const mainImage = media.find((item) => (
    item.media_type === 'image'
    && item.is_primary === true
    && item.is_visible !== false
    && Boolean(String(item.url || '').trim())
  ))
  if (!mainImage?.url) return null

  return {
    mainImageUrl: mainImage.url.trim(),
    altText: String(mainImage.alt || mainImage.title || product.name || '').trim(),
    title: String(product.name || '').trim(),
    caption: String(product.short_description || '').trim(),
  }
}

const productsWithMainImages = computed(() => products.value.map((product) => ({
  product,
  selectionContent: homeMainProductSelectionContentFromProduct(product),
})))

const parseProductIDFromTargetUrl = (value: string): number | null => {
  try {
    const url = new URL(value, window.location.origin)
    const productID = Number(url.searchParams.get('product_id'))
    return Number.isInteger(productID) && productID > 0 ? productID : null
  } catch {
    return null
  }
}

const loadSelectedProductContent = async (productId: number): Promise<void> => {
  const productInCurrentPage = products.value.find((item) => Number(item.id) === productId)
  if (productInCurrentPage) {
    selectedProductContent.value = homeMainProductSelectionContentFromProduct(productInCurrentPage)
    return
  }

  try {
    const product = await productApi.get(productId) as ProductRecord
    if (selectedProductId.value === productId) {
      selectedProductContent.value = homeMainProductSelectionContentFromProduct(product)
    }
  } catch (error) {
    console.error('Failed to load selected home main product:', error)
    selectedProductContent.value = null
  }
}

const loadCategories = async (): Promise<void> => {
  if (loadedCategories.value) return
  loadingCategories.value = true
  try {
    const response = await productCategoryApi.list()
    categories.value = flattenProductCategories(response.tree)
    loadedCategories.value = true
    initializeSelectionFromTargetUrl()
  } catch (error) {
    console.error('Failed to load product categories for home main product target:', error)
    toast.error('商品分类加载失败')
  } finally {
    loadingCategories.value = false
  }
}

const initializeSelectionFromTargetUrl = (): void => {
  const target = String(props.initialTargetUrl || '').trim()
  selectedCategoryId.value = ''
  selectedProductId.value = parseProductIDFromTargetUrl(target)
  productSearch.value = ''
  pagination.value.page = 1
  if (!target || !categories.value.length) return

  try {
    const pathname = new URL(target, window.location.origin).pathname
    const category = categories.value.find((item) => {
      const route = String(item.route_path || '')
      if (!route) return false
      return pathname.replace(/\/+$/, '') === route.replace(/\/+$/, '')
    })
    if (category) selectedCategoryId.value = String(category.id)
  } catch {
    // Invalid routes require a fresh category and product selection.
  }
  if (selectedCategoryId.value) void loadProducts()
  if (selectedProductId.value) void loadSelectedProductContent(selectedProductId.value)
}

const loadProducts = async (): Promise<void> => {
  if (!selectedCategoryId.value) return
  loadingProducts.value = true
  try {
    const payload = await productApi.list({
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
      status: 'active',
      locale: props.productLocale,
      category_id: selectedCategoryId.value,
      search: productSearch.value.trim() || undefined,
    })
    products.value = Array.isArray(payload.products) ? payload.products : []
    pagination.value.total = Number(payload.pagination?.total || 0)
    pagination.value.totalPages = Math.max(1, Number(payload.pagination?.total_pages || 1))
  } catch (error) {
    console.error('Failed to load products for home main product target:', error)
    products.value = []
    pagination.value.total = 0
    pagination.value.totalPages = 1
    toast.error('产品加载失败')
  } finally {
    loadingProducts.value = false
  }
}

const selectCategory = (category: ProductCategoryRecord): void => {
  selectedCategoryId.value = String(category.id)
  selectedProductId.value = null
  selectedProductContent.value = null
  pagination.value.page = 1
  void loadProducts()
}

const isProductSelected = (productId?: number | string): boolean => (
  Number.isInteger(Number(productId)) && selectedProductId.value === Number(productId)
)

const selectProduct = (product: ProductRecord): void => {
  const id = Number(product.id)
  if (!Number.isInteger(id) || id <= 0) return
  const selectionContent = homeMainProductSelectionContentFromProduct(product)
  if (!selectionContent) return
  selectedProductId.value = id
  selectedProductContent.value = selectionContent
}

const reloadProducts = (): void => {
  pagination.value.page = 1
  void loadProducts()
}

const changePage = (page: number): void => {
  pagination.value.page = Math.max(1, Math.min(page, pagination.value.totalPages))
  void loadProducts()
}

const applySelection = (): void => {
  const category = categories.value.find((item) => String(item.id) === selectedCategoryId.value)
  if (!category || !selectedProductId.value) {
    toast.error('请选择分类和一个产品')
    return
  }
  const selectionContent = selectedProductContent.value
  if (!selectionContent) {
    toast.error('所选商品没有可用主图，请重新选择')
    return
  }
  const categoryRoute = String(category.route_path || '').trim()
  if (!categoryRoute.startsWith('/shop/')) {
    toast.error('分类没有可用的前台路径')
    return
  }
  const path = categoryRoute
  emit('apply', {
    targetUrl: `${path}?product_id=${selectedProductId.value}`,
    imageUrl: selectionContent.mainImageUrl,
    altText: selectionContent.altText,
    title: selectionContent.title,
    caption: selectionContent.caption,
  })
  emit('update:open', false)
}

watch(() => props.open, (open) => {
  if (open) {
    void loadCategories()
    if (loadedCategories.value) initializeSelectionFromTargetUrl()
  }
})
</script>

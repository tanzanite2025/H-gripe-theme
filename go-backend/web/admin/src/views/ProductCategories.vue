<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('productCategories.pageTitle')" :description="t('productCategories.pageDescription')">
      <template #actions>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/products">{{ t('productCategories.productsLink') }}</RouterLink>
        </Button>
        <Button variant="outline" :disabled="loading || savingAll" @click="fetchCategories">
          <RefreshCcw class="size-4" />
          {{ t('productCategories.reload') }}
        </Button>
        <Button v-if="hasPermission('product:create')" variant="outline" :disabled="savingAll" @click="addRootCategory">
          <Plus class="size-4" />
          {{ t('productCategories.addRoot') }}
        </Button>
        <Button v-if="hasPermission('product:edit') || hasPermission('product:create')" :disabled="!hasChanges || savingAll" @click="saveAll">
          <LoaderCircle v-if="savingAll" class="size-4 animate-spin" />
          <Save v-else class="size-4" />
          {{ t('productCategories.saveAll') }}
        </Button>
      </template>
    </AdminPageHeader>

    <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
      <Card v-for="item in statCards" :key="item.label" size="sm">
        <CardHeader class="flex flex-row items-center justify-between gap-3 px-3 py-1">
          <CardDescription class="mt-0 min-w-0 truncate whitespace-nowrap text-xs font-semibold tracking-normal">{{ item.label }}</CardDescription>
          <CardTitle class="shrink-0 whitespace-nowrap text-xl font-semibold tracking-normal normal-case">{{ item.value }}</CardTitle>
        </CardHeader>
      </Card>
    </div>

    <Card>
      <CardHeader class="border-b">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div>
            <CardTitle class="flex items-center gap-2">
              <FolderTree class="size-5" />
              {{ t('productCategories.treeTitle') }}
            </CardTitle>
            <CardDescription>{{ t('productCategories.treeDescription') }}</CardDescription>
          </div>
          <Input v-model="search" class="max-w-sm" :placeholder="t('productCategories.searchPlaceholder')" />
        </div>
      </CardHeader>
      <CardContent class="p-0">
        <div v-if="loading" class="flex items-center justify-center gap-2 p-8 text-sm text-muted-foreground">
          <LoaderCircle class="size-4 animate-spin" />
          {{ t('common.loading') }}…
        </div>
        <div v-else>
          <div class="product-category-tree-header hidden border-b bg-muted/30 px-4 py-2 text-[14px] font-medium text-muted-foreground xl:grid">
            <div>{{ t('productCategories.columns.name') }}</div>
            <div>{{ t('productCategories.columns.image') }}</div>
            <div>{{ t('productCategories.columns.slug') }}</div>
            <div>{{ t('productCategories.columns.parent') }}</div>
            <div>{{ t('productCategories.columns.description') }}</div>
            <div>{{ t('productCategories.columns.translations') }}</div>
            <div>{{ t('productCategories.columns.status') }}</div>
            <div class="text-right">{{ t('productCategories.columns.actions') }}</div>
          </div>

          <div v-if="visibleRows.length" class="divide-y">
            <ProductCategoryTreeRow
              v-for="row in visibleRows"
              :key="row.key"
              :row="row"
              :parent-options="parentOptions(row)"
              :max-depth="maxDepth"
              :saving="savingAll"
              :can-create="hasPermission('product:create')"
              :can-delete="hasPermission('product:delete')"
              :can-translate="hasPermission('product:edit')"
              @add-sibling="addSibling"
              @add-child="addChild"
              @change-parent="changeParent"
              @pick-image="openImagePicker"
              @clear-image="clearImage"
              @delete="requestDelete"
              @edit-translations="openTranslationDialog"
              @normalize-slug="normalizeSlug"
              @mark-dirty="markDirty"
            />
          </div>
          <div v-else class="p-8 text-center text-sm text-muted-foreground">
            {{ search.trim() ? t('productCategories.noMatches') : t('productCategories.empty') }}
          </div>
        </div>
      </CardContent>
    </Card>

    <AdminConfirmDialog
      v-model:open="confirmation.open"
      :title="t('productCategories.deleteTitle')"
      :description="t('productCategories.deleteDescription', { name: confirmation.target?.name || t('productCategories.unnamed') })"
      :confirm-label="t('productCategories.deleteCategory')"
      destructive
      @confirm="deleteCategory"
    />

    <ProductCategoryTranslationDialog
      v-model:open="translationEditor.open"
      :category-name="translationEditor.category?.name"
      :translations="translationEditor.translations"
      :language-options="languageOptions"
      :loading="translationEditor.loading"
      :saving="translationEditor.saving"
      @save="saveTranslations"
    />

    <MediaAssetPickerDialog
      v-model:open="mediaPickerVisible"
      :selected-urls="selectedMediaUrls"
      :can-upload="hasPermission('media:create') && (hasPermission('product:create') || hasPermission('product:edit'))"
      :uploading="categoryImageUploading"
      :upload-accept="categoryImageUploadAccept"
      @select="selectCategoryImage"
      @upload-file="uploadProductCategoryImage"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import { FolderTree, LoaderCircle, Plus, RefreshCcw, Save } from '@lucide/vue'
import AdminConfirmDialog from '@/components/admin/AdminConfirmDialog.vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import MediaAssetPickerDialog from '@/components/admin/media/MediaAssetPickerDialog.vue'
import ProductCategoryTreeRow from '@/components/admin/product/ProductCategoryTreeRow.vue'
import ProductCategoryTranslationDialog from '@/components/admin/product/ProductCategoryTranslationDialog.vue'
import type {
  DraftCategoryRow,
  ProductCategoryTranslationPayload,
} from '@/modules/product/productCategoryTypes'
import { useProductCategoryTreeEditor } from '@/composables/product/useProductCategoryTreeEditor'
import productCategoryApi, { type ProductCategoryTranslationRecord } from '@/api/productCategories'
import mediaApi, { type MediaAsset } from '@/api/media'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { useSupportedLanguages } from '@/composables/useSupportedLanguages'
import { useAuthStore } from '@/stores/auth'
import { assetAccessURL } from '@/lib/mediaPresentation'
import { uploadSpecAccept, validateUploadFile } from '@/lib/uploadSpecs'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
const authStore = useAuthStore()
const supportedLanguages = useSupportedLanguages()
const languageOptions = supportedLanguages.languageOptions
const search = ref('')
const mediaPickerVisible = ref(false)
const categoryImageUploading = ref(false)
const mediaPickerTarget = ref<DraftCategoryRow | null>(null)
const categoryImageUploadAccept = uploadSpecAccept('product_image')
const confirmation = reactive<{ open: boolean; target: DraftCategoryRow | null }>({ open: false, target: null })
const translationEditor = reactive<{
  open: boolean
  loading: boolean
  saving: boolean
  category: DraftCategoryRow | null
  translations: ProductCategoryTranslationRecord[]
}>({
  open: false,
  loading: false,
  saving: false,
  category: null,
  translations: [],
})
const {
  loading,
  savingAll,
  rows,
  maxDepth,
  stats,
  hasChanges,
  addRootCategory,
  addSibling,
  addChild,
  changeParent,
  fetchCategories,
  markDirty,
  normalizeSlug,
  parentOptions,
  removeUnsavedRow,
  removeUnsavedSubtree,
  saveAll,
  subtreeKeys,
} = useProductCategoryTreeEditor()

const hasPermission = (permission: string) => authStore.hasPermission(permission)
const selectedMediaUrls = computed(() => (
  mediaPickerTarget.value?.image_url ? [mediaPickerTarget.value.image_url] : []
))
const statCards = computed(() => [
  { label: t('productCategories.stats.total'), value: stats.value.total },
  { label: t('productCategories.stats.enabled'), value: stats.value.enabled },
  { label: t('productCategories.stats.unsaved'), value: stats.value.changed },
  { label: t('productCategories.stats.translationIncomplete'), value: stats.value.translationIncomplete },
  { label: t('productCategories.stats.deepestLevel'), value: `${stats.value.deepestLevel} / ${stats.value.maxDepth}` },
])
const visibleRows = computed(() => {
  const keyword = search.value.trim().toLowerCase()
  if (!keyword) return rows.value
  return rows.value.filter((row) => (
    row.name.toLowerCase().includes(keyword)
    || row.slug.toLowerCase().includes(keyword)
    || row.description.toLowerCase().includes(keyword)
  ))
})

const openImagePicker = (row: DraftCategoryRow): void => {
  mediaPickerTarget.value = row
  mediaPickerVisible.value = true
}

const selectCategoryImage = (selection: { url: string; asset: MediaAsset }): void => {
  const row = mediaPickerTarget.value
  const assetID = Number(selection.asset?.id)
  if (!row || !Number.isFinite(assetID) || assetID <= 0 || !selection.url) return
  row.image_media_asset_id = assetID
  row.image_url = selection.url
  markDirty(row)
  mediaPickerVisible.value = false
}

const uploadProductCategoryImage = async (file: File): Promise<void> => {
  if (categoryImageUploading.value) return
  categoryImageUploading.value = true
  try {
    const validation = await validateUploadFile(file, 'product_image')
    if (!validation.ok) {
      toast.error(validation.error || t('productCategories.imageUploadInvalid'))
      return
    }
    if (validation.warning) toast.warning(validation.warning)

    const formData = new FormData()
    formData.append('file', file)
    formData.append('media_type', 'image')
    formData.append('image_purpose', 'product_image')
    const asset = await mediaApi.uploadBusinessDraftAsset(formData, 'catalog')
    const url = assetAccessURL(asset).trim()
    if (!url) throw new Error('Uploaded category image is missing a URL')
    selectCategoryImage({ url, asset })
    toast.success(t('productCategories.imageUploadSelected'))
  } catch (error) {
    console.error('Failed to upload product category image:', error)
    toast.error(t('productCategories.imageUploadFailed'))
  } finally {
    categoryImageUploading.value = false
  }
}

const clearImage = (row: DraftCategoryRow): void => {
  row.image_media_asset_id = null
  row.image_url = ''
  markDirty(row)
}

const requestDelete = (row: DraftCategoryRow) => {
  const keys = subtreeKeys(row.key)
  if (keys.size > 1) {
    if (removeUnsavedSubtree(row)) return
    toast.error(t('productCategories.deleteChildrenFirst'))
    return
  }
  if (removeUnsavedRow(row)) return
  Object.assign(confirmation, { open: true, target: row })
}

const deleteCategory = async () => {
  const row = confirmation.target
  confirmation.open = false
  if (!row?.id) return
  try {
    await productCategoryApi.remove(row.id)
    toast.success(t('productCategories.deleted'))
    await fetchCategories()
  } catch (error) {
    console.error('Failed to delete product category:', error)
    toast.error(t('productCategories.deleteFailed'))
  } finally {
    confirmation.target = null
  }
}

const openTranslationDialog = async (row: DraftCategoryRow): Promise<void> => {
  if (!row.id) return
  Object.assign(translationEditor, {
    open: true,
    loading: true,
    saving: false,
    category: row,
    translations: [],
  })
  try {
    translationEditor.translations = await productCategoryApi.translations(row.id)
  } catch (error) {
    console.error('Failed to fetch product category translations:', error)
    toast.error(t('productCategories.translationLoadFailed'))
    translationEditor.open = false
  } finally {
    translationEditor.loading = false
  }
}

const saveTranslations = async (translations: ProductCategoryTranslationPayload[]): Promise<void> => {
  if (!translationEditor.category?.id) return
  translationEditor.saving = true
  try {
    translationEditor.translations = await productCategoryApi.updateTranslations(
      translationEditor.category.id,
      translations,
    )
    translationEditor.open = false
    toast.success(t('productCategories.translationSaved'))
  } catch (error) {
    console.error('Failed to save product category translations:', error)
    toast.error(t('productCategories.translationSaveFailed'))
  } finally {
    translationEditor.saving = false
  }
}

onMounted(() => {
  void Promise.all([
    supportedLanguages.fetchLanguages(),
    fetchCategories(),
  ])
})
</script>

<style scoped>
.product-category-tree-header {
  width: 100%;
  min-width: 0;
  grid-template-columns: minmax(220px, 1.3fr) minmax(128px, 0.5fr) minmax(140px, 0.8fr) minmax(160px, 0.9fr) minmax(160px, 1fr) minmax(92px, 0.5fr) 56px minmax(140px, max-content);
  gap: 0.75rem;
}
</style>


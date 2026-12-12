<template>
  <div class="space-y-4">
    <AdminPageHeader
      title="首页主力产品"
      description="选择商品后自动带入商品名称、短描述和主图 ALT。可在此单独修改，修改内容仅用于首页本店精选，不会改动商品资料。"
    >
      <template #actions>
        <Button
          variant="ghost"
          size="icon"
          aria-label="前台展示说明"
          title="前台展示说明"
          @click="displayHelpDialogOpen = true"
        >
          <HelpCircle class="size-4" />
        </Button>
        <Button
          variant="outline"
          size="sm"
          :disabled="loading || savingIndex !== null"
          @click="loadItems"
        >
          <LoaderCircle v-if="loading" class="size-3.5 animate-spin" />
          <RefreshCw v-else class="size-3.5" />
          刷新
        </Button>
      </template>
    </AdminPageHeader>

    <AdminStorefrontLanguageDisplayCard
      :model-value="locale"
      :language-options="languageOptions"
      :disabled="loading || savingIndex !== null"
      :loading="loading || savingIndex !== null"
      aria-label="首页主力产品内容语言"
      @update:model-value="locale = $event"
    />

    <Dialog v-model:open="displayHelpDialogOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>前台展示</DialogTitle>
          <DialogDescription class="text-sm font-medium normal-case tracking-normal leading-relaxed">
            每个入口分别保存并发布，配置完成一张即可先展示，不需要等待其他入口。
          </DialogDescription>
        </DialogHeader>
      </DialogContent>
    </Dialog>

    <Card class="overflow-hidden">
      <CardHeader class="border-b">
        <CardTitle>6 个本店精选位</CardTitle>
        <CardDescription>
          每个入口从所选商品读取主图，在 1:1 卡片中完整显示，并通过分类和产品选择生成前台链接。
        </CardDescription>
      </CardHeader>
      <CardContent class="space-y-2.5 p-2.5 sm:p-3">
        <div v-if="loading" class="flex min-h-64 items-center justify-center text-[14px] font-bold text-muted-foreground">
          正在加载首页主力产品配置
        </div>
        <div v-else class="space-y-2.5">
          <HomeMainProductCategoryEditorRow
            v-for="(item, index) in items"
            :key="item.client_id"
            :item="item"
            :index="index"
            :can-edit="canEdit && savingIndex === null"
            :saving="savingIndex === index"
            :product-locale="locale"
            @update:item="updateItem(index, $event)"
            @save-and-publish="saveAndPublishItem"
          />
        </div>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { toast } from 'vue-sonner'
import { HelpCircle, LoaderCircle, RefreshCw } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import HomeMainProductCategoryEditorRow from '@/components/admin/visual-showcase/HomeMainProductCategoryEditorRow.vue'
import {
  createVisualShowcaseHomeMainProductCategoryAdministrationItemFormState,
  visualShowcaseHomeMainProductCategoriesAdministrationRowsFromApiItems,
  visualShowcaseHomeMainProductCategoriesAdministrationSavePayloadFromFormRow,
  visualShowcaseHomeMainProductCategoryAdministrationItemValidationMessage,
} from '@/modules/visual-showcase/visualShowcaseFormState'
import {
  HOME_MAIN_PRODUCT_CATEGORIES_REQUIRED_ITEM_COUNT,
  HOME_MAIN_PRODUCT_CATEGORIES_SHOWCASE_KEY,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import type {
  VisualShowcaseAdministrationItemFormState,
} from '@/modules/visual-showcase/visualShowcaseTypes'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { useAuthStore } from '@/stores/auth'
import { buildLanguageOptions, STOREFRONT_SUPPORTED_LANGUAGES } from '@/lib/languages'
import visualShowcaseApi from '@/api/visualShowcase'

const authStore = useAuthStore()
const languageOptions = buildLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES)
const locale = ref('en')
const items = ref<VisualShowcaseAdministrationItemFormState[]>(
  Array.from(
    { length: HOME_MAIN_PRODUCT_CATEGORIES_REQUIRED_ITEM_COUNT },
    (_, index) => createVisualShowcaseHomeMainProductCategoryAdministrationItemFormState(index),
  ),
)
const loading = ref(false)
const savingIndex = ref<number | null>(null)
const displayHelpDialogOpen = ref(false)

const canEdit = computed(() => authStore.hasPermission('content:edit'))

const updateItem = (index: number, item: VisualShowcaseAdministrationItemFormState): void => {
  items.value = items.value.map((current, itemIndex) => itemIndex === index ? item : current)
}

const loadItems = async (): Promise<void> => {
  if (savingIndex.value !== null) return
  loading.value = true
  try {
    const response = await visualShowcaseApi.getItems(HOME_MAIN_PRODUCT_CATEGORIES_SHOWCASE_KEY, locale.value)
    items.value = visualShowcaseHomeMainProductCategoriesAdministrationRowsFromApiItems(response.items)
  } catch (error) {
    console.error('Failed to load home main product categories:', error)
    toast.error('首页主力产品配置加载失败')
    items.value = visualShowcaseHomeMainProductCategoriesAdministrationRowsFromApiItems([])
  } finally {
    loading.value = false
  }
}

const saveAndPublishItem = async ({
  index,
  item,
}: {
  index: number
  item: VisualShowcaseAdministrationItemFormState
}): Promise<void> => {
  if (!canEdit.value || savingIndex.value !== null) return

  const validationMessage = visualShowcaseHomeMainProductCategoryAdministrationItemValidationMessage(item, index)
  if (validationMessage) {
    toast.error(validationMessage)
    return
  }

  savingIndex.value = index
  try {
    const response = await visualShowcaseApi.saveSingleVisualShowcaseItem(
      HOME_MAIN_PRODUCT_CATEGORIES_SHOWCASE_KEY,
      locale.value,
      index + 1,
      visualShowcaseHomeMainProductCategoriesAdministrationSavePayloadFromFormRow(item, index),
    )
    const savedItem = visualShowcaseHomeMainProductCategoriesAdministrationRowsFromApiItems(response.items)[index]
    if (savedItem) updateItem(index, savedItem)
    toast.success(`第 ${index + 1} 个入口已保存并发布`)
  } catch (error) {
    console.error(`Failed to save and publish home main product item ${index + 1}:`, error)
    toast.error(`第 ${index + 1} 个入口保存发布失败`)
  } finally {
    savingIndex.value = null
  }
}

watch(locale, () => {
  if (!loading.value && savingIndex.value === null) void loadItems()
})

onMounted(() => {
  void loadItems()
})
</script>

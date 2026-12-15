<template>
  <AdminFormSection id="bicycle-tire-specifications" title="自行车外胎规格" description="制造商没有提供的规格留空。">
    <div class="mb-4 rounded-lg border border-primary/20 bg-primary/5 p-3">
      <AdminFormField label="Schwalbe 型号 / Article No.">
        <Select
          :model-value="selectedArticleNo || '__none__'"
          :disabled="locked || catalogLoading || catalogItems.length === 0"
          @update:model-value="emit('catalog-model-select', String($event))"
        >
          <SelectTrigger class="w-full"><SelectValue :placeholder="catalogLoading ? '正在读取型号目录…' : '选择目录型号或手工填写'" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">不使用目录</SelectItem>
            <SelectItem v-for="item in catalogItems" :key="item.article_no" :value="item.article_no">
              {{ item.model_name }} · {{ item.etrto }} · {{ item.article_no }}{{ item.product_exists ? '（已有商品）' : '' }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <p v-if="catalogLoading" class="mt-2 text-[14px] text-muted-foreground">正在读取 Schwalbe 型号目录。</p>
      <p v-else-if="catalogError" class="mt-2 flex items-center gap-2 text-[14px] text-destructive">
        {{ catalogError }}
        <Button type="button" variant="link" size="sm" class="h-auto p-0" @click="emit('retry-catalog')">重试</Button>
      </p>
      <p v-else-if="catalogItems.length === 0" class="mt-2 text-[14px] text-muted-foreground">目录不可用时可以直接手工填写外胎规格。</p>
      <p v-else class="mt-2 text-[14px] text-muted-foreground">选择目录型号会填入外胎规格和 EAN；各项仍可修改，缺失字段保持空白。</p>
    </div>
    <fieldset :disabled="locked" class="grid gap-4 md:grid-cols-3">
      <AdminFormField label="Article No." description-on-demand description="填写制造商公布的外胎货号；没有可靠编号时留空。"><Input v-model="specification.article_no" maxlength="70" /></AdminFormField>
      <AdminFormField label="ETRTO" description-on-demand description="按制造商标注填写，例如 40-622。"><Input v-model="specification.etrto" maxlength="32" placeholder="例如 40-622" /></AdminFormField>
      <AdminFormField label="英寸规格" description-on-demand description="填写制造商标注的英寸规格；不要从 ETRTO 自动推算。"><Input v-model="specification.inch_designation" maxlength="32" /></AdminFormField>
      <AdminFormField label="适用骑行场景" description-on-demand class="md:col-span-3" description="可多选，按制造商资料选择。没有资料时留空。">
        <div role="group" aria-label="适用骑行场景" class="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
          <label v-for="choice in ridingUseChoices" :key="choice.value" class="flex items-center gap-2 rounded-md border px-3 py-2 text-sm">
            <input v-model="specification.riding_uses" type="checkbox" :value="choice.value" :disabled="!choice.isEnabled && !specification.riding_uses.includes(choice.value)" class="size-4 accent-primary" />
            {{ choice.label }}<span v-if="!choice.isEnabled" class="text-muted-foreground">（已停用）</span>
          </label>
        </div>
      </AdminFormField>
      <AdminFormField label="外胎净重（g）" description-on-demand description="填写单条外胎净重，不含包装。"><Input v-model="specification.weight_g" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField label="版本 / 胎体"><Input v-model="specification.version_label" maxlength="120" /></AdminFormField>
      <AdminFormField label="胶料"><Input v-model="specification.compound" maxlength="120" /></AdminFormField>
      <AdminFormField label="颜色"><Input v-model="specification.color" maxlength="120" /></AdminFormField>
      <AdminFormField label="胎圈"><Input v-model="specification.bead" maxlength="64" placeholder="例如 WIRED、Folding" /></AdminFormField>
      <AdminFormField label="E-bike 评级" description-on-demand description="照制造商公布的评级填写；没有评级资料时留空。"><Input v-model="specification.e_bike_rating" maxlength="64" /></AdminFormField>
      <AdminFormField label="EPI"><Input v-model="specification.epi" type="number" min="1" step="1" /></AdminFormField>
      <AdminFormField label="载重（kg）" description-on-demand description="填写制造商给出的单条外胎载重；没有资料时留空。"><Input v-model="specification.load_kg" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField label="密封类型"><Input v-model="specification.seal" maxlength="120" placeholder="例如 Tube、TLE" /></AdminFormField>
      <AdminFormField label="胎面 / 花纹"><Input v-model="specification.tread" maxlength="120" /></AdminFormField>
      <AdminFormField label="最小胎压（bar）"><Input v-model="specification.min_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField label="最大胎压（bar）"><Input v-model="specification.max_pressure_bar" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField label="最小胎压（psi）"><Input v-model="specification.min_pressure_psi" type="number" min="0.01" step="any" /></AdminFormField>
      <AdminFormField label="最大胎压（psi）"><Input v-model="specification.max_pressure_psi" type="number" min="0.01" step="any" /></AdminFormField>
    </fieldset>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">规格由源语言商品维护。</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>

<script setup lang="ts">
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { SchwalbeTireCatalogItem } from '@/api/schwalbeTireCatalog'
import type { BicycleTireSpecificationForm } from '@/modules/product/bicycleTireDedicatedSpecificationFormValuesAndValidation'
import { useProductRidingUseCatalog } from '@/modules/product/productRidingUseCatalog'

const { choices: ridingUseChoices } = useProductRidingUseCatalog()

withDefaults(defineProps<{
  specification: BicycleTireSpecificationForm
  locked?: boolean
  error?: string
  catalogItems?: SchwalbeTireCatalogItem[]
  catalogLoading?: boolean
  catalogError?: string
  selectedArticleNo?: string
}>(), {
  locked: false,
  catalogItems: () => [],
  catalogLoading: false,
  catalogError: '',
  selectedArticleNo: '',
})
const emit = defineEmits<{ 'catalog-model-select': [articleNo: string]; 'retry-catalog': [] }>()
</script>

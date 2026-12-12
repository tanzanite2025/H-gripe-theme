<template>
  <fieldset class="min-w-0 space-y-2" :disabled="locked || loading">
    <legend class="text-sm font-medium">{{ headingLabel }}</legend>
    <p class="text-[14px] text-muted-foreground">只选择随此销售 SKU 提供且有制造商资料支持的开档规格；另购端盖不计入。</p>
    <p v-if="loading" class="text-sm text-muted-foreground">正在加载标准目录…</p>
    <p v-else-if="error" role="alert" class="text-sm text-destructive">{{ error }}</p>
    <p v-else-if="!visibleStandards.length" class="text-sm text-muted-foreground">暂无审核通过、允许新选的开档规格，请先维护开档规格目录。</p>
    <Select v-if="!loading && !error && visibleStandards.length" v-model="selectedCodes" multiple :disabled="locked">
      <SelectTrigger class="h-auto min-h-10 w-full" :aria-label="headingLabel">
        <SelectValue placeholder="从标准目录选择（可多选）" class="truncate">
          {{ selectedStandards.length ? selectedStandards.map(standard => standard.display_name).join('、') : '从标准目录选择（可多选）' }}
        </SelectValue>
      </SelectTrigger>
      <SelectContent position="popper">
        <SelectItem v-for="standard in visibleStandards" :key="standard.standard_code" :value="standard.standard_code"
          :disabled="standard.lifecycle_status !== 'active' && !originalCodes.includes(standard.standard_code)">
          {{ standard.display_name }}{{ standard.lifecycle_status === 'retired' ? '（停止新选）' : standard.lifecycle_status === 'withdrawn' ? '（已撤回）' : '' }}
        </SelectItem>
      </SelectContent>
    </Select>
    <ul v-if="selectedStandards.length" class="space-y-1 text-[14px] text-muted-foreground">
      <li v-for="standard in selectedStandards" :key="standard.standard_code">
        {{ standard.display_name }} · 开档宽度 {{ standard.hub_over_locknut_dimension_mm }} mm · 轴径 {{ standard.dropout_interface_diameter_mm ?? '—' }} mm
        <span v-if="standard.lifecycle_status !== 'active'"> · {{ standard.lifecycle_status === 'retired' ? '停止新选，可保留已有引用' : '已撤回，不能用于匹配，请重新选择' }}</span>
      </li>
    </ul>
    <p v-for="code in unresolvedCodes" :key="code" role="alert" class="text-sm text-destructive">目录中找不到已有规格 {{ code }}，请核对后重新选择。</p>
  </fieldset>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { bicycleAxleInterfaceStandardsApi, type BicycleAxleInterfacePosition, type BicycleAxleInterfaceStandardReference } from '@/api/bicycleAxleInterfaceStandards'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'

const selectedCodes = defineModel<string[]>({ required: true })
const props = defineProps<{ position: BicycleAxleInterfacePosition; headingLabel?: string; locked?: boolean }>()
const headingLabel = computed(() => props.headingLabel || `${props.position === 'front' ? '前轮' : '后轮'}开档规格`)
const originalCodes = [...selectedCodes.value]
const standards = ref<BicycleAxleInterfaceStandardReference[]>([])
const loading = ref(true)
const error = ref('')
const visibleStandards = computed(() => standards.value.filter(standard => standard.lifecycle_status === 'active' || originalCodes.includes(standard.standard_code)))
const selectedStandards = computed(() => standards.value.filter(standard => selectedCodes.value.includes(standard.standard_code)))
const unresolvedCodes = computed(() => loading.value || error.value ? [] : selectedCodes.value.filter(code => !standards.value.some(standard => standard.standard_code === code)))

onMounted(async () => {
  try {
    const firstPage = await bicycleAxleInterfaceStandardsApi.list({ position: props.position, page_size: 100 })
    standards.value = [...firstPage.standards]
    for (let page = 2; page <= firstPage.pagination.total_pages; page++) {
      const result = await bicycleAxleInterfaceStandardsApi.list({ position: props.position, page_size: 100, page })
      standards.value.push(...result.standards)
    }
  } catch {
    error.value = '开档规格目录加载失败，请刷新后重试。'
  } finally {
    loading.value = false
  }
})
</script>

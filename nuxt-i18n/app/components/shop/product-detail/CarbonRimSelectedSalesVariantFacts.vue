<template>
  <dl v-if="hasVisibleSalesVariantFacts" class="grid grid-cols-2 gap-2 rounded-lg border p-3 text-sm" data-carbon-rim-selected-sku-facts>
    <template v-if="skuName && !isOptionSelectable('carbon_rim_sku_name')">
      <dt>{{ locale === 'zh_cn' ? 'SKU 名称' : 'SKU name' }}</dt>
      <dd class="break-words">{{ skuName }}</dd>
    </template>
    <template v-if="specification?.spoke_hole_count && !isOptionSelectable('carbon_rim_spoke_hole_count')">
      <dt>{{ locale === 'zh_cn' ? '孔数' : 'Spoke hole count' }}</dt>
      <dd>{{ locale === 'zh_cn' ? `${specification.spoke_hole_count} 孔` : `${specification.spoke_hole_count}H` }}</dd>
    </template>
    <template v-if="specification?.drilling_pattern && !isOptionSelectable('carbon_rim_drilling_pattern')">
      <dt>{{ locale === 'zh_cn' ? '辐条孔位布局' : 'Drilling pattern' }}</dt>
      <dd>{{ drillingPatternLabel }}</dd>
    </template>
    <template v-if="specification?.finish_code && !isOptionSelectable('carbon_rim_finish_code')">
      <dt>{{ locale === 'zh_cn' ? '涂装/表面处理' : 'Finish' }}</dt>
      <dd>{{ buildCarbonRimFinishDisplayLabel(specification.finish_code, locale) }}</dd>
    </template>
    <template v-if="specification && !isOptionSelectable('carbon_rim_decal_name')">
      <dt>{{ locale === 'zh_cn' ? '水标/LOGO' : 'Decal / logo' }}</dt>
      <dd>{{ specification?.decal_name || (locale === 'zh_cn' ? '无水标' : 'No decal') }}</dd>
    </template>
    <template v-if="specification?.erd_mm != null">
      <dt>ERD</dt><dd>{{ specification.erd_mm }} mm</dd>
      <dt>{{ locale === 'zh_cn' ? '测量约定' : 'Measurement convention' }}</dt>
      <dd class="break-words">{{ specification.erd_measurement_notes }}</dd>
    </template>
  </dl>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'
import { computed } from 'vue'
import { buildCarbonRimFinishDisplayLabel } from '~/utils/productDetail/carbonRimSalesVariantOptionGroups'
import type { CarbonRimVariantSpecification } from '~/types/productDetail'

const props = withDefaults(defineProps<{
  specification?: CarbonRimVariantSpecification | null
  skuName?: string
  selectableOptionSlugs?: string[]
}>(), {
  skuName: '',
  selectableOptionSlugs: () => [],
})
const { locale } = useI18n()

const isOptionSelectable = (slug: string): boolean => props.selectableOptionSlugs.includes(slug)

const drillingPatternLabel = computed(() => {
  const value = props.specification?.drilling_pattern || ''
  if (locale.value !== 'zh_cn') return value
  if (value === 'uniform') return '均匀孔位（1:1）'
  if (value === 'paired') return '成对孔位'
  if (value === '2-to-1') return '2:1 孔位'
  if (value === 'g3') return 'G3 孔位'
  return value
})

const hasVisibleSalesVariantFacts = computed(() => Boolean(
  (props.skuName && !isOptionSelectable('carbon_rim_sku_name'))
  || (props.specification?.spoke_hole_count && !isOptionSelectable('carbon_rim_spoke_hole_count'))
  || (props.specification?.drilling_pattern && !isOptionSelectable('carbon_rim_drilling_pattern'))
  || (props.specification?.finish_code && !isOptionSelectable('carbon_rim_finish_code'))
  || (props.specification && !isOptionSelectable('carbon_rim_decal_name'))
  || props.specification?.erd_mm != null,
))
</script>

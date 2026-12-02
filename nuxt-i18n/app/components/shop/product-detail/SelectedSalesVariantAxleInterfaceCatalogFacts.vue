<template>
  <section v-if="variant?.wheelset_variant_specification" class="grid gap-2 text-sm" aria-label="Axle interface standards">
    <div v-for="position in positions" :key="position.key">
      <span class="font-medium">{{ position.label }}: </span>
      <span>{{ position.values.join(' / ') }}</span>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '#imports'
import type { ProductVariant } from '~/types/productDetail'

const props = defineProps<{ variant?: Pick<ProductVariant, 'wheelset_variant_specification' | 'axle_interface_standards'> | null }>()
const { locale } = useI18n()
const positions = computed(() => (['front', 'rear'] as const).map(position => ({
  key: position,
  label: locale.value === 'zh_cn' ? (position === 'front' ? '前轮轴接口' : '后轮轴接口') : (position === 'front' ? 'Front axle interface' : 'Rear axle interface'),
  values: (props.variant?.wheelset_variant_specification?.[`${position}_wheel`]?.axle_interface_standard_codes || []).map(code => {
    const standard = props.variant?.axle_interface_standards?.find(standard => standard.standard_code === code)
    return standard ? `${standard.display_name} · ${standard.dropout_interface_diameter_mm ?? '—'} × ${standard.hub_over_locknut_dimension_mm} mm` : code
  }),
})))
</script>

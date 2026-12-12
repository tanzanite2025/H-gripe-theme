<template>
  <section v-if="positions.length" class="hub-selected-sku-facts" data-hub-selected-sku-facts>
    <p v-if="specification?.model">{{ specification.model }}</p>
    <p v-if="ridingUseLabels?.length">{{ ridingUseLabels.join(' / ') }}</p>
    <p v-else-if="specification?.riding_uses?.length">{{ specification.riding_uses.map(key => getProductRidingUseDisplayLabel(key, locale)).join(' / ') }}</p>
    <div v-if="manufacturerProductIdentifier || standardProductIdentifier" class="hub-selected-sku-facts__position">
      <h3>{{ isChinese ? '本 SKU 识别码' : 'SKU identifiers' }}</h3>
      <dl>
        <div v-if="manufacturerProductIdentifier" class="hub-selected-sku-facts__row"><dt>MPN</dt><dd>{{ manufacturerProductIdentifier }}</dd></div>
        <div v-if="standardProductIdentifier" class="hub-selected-sku-facts__row"><dt>GTIN</dt><dd>{{ standardProductIdentifier }}</dd></div>
      </dl>
    </div>
    <div v-for="position in positions" :key="position.key" class="hub-selected-sku-facts__position">
      <h3>{{ position.label }}</h3>
      <dl>
        <div v-for="fact in position.facts" :key="fact.key" class="hub-selected-sku-facts__row">
          <dt>{{ fact.label }}</dt>
          <dd>{{ fact.value }}</dd>
        </div>
      </dl>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getProductRidingUseDisplayLabel } from '~/utils/productDetail/productRidingUseDisplayLabel'
import { useI18n } from '#imports'
import type { BicycleAxleInterfaceStandardReference, HubVariantPositionConfiguration, HubVariantSpecification } from '~/types/productDetail'

const props = defineProps<{ specification?: HubVariantSpecification | null; ridingUseLabels?: string[]; axleInterfaceStandards?: BicycleAxleInterfaceStandardReference[]; manufacturerProductIdentifier?: string; standardProductIdentifier?: string }>()
const { locale } = useI18n()
const isChinese = computed(() => locale.value === 'zh_cn')

const brakeInterfaceLabel = (value: HubVariantPositionConfiguration['brake_interface']): string => ({
  '6_bolt': isChinese.value ? '6 螺栓碟刹' : '6-bolt disc',
  center_lock: 'Center Lock',
  rim_brake: isChinese.value ? '圈刹' : 'Rim brake',
  no_disc_mount: isChinese.value ? '无碟刹安装座' : 'No disc mount',
  other: isChinese.value ? '其他' : 'Other',
})[value]

const spokeHeadStyleLabel = (value: HubVariantPositionConfiguration['spoke_head_style']): string => ({
  j_bend: 'J-bend',
  straight_pull: isChinese.value ? '直拉' : 'Straight-pull',
  other: isChinese.value ? '其他' : 'Other',
})[value]

const driveInterfaceLabel = (value: NonNullable<HubVariantPositionConfiguration['drive_interface']>): string => ({
  freehub: isChinese.value ? '飞轮塔基' : 'Freehub',
  freewheel: isChinese.value ? '旋飞' : 'Freewheel',
  fixed: isChinese.value ? '死飞' : 'Fixed gear',
  single_speed: isChinese.value ? '单速' : 'Single speed',
  internal_gear: isChinese.value ? '内变速' : 'Internal gear',
  other: isChinese.value ? '其他' : 'Other',
})[value]

const distributionLabel = (value: NonNullable<HubVariantPositionConfiguration['spoke_hole_distribution']>): string => ({
  uniform: isChinese.value ? '均匀分布' : 'Uniform',
  paired: isChinese.value ? '成对分布' : 'Paired',
  '2-to-1': '2:1',
  g3: 'G3',
  other: isChinese.value ? '其他非均匀分布' : 'Other non-uniform pattern',
})[value]

const positions = computed(() => {
  const result: Array<{ key: string; label: string; facts: Array<{ key: string; label: string; value: string }> }> = []
  const appendPosition = (key: 'front_hub' | 'rear_hub', configuration?: HubVariantPositionConfiguration) => {
    if (!configuration) return
    const front = key === 'front_hub'
    const facts = [
      ...(configuration.material ? [{key: 'material', label: isChinese.value ? '材质' : 'Material', value: configuration.material}] : []),
      ...(configuration.bearing_type ? [{key: 'bearing_type', label: isChinese.value ? '轴承类型' : 'Bearing type', value: configuration.bearing_type}] : []),
      ...(configuration.spoke_flange_geometry ? [{key: 'geometry', label: isChinese.value ? '法兰几何（mm）' : 'Flange geometry (mm)', value: `L ${configuration.spoke_flange_geometry.left_flange_distance_from_center_mm} / R ${configuration.spoke_flange_geometry.right_flange_distance_from_center_mm} · PCD ${configuration.spoke_flange_geometry.left_flange_pcd_mm} / ${configuration.spoke_flange_geometry.right_flange_pcd_mm}`}] : []),
      ...configuration.axle_interface_standard_codes.map(code => {
        const standard = props.axleInterfaceStandards?.find(standard => standard.standard_code === code)
        return {
          key: code,
          label: isChinese.value ? '轴接口标准' : 'Axle interface standard',
          value: standard ? `${standard.display_name} · ${standard.dropout_interface_diameter_mm ?? '—'} × ${standard.hub_over_locknut_dimension_mm} mm` : code,
        }
      }),
      { key: 'brake_interface', label: isChinese.value ? '刹车接口' : 'Brake interface', value: brakeInterfaceLabel(configuration.brake_interface) },
      { key: 'spoke_hole_count', label: isChinese.value ? '辐条孔数' : 'Spoke hole count', value: `${configuration.spoke_hole_count}H` },
      ...(configuration.spoke_hole_distribution ? [{ key: 'spoke_hole_distribution', label: isChinese.value ? '孔位分布' : 'Hole distribution', value: distributionLabel(configuration.spoke_hole_distribution) }] : []),
      { key: 'spoke_head_style', label: isChinese.value ? '辐条头型' : 'Spoke head style', value: spokeHeadStyleLabel(configuration.spoke_head_style) },
      ...(configuration.spoke_hole_diameter_mm != null ? [{ key: 'spoke_hole_diameter_mm', label: isChinese.value ? '辐条孔径' : 'Spoke hole diameter', value: `${configuration.spoke_hole_diameter_mm} mm` }] : []),
      ...(!front && configuration.drive_interface ? [{ key: 'drive_interface', label: isChinese.value ? '驱动接口' : 'Drive interface', value: driveInterfaceLabel(configuration.drive_interface) }] : []),
      ...(!front && configuration.freehub_body ? [{ key: 'freehub_body', label: isChinese.value ? '塔基' : 'Freehub body', value: configuration.freehub_body }] : []),
      ...(configuration.weight_g != null ? [{ key: 'weight_g', label: isChinese.value ? '花鼓净重' : 'Hub net weight', value: `${configuration.weight_g} g` }] : []),
    ]
    result.push({ key, label: front ? (isChinese.value ? '前花鼓' : 'Front hub') : (isChinese.value ? '后花鼓' : 'Rear hub'), facts })
  }
  appendPosition('front_hub', props.specification?.front_hub)
  appendPosition('rear_hub', props.specification?.rear_hub)
  return result
})
</script>

<style scoped>
.hub-selected-sku-facts {
  display: grid;
  gap: 1rem;
  border-top: 1px solid var(--tz-border-subtle);
  padding-top: 1rem;
}

.hub-selected-sku-facts__position h3 {
  margin: 0 0 0.5rem;
  color: var(--tz-text-primary);
  font-size: 0.875rem;
  font-weight: 700;
}

.hub-selected-sku-facts__position dl {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));
  gap: 0.375rem 1rem;
  margin: 0;
}

.hub-selected-sku-facts__row {
  display: flex;
  min-width: 0;
  justify-content: space-between;
  gap: 0.75rem;
  border-bottom: 1px solid var(--tz-border-subtle);
  padding: 0.375rem 0;
  font-size: 14px;
}

.hub-selected-sku-facts__row dt {
  color: var(--tz-text-secondary);
}

.hub-selected-sku-facts__row dd {
  min-width: 0;
  margin: 0;
  color: var(--tz-text-primary);
  font-weight: 600;
  overflow-wrap: anywhere;
  text-align: right;
}
</style>

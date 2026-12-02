<template>
  <section class="fitment-axle-interface-standards" :aria-label="t('fitmentCatalog.entry.axleInterfaceStandards')">
    <h4 class="fitment-axle-interface-standards__title">
      {{ t('fitmentCatalog.entry.axleInterfaceStandards') }}
    </h4>

    <p v-if="!standards.length" class="fitment-axle-interface-standards__empty">
      {{ t('fitmentCatalog.states.noAxleInterfaceStandards') }}
    </p>

    <div v-else class="fitment-axle-interface-standards__list">
      <article
        v-for="standard in standards"
        :key="standard.id"
        class="fitment-axle-interface-standard"
      >
        <div class="fitment-axle-interface-standard__heading">
          <strong>{{ standard.display_name }}</strong>
          <span>{{ standard.standard_code }}</span>
        </div>

        <dl class="fitment-axle-interface-standard__facts">
          <div>
            <dt>{{ t('fitmentCatalog.axleInterface.position') }}</dt>
            <dd>{{ t(`fitmentCatalog.axleInterface.positions.${standard.position}`) }}</dd>
          </div>
          <div>
            <dt>{{ t('fitmentCatalog.axleInterface.axleType') }}</dt>
            <dd>{{ formatAxleType(standard.axle_type) }}</dd>
          </div>
          <div>
            <dt>{{ t('fitmentCatalog.axleInterface.hubOverLocknutDimension') }}</dt>
            <dd>{{ standard.hub_over_locknut_dimension_mm }} {{ t('fitmentCatalog.axleInterface.millimetres') }}</dd>
          </div>
        </dl>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from '#imports'
import type { FitmentAxleInterfaceStandard, FitmentAxleInterfaceType } from '~/types/fitmentCatalog'

defineProps<{
  standards: FitmentAxleInterfaceStandard[]
}>()

const { t } = useI18n()

const formatAxleType = (axleType: FitmentAxleInterfaceType) => {
  const keyByAxleType: Record<FitmentAxleInterfaceType, string> = {
    quick_release: 'quickRelease',
    thru_axle: 'thruAxle',
    bolt_on: 'boltOn',
    other: 'other',
  }
  return t(`fitmentCatalog.axleInterface.axleTypes.${keyByAxleType[axleType]}`)
}
</script>

<style scoped>
.fitment-axle-interface-standards {
  display: grid;
  gap: 0.65rem;
}

.fitment-axle-interface-standards__title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 0.85rem;
  font-weight: 800;
}

.fitment-axle-interface-standards__empty {
  margin: 0;
  color: var(--tz-text-muted);
  font-size: 0.8rem;
}

.fitment-axle-interface-standards__list {
  display: grid;
  gap: 0.55rem;
}

.fitment-axle-interface-standard {
  display: grid;
  gap: 0.55rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.5rem;
  padding: 0.7rem;
  background: var(--tz-surface-subtle);
}

.fitment-axle-interface-standard__heading {
  display: flex;
  min-width: 0;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
}

.fitment-axle-interface-standard__heading strong {
  min-width: 0;
  color: var(--tz-text-primary);
  font-size: 0.82rem;
  overflow-wrap: anywhere;
}

.fitment-axle-interface-standard__heading span {
  flex: 0 0 auto;
  color: var(--tz-text-muted);
  font-size: 0.72rem;
  overflow-wrap: anywhere;
}

.fitment-axle-interface-standard__facts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 10rem), 1fr));
  gap: 0.5rem;
  margin: 0;
}

.fitment-axle-interface-standard__facts div {
  min-width: 0;
}

.fitment-axle-interface-standard__facts dt {
  color: var(--tz-text-muted);
  font-size: 0.68rem;
}

.fitment-axle-interface-standard__facts dd {
  margin: 0.15rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.75rem;
  font-weight: 700;
  overflow-wrap: anywhere;
}
</style>

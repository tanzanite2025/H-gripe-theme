<template>
  <div v-if="isLoading" class="wheelset-axle-question-input__state" role="status">
    <Icon name="lucide:loader-circle" class="h-5 w-5 animate-spin" />
    <span>{{ t('wheelsetSelectionAssistant.states.loading') }}</span>
  </div>
  <div v-else-if="error" class="wheelset-axle-question-input__state" role="alert">
    <p>{{ error }}</p>
    <button type="button" @click="loadAxleInterfaceStandards">
      {{ t('wheelsetSelectionAssistant.states.retry') }}
    </button>
  </div>
  <p v-else-if="frontStandards.length === 0 || rearStandards.length === 0" class="wheelset-axle-question-input__state" role="status">
    {{ t('fitmentCatalog.states.noAxleInterfaceStandards') }}
  </p>
  <div v-else class="wheelset-axle-question-input__selectors">
    <label class="wheelset-axle-question-input__field" for="wheelset-selection-front-axle-standard">
      <span>
        {{ t('fitmentCatalog.axleInterface.positions.front') }}
        ·
        {{ t('fitmentCatalog.axleInterface.hubOverLocknutDimension') }}
      </span>
      <select
        id="wheelset-selection-front-axle-standard"
        v-model="selectedFrontStandardCode"
        :disabled="isSelecting"
        @change="submitWhenBothAxlesAreSelected"
      >
        <option value="" disabled>{{ t('fitmentCatalog.entry.axleInterfaceStandards') }}</option>
        <option v-for="standard in frontStandards" :key="standard.standard_code" :value="standard.standard_code">
          {{ formatStandardLabel(standard) }}
        </option>
      </select>
    </label>

    <label class="wheelset-axle-question-input__field" for="wheelset-selection-rear-axle-standard">
      <span>
        {{ t('fitmentCatalog.axleInterface.positions.rear') }}
        ·
        {{ t('fitmentCatalog.axleInterface.hubOverLocknutDimension') }}
      </span>
      <select
        id="wheelset-selection-rear-axle-standard"
        v-model="selectedRearStandardCode"
        :disabled="isSelecting"
        @change="submitWhenBothAxlesAreSelected"
      >
        <option value="" disabled>{{ t('fitmentCatalog.entry.axleInterfaceStandards') }}</option>
        <option v-for="standard in rearStandards" :key="standard.standard_code" :value="standard.standard_code">
          {{ formatStandardLabel(standard) }}
        </option>
      </select>
    </label>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from '#imports'
import { useFitmentCatalogApi } from '~/composables/fitment-catalog/useFitmentCatalogApi'
import type { FitmentAxleInterfaceStandard } from '~/types/fitmentCatalog'
import { toUserFacingApiError } from '~/utils/storefrontApiFailures'

const props = defineProps<{ isSelecting: boolean }>()
const emit = defineEmits<{
  selectAxleInterfaces: [selection: {
    front: { standardCode: string, label: string }
    rear: { standardCode: string, label: string }
  }]
}>()

const { t } = useI18n()
const { fetchAxleInterfaceStandards } = useFitmentCatalogApi()
const standards = ref<FitmentAxleInterfaceStandard[]>([])
const selectedFrontStandardCode = ref('')
const selectedRearStandardCode = ref('')
const isLoading = ref(false)
const error = ref<string | null>(null)
let hasEmittedSelection = false

const frontStandards = computed(() => standards.value.filter(standard => standard.position === 'front'))
const rearStandards = computed(() => standards.value.filter(standard => standard.position === 'rear'))

const loadAxleInterfaceStandards = async () => {
  isLoading.value = true
  error.value = null
  try {
    const firstPage = await fetchAxleInterfaceStandards({ page: 1, page_size: 20 })
    const nextStandards = [...firstPage.data.standards]
    for (let page = 2; page <= firstPage.data.pagination.total_pages; page++) {
      const nextPage = await fetchAxleInterfaceStandards({ page, page_size: 20 })
      nextStandards.push(...nextPage.data.standards)
    }
    standards.value = nextStandards.filter(standard => standard.lifecycle_status === 'active')
  } catch (cause) {
    error.value = toUserFacingApiError(
      cause,
      t('wheelsetSelectionAssistant.states.unavailable'),
    )
  } finally {
    isLoading.value = false
  }
}

const formatInterfaceVariant = (interfaceVariant: string) => (
  interfaceVariant
    .replace(/_(\d+)_(\d+)mm/g, ' $1.$2 mm')
    .replace(/_(\d+)mm/g, ' $1 mm')
    .replace(/_/g, ' ')
    .replace(/\b\w/g, letter => letter.toUpperCase())
    .replace(/\bMm\b/g, 'mm')
)

const formatStandardLabel = (standard: FitmentAxleInterfaceStandard) => {
  const axleTypeTranslationKey = {
    quick_release: 'quickRelease',
    thru_axle: 'thruAxle',
    bolt_on: 'boltOn',
    other: 'other',
  }[standard.axle_type]
  const positionLabel = t(`fitmentCatalog.axleInterface.positions.${standard.position}`)
  const axleTypeLabel = t(`fitmentCatalog.axleInterface.axleTypes.${axleTypeTranslationKey}`)
  const interfaceVariantLabel = formatInterfaceVariant(standard.interface_variant)
  const standardDetails = [
    positionLabel,
    `${t('fitmentCatalog.axleInterface.hubOverLocknutDimension')} ${standard.hub_over_locknut_dimension_mm} ${t('fitmentCatalog.axleInterface.millimetres')}`,
    axleTypeLabel,
    interfaceVariantLabel,
    standard.standard_code,
  ].filter(Boolean)

  return standardDetails.join(' · ')
}

const submitWhenBothAxlesAreSelected = () => {
  if (props.isSelecting || hasEmittedSelection) return
  const frontStandard = frontStandards.value.find(standard => standard.standard_code === selectedFrontStandardCode.value)
  const rearStandard = rearStandards.value.find(standard => standard.standard_code === selectedRearStandardCode.value)
  if (!frontStandard || !rearStandard) return

  hasEmittedSelection = true
  emit('selectAxleInterfaces', {
    front: {
      standardCode: frontStandard.standard_code,
      label: formatStandardLabel(frontStandard),
    },
    rear: {
      standardCode: rearStandard.standard_code,
      label: formatStandardLabel(rearStandard),
    },
  })
}

onMounted(loadAxleInterfaceStandards)
</script>

<style scoped>
.wheelset-axle-question-input__selectors {
  display: grid;
  min-height: 0;
  flex: 1 1 0;
  gap: 1rem;
  align-content: start;
  overflow-y: auto;
  scrollbar-gutter: stable;
}

.wheelset-axle-question-input__field {
  display: grid;
  min-width: 0;
  gap: 0.55rem;
  color: var(--tz-text-primary);
  font-size: 0.88rem;
  font-weight: 800;
}

.wheelset-axle-question-input__field select {
  width: 100%;
  min-height: 2.85rem;
  border: 1px solid var(--quickbuy-divider-strong, var(--tz-border-strong));
  border-radius: 0.75rem;
  background: var(--quickbuy-panel-surface-raised, var(--tz-surface-muted));
  padding: 0.55rem 0.75rem;
  color: var(--tz-text-primary);
  font-size: 0.88rem;
  font-weight: 650;
}

.wheelset-axle-question-input__state {
  display: grid;
  min-height: 7rem;
  flex: 1 1 0;
  place-content: center;
  justify-items: center;
  gap: 0.75rem;
  color: var(--tz-text-secondary, #cbd5e1);
  text-align: center;
}

.wheelset-axle-question-input__state p {
  margin: 0;
}

.wheelset-axle-question-input__state button {
  min-height: 2.25rem;
  border-radius: 9999px;
  background: var(--tz-site-accent, #059669);
  padding: 0.4rem 0.9rem;
  color: #ffffff;
  font-size: 0.8rem;
  font-weight: 800;
}

@media (min-width: 768px) {
  .wheelset-axle-question-input__selectors {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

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
  <div v-else class="wheelset-axle-question-input__selectors">
    <fieldset class="wheelset-axle-question-input__position">
      <legend>
        {{ t('fitmentCatalog.axleInterface.positions.front') }}
        ·
        {{ t('fitmentCatalog.axleInterface.hubOverLocknutDimension') }}
      </legend>
      <div class="wheelset-axle-question-input__choices">
        <label
          v-for="standard in frontStandards"
          :key="standard.standard_code"
          class="wheelset-axle-question-input__choice"
          :class="{ 'is-selected': selectedFrontStandardCode === standard.standard_code }"
        >
          <input
            v-model="selectedFrontStandardCode"
            type="radio"
            name="wheelset-selection-front-axle-standard"
            :value="standard.standard_code"
            :disabled="isSelecting"
            @change="submitWhenBothAxlesAreSelected"
          >
          <span class="wheelset-axle-question-input__indicator" aria-hidden="true">
            <span />
          </span>
          <span class="wheelset-axle-question-input__choice-details">
            <span class="wheelset-axle-question-input__dimension">
              {{ axleTypeLabel(standard) }} · {{ formatAxleDimension(standard) }}
            </span>
            <span v-if="standard.interface_variant" class="wheelset-axle-question-input__variant">
              {{ formatInterfaceVariant(standard.interface_variant) }}
            </span>
          </span>
        </label>
        <label
          class="wheelset-axle-question-input__choice wheelset-axle-question-input__choice--unknown"
          :class="{ 'is-selected': selectedFrontStandardCode === unknownStandardCode }"
        >
          <input
            v-model="selectedFrontStandardCode"
            type="radio"
            name="wheelset-selection-front-axle-standard"
            :value="unknownStandardCode"
            :disabled="isSelecting"
            @change="submitWhenBothAxlesAreSelected"
          >
          <span class="wheelset-axle-question-input__indicator" aria-hidden="true">
            <span />
          </span>
          <span class="wheelset-axle-question-input__choice-details">
            <span class="wheelset-axle-question-input__dimension">
              {{ t('wheelsetSelectionAssistant.axleQuestion.unknown') }}
            </span>
          </span>
        </label>
      </div>
    </fieldset>

    <fieldset class="wheelset-axle-question-input__position">
      <legend>
        {{ t('fitmentCatalog.axleInterface.positions.rear') }}
        ·
        {{ t('fitmentCatalog.axleInterface.hubOverLocknutDimension') }}
      </legend>
      <div class="wheelset-axle-question-input__choices">
        <label
          v-for="standard in rearStandards"
          :key="standard.standard_code"
          class="wheelset-axle-question-input__choice"
          :class="{ 'is-selected': selectedRearStandardCode === standard.standard_code }"
        >
          <input
            v-model="selectedRearStandardCode"
            type="radio"
            name="wheelset-selection-rear-axle-standard"
            :value="standard.standard_code"
            :disabled="isSelecting"
            @change="submitWhenBothAxlesAreSelected"
          >
          <span class="wheelset-axle-question-input__indicator" aria-hidden="true">
            <span />
          </span>
          <span class="wheelset-axle-question-input__choice-details">
            <span class="wheelset-axle-question-input__dimension">
              {{ axleTypeLabel(standard) }} · {{ formatAxleDimension(standard) }}
            </span>
            <span v-if="standard.interface_variant" class="wheelset-axle-question-input__variant">
              {{ formatInterfaceVariant(standard.interface_variant) }}
            </span>
          </span>
        </label>
        <label
          class="wheelset-axle-question-input__choice wheelset-axle-question-input__choice--unknown"
          :class="{ 'is-selected': selectedRearStandardCode === unknownStandardCode }"
        >
          <input
            v-model="selectedRearStandardCode"
            type="radio"
            name="wheelset-selection-rear-axle-standard"
            :value="unknownStandardCode"
            :disabled="isSelecting"
            @change="submitWhenBothAxlesAreSelected"
          >
          <span class="wheelset-axle-question-input__indicator" aria-hidden="true">
            <span />
          </span>
          <span class="wheelset-axle-question-input__choice-details">
            <span class="wheelset-axle-question-input__dimension">
              {{ t('wheelsetSelectionAssistant.axleQuestion.unknown') }}
            </span>
          </span>
        </label>
      </div>
    </fieldset>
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
const unknownStandardCode = 'unknown'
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

const axleTypeLabel = (standard: FitmentAxleInterfaceStandard) => {
  const translationKey = {
    quick_release: 'quickRelease',
    thru_axle: 'thruAxle',
    bolt_on: 'boltOn',
    other: 'other',
  }[standard.axle_type]

  const label = t(`fitmentCatalog.axleInterface.axleTypes.${translationKey}`)
  return standard.axle_type === 'quick_release' ? `${label} QR` : label
}

const formatAxleDimension = (standard: FitmentAxleInterfaceStandard) => {
  const old = standard.hub_over_locknut_dimension_mm
  const interfaceDiameter = standard.dropout_interface_diameter_mm
  const dimensionLabel = t('fitmentCatalog.axleInterface.millimetres')

  return interfaceDiameter == null
    ? `${old} ${dimensionLabel} OLD`
    : `${old} × ${interfaceDiameter} ${dimensionLabel}`
}

const formatStandardLabel = (standard: FitmentAxleInterfaceStandard) => {
  const positionLabel = t(`fitmentCatalog.axleInterface.positions.${standard.position}`)
  const axleTypeName = axleTypeLabel(standard)
  const interfaceVariantLabel = formatInterfaceVariant(standard.interface_variant)
  const standardDetails = [
    positionLabel,
    `${axleTypeName} · ${formatAxleDimension(standard)}`,
    interfaceVariantLabel,
  ].filter(Boolean)

  return standardDetails.join(' · ')
}

const submitWhenBothAxlesAreSelected = () => {
  if (props.isSelecting || hasEmittedSelection) return
  const frontIsUnknown = selectedFrontStandardCode.value === unknownStandardCode
  const rearIsUnknown = selectedRearStandardCode.value === unknownStandardCode
  const frontStandard = frontStandards.value.find(standard => standard.standard_code === selectedFrontStandardCode.value)
  const rearStandard = rearStandards.value.find(standard => standard.standard_code === selectedRearStandardCode.value)
  if ((!frontIsUnknown && !frontStandard) || (!rearIsUnknown && !rearStandard)) return

  hasEmittedSelection = true
  emit('selectAxleInterfaces', {
    front: {
      standardCode: frontStandard?.standard_code || unknownStandardCode,
      label: frontStandard
        ? formatStandardLabel(frontStandard)
        : `${t('fitmentCatalog.axleInterface.positions.front')} · ${t('wheelsetSelectionAssistant.axleQuestion.unknown')}`,
    },
    rear: {
      standardCode: rearStandard?.standard_code || unknownStandardCode,
      label: rearStandard
        ? formatStandardLabel(rearStandard)
        : `${t('fitmentCatalog.axleInterface.positions.rear')} · ${t('wheelsetSelectionAssistant.axleQuestion.unknown')}`,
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

.wheelset-axle-question-input__position {
  min-width: 0;
  margin: 0;
  border: 0;
  padding: 0;
}

.wheelset-axle-question-input__position legend {
  margin-bottom: 0.55rem;
  color: var(--tz-text-primary);
  font-size: 0.88rem;
  font-weight: 800;
}

.wheelset-axle-question-input__choices {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.5rem;
}

.wheelset-axle-question-input__choice {
  position: relative;
  display: flex;
  min-width: 0;
  min-height: 3.5rem;
  align-items: flex-start;
  gap: 0.55rem;
  border: 1px solid var(--quickbuy-divider-strong, var(--tz-border-strong));
  border-radius: 0.75rem;
  background: var(--quickbuy-panel-surface-raised, var(--tz-surface-muted));
  padding: 0.65rem;
  color: var(--tz-text-primary);
  cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease;
}

.wheelset-axle-question-input__choice:hover {
  border-color: color-mix(in srgb, var(--tz-site-accent, #059669) 55%, var(--tz-border-strong));
}

.wheelset-axle-question-input__choice.is-selected {
  border-color: var(--tz-site-accent, #059669);
  background: color-mix(in srgb, var(--quickbuy-panel-surface-raised, var(--tz-surface-muted)) 84%, var(--tz-site-accent, #059669));
}

.wheelset-axle-question-input__choice:focus-within {
  outline: 2px solid var(--tz-site-accent, #059669);
  outline-offset: 2px;
}

.wheelset-axle-question-input__choice input {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  clip-path: inset(50%);
}

.wheelset-axle-question-input__indicator {
  display: grid;
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
  place-items: center;
  margin-top: 0.08rem;
  border: 2px solid var(--tz-border-strong);
  border-radius: 999px;
  background: transparent;
}

.wheelset-axle-question-input__indicator > span {
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 999px;
  background: var(--tz-site-accent, #059669);
  opacity: 0;
  transform: scale(0.55);
  transition: opacity 160ms ease, transform 160ms ease;
}

.wheelset-axle-question-input__choice.is-selected .wheelset-axle-question-input__indicator {
  border-color: var(--tz-site-accent, #059669);
}

.wheelset-axle-question-input__choice.is-selected .wheelset-axle-question-input__indicator > span {
  opacity: 1;
  transform: scale(1);
}

.wheelset-axle-question-input__choice-details {
  display: grid;
  min-width: 0;
  gap: 0.12rem;
}

.wheelset-axle-question-input__dimension {
  font-size: 1rem;
  font-weight: 850;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.wheelset-axle-question-input__variant {
  color: var(--tz-text-secondary, #cbd5e1);
  font-size: 14px;
  font-weight: 700;
  line-height: 1.35;
  overflow-wrap: anywhere;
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
  font-size: 14px;
  font-weight: 800;
}

@media (min-width: 768px) {
  .wheelset-axle-question-input__selectors {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

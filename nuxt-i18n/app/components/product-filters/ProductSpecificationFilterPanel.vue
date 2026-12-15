<template>
  <div class="product-specification-filter-panel">
    <details v-if="wheelSizeSpecificationGroups.length" name="storefront-product-specification-filters" class="product-specification-filter-panel__accordion">
      <summary class="product-specification-filter-panel__accordion-title">
        <span>{{ t('sidebar.productFinder.wheelSize', 'Wheel size') }}</span>
        <span
          class="product-specification-filter-panel__selection-summary"
          :class="{ 'product-specification-filter-panel__selection-summary--active': wheelSizeSelectionLabels.length }"
          :title="wheelSizeSelectionLabels.join(' · ') || allOptionsLabel"
        >
          <span aria-hidden="true">{{ wheelSizeSelectionLabels[0] || allOptionsLabel }}</span>
          <span v-if="wheelSizeSelectionLabels.length > 1" aria-hidden="true">+{{ wheelSizeSelectionLabels.length - 1 }}</span>
          <span class="sr-only">{{ wheelSizeSelectionLabels.join(' · ') || allOptionsLabel }}</span>
        </span>
        <Icon name="lucide:chevron-down" aria-hidden="true" />
      </summary>
      <div class="product-specification-filter-panel__section">
        <p v-if="!wheelSizeOptions.length" class="product-specification-filter-panel__hint">
          {{ t('sidebar.productFinder.empty', 'No filter options are available for this category yet.') }}
        </p>
        <p v-else-if="wheelSizeSpecificationGroups.length > 1" class="product-specification-filter-panel__hint">
          {{ t('sidebar.productFinder.wheelSizeHint', 'Choose the same size for both wheels or set the front and rear separately.') }}
        </p>
        <div class="product-specification-filter-panel__wheel-size-options">
          <fieldset
            v-for="specificationGroup in wheelSizeSpecificationGroups"
            :key="specificationGroup.slug"
            class="product-specification-filter-panel__group"
          >
            <legend class="product-specification-filter-panel__legend">
              {{ getSpecificationLabel(specificationGroup) }}
            </legend>
            <div class="product-specification-filter-panel__checkbox-grid">
              <button
                type="button"
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAllSpecificationValuesSelected(specificationGroup.slug) }"
                :aria-pressed="isAllSpecificationValuesSelected(specificationGroup.slug)"
                @click="toggleSpecificationFilterValues(specificationGroup.slug, [], false)"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <span>{{ t('shopCategoryMenu.all', 'All') }}</span>
              </button>
              <label
                v-for="option in wheelSizeFilterOptions"
                :key="option.key"
                class="product-specification-filter-panel__checkbox-option"
                :class="{
                  'product-specification-filter-panel__checkbox-option--selected': isWheelSizeFilterOptionSelected(specificationGroup.slug, option),
                  'product-specification-filter-panel__checkbox-option--disabled': isWheelSizeFilterOptionDisabled(specificationGroup.slug),
                }"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <input
                  type="checkbox"
                  :checked="isWheelSizeFilterOptionSelected(specificationGroup.slug, option)"
                  :disabled="isWheelSizeFilterOptionDisabled(specificationGroup.slug)"
                  @change="toggleWheelSizeFilterOption(specificationGroup.slug, option)"
                >
                <span>{{ option.label }}</span>
              </label>
            </div>
          </fieldset>
        </div>
      </div>
    </details>

    <details v-if="ridingUses.length" name="storefront-product-specification-filters" class="product-specification-filter-panel__accordion">
      <summary class="product-specification-filter-panel__accordion-title">
        <span>{{ t('sidebar.productFinder.ridingUse', 'Riding style') }}</span>
        <span
          class="product-specification-filter-panel__selection-summary"
          :class="{ 'product-specification-filter-panel__selection-summary--active': ridingUseSelectionLabels.length }"
          :title="ridingUseSelectionLabels.join(' · ') || allOptionsLabel"
        >
          <span aria-hidden="true">{{ ridingUseSelectionLabels[0] || allOptionsLabel }}</span>
          <span v-if="ridingUseSelectionLabels.length > 1" aria-hidden="true">+{{ ridingUseSelectionLabels.length - 1 }}</span>
          <span class="sr-only">{{ ridingUseSelectionLabels.join(' · ') || allOptionsLabel }}</span>
        </span>
        <Icon name="lucide:chevron-down" aria-hidden="true" />
      </summary>
      <div class="product-specification-filter-panel__section product-specification-filter-panel__checkbox-grid">
        <button
          type="button"
          class="product-specification-filter-panel__checkbox-option"
          :class="{ 'product-specification-filter-panel__checkbox-option--selected': !modelValue.ridingUses?.length }"
          :aria-pressed="!modelValue.ridingUses?.length"
          @click="emit('update:modelValue', { ...modelValue, ridingUses: [] })"
        >
          <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
          <span>{{ t('shopCategoryMenu.all', 'All') }}</span>
        </button>
        <label
          v-for="ridingUse in ridingUses"
          :key="ridingUse.code"
          class="product-specification-filter-panel__checkbox-option"
          :class="{ 'product-specification-filter-panel__checkbox-option--selected': modelValue.ridingUses?.includes(ridingUse.code) }"
        >
          <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
          <input
            type="checkbox"
            :checked="modelValue.ridingUses?.includes(ridingUse.code) || false"
            @change="toggleRidingUse(ridingUse.code)"
          >
          <span>{{ translateRidingUseLabel(ridingUse) }}</span>
        </label>
      </div>
    </details>

    <details v-if="tubelessSupportSpecification" name="storefront-product-specification-filters" class="product-specification-filter-panel__accordion">
      <summary class="product-specification-filter-panel__accordion-title">
        <span>{{ t('sidebar.productFinder.tubelessSupport', 'Tubeless support') }}</span>
        <span
          class="product-specification-filter-panel__selection-summary"
          :class="{ 'product-specification-filter-panel__selection-summary--active': hasSelectedTubelessSupport }"
        >
          <span>{{ hasSelectedTubelessSupport ? tubelessSupportedLabel : allOptionsLabel }}</span>
        </span>
        <Icon name="lucide:chevron-down" aria-hidden="true" />
      </summary>
      <div class="product-specification-filter-panel__section product-specification-filter-panel__checkbox-grid">
        <button
          type="button"
          class="product-specification-filter-panel__checkbox-option"
          :class="{ 'product-specification-filter-panel__checkbox-option--selected': !hasSelectedTubelessSupport }"
          :aria-pressed="!hasSelectedTubelessSupport"
          @click="toggleSpecificationFilterValues(tubelessSupportSpecification.slug, [], false)"
        >
          <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
          <span>{{ allOptionsLabel }}</span>
        </button>
        <button
          type="button"
          class="product-specification-filter-panel__checkbox-option"
          :class="{ 'product-specification-filter-panel__checkbox-option--selected': hasSelectedTubelessSupport }"
          :aria-pressed="hasSelectedTubelessSupport"
          @click="toggleSpecificationFilterValues(tubelessSupportSpecification.slug, ['true'], true)"
        >
          <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
          <span>{{ tubelessSupportedLabel }}</span>
        </button>
      </div>
    </details>

    <details v-if="compatibilitySpecifications.length" name="storefront-product-specification-filters" class="product-specification-filter-panel__accordion">
      <summary class="product-specification-filter-panel__accordion-title">
        <span>{{ t('sidebar.productFinder.compatibility', 'Compatibility') }}</span>
        <span
          class="product-specification-filter-panel__selection-summary"
          :class="{ 'product-specification-filter-panel__selection-summary--active': compatibilitySelectionLabels.length }"
          :title="compatibilitySelectionLabels.join(' · ') || allOptionsLabel"
        >
          <span aria-hidden="true">{{ compatibilitySelectionLabels[0] || allOptionsLabel }}</span>
          <span v-if="compatibilitySelectionLabels.length > 1" aria-hidden="true">+{{ compatibilitySelectionLabels.length - 1 }}</span>
          <span class="sr-only">{{ compatibilitySelectionLabels.join(' · ') || allOptionsLabel }}</span>
        </span>
        <Icon name="lucide:chevron-down" aria-hidden="true" />
      </summary>
      <div class="product-specification-filter-panel__section">
        <div class="product-specification-filter-panel__mobile-axle-accordions">
          <section
            v-for="specification in axleCompatibilitySpecifications"
            :key="specification.slug"
            class="product-specification-filter-panel__mobile-axle-accordion"
          >
            <button
              type="button"
              class="product-specification-filter-panel__mobile-axle-trigger"
              :aria-expanded="expandedAxlePosition === axlePositionForSpecification(specification.slug)"
              :aria-controls="axlePanelId(specification.slug)"
              @click="toggleAxleAccordion(specification.slug)"
            >
              <span>{{ getSpecificationLabel(specification) }}</span>
              <Icon
                :name="expandedAxlePosition === axlePositionForSpecification(specification.slug) ? 'lucide:chevron-up' : 'lucide:chevron-down'"
                aria-hidden="true"
              />
            </button>
            <div
              v-if="axleSelectionSummary(specification)"
              class="product-specification-filter-panel__mobile-axle-selection"
              role="status"
            >
              <span>{{ t('sidebar.productFinder.selected', 'Selected') }}</span>
              <span>{{ axleSelectionSummary(specification) }}</span>
            </div>
            <div
              v-show="expandedAxlePosition === axlePositionForSpecification(specification.slug)"
              :id="axlePanelId(specification.slug)"
              class="product-specification-filter-panel__mobile-axle-options"
            >
              <div class="product-specification-filter-panel__checkbox-grid">
                <button
                  type="button"
                  class="product-specification-filter-panel__checkbox-option"
                  :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAllSpecificationValuesSelected(specification.slug) }"
                  :aria-pressed="isAllSpecificationValuesSelected(specification.slug)"
                  @click="toggleSpecificationFilterValues(specification.slug, [], false)"
                >
                  <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                  <span>{{ t('shopCategoryMenu.all', 'All') }}</span>
                </button>
                <label
                  class="product-specification-filter-panel__checkbox-option"
                  :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAxlePositionUnknown(specification.slug) }"
                >
                  <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                  <input
                    type="checkbox"
                    :checked="isAxlePositionUnknown(specification.slug)"
                    @change="markAxlePositionUnknown(specification.slug)"
                  >
                  <span>{{ t('sidebar.productFinder.notSure', 'I’m not sure') }}</span>
                </label>
                <label
                  v-for="value in getSpecificationOptions(specification)"
                  :key="value"
                  class="product-specification-filter-panel__checkbox-option"
                  :class="{ 'product-specification-filter-panel__checkbox-option--selected': selectedValuesForSpecification(specification.slug).includes(value) }"
                >
                  <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                  <input
                    type="checkbox"
                    :checked="selectedValuesForSpecification(specification.slug).includes(value)"
                    @change="toggleSpecificationFilterOption(specification.slug, value)"
                  >
                  <span>{{ getFilterOptionLabel(specification, value) }}</span>
                </label>
              </div>
            </div>
          </section>
        </div>
        <div class="product-specification-filter-panel__specification-list product-specification-filter-panel__desktop-compatibility-options">
          <fieldset
            v-for="specification in axleCompatibilitySpecifications"
            :key="specification.slug"
            class="product-specification-filter-panel__group product-specification-filter-panel__desktop-axle-options"
          >
            <legend class="product-specification-filter-panel__legend">
              {{ getSpecificationLabel(specification) }}
            </legend>
            <div class="product-specification-filter-panel__checkbox-grid">
              <button
                type="button"
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAllSpecificationValuesSelected(specification.slug) }"
                :aria-pressed="isAllSpecificationValuesSelected(specification.slug)"
                @click="toggleSpecificationFilterValues(specification.slug, [], false)"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <span>{{ t('shopCategoryMenu.all', 'All') }}</span>
              </button>
              <label
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAxlePositionUnknown(specification.slug) }"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <input
                  type="checkbox"
                  :checked="isAxlePositionUnknown(specification.slug)"
                  @change="markAxlePositionUnknown(specification.slug)"
                >
                <span>{{ t('sidebar.productFinder.notSure', 'I’m not sure') }}</span>
              </label>
              <label
                v-for="value in getSpecificationOptions(specification)"
                :key="value"
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': selectedValuesForSpecification(specification.slug).includes(value) }"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <input
                  type="checkbox"
                  :checked="selectedValuesForSpecification(specification.slug).includes(value)"
                  @change="toggleSpecificationFilterOption(specification.slug, value)"
                >
                <span>{{ getFilterOptionLabel(specification, value) }}</span>
              </label>
            </div>
          </fieldset>
          <fieldset
            v-for="specification in nonAxleCompatibilitySpecifications"
            :key="specification.slug"
            class="product-specification-filter-panel__group product-specification-filter-panel__non-axle-options"
          >
            <legend class="product-specification-filter-panel__legend">
              {{ getSpecificationLabel(specification) }}
            </legend>
            <div class="product-specification-filter-panel__checkbox-grid">
              <button
                type="button"
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': isAllSpecificationValuesSelected(specification.slug) }"
                :aria-pressed="isAllSpecificationValuesSelected(specification.slug)"
                @click="toggleSpecificationFilterValues(specification.slug, [], false)"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <span>{{ t('shopCategoryMenu.all', 'All') }}</span>
              </button>
              <label
                v-for="value in getSpecificationOptions(specification)"
                :key="value"
                class="product-specification-filter-panel__checkbox-option"
                :class="{ 'product-specification-filter-panel__checkbox-option--selected': selectedValuesForSpecification(specification.slug).includes(value) }"
              >
                <span class="product-specification-filter-panel__checkbox-indicator" aria-hidden="true" />
                <input
                  type="checkbox"
                  :checked="selectedValuesForSpecification(specification.slug).includes(value)"
                  @change="toggleSpecificationFilterOption(specification.slug, value)"
                >
                <span>{{ getFilterOptionLabel(specification, value) }}</span>
              </label>
            </div>
          </fieldset>
        </div>
      </div>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from '#imports'
import {
  isWheelSizeSpecificationFilterSlug,
  type ProductRidingUseFilterOption,
  type ProductWheelSizeFilterOption,
  type ProductSpecificationFilterOption,
} from '~/composables/useProductSpecificationFilterOptions'

interface ProductSpecificationFilterSelection {
  attributes: Record<string, string[]>
  ridingUses?: string[]
  unknownAxlePositions?: Array<'front' | 'rear'>
}

const props = defineProps<{
  specifications: ProductSpecificationFilterOption[]
  ridingUses: ProductRidingUseFilterOption[]
  wheelSizeOptions: ProductWheelSizeFilterOption[]
  wheelSizeSpecificationGroups: ProductSpecificationFilterOption[]
  modelValue: ProductSpecificationFilterSelection
}>()

const emit = defineEmits<{
  'update:modelValue': [selection: ProductSpecificationFilterSelection]
}>()

const { t } = useI18n()
const axleSpecificationSlugs = new Set(['front_axle', 'rear_axle'])
const expandedAxlePosition = ref<'front' | 'rear' | null>('front')
const wheelSizeFilterOptions = computed(() => props.wheelSizeOptions)
const getSpecificationOptions = (specification: ProductSpecificationFilterOption) => (
  Array.from(new Set([...specification.values, ...specification.options]))
)
const isWheelSizeFilterOptionDisabled = (slug: string) => {
  if (slug === 'wheel_size') {
    return Boolean(
      selectedValuesForSpecification('front_wheel_size').length
      || selectedValuesForSpecification('rear_wheel_size').length,
    )
  }

  return Boolean(selectedValuesForSpecification('wheel_size').length)
}
const tubelessSupportSpecification = computed(() => props.specifications.find(specification => (
  specification.slug === 'tire_tubeless_support' && getSpecificationOptions(specification).includes('true')
)))
const compatibilitySpecifications = computed(() => props.specifications.filter(specification => (
  specification.slug !== 'tire_tubeless_support'
  && !isWheelSizeSpecificationFilterSlug(specification.slug) && getSpecificationOptions(specification).length > 0
)))
const axleCompatibilitySpecifications = computed(() => compatibilitySpecifications.value.filter(specification => (
  axleSpecificationSlugs.has(specification.slug)
)))
const nonAxleCompatibilitySpecifications = computed(() => compatibilitySpecifications.value.filter(specification => (
  !axleSpecificationSlugs.has(specification.slug)
)))

const specificationLabelTranslations: Record<string, string> = {
  front_axle: 'frontAxle',
  rear_axle: 'rearAxle',
  brake_mount: 'brakeInterface',
  freehub: 'freehubBody',
}

const axleInterfaceTypeLabels: Record<string, string> = {
  qr: 'QR',
  ta: 'TA',
  quick_release: 'QR',
  thru_axle: 'TA',
  bolt_on: 'Bolt-on',
}
const axleInterfaceVariantLabels: Record<string, string> = {
  boost: 'Boost',
  standard: 'STD',
}

const ridingUseLabelTranslations: Record<string, string> = {
  'all-mountain': 'allMountain',
  bmx: 'bmx',
  'cross-country': 'crossCountry',
  cyclocross: 'cyclocross',
  'dirt-jump': 'dirtJump',
  downhill: 'downhill',
  enduro: 'enduro',
  'fat-bike': 'fatBike',
  'folding-bike': 'foldingBike',
  gravel: 'gravel',
  road: 'road',
  snow: 'snow',
  'touring-bikepacking': 'touringBikepacking',
  trail: 'trail',
  track: 'track',
  'triathlon-time-trial': 'triathlonTimeTrial',
  trials: 'trials',
  'urban-commuting': 'urbanCommuting',
}

const getSpecificationLabel = (specification: Pick<ProductSpecificationFilterOption, 'slug' | 'name'>) => {
  if (specification.slug === 'wheel_size') {
    return props.wheelSizeSpecificationGroups.length > 1
      ? t('sidebar.productFinder.sameFrontRear', 'Same size front and rear')
      : t('sidebar.productFinder.wheelSize', 'Wheel size')
  }
  if (specification.slug === 'front_wheel_size') {
    return t('sidebar.productFinder.frontWheelSize', 'Front wheel')
  }
  if (specification.slug === 'rear_wheel_size') {
    return t('sidebar.productFinder.rearWheelSize', 'Rear wheel')
  }

  const translationKey = specificationLabelTranslations[specification.slug]
  return translationKey
    ? t(`sidebar.productFinder.fields.${translationKey}`, specification.name)
    : specification.name
}

const getFilterOptionLabel = (specification: ProductSpecificationFilterOption, value: string) => {
  if (specification.slug === 'front_axle' || specification.slug === 'rear_axle') {
    const axleInterface = value.match(/^(?:front|rear)_(qr|ta|quick_release|thru_axle|bolt_on)_(\d+)x(\d+)(?:_([a-z0-9_]+))?$/i)
    if (axleInterface) {
      const axleType = axleInterface[1]?.toLowerCase() || ''
      const axleTypeLabel = axleInterfaceTypeLabels[axleType] || axleType.replace(/_/g, ' ').toUpperCase()
      const axleVariant = axleInterface[4]?.split('_')[0]?.toLowerCase() || ''
      const axleVariantLabel = axleInterfaceVariantLabels[axleVariant]
      return `${axleTypeLabel} ${axleInterface[2]} × ${axleInterface[3]} mm${axleVariantLabel ? ` ${axleVariantLabel}` : ''}`
    }
  }

  return value.replace(/_/g, ' ').replace(/\b\w/g, letter => letter.toUpperCase())
}

const translateRidingUseLabel = (ridingUse: ProductRidingUseFilterOption) => {
  const translationKey = ridingUseLabelTranslations[ridingUse.code]
  return translationKey
    ? t(`sidebar.productFinder.ridingUseLabels.${translationKey}`, ridingUse.label)
    : ridingUse.label
}

const selectedValuesForSpecification = (slug: string) => props.modelValue.attributes[slug] || []

const axlePositionForSpecification = (slug: string): 'front' | 'rear' => (
  slug === 'rear_axle' ? 'rear' : 'front'
)

const axlePanelId = (slug: string) => `product-specification-filter-${axlePositionForSpecification(slug)}-axle-options`

const isAxlePositionUnknown = (slug: string) => (
  props.modelValue.unknownAxlePositions?.includes(axlePositionForSpecification(slug)) || false
)

const isAllSpecificationValuesSelected = (slug: string) => (
  !selectedValuesForSpecification(slug).length
  && (!axleSpecificationSlugs.has(slug) || !isAxlePositionUnknown(slug))
)

const axleSelectionSummary = (specification: ProductSpecificationFilterOption) => {
  if (isAllSpecificationValuesSelected(specification.slug)) {
    return t('shopCategoryMenu.all', 'All')
  }

  if (isAxlePositionUnknown(specification.slug)) {
    return t('sidebar.productFinder.notSure', 'I’m not sure')
  }

  return selectedValuesForSpecification(specification.slug)
    .map(value => getFilterOptionLabel(specification, value))
    .join(' · ')
}

const toggleAxleAccordion = (slug: string) => {
  const position = axlePositionForSpecification(slug)
  expandedAxlePosition.value = expandedAxlePosition.value === position ? null : position
}

const isWheelSizeFilterOptionSelected = (slug: string, option: ProductWheelSizeFilterOption) => (
  option.values.some(value => selectedValuesForSpecification(slug).includes(value))
)

const allOptionsLabel = computed(() => t('shopCategoryMenu.all', 'All'))
const tubelessSupportedLabel = computed(() => t('sidebar.productFinder.tubelessSupported', 'Tubeless compatible'))
const hasSelectedTubelessSupport = computed(() => selectedValuesForSpecification('tire_tubeless_support').includes('true'))
const wheelSizeSelectionLabels = computed(() => props.wheelSizeSpecificationGroups.flatMap(group =>
  wheelSizeFilterOptions.value
    .filter(option => isWheelSizeFilterOptionSelected(group.slug, option))
    .map(option => group.slug === 'wheel_size' ? option.label : [getSpecificationLabel(group), option.label].join(' ')),
))
const ridingUseSelectionLabels = computed(() => props.ridingUses
  .filter(ridingUse => props.modelValue.ridingUses?.includes(ridingUse.code))
  .map(translateRidingUseLabel),
)
const compatibilitySelectionLabels = computed(() => compatibilitySpecifications.value.flatMap(specification => {
  const label = getSpecificationLabel(specification)
  if (axleSpecificationSlugs.has(specification.slug) && isAxlePositionUnknown(specification.slug)) {
    return [[label, t('sidebar.productFinder.notSure', 'I’m not sure')].join(' ')]
  }
  return selectedValuesForSpecification(specification.slug)
    .map(value => [label, getFilterOptionLabel(specification, value)].join(' '))
}))

const toggleWheelSizeFilterOption = (slug: string, option: ProductWheelSizeFilterOption) => {
  const isSelected = isWheelSizeFilterOptionSelected(slug, option)
  const selectedValues = selectedValuesForSpecification(slug)
  const nextSelectedValues = isSelected
    ? selectedValues.filter(value => !option.values.includes(value))
    : Array.from(new Set([...selectedValues, ...option.values]))

  toggleSpecificationFilterValues(slug, nextSelectedValues, !isSelected)
}

const toggleSpecificationFilterOption = (slug: string, value: string) => {
  const selectedValues = selectedValuesForSpecification(slug)
  const isSelected = selectedValues.includes(value)
  const nextSelectedValues = isSelected
    ? selectedValues.filter(selectedValue => selectedValue !== value)
    : [...selectedValues, value]

  toggleSpecificationFilterValues(slug, nextSelectedValues, !isSelected)
}

const toggleSpecificationFilterValues = (slug: string, values: string[], isSelecting: boolean) => {
  const attributes = Object.fromEntries(Object.entries(props.modelValue.attributes).map(([key, selectedValues]) => (
    [key, [...selectedValues]]
  )))
  const unknownAxlePositions = [...(props.modelValue.unknownAxlePositions || [])]

  if (axleSpecificationSlugs.has(slug)) {
    const position = axlePositionForSpecification(slug)
    const unknownPositionIndex = unknownAxlePositions.indexOf(position)
    if (unknownPositionIndex >= 0) unknownAxlePositions.splice(unknownPositionIndex, 1)
  }

  if (slug === 'wheel_size' && isSelecting) {
    delete attributes.front_wheel_size
    delete attributes.rear_wheel_size
  } else if ((slug === 'front_wheel_size' || slug === 'rear_wheel_size') && isSelecting) {
    delete attributes.wheel_size
  }

  if (values.length) {
    attributes[slug] = values
  } else {
    delete attributes[slug]
  }

  emit('update:modelValue', {
    ...props.modelValue,
    attributes,
    unknownAxlePositions,
  })
}

const markAxlePositionUnknown = (slug: string) => {
  const position = axlePositionForSpecification(slug)
  const attributes = { ...props.modelValue.attributes }
  delete attributes[slug]
  const unknownAxlePositions = props.modelValue.unknownAxlePositions || []
  const nextUnknownAxlePositions = unknownAxlePositions.includes(position)
    ? unknownAxlePositions.filter(unknownPosition => unknownPosition !== position)
    : [...unknownAxlePositions, position]

  emit('update:modelValue', {
    ...props.modelValue,
    attributes,
    unknownAxlePositions: nextUnknownAxlePositions,
  })
}

const toggleRidingUse = (code: string) => {
  const selectedRidingUses = props.modelValue.ridingUses || []
  const nextRidingUses = selectedRidingUses.includes(code)
    ? selectedRidingUses.filter(selectedCode => selectedCode !== code)
    : [...selectedRidingUses, code]

  emit('update:modelValue', {
    ...props.modelValue,
    ridingUses: nextRidingUses,
  })
}

</script>

<style scoped>
.product-specification-filter-panel {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.product-specification-filter-panel__accordion {
  min-width: 0;
  border: 1px solid var(--tz-border-strong, #cbd5e1);
  border-radius: 0.85rem;
  box-shadow: 0 1px 3px rgb(15 23 42 / 0.045);
}

.product-specification-filter-panel__accordion-title {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, clamp(7.5rem, 42vw, 13rem)) 1rem;
  min-height: 2.85rem;
  align-items: center;
  gap: 0.65rem;
  padding: 0.6rem 0.8rem;
  border-radius: inherit;
  color: var(--tz-text-primary, #18212b);
  font-size: 0.9rem;
  font-weight: 760;
  list-style: none;
  cursor: pointer;
  overflow-wrap: anywhere;
}

.product-specification-filter-panel__selection-summary {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
  min-width: 0;
  padding: 0.3rem 0.5rem;
  border: 1px solid var(--tz-border-subtle, #d7e0e5);
  border-radius: 999px;
  background: var(--tz-surface-subtle, #f2f5f6);
  color: var(--tz-text-secondary, #637080);
  font-size: 0.75rem;
  line-height: 1.2;
  white-space: nowrap;
}

.product-specification-filter-panel__selection-summary > span:first-child {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.product-specification-filter-panel__selection-summary--active {
  border-color: rgba(5, 150, 105, 0.25);
  background: rgba(5, 150, 105, 0.09);
  color: #047857;
}

.product-specification-filter-panel__accordion-title::-webkit-details-marker {
  display: none;
}

.product-specification-filter-panel__accordion-title :deep(svg) {
  width: 1rem;
  height: 1rem;
  flex: 0 0 auto;
}

.product-specification-filter-panel__accordion[open] > .product-specification-filter-panel__accordion-title :deep(svg) {
  transform: rotate(180deg);
}

.product-specification-filter-panel__section {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
  padding: 0.75rem 0.8rem;
  border-top: 1px solid var(--tz-border-subtle, #d7e0e5);
}

.product-specification-filter-panel__hint {
  margin: -0.25rem 0 0;
  color: var(--tz-text-muted, #77818c);
  font-size: 0.78rem;
  line-height: 1.45;
}

.product-specification-filter-panel__specification-list {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.product-specification-filter-panel__mobile-axle-accordions {
  display: none;
}

.product-specification-filter-panel__group {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.product-specification-filter-panel__legend {
  margin: 0 0 0.45rem;
  padding: 0;
  color: var(--tz-text-secondary, #637080);
  font-size: 0.76rem;
  font-weight: 650;
}

.product-specification-filter-panel__checkbox-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 0.5rem;
}

.product-specification-filter-panel__checkbox-option {
  position: relative;
  display: flex;
  min-width: 0;
  min-height: 2.65rem;
  align-items: center;
  gap: 0.55rem;
  box-sizing: border-box;
  padding: 0.5rem 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--tz-text-secondary, #637080);
  font-size: 0.82rem;
  line-height: 1.25;
  cursor: pointer;
  transition: color 150ms ease;
}

.product-specification-filter-panel__checkbox-option input {
  position: absolute;
  width: 1px;
  height: 1px;
  opacity: 0;
  pointer-events: none;
}

.product-specification-filter-panel__checkbox-indicator {
  position: relative;
  display: inline-block;
  width: 1.1rem;
  height: 1.1rem;
  flex: 0 0 1.1rem;
  box-sizing: border-box;
  border: 1px solid var(--tz-text-muted, #77818c);
  border-radius: 50%;
  background: #fff;
}

.product-specification-filter-panel__checkbox-option--selected .product-specification-filter-panel__checkbox-indicator {
  border: 2px solid #65ad3b;
}

.product-specification-filter-panel__checkbox-option--selected .product-specification-filter-panel__checkbox-indicator::after {
  position: absolute;
  z-index: 1;
  box-sizing: border-box;
  top: -0.2rem;
  left: 0.32rem;
  width: 0.48rem;
  height: 0.95rem;
  border: solid #65ad3b;
  border-width: 0 2.5px 2.5px 0;
  content: '';
  transform: rotate(45deg);
}

.product-specification-filter-panel__checkbox-option span {
  min-width: 0;
  overflow-wrap: anywhere;
}

.product-specification-filter-panel__checkbox-option:hover,
.product-specification-filter-panel__checkbox-option:focus-within {
  color: #047857;
}

.product-specification-filter-panel__checkbox-option--selected {
  color: var(--tz-text-primary, #18212b);
  font-weight: 700;
}

.product-specification-filter-panel__checkbox-option--selected:focus-within {
  color: #047857;
}

.product-specification-filter-panel__checkbox-option:focus-within {
  color: #047857;
}

.product-specification-filter-panel__checkbox-option:focus-within > span:last-child {
  text-decoration: underline;
  text-decoration-color: #059669;
  text-underline-offset: 0.2rem;
}

.product-specification-filter-panel__checkbox-option--disabled {
  cursor: not-allowed;
  opacity: 0.48;
}

.product-specification-filter-panel__wheel-size-options {
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}

@media (max-width: 850px) {
  .product-specification-filter-panel__checkbox-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .product-specification-filter-panel__checkbox-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .product-specification-filter-panel__mobile-axle-accordions {
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--tz-border-subtle, #d7e0e5);
  }

  .product-specification-filter-panel__mobile-axle-accordion {
    border-bottom: 1px solid var(--tz-border-subtle, #d7e0e5);
  }

  .product-specification-filter-panel__mobile-axle-trigger {
    display: flex;
    width: 100%;
    min-height: 3rem;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.65rem 0.1rem;
    border: 0;
    background: transparent;
    color: var(--tz-text-primary, #18212b);
    font-size: 0.86rem;
    font-weight: 700;
    text-align: left;
    cursor: pointer;
  }

  .product-specification-filter-panel__mobile-axle-trigger :deep(svg) {
    width: 1.1rem;
    height: 1.1rem;
    flex: 0 0 auto;
    color: var(--tz-text-muted, #77818c);
  }

  .product-specification-filter-panel__mobile-axle-trigger:focus-visible {
    outline: 2px solid #059669;
    outline-offset: 2px;
  }

  .product-specification-filter-panel__mobile-axle-selection {
    display: flex;
    min-height: 2.35rem;
    align-items: center;
    gap: 0.5rem;
    padding: 0 0.1rem 0.65rem;
    color: var(--tz-text-secondary, #637080);
    font-size: 0.79rem;
    line-height: 1.4;
  }

  .product-specification-filter-panel__mobile-axle-selection > span:first-child {
    flex: 0 0 auto;
    color: var(--tz-text-muted, #77818c);
  }

  .product-specification-filter-panel__mobile-axle-selection > span:last-child {
    min-width: 0;
    font-weight: 650;
  }

  .product-specification-filter-panel__mobile-axle-options {
    padding: 0 0 0.8rem;
  }

  .product-specification-filter-panel__desktop-compatibility-options {
    gap: 0.85rem;
  }

  .product-specification-filter-panel__desktop-axle-options {
    display: none;
  }
}
</style>

<template>
  <WheelsetSelectionAssistantStagedLayout :show-results="selectedOption?.selection_status === 'available'">
    <template #question>
      <section class="bicycle-model-wheelset-fitment-selector">
        <FitmentCatalogSearchForm
          :search-query="searchQuery"
          :year="year"
          :is-searching="isSearching"
          @update:search-query="searchQuery = $event"
          @update:year="year = $event"
          @submit="searchFitmentCatalog"
          @clear="clearSearch"
        />

        <p v-if="error" class="bicycle-model-wheelset-fitment-selector__state bicycle-model-wheelset-fitment-selector__state--error" role="alert">
          {{ error }}
        </p>
        <p v-else-if="hasTooManyResults" class="bicycle-model-wheelset-fitment-selector__state">
          {{ t('fitmentCatalog.wheelset.refineSearch') }}
        </p>
        <p v-else-if="searchCompleted && options.length === 0" class="bicycle-model-wheelset-fitment-selector__state">
          {{ t('fitmentCatalog.wheelset.noModelOptions') }}
        </p>

        <div v-if="options.length > 0" class="bicycle-model-wheelset-fitment-selector__brand-groups">
          <section
            v-for="group in brandGroups"
            :key="group.brand_name"
            class="bicycle-model-wheelset-fitment-selector__brand-group"
            :aria-label="group.brand_name"
          >
            <h3>{{ group.brand_name }}</h3>
            <div class="bicycle-model-wheelset-fitment-selector__brand-options">
              <button
                v-for="option in group.options"
                :key="optionKey(option)"
                type="button"
                class="bicycle-model-wheelset-fitment-selector__brand-option"
                :class="{ 'is-selected': selectedOptionKey === optionKey(option) }"
                :aria-pressed="selectedOptionKey === optionKey(option)"
                :disabled="option.selection_status !== 'available'"
                @click="selectedOptionKey = optionKey(option)"
              >
                <span>{{ formatOptionLabel(option) }}</span>
                <span
                  v-if="option.selection_status === 'incomplete'"
                  class="bicycle-model-wheelset-fitment-selector__brand-option-status"
                >
                  {{ t('fitmentCatalog.wheelset.incompleteModelOption') }}
                </span>
              </button>
            </div>
          </section>
        </div>

        <template v-if="selectedOption">
          <div class="bicycle-model-wheelset-fitment-selector__component-facts">
            <section class="bicycle-model-wheelset-fitment-selector__component-facts-section" :aria-label="t('fitmentCatalog.tabs.frame')">
              <h3>{{ t('fitmentCatalog.tabs.frame') }}</h3>
              <dl>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.wheelSize') }} · {{ t('fitmentCatalog.axleInterface.positions.rear') }}</dt>
                  <dd>{{ selectedOption.frame.wheel_size }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.axleInterfaceStandards') }}</dt>
                  <dd>{{ axleStandardNames(selectedOption.frame.axle_interface_standards, 'rear') }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.recordUpdatedAt') }}</dt>
                  <dd>{{ formatDate(selectedOption.frame.updated_at || selectedOption.frame.created_at) }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.sourceVerifiedAt') }}</dt>
                  <dd>{{ formatDate(selectedOption.frame.latest_current_verified_at) }}</dd>
                </div>
              </dl>
            </section>

            <section class="bicycle-model-wheelset-fitment-selector__component-facts-section" :aria-label="t('fitmentCatalog.tabs.fork')">
              <h3>{{ t('fitmentCatalog.tabs.fork') }}</h3>
              <dl>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.wheelSize') }} · {{ t('fitmentCatalog.axleInterface.positions.front') }}</dt>
                  <dd>{{ selectedOption.fork.wheel_size }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.axleInterfaceStandards') }}</dt>
                  <dd>{{ axleStandardNames(selectedOption.fork.axle_interface_standards, 'front') }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.recordUpdatedAt') }}</dt>
                  <dd>{{ formatDate(selectedOption.fork.updated_at || selectedOption.fork.created_at) }}</dd>
                </div>
                <div>
                  <dt>{{ t('fitmentCatalog.entry.sourceVerifiedAt') }}</dt>
                  <dd>{{ formatDate(selectedOption.fork.latest_current_verified_at) }}</dd>
                </div>
              </dl>
            </section>
          </div>

          <p class="bicycle-model-wheelset-fitment-selector__scope-note">
            {{ t('fitmentCatalog.wheelset.scopeNotice') }}
          </p>
        </template>
      </section>
    </template>

    <template #results>
      <WheelsetSelectionProductResultsPanel
        :selected-label="selectedProductLabel"
        :products="products.products.value"
        :total="products.total.value"
        :total-is-exact="products.totalIsExact.value"
        :loading="products.loading.value"
        :error="products.error.value"
        :page="products.page.value"
        :has-more="products.hasMore.value"
        @previous-page="products.setPage(products.page.value - 1)"
        @next-page="products.setPage(products.page.value + 1)"
        @retry="products.reload"
      />
    </template>
  </WheelsetSelectionAssistantStagedLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from '#imports'
import FitmentCatalogSearchForm from '~/components/fitment-catalog/FitmentCatalogSearchForm.vue'
import WheelsetSelectionAssistantStagedLayout from '~/components/wheelset-selection/WheelsetSelectionAssistantStagedLayout.vue'
import WheelsetSelectionProductResultsPanel from '~/components/wheelset-selection/WheelsetSelectionProductResultsPanel.vue'
import { useFitmentCatalogApi } from '~/composables/fitment-catalog/useFitmentCatalogApi'
import { useWheelsetSelectionProducts } from '~/composables/useWheelsetSelectionProducts'
import type {
  BicycleWheelsetFitmentOption,
  FitmentAxleInterfaceStandard,
  FitmentFrameEntry,
  FitmentForkEntry,
} from '~/types/fitmentCatalog'
import { toUserFacingApiError } from '~/utils/storefrontApiFailures'

const { t, locale } = useI18n()
const { fetchBicycleWheelsetOptions } = useFitmentCatalogApi()
const searchQuery = ref('')
const year = ref<number | null>(null)
const isSearching = ref(false)
const searchCompleted = ref(false)
const hasTooManyResults = ref(false)
const error = ref<string | null>(null)
const brandGroups = ref<{ brand_name: string, options: BicycleWheelsetFitmentOption[] }[]>([])
const selectedOptionKey = ref('')
let requestSequence = 0

const options = computed(() => brandGroups.value.flatMap(group => group.options))
const availableOptions = computed(() => options.value.filter((option) => option.selection_status === 'available'))
const optionKey = (option: BicycleWheelsetFitmentOption) => `${option.frame.id}:${option.fork.id}`
const selectedOption = computed(() => options.value.find((option) => optionKey(option) === selectedOptionKey.value) || null)
const productQuery = computed(() => selectedOption.value
  ? selectedOption.value.wheelset_product_query || { category_slug: 'wheelset', spec_filters: {} }
  : { category_slug: 'wheelset', spec_filters: {} })
const products = useWheelsetSelectionProducts(
  productQuery,
  computed(() => selectedOption.value?.selection_status === 'available'),
)

const formatYear = (entry: FitmentFrameEntry | FitmentForkEntry) => {
  switch (entry.year_mode) {
    case 'single':
      return entry.year_from ? String(entry.year_from) : t('fitmentCatalog.entry.unknownYear')
    case 'range':
      return entry.year_from && entry.year_to
        ? `${entry.year_from} - ${entry.year_to}`
        : t('fitmentCatalog.entry.unknownYear')
    case 'all':
      return t('fitmentCatalog.entry.allYears')
    default:
      return t('fitmentCatalog.entry.unknownYear')
  }
}

const formatOptionLabel = (option: BicycleWheelsetFitmentOption) => {
  const identity = [option.frame.model_name, option.frame.generation_name]
    .filter(Boolean)
    .join(' ')
  const market = option.frame.market_code ? ` · ${option.frame.market_code}` : ''
  return `${identity} · ${formatYear(option.frame)}${market}`
}

const selectedProductLabel = computed(() => selectedOption.value
  ? `${selectedOption.value.frame.brand_name} ${formatOptionLabel(selectedOption.value)}`
  : '')

const formatDate = (value?: string | null) => {
  if (!value) return t('fitmentCatalog.entry.dateUnavailable')
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? t('fitmentCatalog.entry.dateUnavailable')
    : new Intl.DateTimeFormat(locale.value.replace('_', '-'), { dateStyle: 'medium' }).format(date)
}

const axleStandardNames = (standards: FitmentAxleInterfaceStandard[], position: 'front' | 'rear') => {
  const names = standards
    .filter((standard) => standard.position === position)
    .map((standard) => standard.display_name)
  return names.length ? names.join(', ') : t('fitmentCatalog.states.noAxleInterfaceStandards')
}

const searchFitmentCatalog = async () => {
  const normalizedSearch = searchQuery.value.trim()
  if (normalizedSearch.length === 1) {
    error.value = t('fitmentCatalog.wheelset.searchMinimumLength')
    return
  }

  const requestId = ++requestSequence
  isSearching.value = true
  searchCompleted.value = false
  hasTooManyResults.value = false
  error.value = null
  brandGroups.value = []
  selectedOptionKey.value = ''

  try {
    const response = await fetchBicycleWheelsetOptions({
      search: normalizedSearch,
      year: year.value ?? undefined,
    })
    if (requestId !== requestSequence) return

    if (response.data.requires_refined_search) {
      hasTooManyResults.value = true
      return
    }

    brandGroups.value = response.data.brand_groups
    if (availableOptions.value.length === 1) selectedOptionKey.value = optionKey(availableOptions.value[0]!)
    searchCompleted.value = true
  } catch (cause: any) {
    if (requestId !== requestSequence) return
    error.value = toUserFacingApiError(cause, t('fitmentCatalog.states.unavailable'))
  } finally {
    if (requestId === requestSequence) isSearching.value = false
  }
}

const clearSearch = () => {
  requestSequence += 1
  searchQuery.value = ''
  year.value = null
  isSearching.value = false
  searchCompleted.value = false
  hasTooManyResults.value = false
  error.value = null
  brandGroups.value = []
  selectedOptionKey.value = ''
  void searchFitmentCatalog()
}

onMounted(() => {
  void searchFitmentCatalog()
})
</script>

<style scoped>
.bicycle-model-wheelset-fitment-selector {
  display: grid;
  min-height: 0;
  gap: 1rem;
  overflow: auto;
  padding: 1rem;
}

.bicycle-model-wheelset-fitment-selector__state {
  margin: 0;
  color: var(--tz-text-secondary);
  font-size: 0.8rem;
  line-height: 1.5;
}

.bicycle-model-wheelset-fitment-selector__state--error {
  color: var(--tz-danger, #b42318);
}

.bicycle-model-wheelset-fitment-selector__brand-groups {
  display: grid;
  gap: 1rem;
}

.bicycle-model-wheelset-fitment-selector__brand-group {
  display: grid;
  min-width: 0;
  gap: 0.5rem;
}

.bicycle-model-wheelset-fitment-selector__brand-group h3 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: 0.78rem;
  font-weight: 800;
}

.bicycle-model-wheelset-fitment-selector__brand-options {
  display: grid;
  gap: 0.45rem;
}

.bicycle-model-wheelset-fitment-selector__brand-option {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.75rem;
  width: 100%;
  min-width: 0;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.375rem;
  padding: 0.65rem 0.75rem;
  color: var(--tz-text-primary);
  background: var(--tz-surface-card);
  text-align: left;
  font-size: 0.75rem;
  font-weight: 700;
  cursor: pointer;
}

.bicycle-model-wheelset-fitment-selector__brand-option.is-selected {
  border-color: var(--tz-accent, #0f766e);
  box-shadow: inset 0 0 0 1px var(--tz-accent, #0f766e);
}

.bicycle-model-wheelset-fitment-selector__brand-option:disabled {
  color: var(--tz-text-muted);
  background: var(--tz-surface-muted, #f3f5f8);
  cursor: not-allowed;
}

.bicycle-model-wheelset-fitment-selector__brand-option-status {
  flex: 0 0 auto;
  color: var(--tz-text-muted);
  font-size: 0.68rem;
  font-weight: 500;
}

.bicycle-model-wheelset-fitment-selector__component-facts {
  display: grid;
  gap: 0.75rem;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section {
  min-width: 0;
  border-top: 1px solid var(--tz-border-subtle);
  padding-top: 0.75rem;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section h3 {
  margin: 0 0 0.5rem;
  color: var(--tz-text-primary);
  font-size: 0.78rem;
  font-weight: 800;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section dl {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.6rem 1rem;
  margin: 0;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section dl > div {
  min-width: 0;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section dt {
  color: var(--tz-text-muted);
  font-size: 0.65rem;
}

.bicycle-model-wheelset-fitment-selector__component-facts-section dd {
  margin: 0.15rem 0 0;
  color: var(--tz-text-secondary);
  font-size: 0.75rem;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.bicycle-model-wheelset-fitment-selector__scope-note {
  margin: 0;
  color: var(--tz-text-muted);
  font-size: 0.68rem;
  line-height: 1.45;
}

@media (max-width: 480px) {
  .bicycle-model-wheelset-fitment-selector__component-facts-section dl {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

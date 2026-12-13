<template>
  <!-- 弹窗模态框 (由 GradientDockMenu 触发) -->
  <teleport to="body">
    <!-- 遮罩层 -->
    <Transition name="fade">
      <div
        class="quickbuy-modal-mask fixed inset-0 z-[10002] flex items-center justify-center p-0 md:p-4 tz-mobile-safe-modal-mask tz-mobile-dialog-mask"
        @click.self="handleClose"
      >
        <!-- 半透明背景遮罩 -->
        <div
          class="absolute inset-0 bg-slate-900/20 backdrop-blur-sm"
          aria-hidden="true"
          @click="handleClose"
        ></div>
        <!-- 弹窗内容 -->
        <Transition name="slide-up" appear>
          <div
            class="sidebar-panel quickbuy-modal-shell tz-mobile-dialog-surface tz-surface-card relative w-[90vw] max-w-none h-[80vh] max-h-[80vh] backdrop-blur-xl rounded-2xl shadow-[0_18px_44px_rgba(20,32,43,0.16)] box-border flex flex-col overflow-hidden"
            role="dialog"
            aria-modal="true"
            @click.stop
          >
        <!-- 头部 -->
        <header class="quickbuy-modal-header grid items-center px-3.5 max-md:px-2 py-2.5 max-md:py-2 rounded-t-2xl max-md:gap-1.5">
          <span class="quickbuy-mobile-header-title">QUICKBUY</span>
          <div class="quickbuy-step-header-rail">
            <div class="quickbuy-step-control">
              <nav class="quickbuy-step-nav" :aria-label="t('quickBuy.stepsAriaLabel')">
                <ol class="flex items-center justify-center gap-5 max-md:gap-3 list-none m-0 p-0 max-md:flex-nowrap">
                  <li
                    v-for="n in totalSteps"
                    :key="n"
                    class="inline-flex items-center gap-5 max-md:gap-3"
                  >
                    <button
                      class="quickbuy-step-button w-8 h-8 max-md:w-7 max-md:h-7 rounded-full grid place-items-center font-bold transition-all duration-200"
                      type="button"
                      :aria-current="n === currentStepIndex ? 'step' : undefined"
                      :aria-label="steps[n - 1]?.name || t('quickBuy.placeholder.stepTitle', { step: n })"
                      :title="steps[n - 1]?.name || t('quickBuy.placeholder.stepTitle', { step: n })"
                      :disabled="isMobileQuickBuyLayout && n > currentStepIndex"
                      :class="[
                        n === currentStepIndex ? 'bg-white text-black shadow-[0_0_0_3px_rgba(255,255,255,0.16)]' :
                        n < currentStepIndex ? 'bg-[var(--tz-surface-muted)] tz-text-primary' :
                        'bg-[var(--tz-surface-subtle)] tz-text-secondary'
                      ]"
                      @click="goToStep(n)"
                    >{{ n }}</button>
                    <span v-if="n < totalSteps" class="w-12 max-md:w-5 h-1 rounded-full bg-white/[0.18]" aria-hidden="true" />
                  </li>
                </ol>
              </nav>
              <span
                v-if="showStepHint"
                class="quickbuy-step-hint"
                aria-hidden="true"
              >
                <Icon name="lucide:pointer" />
              </span>
            </div>
          </div>
          <div class="quickbuy-modal-header-actions">
            <QuickBuyLocalizedHelpQuestionMarkDialog
              class="quickbuy-mobile-help"
              :title="t('quickBuy.help.title', 'QUICK instructions')"
              :content="quickBuyFlowHelpContent"
              :trigger-aria-label="t('quickBuy.selection.label', 'Selected products')"
              :close-label="t('common.close', 'Close')"
            />
            <button
              class="quickbuy-modal-close tz-global-close-btn relative z-10"
              type="button"
              :aria-label="t('common.close', 'Close')"
              :title="t('common.close', 'Close')"
              @click="handleClose"
            >
              <Icon name="lucide:x" aria-hidden="true" />
            </button>
          </div>
        </header>

        <!-- 主体内容 -->
        <section class="quickbuy-modal-body px-3.5 py-3 flex-1 min-h-0 overflow-y-auto overflow-x-hidden">
          <div class="quickbuy-workspace quickbuy-workspace--desktop">
            <QuickBuyCandidateProductSelectionPanel
              v-model:query="query"
              :title="currentStep.name"
              :fallback-title="t('quickBuy.placeholder.stepTitle', { step: currentStepIndex })"
              :help-title="t('quickBuy.help.title', 'QUICK instructions')"
              :help-content="quickBuyFlowHelpContent"
              :search-placeholder="t('quickBuy.search.placeholder')"
              :products="candidateProducts"
              :filters="candidateFilters"
              :selected-filters="currentSpecFilters"
              :filters-label="t('quickBuy.filters.label', 'Filters')"
              :clear-filters-label="t('quickBuy.filters.clear', 'Clear')"
              :no-filter-values-label="t('quickBuy.filters.empty', 'No values available')"
              :error-message="quickBuyError"
              :loading="loadingCandidates"
              :can-go-to-previous-product-page="canGoToPreviousQuickBuyCandidateProductPage"
              :can-go-to-next-product-page="canGoToNextQuickBuyCandidateProductPage"
              :show-product-pagination="showCandidatePagination"
              :product-page="candidatePage"
              :previous-label="t('common.previous', 'Previous')"
              :next-label="t('common.next', 'Next')"
              :product-rail-label="t('quickBuy.productRail.label', 'Available products')"
              :empty-label="t('quickBuy.productRail.empty', 'No products are available for this step.')"
              :loading-label="t('common.loading', 'Loading...')"
              :current-page-label="t('common.currentPage', 'Current page')"
              :help-trigger-aria-label="t('quickBuy.selection.label', 'Selected products')"
              :close-label="t('common.close', 'Close')"
              :is-product-selected="isCurrentStepProductSelected"
              @query-input="scheduleSearch"
              @submit-search="triggerSearch"
              @previous-product-page="goToPreviousQuickBuyCandidateProductPage"
              @next-product-page="goToNextQuickBuyCandidateProductPage"
              @select-product="toggleCandidateSelection"
              @open-product-details="openQuickBuyCandidateProductDetails"
              @toggle-filter="toggleSpecFilter"
              @clear-filters="clearSpecFilters"
            />

            <QuickBuySelectedProductsSummaryPanel
              :title="t('quickBuy.selection.label', 'Selected products')"
              :slots="quickBuySelectedProductSlots"
              :total-qty="totalQty"
              :total-weight-g="totalWeightG"
              :formatted-total-price="formattedTotalPrice"
              :has-selected-products="selectedProducts.length > 0"
              :items-label="t('quickBuy.summary.items', 'Items')"
              :weight-label="t('quickBuy.summary.weight', 'Weight')"
              :price-label="t('quickBuy.summary.price', 'Price')"
              :add-to-cart-label="t('quickBuy.actions.addToCart', 'Add to cart')"
              :direct-payment-label="t('quickBuy.actions.directPayment', 'Pay now')"
              :decrease-label="t('common.decrease', 'Decrease')"
              :increase-label="t('common.increase', 'Increase')"
              :remove-label="t('common.remove', 'Remove')"
              :view-details-label="t('products.detail.viewDetails', 'View details')"
              :close-label="t('common.close', 'Close')"
              :done-label="t('common.done', 'Done')"
              :previous-product-label="t('common.previous', 'Previous')"
              :next-product-label="t('common.next', 'Next')"
              @remove-product="removeSelectedProduct"
              @change-quantity="changeSelectedProductQuantity"
              @update-quantity="updateSelectedProductQuantity"
              @add-to-cart="addSelectedProductsAndOpenCart"
              @direct-payment="addSelectedProductsAndOpenCheckout"
            />
          </div>

          <div class="quickbuy-mobile-workspace">
            <div class="quickbuy-mobile-step-workspace">
              <section
                v-if="mobileFlowIsComplete"
                class="quickbuy-mobile-complete-state"
                role="status"
              >
                <Icon name="lucide:circle-check" class="quickbuy-mobile-complete-state__icon" aria-hidden="true" />
                <p>{{ t('quickBuy.allStepsComplete', 'All steps are complete.') }}</p>
                <button type="button" @click="goToStep(totalSteps)">
                  {{ t('quickBuy.editLastStep', 'Review the last step') }}
                </button>
              </section>

              <div v-else class="quickbuy-mobile-step-content">
                <header class="quickbuy-mobile-step-heading">
                  <span class="quickbuy-mobile-step-heading__index">{{ currentStepIndex }}</span>
                  <h2>{{ currentStep.name || t('quickBuy.placeholder.stepTitle', { step: currentStepIndex }) }}</h2>
                </header>

                <QuickBuyCandidateProductSelectionPanel
                  v-if="!mobileStepUsesTextFallback"
                  v-model:query="query"
                  :title="currentStep.name"
                  :fallback-title="t('quickBuy.placeholder.stepTitle', { step: currentStepIndex })"
                  :help-title="t('quickBuy.help.title', 'QUICK instructions')"
                  :help-content="quickBuyFlowHelpContent"
                  :search-placeholder="t('quickBuy.search.placeholder')"
                  :products="mobileStepCandidateProducts"
                  :filters="candidateFilters"
                  :selected-filters="currentSpecFilters"
                  :filters-label="t('quickBuy.filters.label', 'Filters')"
                  :clear-filters-label="t('quickBuy.filters.clear', 'Clear')"
                  :no-filter-values-label="t('quickBuy.filters.empty', 'No values available')"
                  :error-message="quickBuyError"
                  :loading="loadingCandidates"
                  :can-go-to-previous-product-page="!currentStepSelectedProduct && canGoToPreviousQuickBuyCandidateProductPage"
                  :can-go-to-next-product-page="!currentStepSelectedProduct && canGoToNextQuickBuyCandidateProductPage"
                  :show-product-pagination="!currentStepSelectedProduct && showCandidatePagination"
                  :product-page="candidatePage"
                  :previous-label="t('common.previous', 'Previous')"
                  :next-label="t('common.next', 'Next')"
                  :product-rail-label="t('quickBuy.productRail.label', 'Available products')"
                  :empty-label="t('quickBuy.productRail.empty', 'No products are available for this step.')"
                  :loading-label="t('common.loading', 'Loading...')"
                  :current-page-label="t('common.currentPage', 'Current page')"
                  :help-trigger-aria-label="t('quickBuy.selection.label', 'Selected products')"
                  :close-label="t('common.close', 'Close')"
                  :is-product-selected="isCurrentStepProductSelected"
                  hide-title
                  :show-help="false"
                  :show-search="false"
                  :show-filters="false"
                  :show-empty-state="!mobileStepUsesTextFallback"
                  @query-input="scheduleSearch"
                  @submit-search="triggerSearch"
                  @previous-product-page="goToPreviousQuickBuyCandidateProductPage"
                  @next-product-page="goToNextQuickBuyCandidateProductPage"
                  @select-product="toggleCandidateSelection"
                  @open-product-details="openQuickBuyCandidateProductDetails"
                  @toggle-filter="toggleSpecFilter"
                  @clear-filters="clearSpecFilters"
                />

                <section
                  v-if="currentStepSelectedProduct && currentStepCatalogProduct"
                  class="quickbuy-mobile-product-configuration"
                  :aria-label="currentStepCatalogProduct.title"
                >
                  <h3>{{ currentStepCatalogProduct.title }}</h3>
                  <div
                    v-for="field in mobileProductSpecificationFields"
                    :key="field.key"
                    class="quickbuy-mobile-product-configuration__field"
                  >
                    <label v-if="field.values.length === 0" :for="mobileStepTextFieldId(field.key)">
                      {{ field.label }}
                    </label>
                    <fieldset v-else-if="field.values.length > 1">
                      <legend>{{ field.label }}</legend>
                      <div class="quickbuy-mobile-product-configuration__options">
                        <button
                          v-for="option in field.values"
                          :key="option.value"
                          type="button"
                          :disabled="!availableMobileProductFieldValues(field).some(availableOption => availableOption.value === option.value)"
                          :class="{
                            'quickbuy-mobile-product-configuration__option--selected':
                              selectedMobileProductFieldValues[field.key] === option.value,
                          }"
                          :aria-pressed="selectedMobileProductFieldValues[field.key] === option.value"
                          @click="selectMobileProductFieldValue(field.key, option.value)"
                        >
                          {{ option.label }}
                        </button>
                      </div>
                    </fieldset>
                    <input
                      v-if="field.values.length === 0"
                      :id="mobileStepTextFieldId(field.key)"
                      :value="currentStepTextAnswers[field.key] || ''"
                      type="text"
                      :placeholder="field.label"
                      @input="updateCurrentStepTextAnswer(field.key, $event)"
                    >
                    <div v-else class="quickbuy-mobile-product-configuration__fixed-value">
                      <span>{{ field.label }}</span>
                      <p>{{ field.values[0]?.label }}</p>
                    </div>
                  </div>
                </section>

                <section
                  v-else-if="mobileStepUsesTextFallback"
                  class="quickbuy-mobile-product-configuration quickbuy-mobile-product-configuration--text-only"
                >
                  <label
                    v-for="field in mobileStepTextFields"
                    :key="field.key"
                    :for="mobileStepTextFieldId(field.key)"
                  >
                    <span>{{ field.label }}</span>
                    <input
                      :id="mobileStepTextFieldId(field.key)"
                      :value="currentStepTextAnswers[field.key] || ''"
                      type="text"
                      :placeholder="field.label"
                      @input="updateCurrentStepTextAnswer(field.key, $event)"
                    >
                  </label>
                </section>

                <p
                  v-if="quickBuyError && (candidateProducts.length > 0 || currentStepSelectedProduct)"
                  class="quickbuy-mobile-step-error"
                  role="alert"
                >
                  {{ quickBuyError }}
                </p>

                <div class="quickbuy-mobile-step-actions">
                  <button
                    v-if="currentStepIndex > 1"
                    type="button"
                    class="quickbuy-mobile-step-action quickbuy-mobile-step-action--back"
                    @click="goToStep(currentStepIndex - 1)"
                  >
                    {{ t('common.previous', 'Previous') }}
                  </button>
                  <button
                    type="button"
                    class="quickbuy-mobile-step-action quickbuy-mobile-step-action--next"
                    :disabled="!canContinueMobileStep"
                    @click="continueMobileStep"
                  >
                    {{ currentStepIndex === totalSteps ? t('common.done', 'Done') : t('common.next', 'Next') }}
                  </button>
                </div>
              </div>
            </div>

            <QuickBuySelectedProductsSummaryPanel
              :title="t('quickBuy.selection.label', 'Selected products')"
              :slots="mobileQuickBuySelectedProductSlots"
              :total-qty="totalQty"
              :total-weight-g="totalWeightG"
              :formatted-total-price="formattedTotalPrice"
              :has-selected-products="selectedProducts.length > 0"
              :items-label="t('quickBuy.summary.items', 'Items')"
              :weight-label="t('quickBuy.summary.weight', 'Weight')"
              :price-label="t('quickBuy.summary.price', 'Price')"
              :add-to-cart-label="t('quickBuy.actions.addToCart', 'Add to cart')"
              :direct-payment-label="t('quickBuy.actions.directPayment', 'Pay now')"
              :decrease-label="t('common.decrease', 'Decrease')"
              :increase-label="t('common.increase', 'Increase')"
              :remove-label="t('common.remove', 'Remove')"
              :view-details-label="t('products.detail.viewDetails', 'View details')"
              :close-label="t('common.close', 'Close')"
              :done-label="t('common.done', 'Done')"
              :previous-product-label="t('common.previous', 'Previous')"
              :next-product-label="t('common.next', 'Next')"
              :show-header="false"
              mobile-step-list
              @remove-product="removeSelectedProduct"
              @change-quantity="changeSelectedProductQuantity"
              @update-quantity="updateSelectedProductQuantity"
              @add-to-cart="addSelectedProductsAndOpenCart"
              @direct-payment="addSelectedProductsAndOpenCheckout"
            />
          </div>
        </section>
          </div>
        </Transition>
      </div>
    </Transition>

  </teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useCart } from '~/composables/useCart'
import { useGlobalProductDetailBottomSheet } from '~/composables/useGlobalProductDetailBottomSheet'
import { useQuickBuySelectionState } from '~/composables/useQuickBuySelectionState'
import { useQuickBuySession } from '~/composables/useQuickBuySession'
import { useVisibleOverlayBackRegistration } from '~/composables/useVisibleOverlayBackRegistration'
import QuickBuyCandidateProductSelectionPanel from '~/components/quick-buy/QuickBuyCandidateProductSelectionPanel.vue'
import QuickBuyLocalizedHelpQuestionMarkDialog from '~/components/quick-buy/QuickBuyLocalizedHelpQuestionMarkDialog.vue'
import QuickBuySelectedProductsSummaryPanel from '~/components/quick-buy/QuickBuySelectedProductsSummaryPanel.vue'
import { useShopProducts } from '~/composables/useShopProducts'
import type { ShopProduct, ShopProductVariant } from '~/composables/useShopProducts'
import type {
  QuickBuyConfig,
  QuickBuySpecFilter,
  QuickBuyStep,
} from '~/utils/quickBuy/types'
import { majorToMinor } from '~/utils/money'

type Maybe<T> = T | null | undefined

interface QuickBuyMobileProductFieldOption {
  value: string
  label: string
  variantIds: number[]
}

interface QuickBuyMobileProductField {
  key: string
  label: string
  values: QuickBuyMobileProductFieldOption[]
}

interface QuickBuyMobileTextField {
  key: string
  label: string
}

const props = defineProps<{ config: QuickBuyConfig | null }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()

const defaultQuickBuySteps = computed<QuickBuyStep[]>(() => [
  {
    id: 1,
    slug: 'product-search',
    name: t('quickBuy.defaultSteps.step1', 'Step 1'),
  },
  {
    id: 2,
    slug: 'specifications',
    name: t('quickBuy.defaultSteps.step2', 'Step 2'),
  },
  {
    id: 3,
    slug: 'quantity',
    name: t('quickBuy.defaultSteps.step3', 'Step 3'),
  },
])

const currentStepIndex = ref(1)
const showStepHint = ref(true)
const isMobileQuickBuyLayout = ref(false)
const mobileFlowIsComplete = ref(false)
const query = ref('')
const candidateProducts = ref<ShopProduct[]>([])
const selectedProductDetailsByStepKey = ref<Record<string, ShopProduct>>({})
const selectedProductFieldValuesByStepKey = ref<Record<string, Record<string, string>>>({})
const textAnswersByStepKey = ref<Record<string, Record<string, string>>>({})
const candidateFilters = ref<QuickBuySpecFilter[]>([])
const stepFilterSelections = ref<Record<string, Record<string, string[]>>>({})
const loadingCandidates = ref(false)
const quickBuyError = ref('')
const candidatePage = ref(1)
const hasMoreCandidates = ref(false)

const QUICK_BUY_CANDIDATE_PAGE_SIZE = 6

let searchTimer: Maybe<number> = null

const { addToCart, openCheckout } = useCart()
const { openGlobalProductDetailBottomSheet } = useGlobalProductDetailBottomSheet()
const quickBuySession = useQuickBuySession('dock')
const { session, fetchStepCandidates, createSession, error: quickBuySessionError } = quickBuySession
const { fetchPublicShopProducts } = useShopProducts()

const propConfiguredSteps = computed<QuickBuyStep[]>(() => props.config?.steps ?? [])
const sessionConfiguredSteps = computed<QuickBuyStep[]>(() => session.value?.flow?.steps ?? [])
const configuredSteps = computed<QuickBuyStep[]>(() =>
  propConfiguredSteps.value.length ? propConfiguredSteps.value : sessionConfiguredSteps.value,
)
const hasConfiguredFlow = computed(() => configuredSteps.value.length > 0)
const steps = computed(() => hasConfiguredFlow.value ? configuredSteps.value : defaultQuickBuySteps.value)
const totalSteps = computed(() => steps.value.length)
const currentStep = computed<QuickBuyStep>(() => steps.value[currentStepIndex.value - 1] || { id: 0, slug: '', name: '' })
const currentStepKey = computed(() => currentStep.value.stepKey || currentStep.value.slug || `step-${currentStepIndex.value}`)
const currentSpecFilters = computed(() => stepFilterSelections.value[currentStepKey.value] || {})
const currentStepSelectedProduct = computed(() => (
  selectedProducts.value.find(item => item.stepKey === currentStepKey.value) || null
))
const currentStepCatalogProduct = computed(() => (
  selectedProductDetailsByStepKey.value[currentStepKey.value]
  || candidateProducts.value.find(product => product.id === currentStepSelectedProduct.value?.productId)
  || null
))
const mobileStepCandidateProducts = computed(() => (
  currentStepSelectedProduct.value && currentStepCatalogProduct.value
    ? [currentStepCatalogProduct.value]
    : candidateProducts.value
))
const mobileStepUsesTextFallback = computed(() => (
  !loadingCandidates.value
  && !quickBuyError.value
  && candidateProducts.value.length === 0
  && !currentStepSelectedProduct.value
))
const currentStepTextAnswers = computed(() => textAnswersByStepKey.value[currentStepKey.value] || {})
const selectedMobileProductFieldValues = computed(() => (
  selectedProductFieldValuesByStepKey.value[currentStepKey.value] || {}
))
const quickBuyFlowHelpContent = computed(() =>
  props.config?.flowHelpText?.trim()
  || session.value?.flow?.helpText?.trim()
  || t('quickBuy.selection.editHint', 'Review and adjust your selections'),
)

const {
  selectedProducts,
  selectedProductSlots: quickBuySelectedProductSlots,
  totalQty,
  totalWeightG,
  totalPrice,
  hydrateSelectedProductsFromSession,
  toggleProductSelection,
  selectProductVariant,
  removeSelectedProduct,
  changeSelectedProductQuantity,
  updateSelectedProductQuantity,
} = useQuickBuySelectionState(steps, hasConfiguredFlow, quickBuySession)

const mobileQuickBuySelectedProductSlots = computed(() =>
  quickBuySelectedProductSlots.value
    .slice(0, totalSteps.value)
    .filter(slot => Boolean(slot.item))
    .map(slot => ({ ...slot, item: slot.item! })),
)

const mobileStepTextFields = computed<QuickBuyMobileTextField[]>(() => {
  const fields = candidateFilters.value.map(filter => ({
    key: filter.slug,
    label: filter.unit ? `${filter.name} (${filter.unit})` : filter.name,
  }))
  return fields.length
    ? fields
    : [{
        key: 'step-specification',
        label: currentStep.value.name || t('quickBuy.placeholder.stepTitle', { step: currentStepIndex.value }),
      }]
})

const mobileProductSpecificationFields = computed(() => (
  currentStepCatalogProduct.value
    ? createQuickBuyMobileProductSpecificationFields(currentStepCatalogProduct.value)
    : []
))

const mobileStepTextInputFields = computed(() => (
  mobileProductSpecificationFields.value.filter(field => field.values.length === 0)
))

const currentStepMatchingVariant = computed(() => {
  const product = currentStepCatalogProduct.value
  if (!product) return null

  const variantFields = mobileProductSpecificationFields.value.filter(field => field.values.length > 0)
  const selectableFields = variantFields.filter(field => field.values.length > 1)
  if (selectableFields.some(field => !selectedMobileProductFieldValues.value[field.key])) return null

  return product.variants.find(variant => variantFields.every((field) => {
    const selectedValue = field.values.length === 1
      ? field.values[0]?.value
      : selectedMobileProductFieldValues.value[field.key]
    return field.values.some(option =>
      option.value === selectedValue && option.variantIds.includes(variant.id),
    )
  })) || null
})

const canContinueMobileStep = computed(() => {
  if (mobileStepUsesTextFallback.value) {
    return mobileStepTextFields.value.every(field => Boolean(currentStepTextAnswers.value[field.key]?.trim()))
  }

  if (!currentStepSelectedProduct.value || !currentStepCatalogProduct.value) return false

  const allVariantChoicesSelected = mobileProductSpecificationFields.value
    .filter(field => field.values.length > 1)
    .every(field => Boolean(selectedMobileProductFieldValues.value[field.key]))
  const allTextAnswersFilled = mobileStepTextInputFields.value
    .every(field => Boolean(currentStepTextAnswers.value[field.key]?.trim()))

  return allVariantChoicesSelected
    && allTextAnswersFilled
    && (!mobileProductSpecificationFields.value.some(field => field.values.length > 1)
      || Boolean(currentStepMatchingVariant.value))
})

const formattedTotalPrice = computed(() => {
  return formatAmount(totalPrice.value)
})

const canGoToPreviousQuickBuyCandidateProductPage = computed(() => candidatePage.value > 1)
const canGoToNextQuickBuyCandidateProductPage = computed(() => hasMoreCandidates.value)
const showCandidatePagination = computed(() =>
  canGoToPreviousQuickBuyCandidateProductPage.value || canGoToNextQuickBuyCandidateProductPage.value,
)

let fetchSequence = 0

const formatAmount = (value: number) => {
  try {
    return new Intl.NumberFormat(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(Number(value || 0))
  } catch {
    return String(value)
  }
}

const mobileProductSpecificationFieldLabel = (fieldKey: string, fallback = ''): string => {
  const translatedLabels: Record<string, string> = {
    freehub_body: t('quickBuy.configuration.freehubBody', 'Freehub body') as string,
    front_axle: t('quickBuy.configuration.frontAxle', 'Front hub spacing') as string,
    rear_axle: t('quickBuy.configuration.rearAxle', 'Rear hub spacing') as string,
    spoke_hole_count: t('quickBuy.configuration.spokeHoleCount', 'Spoke hole count') as string,
    drilling_pattern: t('quickBuy.configuration.drillingPattern', 'Drilling pattern') as string,
    finish_code: t('quickBuy.configuration.finish', 'Finish') as string,
  }
  return fallback || translatedLabels[fieldKey] || fieldKey.replaceAll('_', ' ')
}

const createQuickBuyMobileProductSpecificationFields = (
  product: ShopProduct,
): QuickBuyMobileProductField[] => {
  const fieldsByKey = new Map<string, {
    key: string
    label: string
    values: Map<string, QuickBuyMobileProductFieldOption>
  }>()

  const ensureMobileProductSpecificationField = (key: string, fallbackLabel = '') => {
    let field = fieldsByKey.get(key)
    if (!field) {
      field = {
        key,
        label: mobileProductSpecificationFieldLabel(key, fallbackLabel),
        values: new Map<string, QuickBuyMobileProductFieldOption>(),
      }
      fieldsByKey.set(key, field)
    }
    return field
  }

  const addMobileProductSpecificationOption = (
    key: string,
    rawValue: unknown,
    variant: ShopProductVariant,
    displayLabel?: string,
  ) => {
    const value = String(rawValue || '').trim()
    if (!value) return
    const field = ensureMobileProductSpecificationField(key)
    const option = field.values.get(value) || {
      value,
      label: displayLabel || value,
      variantIds: [],
    }
    if (!option.variantIds.includes(variant.id)) option.variantIds.push(variant.id)
    field.values.set(value, option)
  }

  const addMobileProductAxleStandardOptions = (
    fieldKey: 'front_axle' | 'rear_axle',
    standardCodes: string[],
    variant: ShopProductVariant,
  ) => {
    for (const standardCode of standardCodes) {
      const reference = variant.axle_interface_standards?.find(standard => (
        standard.standard_code === standardCode
      ))
      const displayLabel = reference?.display_name
        || (reference?.hub_over_locknut_dimension_mm
          ? `${reference.hub_over_locknut_dimension_mm} mm OLD`
          : standardCode)
      addMobileProductSpecificationOption(fieldKey, standardCode, variant, displayLabel)
    }
  }

  const salesUnits = new Set(
    product.variants
      .map(variant => variant.hub_variant_specification?.sales_unit || '')
      .filter(Boolean),
  )
  const isHubProduct = product.productType === 'hub'
    || product.variants.some(variant => Boolean(variant.hub_variant_specification))
  const isWheelsetProduct = product.productType === 'wheelset'
    || product.variants.some(variant => Boolean(variant.wheelset_variant_specification))
  const isCarbonRimProduct = product.productType === 'carbon_rim'
    || product.productCategorySlug?.includes('rim')
    || product.variants.some(variant => Boolean(variant.carbon_rim_specification))

  for (const variant of product.variants) {
    for (const [fieldKey, value] of Object.entries(variant.optionValues || {})) {
      addMobileProductSpecificationOption(fieldKey, value, variant)
    }

    addMobileProductSpecificationOption(
      'freehub_body',
      product.wheelsetSpecification?.rear_wheel.freehub_body,
      variant,
    )

    const hubSpecification = variant.hub_variant_specification
    if (hubSpecification?.front_hub) {
      addMobileProductAxleStandardOptions('front_axle', hubSpecification.front_hub.axle_interface_standard_codes || [], variant)
    }
    if (hubSpecification?.rear_hub) {
      addMobileProductAxleStandardOptions('rear_axle', hubSpecification.rear_hub.axle_interface_standard_codes || [], variant)
      addMobileProductSpecificationOption('freehub_body', hubSpecification.rear_hub.freehub_body, variant)
    }

    const wheelsetSpecification = variant.wheelset_variant_specification
    if (wheelsetSpecification) {
      addMobileProductAxleStandardOptions('front_axle', wheelsetSpecification.front_wheel.axle_interface_standard_codes || [], variant)
      addMobileProductAxleStandardOptions('rear_axle', wheelsetSpecification.rear_wheel.axle_interface_standard_codes || [], variant)
    }

    const carbonRimSpecification = variant.carbon_rim_specification
    if (carbonRimSpecification) {
      addMobileProductSpecificationOption('spoke_hole_count', carbonRimSpecification.spoke_hole_count, variant)
      addMobileProductSpecificationOption('drilling_pattern', carbonRimSpecification.drilling_pattern, variant)
      addMobileProductSpecificationOption('finish_code', carbonRimSpecification.finish_code, variant)
    }
  }

  const fallbackFields: Array<{ key: string, label: string }> = []
  if (isHubProduct) {
    const supportsFrontHub = !salesUnits.size
      || salesUnits.has('front_hub')
      || salesUnits.has('hubset')
    const supportsRearHub = !salesUnits.size
      || salesUnits.has('rear_hub')
      || salesUnits.has('hubset')
    if (supportsFrontHub) {
      fallbackFields.push({ key: 'front_axle', label: mobileProductSpecificationFieldLabel('front_axle') })
    }
    if (supportsRearHub) {
      fallbackFields.push({ key: 'freehub_body', label: mobileProductSpecificationFieldLabel('freehub_body') })
      fallbackFields.push({ key: 'rear_axle', label: mobileProductSpecificationFieldLabel('rear_axle') })
    }
  } else if (isWheelsetProduct) {
    fallbackFields.push(
      { key: 'front_axle', label: mobileProductSpecificationFieldLabel('front_axle') },
      { key: 'rear_axle', label: mobileProductSpecificationFieldLabel('rear_axle') },
      { key: 'freehub_body', label: mobileProductSpecificationFieldLabel('freehub_body') },
    )
  } else if (isCarbonRimProduct) {
    fallbackFields.push(
      { key: 'spoke_hole_count', label: mobileProductSpecificationFieldLabel('spoke_hole_count') },
      { key: 'drilling_pattern', label: mobileProductSpecificationFieldLabel('drilling_pattern') },
      { key: 'finish_code', label: mobileProductSpecificationFieldLabel('finish_code') },
    )
  }

  for (const field of fallbackFields) {
    ensureMobileProductSpecificationField(field.key, field.label)
  }

  return Array.from(fieldsByKey.values()).map(field => ({
    key: field.key,
    label: field.label,
    values: Array.from(field.values.values()),
  }))
}

const loadQuickBuyCandidateProductsByPage = async (page = 1) => {
  const sequence = fetchSequence + 1
  fetchSequence = sequence
  loadingCandidates.value = true
  quickBuyError.value = ''
  candidatePage.value = page
  hasMoreCandidates.value = false
  candidateProducts.value = []
  candidateFilters.value = []

  try {
    const activeSession = await createSession()
    if (sequence !== fetchSequence) return
    hydrateSelectedProductsFromSession(activeSession)

    let result: ReturnType<typeof normalizeCandidatePage>
    const shouldUseConfiguredCandidates = Boolean(
      propConfiguredSteps.value.length || activeSession?.flow?.steps?.length,
    )
    if (shouldUseConfiguredCandidates) {
      const res = await fetchStepCandidates(currentStepKey.value, {
        keyword: query.value.trim(),
        page,
        pageSize: QUICK_BUY_CANDIDATE_PAGE_SIZE,
        specFilters: currentSpecFilters.value,
      })
      if (sequence !== fetchSequence) return
      if (!res) {
        throw new Error(quickBuySessionError.value || 'Unable to load QUICK candidates')
      }
      result = normalizeCandidatePage(res)
    } else {
      const res = await fetchPublicShopProducts({
        page,
        page_size: QUICK_BUY_CANDIDATE_PAGE_SIZE,
        status: 'active',
        ...(query.value.trim() ? { keyword: query.value.trim() } : {}),
      })
      if (sequence !== fetchSequence) return
      result = normalizeCandidatePage(res)
    }
    candidateProducts.value = result.items
    candidateFilters.value = result.filters
    candidatePage.value = result.page
    hasMoreCandidates.value = result.hasMore

    const selectedProduct = selectedProducts.value.find(item => item.stepKey === currentStepKey.value)
    const selectedCatalogProduct = result.items.find(item => item.id === selectedProduct?.productId)
    if (selectedProduct && selectedCatalogProduct) {
      selectedProductDetailsByStepKey.value = {
        ...selectedProductDetailsByStepKey.value,
        [currentStepKey.value]: selectedCatalogProduct,
      }
      initializeMobileProductFieldSelections(
        currentStepKey.value,
        selectedCatalogProduct,
        selectedProduct.variantId,
        true,
      )
    }
  } catch (err) {
    if (sequence !== fetchSequence) return
    quickBuyError.value = (err as Error).message || String(err)
    candidateProducts.value = []
  } finally {
    if (sequence === fetchSequence) {
      loadingCandidates.value = false
    }
  }
}

const normalizeCandidatePage = (result: {
  items: ShopProduct[]
  page?: number
  hasMore?: boolean
  quickBuyFilters?: QuickBuySpecFilter[]
}) => ({
  items: result.items,
  page: result.page || 1,
  hasMore: Boolean(result.hasMore),
  filters: result.quickBuyFilters || [],
})

const initializeMobileProductFieldSelections = (
  stepKey: string,
  product: ShopProduct,
  selectedVariantId: number | null | undefined,
  preselectAvailableChoices = false,
) => {
  const fields = createQuickBuyMobileProductSpecificationFields(product)
  const selectedVariant = product.variants.find(variant => variant.id === Number(selectedVariantId)) || null
  const fieldSelections: Record<string, string> = {}

  for (const field of fields) {
    if (field.values.length === 1) {
      fieldSelections[field.key] = field.values[0]?.value || ''
      continue
    }
    if (!preselectAvailableChoices || !selectedVariant) continue

    const selectedValue = field.values.find(option => option.variantIds.includes(selectedVariant.id))
    if (selectedValue) fieldSelections[field.key] = selectedValue.value
  }

  selectedProductFieldValuesByStepKey.value = {
    ...selectedProductFieldValuesByStepKey.value,
    [stepKey]: fieldSelections,
  }
}

const availableMobileProductFieldValues = (field: QuickBuyMobileProductField) => {
  const product = currentStepCatalogProduct.value
  if (!product) return field.values

  const selectedValues = selectedMobileProductFieldValues.value
  const otherFieldSelections = Object.fromEntries(
    Object.entries(selectedValues).filter(([fieldKey]) => fieldKey !== field.key),
  )
  const availableVariantIds = new Set(getMobileProductVariantsMatchingFieldSelections(
    product,
    otherFieldSelections,
  ).map(variant => variant.id))

  return field.values.filter(option =>
    option.variantIds.some(variantId => availableVariantIds.has(variantId)),
  )
}

const getMobileProductVariantsMatchingFieldSelections = (
  product: ShopProduct,
  selections: Record<string, string>,
) => product.variants.filter(variant => Object.entries(selections).every(([fieldKey, selectedValue]) => {
  const field = mobileProductSpecificationFields.value.find(item => item.key === fieldKey)
  return field?.values.some(option => (
    option.value === selectedValue && option.variantIds.includes(variant.id)
  )) || false
}))

const selectMobileProductFieldValue = async (fieldKey: string, value: string) => {
  const product = currentStepCatalogProduct.value
  if (!product) return

  const nextSelections = {
    ...selectedMobileProductFieldValues.value,
    [fieldKey]: value,
  }
  for (const [otherFieldKey, otherValue] of Object.entries(nextSelections)) {
    if (otherFieldKey === fieldKey) continue
    const otherField = mobileProductSpecificationFields.value.find(item => item.key === otherFieldKey)
    if (!otherField) continue
    const hasCompatibleVariant = otherField.values.some(option => (
      option.value === otherValue
      && getMobileProductVariantsMatchingFieldSelections(product, nextSelections)
        .some(variant => option.variantIds.includes(variant.id))
    ))
    if (!hasCompatibleVariant) delete nextSelections[otherFieldKey]
  }

  selectedProductFieldValuesByStepKey.value = {
    ...selectedProductFieldValuesByStepKey.value,
    [currentStepKey.value]: nextSelections,
  }

  const matchingVariant = currentStepMatchingVariant.value
  if (!matchingVariant) return

  const saved = await selectProductVariant(product, currentStepKey.value, matchingVariant)
  if (saved === false) {
    quickBuyError.value = quickBuySessionError.value || 'Unable to save QUICK selection'
  }
}

const updateCurrentStepTextAnswer = (fieldKey: string, event: Event) => {
  const value = (event.target as HTMLInputElement | null)?.value || ''
  textAnswersByStepKey.value = {
    ...textAnswersByStepKey.value,
    [currentStepKey.value]: {
      ...currentStepTextAnswers.value,
      [fieldKey]: value,
    },
  }
}

const mobileStepTextFieldId = (fieldKey: string) => (
  `quickbuy-mobile-text-${currentStepKey.value}-${fieldKey}`
)

const scheduleSearch = () => {
  if (searchTimer) {
    window.clearTimeout(searchTimer)
  }
  searchTimer = window.setTimeout(() => {
    loadQuickBuyCandidateProductsByPage()
    searchTimer = null
  }, 300)
}

const triggerSearch = () => {
  if (searchTimer) {
    window.clearTimeout(searchTimer)
    searchTimer = null
  }
  loadQuickBuyCandidateProductsByPage()
}

const goToPreviousQuickBuyCandidateProductPage = () => {
  if (!canGoToPreviousQuickBuyCandidateProductPage.value || loadingCandidates.value) return
  loadQuickBuyCandidateProductsByPage(candidatePage.value - 1)
}

const goToNextQuickBuyCandidateProductPage = () => {
  if (!canGoToNextQuickBuyCandidateProductPage.value || loadingCandidates.value) return
  loadQuickBuyCandidateProductsByPage(candidatePage.value + 1)
}

const isCurrentStepProductSelected = (product: ShopProduct) =>
  selectedProducts.value.some(item => (
    item.stepKey === currentStepKey.value && item.productId === product.id
  ))

const toggleCandidateSelection = async (product: ShopProduct) => {
  const previousSelection = currentStepSelectedProduct.value
  const saved = await toggleProductSelection(product, currentStepKey.value)
  if (saved === false) {
    quickBuyError.value = quickBuySessionError.value || 'Unable to save QUICK selection'
    return
  }

  const nextSelection = currentStepSelectedProduct.value
  if (nextSelection?.productId === product.id) {
    selectedProductDetailsByStepKey.value = {
      ...selectedProductDetailsByStepKey.value,
      [currentStepKey.value]: product,
    }
    textAnswersByStepKey.value = {
      ...textAnswersByStepKey.value,
      [currentStepKey.value]: {},
    }
    initializeMobileProductFieldSelections(currentStepKey.value, product, nextSelection.variantId)
  } else {
    const nextProductDetails = { ...selectedProductDetailsByStepKey.value }
    delete nextProductDetails[currentStepKey.value]
    selectedProductDetailsByStepKey.value = nextProductDetails

    const nextFieldSelections = { ...selectedProductFieldValuesByStepKey.value }
    delete nextFieldSelections[currentStepKey.value]
    selectedProductFieldValuesByStepKey.value = nextFieldSelections

    const nextTextAnswers = { ...textAnswersByStepKey.value }
    delete nextTextAnswers[currentStepKey.value]
    textAnswersByStepKey.value = nextTextAnswers
  }

  if (previousSelection?.productId !== nextSelection?.productId) quickBuyError.value = ''
}

const openQuickBuyCandidateProductDetails = (product: ShopProduct) => {
  openGlobalProductDetailBottomSheet({
    id: product.id,
    variantId: product.defaultVariantId,
    slug: product.slug,
    title: product.title,
    thumbnail: product.thumbnail,
  })
}

const toggleSpecFilter = (slug: string, value: string) => {
  const stepKey = currentStepKey.value
  const current = { ...(stepFilterSelections.value[stepKey] || {}) }
  const nextValues = new Set(current[slug] || [])
  if (nextValues.has(value)) {
    nextValues.delete(value)
  } else {
    nextValues.add(value)
  }
  if (nextValues.size > 0) {
    current[slug] = Array.from(nextValues)
  } else {
    delete current[slug]
  }
  stepFilterSelections.value = {
    ...stepFilterSelections.value,
    [stepKey]: current,
  }
  loadQuickBuyCandidateProductsByPage(1)
}

const clearSpecFilters = () => {
  const stepKey = currentStepKey.value
  const next = { ...stepFilterSelections.value }
  delete next[stepKey]
  stepFilterSelections.value = next
  loadQuickBuyCandidateProductsByPage(1)
}

watch([currentStepKey, hasConfiguredFlow], () => {
  query.value = ''
  quickBuyError.value = ''
  loadQuickBuyCandidateProductsByPage()
}, { immediate: true })

watch(totalSteps, (nextTotalSteps) => {
  if (currentStepIndex.value > nextTotalSteps) {
    currentStepIndex.value = nextTotalSteps
  }
})

const dismissStepHint = () => {
  showStepHint.value = false
}

const goToStep = (stepIndex: number) => {
  dismissStepHint()
  if (stepIndex < 1 || stepIndex > totalSteps.value) return
  if (isMobileQuickBuyLayout.value && stepIndex > currentStepIndex.value) return
  mobileFlowIsComplete.value = false
  currentStepIndex.value = stepIndex
}

const continueMobileStep = () => {
  if (!canContinueMobileStep.value) return
  dismissStepHint()
  if (currentStepIndex.value >= totalSteps.value) {
    mobileFlowIsComplete.value = true
    return
  }
  currentStepIndex.value += 1
}

const handleClose = () => {
  emit('close')
}

useVisibleOverlayBackRegistration('quickbuy-modal', () => true, handleClose)

const addSelectedProductsToCart = () => {
  for (const item of selectedProducts.value) {
    addToCart({
      id: item.productId,
      product_id: item.productId,
      variant_id: item.variantId,
      title: item.title,
      name: item.title,
      slug: item.slug,
      sku: item.sku,
      thumbnail: item.thumbnail,
      image: item.thumbnail,
      price_minor: majorToMinor(item.unitPrice, item.currency),
      currency: item.currency,
      weight_grams: item.weightGrams,
    }, item.quantity)
  }
}

const addSelectedProductsAndOpenCart = () => {
  addSelectedProductsToCart()
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('open-cart-drawer'))
  }
  emit('close')
}

const addSelectedProductsAndOpenCheckout = () => {
  addSelectedProductsToCart()
  emit('close')
  openCheckout()
}

let mobileQuickBuyViewportQuery: MediaQueryList | null = null

const updateMobileQuickBuyLayout = () => {
  const wasMobileLayout = isMobileQuickBuyLayout.value
  mobileFlowIsComplete.value = false
  isMobileQuickBuyLayout.value = Boolean(mobileQuickBuyViewportQuery?.matches)
  if (!wasMobileLayout && isMobileQuickBuyLayout.value && query.value.trim()) {
    query.value = ''
    loadQuickBuyCandidateProductsByPage(1)
  }
}

onMounted(() => {
  mobileQuickBuyViewportQuery = window.matchMedia('(max-width: 767px)')
  updateMobileQuickBuyLayout()
  mobileQuickBuyViewportQuery.addEventListener('change', updateMobileQuickBuyLayout)
})

onBeforeUnmount(() => {
  mobileQuickBuyViewportQuery?.removeEventListener('change', updateMobileQuickBuyLayout)
  if (searchTimer) {
    window.clearTimeout(searchTimer)
  }
})
</script>

<style scoped>
/* 遮罩层淡入淡出动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

/* 弹窗滑入滑出动画：与 WishlistDrawer 一致，从底部整块滑入 */
.slide-up-enter-active,
.slide-up-leave-active {
  transition: transform 0.3s ease-out, opacity 0.3s ease-out;
}

.slide-up-enter-from,
.slide-up-leave-to {
  transform: translateY(100%);
  opacity: 0;
}

.slide-up-enter-to,
.slide-up-leave-from {
  transform: translateY(0%);
  opacity: 1;
}

.quickbuy-modal-body {
  display: flex;
  min-height: 0;
  background: var(--quickbuy-shell-surface-soft);
}

.quickbuy-mobile-header-title {
  display: none;
}

.quickbuy-workspace {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(18rem, 0.65fr);
  gap: 0.75rem;
  width: 100%;
  min-height: 100%;
}

.quickbuy-mobile-workspace {
  display: none;
}

.quickbuy-modal-shell {
  --quickbuy-shell-surface: var(--tz-card-surface);
  --quickbuy-shell-surface-soft: var(--tz-form-panel-surface);
  --quickbuy-panel-surface: var(--tz-card-surface);
  --quickbuy-panel-surface-soft: var(--tz-surface-subtle);
  --quickbuy-panel-surface-raised: var(--tz-surface-muted);
  --quickbuy-control-surface: var(--tz-input-surface);
  --quickbuy-control-surface-raised: var(--tz-surface-subtle);
  --quickbuy-divider: var(--tz-border-subtle);
  --quickbuy-divider-strong: var(--tz-border-strong);
  --quickbuy-dark-edge: rgba(20, 32, 43, 0.12);
  --quickbuy-focus-ring: var(--tz-form-control-focus-ring);
  --quickbuy-shadow: 0 18px 54px rgba(20, 32, 43, 0.12);
  border: 0 !important;
  background: var(--quickbuy-shell-surface) !important;
  box-shadow:
    0 30px 90px rgba(20, 32, 43, 0.16),
    inset 0 1px 0 rgba(255, 255, 255, 0.8),
    inset 0 0 0 1px var(--tz-border-subtle) !important;
}

.quickbuy-modal-shell > header {
  background: var(--quickbuy-surface-header, var(--tz-surface-subtle));
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.8),
    inset 0 -1px 0 var(--quickbuy-divider);
}

.quickbuy-modal-header {
  position: relative;
  grid-template-columns: minmax(0, 1fr) auto;
  overflow: visible;
}

.quickbuy-modal-header-actions {
  grid-column: 2;
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
}

.quickbuy-mobile-help {
  display: none;
}

.quickbuy-step-header-rail {
  grid-column: 1;
  z-index: 1;
  display: flex;
  width: 100%;
  min-width: 0;
  align-items: center;
  justify-content: center;
  justify-self: stretch;
}

.quickbuy-step-control {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.quickbuy-step-hint {
  display: grid;
  width: 1.9rem;
  height: 1.9rem;
  flex: 0 0 auto;
  place-items: center;
  color: #059669;
  pointer-events: none;
  filter: drop-shadow(0 0 0.55rem rgba(5, 150, 105, 0.44));
  animation: quickbuy-step-hint-tap 1.8s ease-in-out infinite;
}

.quickbuy-step-hint :deep(svg) {
  width: 1.45rem;
  height: 1.45rem;
  transform: rotate(-45deg);
}

@keyframes quickbuy-step-hint-tap {
  0%,
  100% {
    opacity: 0.72;
    transform: translate(0.12rem, 0.08rem) scale(0.9);
  }

  42% {
    opacity: 1;
    transform: translate(-0.24rem, -0.14rem) scale(1.08);
  }

  58% {
    opacity: 0.94;
    transform: translate(-0.08rem, -0.04rem) scale(0.98);
  }
}

.quickbuy-modal-close {
  justify-self: end;
}

.quickbuy-step-nav {
  position: static;
  min-width: 0;
  overflow: visible;
}

.quickbuy-step-nav ol {
  width: max-content;
}

.quickbuy-step-button {
  padding: 0;
  border: 0;
  cursor: pointer;
  outline: none;
}

.quickbuy-step-button:hover {
  filter: brightness(1.12);
  transform: translateY(-1px);
}

.quickbuy-step-button:focus-visible {
  box-shadow:
    0 0 0 3px rgba(5, 150, 105, 0.22),
    0 0 0 5px rgba(5, 150, 105, 0.08);
}

@media (max-width: 767px) {
  .quickbuy-modal-shell {
    width: 100%;
    max-width: 100%;
    height: 100%;
    max-height: var(--tz-mobile-dialog-max-height);
    min-height: 0;
  }

  .quickbuy-modal-shell > header {
    border-radius: 0.75rem 0.75rem 0 0;
  }

  .quickbuy-modal-header {
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      "title actions"
      "steps steps";
    align-items: start;
    row-gap: 0.2rem;
  }

  .quickbuy-modal-header-actions {
    grid-area: actions;
    gap: 0.35rem;
    align-self: start;
    justify-self: end;
  }

  .quickbuy-mobile-header-title {
    grid-area: title;
    display: block;
    color: rgba(5, 150, 105, 0.88);
    font-size: 14px;
    font-weight: 850;
    letter-spacing: 0.08em;
    text-transform: uppercase;
  }

  .quickbuy-step-header-rail {
    grid-area: steps;
    grid-column: 1 / -1;
    margin-top: 0.05rem;
    padding-bottom: 0;
    justify-content: center;
  }

  .quickbuy-step-hint {
    display: none;
  }

  .quickbuy-mobile-help {
    display: inline-flex;
  }

  .quickbuy-step-nav {
    min-width: 0;
    max-width: none;
    overflow: visible;
  }

  .quickbuy-step-nav ol {
    max-width: none;
  }

  .quickbuy-modal-body {
    padding: 0.5rem;
    overflow: hidden;
  }

  .quickbuy-workspace--desktop {
    display: none;
  }

  .quickbuy-mobile-workspace {
    display: flex;
    width: 100%;
    min-height: 0;
    flex: 1;
    flex-direction: column;
    gap: 0.5rem;
  }

  .quickbuy-mobile-step-workspace {
    flex: 1;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.75rem;
    background: var(--quickbuy-panel-surface, var(--tz-card-surface));
  }

  .quickbuy-mobile-step-content {
    display: flex;
    height: 100%;
    min-width: 0;
    min-height: 0;
    flex-direction: column;
    gap: 0.65rem;
    overflow-x: hidden;
    overflow-y: auto;
    padding: 0.65rem;
  }

  .quickbuy-mobile-step-heading {
    display: flex;
    min-width: 0;
    flex: 0 0 auto;
    align-items: center;
    gap: 0.55rem;
  }

  .quickbuy-mobile-step-heading__index {
    display: grid;
    width: 1.7rem;
    height: 1.7rem;
    flex: 0 0 auto;
    place-items: center;
    border-radius: 0.5rem;
    color: var(--tz-text-secondary);
    background: var(--quickbuy-control-surface, var(--tz-input-surface));
    font-weight: 800;
  }

  .quickbuy-mobile-step-heading h2 {
    min-width: 0;
    margin: 0;
    color: var(--tz-text-primary);
    font-size: 1rem;
    font-weight: 800;
  }

  .quickbuy-mobile-step-content :deep(.quickbuy-selection-panel) {
    min-height: 0;
    overflow: visible;
    padding: 0;
    border: 0;
    border-radius: 0;
    background: transparent;
    box-shadow: none;
  }

  .quickbuy-mobile-step-content :deep(.quickbuy-selection-panel-header),
  .quickbuy-mobile-step-content :deep(.quickbuy-filter-bar),
  .quickbuy-mobile-step-content :deep(.quickbuy-product-pagination) {
    display: none;
  }

  .quickbuy-mobile-step-content :deep(.quickbuy-candidate-area) {
    min-height: 0;
    margin-top: 0;
  }

  .quickbuy-mobile-step-content :deep(.quickbuy-product-grid-shell) {
    min-height: 0;
    padding: 0;
    border: 0;
    background: transparent;
    box-shadow: none;
  }

  .quickbuy-mobile-step-content :deep(.quickbuy-product-grid) {
    grid-template-rows: none;
    grid-auto-rows: minmax(8.5rem, auto);
  }

  .quickbuy-mobile-product-configuration {
    display: grid;
    flex: 0 0 auto;
    gap: 0.7rem;
    padding: 0.75rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.75rem;
    background: var(--quickbuy-panel-surface-soft, var(--tz-surface-subtle));
  }

  .quickbuy-mobile-product-configuration h3 {
    margin: 0;
    color: var(--tz-text-primary);
    font-size: 0.95rem;
    font-weight: 800;
  }

  .quickbuy-mobile-product-configuration__field,
  .quickbuy-mobile-product-configuration__fixed-value {
    display: grid;
    min-width: 0;
    gap: 0.35rem;
  }

  .quickbuy-mobile-product-configuration__field label,
  .quickbuy-mobile-product-configuration__field legend,
  .quickbuy-mobile-product-configuration__fixed-value > span,
  .quickbuy-mobile-product-configuration--text-only label > span {
    color: var(--tz-text-secondary);
    font-size: 0.85rem;
    font-weight: 750;
  }

  .quickbuy-mobile-product-configuration__field fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }

  .quickbuy-mobile-product-configuration__field legend {
    margin-bottom: 0.35rem;
  }

  .quickbuy-mobile-product-configuration__options {
    display: flex;
    flex-wrap: wrap;
    gap: 0.4rem;
  }

  .quickbuy-mobile-product-configuration__options button {
    min-height: 2.25rem;
    padding: 0.4rem 0.7rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 999px;
    color: var(--tz-text-secondary);
    background: var(--quickbuy-control-surface, var(--tz-input-surface));
    font-size: 0.85rem;
    font-weight: 700;
  }

  .quickbuy-mobile-product-configuration__options button:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }

  .quickbuy-mobile-product-configuration__options .quickbuy-mobile-product-configuration__option--selected {
    border-color: var(--tz-site-accent, #059669);
    color: var(--tz-site-accent, #059669);
    background: color-mix(in srgb, var(--tz-site-accent, #059669) 10%, white);
  }

  .quickbuy-mobile-product-configuration__field input,
  .quickbuy-mobile-product-configuration--text-only input {
    width: 100%;
    min-height: 2.5rem;
    box-sizing: border-box;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.55rem;
    color: var(--tz-text-primary);
    background: var(--quickbuy-control-surface, var(--tz-input-surface));
  }

  .quickbuy-mobile-product-configuration__fixed-value p {
    margin: 0;
    color: var(--tz-text-primary);
    font-size: 0.9rem;
  }

  .quickbuy-mobile-step-error {
    margin: 0;
    color: var(--tz-status-danger, #b42318);
    font-size: 0.85rem;
  }

  .quickbuy-mobile-step-actions {
    position: sticky;
    bottom: 0;
    display: flex;
    flex: 0 0 auto;
    justify-content: flex-end;
    gap: 0.5rem;
    margin-top: auto;
    padding: 0.65rem 0 0.15rem;
    background: var(--quickbuy-panel-surface, var(--tz-card-surface));
  }

  .quickbuy-mobile-step-action {
    min-width: 6rem;
    min-height: 2.75rem;
    padding: 0.55rem 0.85rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.6rem;
    color: var(--tz-text-primary);
    background: var(--tz-surface-subtle);
    font-weight: 750;
  }

  .quickbuy-mobile-step-action--next {
    border-color: var(--tz-action-primary);
    color: var(--tz-action-primary-foreground);
    background: var(--tz-action-primary);
  }

  .quickbuy-mobile-step-action:disabled {
    cursor: not-allowed;
    opacity: 0.4;
  }

  .quickbuy-mobile-complete-state {
    display: grid;
    height: 100%;
    align-content: center;
    justify-items: center;
    gap: 0.85rem;
    padding: 1.25rem;
    text-align: center;
  }

  .quickbuy-mobile-complete-state__icon {
    width: 2.5rem;
    height: 2.5rem;
    color: var(--tz-site-accent, #059669);
  }

  .quickbuy-mobile-complete-state p {
    margin: 0;
    color: var(--tz-text-primary);
    font-weight: 750;
  }

  .quickbuy-mobile-complete-state button {
    min-height: 2.5rem;
    padding: 0.5rem 0.8rem;
    border: 1px solid var(--tz-border-subtle);
    border-radius: 0.55rem;
    color: var(--tz-text-secondary);
    background: var(--tz-surface-subtle);
    font-weight: 700;
  }

  .quickbuy-mobile-workspace :deep(.quickbuy-summary-panel) {
    width: 100%;
    min-height: 0;
    flex: 0 0 auto;
  }

  .quickbuy-mobile-workspace :deep(.quickbuy-summary-panel--mobile-step-list) {
    height: auto;
  }

  .quickbuy-mobile-workspace :deep(.quickbuy-selected-list) {
    max-height: 4.9rem;
    overflow-y: auto;
  }
}
</style>

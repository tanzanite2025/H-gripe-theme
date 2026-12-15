<template>
  <section v-if="product" class="product-page" :aria-label="metaTitle">
    <nav
      v-if="productBreadcrumbItems.length"
      class="product-breadcrumb"
      :aria-label="t('breadcrumbs.label', 'Breadcrumb')"
    >
      <ol class="product-breadcrumb__list">
        <li
          v-for="(item, index) in productBreadcrumbItems"
          :key="`${item.type}-${item.id || item.path || index}`"
          class="product-breadcrumb__item"
        >
          <span v-if="index > 0" class="product-breadcrumb__separator" aria-hidden="true">/</span>
          <NuxtLink
            v-if="item.path && index < productBreadcrumbItems.length - 1"
            :to="item.path"
            class="product-breadcrumb__link"
          >
            {{ item.name }}
          </NuxtLink>
          <span v-else class="product-breadcrumb__current" aria-current="page">
            {{ item.name }}
          </span>
        </li>
      </ol>
    </nav>

    <div class="product-hero">
      <ProductDetailMediaGallery
        :items="productGalleryItems"
        :slots="productMediaSlots"
        :selected-media-id="selectedMediaId"
        :preview-media="previewMedia"
        :slots-overflowing="productMediaSlotsOverflowing"
        @select="selectMedia"
        @previous="selectPreviousMedia"
        @next="selectNextMedia"
      />

      <div class="product-summary">
        <h1 class="product-title">{{ product.name }}</h1>
        <SafeRichText
          v-if="product.short_description"
          class="product-description"
          :html="product.short_description"
        />
        <p v-else-if="productSummaryDescription" class="product-description">
          {{ productSummaryDescription }}
        </p>

        <div class="product-meta" aria-live="polite" aria-atomic="true">
          <span v-if="formattedPrice" class="product-price">{{ formattedPrice }}</span>
          <span
            v-if="productTypeBadgeLabel"
            class="product-specification-template-pill"
          >
            {{ productTypeBadgeLabel }}
          </span>
        </div>

        <aside
          v-if="isMadeToOrder"
          class="product-fulfillment-notice"
          aria-live="polite"
        >
          <div class="product-fulfillment-notice__heading">
            <Icon name="lucide:factory" class="h-4 w-4" aria-hidden="true" />
            <strong>{{ t('products.detail.madeToOrder.title', 'Made to order') }}</strong>
          </div>
          <p>{{ t('products.detail.madeToOrder.description', 'This item is produced after your order is confirmed. Production time is added to the shipping time and the expected schedule will be confirmed with your order.') }}</p>
          <p>{{ t('products.detail.madeToOrder.cancellation', 'Cancellation is available only before production or material cutting begins. After production starts, cancellation may be restricted and a custom handling fee may apply.') }}</p>
        </aside>

        <p class="product-signature-note">
          <Icon name="lucide:pen-line" class="h-4 w-4" aria-hidden="true" />
          {{ t('products.detail.signatureNote', 'Orders totaling $750 USD or more require a signature at delivery.') }}
        </p>

        <ProductDetailVariantSelector
          :locale="locale"
          :variant-choices="variantChoices"
          :variant-option-groups="variantOptionGroups"
          :custom-option-groups="customOptionGroups"
          :currency="currentCurrency"
          :selected-variant-id="selectedVariantId"
          :selected-variant-weight="selectedVariantWeight"
          @select-option="({ slug, value }) => selectVariantOption(slug, value)"
          @update:selected-variant-id="selectedVariantId = $event"
          @select-custom-option="({ slug, value }) => selectCustomOption(slug, value)"
        />

        <CarbonRimSelectedSalesVariantFacts
          :specification="selectedVariant?.carbon_rim_specification"
          :sku-name="selectedVariant && isCarbonRimSalesVariantSkuNameCustom(selectedVariant) ? selectedVariant.title : ''"
          :selectable-option-slugs="variantOptionGroups.map(group => group.slug)"
        />
        <SelectedSalesVariantAxleInterfaceCatalogFacts :variant="selectedVariant" />
 <HubSelectedSalesVariantFacts
          v-if="product.product_type === 'hub'"
          :specification="selectedVariant?.hub_variant_specification"
          :riding-use-labels="selectedVariant?.hub_riding_use_labels"
          :manufacturer-product-identifier="selectedVariant?.manufacturer_product_identifier"
          :standard-product-identifier="selectedVariant?.standard_product_identifier"
 :axle-interface-standards="selectedVariant?.axle_interface_standards"
        />

        <ProductCarbonRimAppearanceGuideLink
          :product-specification-template-slug="product.product_type === 'carbon_rim' ? 'carbon_rim' : product.product_specification_template?.slug || ''"
        />

        <ProductDetailQuantityActions
          :quantity="selectedQuantity"
          :max-quantity="maxProductQuantity"
          :can-add-to-cart="canAddToCart"
          :can-buy-now="canBuyNow"
          :buy-now-unavailable-label="productBuyNowUnavailableLabel"
          :quantity-label="t('products.detail.quantity', 'Quantity')"
          :decrease-quantity-label="t('products.detail.decreaseQuantity', 'Decrease quantity')"
          :increase-quantity-label="t('products.detail.increaseQuantity', 'Increase quantity')"
          :buy-now-label="t('checkout.product.buyNow', 'Buy now')"
          @decrease="decreaseSelectedQuantity"
          @increase="increaseSelectedQuantity"
          @input="setSelectedQuantity"
          @add-to-cart="addSelectedToCart"
          @buy-now="checkoutSelectedWithPayment"
        />

        <ProductDetailPaymentSelector
          :options="productPaymentOptions"
          :selected-method="selectedProductPaymentMethod"
          :loading="paymentMethodsLoading"
          :error="paymentMethodsError"
          @update:selected-method="selectProductPaymentMethod"
        />

        <div v-if="shouldPrepareStripeExpressCheckout">
          <ProductDetailExpressCheckout
            ref="stripeExpressCheckoutElementRef"
            :publishable-key="stripeExpressCheckoutPublishableKey"
            :amount="stripeExpressCheckoutAmount"
            :currency="cartCurrency"
            :line-items="stripeExpressCheckoutLineItems"
            :allowed-shipping-countries="stripeExpressCheckoutAllowedShippingCountries"
            :disabled="isStripeExpressCheckoutProcessing"
            :error="stripeExpressCheckoutError"
            @ready="handleStripeExpressCheckoutAvailability"
            @available-payment-methods-change="handleStripeExpressCheckoutAvailability"
            @confirm="handleStripeExpressCheckoutConfirm"
            @shipping-address-change="handleStripeExpressCheckoutShippingAddressChange"
            @shipping-rate-change="handleStripeExpressCheckoutShippingRateChange"
            @error="handleStripeExpressCheckoutError"
          />
        </div>
      </div>
    </div>

    <section
      v-if="spokeRepairKitModels.length"
      class="product-spoke-repair-kit-coverage"
      aria-labelledby="product-spoke-repair-kit-coverage-title"
    >
      <header class="product-spoke-repair-kit-coverage__header">
        <p class="product-spoke-repair-kit-coverage__eyebrow">
          {{ t('products.detail.spokeRepairKit.coverageEyebrow', 'WHEELSET COVERAGE') }}
        </p>
        <h2 id="product-spoke-repair-kit-coverage-title">
          {{ t('products.detail.spokeRepairKit.coverageTitle', 'Wheelset models covered by this repair kit') }}
        </h2>
        <p>
          {{ t('products.detail.spokeRepairKit.coverageDescription', 'Choose one of these recorded wheelset models when ordering. Open a model to review its exact spoke lengths and nipple specification.') }}
        </p>
      </header>

      <ul class="product-spoke-repair-kit-coverage__list">
        <li
          v-for="model in spokeRepairKitModels"
          :key="model.id || `${model.brand_slug}-${model.wheelset_model_slug}`"
          class="product-spoke-repair-kit-coverage__item"
        >
          <div class="product-spoke-repair-kit-coverage__model">
            <span class="product-spoke-repair-kit-coverage__brand">{{ model.brand_name }}</span>
            <strong>{{ model.wheelset_model_name }}</strong>
            <span
              class="product-spoke-repair-kit-coverage__status"
              :class="{ 'is-legacy': model.lifecycle_status === 'legacy' }"
            >
              {{ model.lifecycle_status === 'legacy'
                ? t('products.detail.spokeRepairKit.legacy', 'Legacy')
                : t('products.detail.spokeRepairKit.current', 'Current') }}
            </span>
          </div>
          <NuxtLink
            :to="wheelsetSpokeSpecsLink(model)"
            class="product-spoke-repair-kit-coverage__link"
            :aria-label="t('products.detail.spokeRepairKit.viewSpecsAria', { model: `${model.brand_name} ${model.wheelset_model_name}` }, `View exact spoke specifications for ${model.brand_name} ${model.wheelset_model_name}`)"
          >
            {{ t('products.detail.spokeRepairKit.viewSpecs', 'View spoke lengths') }}
            <Icon name="lucide:arrow-up-right" class="h-4 w-4" aria-hidden="true" />
          </NuxtLink>
        </li>
      </ul>
    </section>

    <ProductDetailSpecifications :groups="specGroups" />

    <div key="product-information-tabs" class="product-tabs-anchor">
      <ProductDetailInformationTabs
        :key="product.id"
        :details-html="product.description"
        :after-sales-html="product.after_sales_template?.content"
        :packaging-html="product.packaging_template?.content"
      />
    </div>

    <ProductReviewsSection
      :product-id="product.id"
      :initial-summary="shopProduct?.reviewSummary"
    />

    <ProductRecommendations
      :key="`product-recommendations-${product.id}`"
      surface="product_detail_bottom"
      :title="t('recommendations.productDetailTitle', 'You may also like')"
      :product-id="product.id"
      :category-id="product.product_category?.id || null"
      :exclude-product-ids="[product.id]"
      :limit="6"
    />
  </section>
  <section v-else-if="pending" class="product-page product-page--pending">Loading...</section>
  <section v-else class="product-page product-page--error" role="alert">Product not found.</section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import { useProductDetailData } from '~/composables/useProductDetailData'
import { useProductDetailMedia } from '~/composables/useProductDetailMedia'
import { useProductDetailPurchase } from '~/composables/useProductDetailPurchase'
import { useProductDetailPresentation } from '~/composables/useProductDetailPresentation'
import { useProductDetailTracking } from '~/composables/useProductDetailTracking'
import { useProductDetailVariants } from '~/composables/useProductDetailVariants'
import CarbonRimSelectedSalesVariantFacts from '~/components/shop/product-detail/CarbonRimSelectedSalesVariantFacts.vue'
import SelectedSalesVariantAxleInterfaceCatalogFacts from '~/components/shop/product-detail/SelectedSalesVariantAxleInterfaceCatalogFacts.vue'
import HubSelectedSalesVariantFacts from '~/components/shop/product-detail/HubSelectedSalesVariantFacts.vue'
import { useProductDetailSeo } from '~/composables/seo/useProductDetailSeo'
import ProductDetailExpressCheckout from '~/components/shop/product-detail/ProductDetailExpressCheckout.vue'
import ProductDetailMediaGallery from '~/components/shop/product-detail/ProductDetailMediaGallery.vue'
import ProductDetailPaymentSelector from '~/components/shop/product-detail/ProductDetailPaymentSelector.vue'
import ProductDetailQuantityActions from '~/components/shop/product-detail/ProductDetailQuantityActions.vue'
import ProductDetailSpecifications from '~/components/shop/product-detail/ProductDetailSpecifications.vue'
import ProductDetailVariantSelector from '~/components/shop/product-detail/ProductDetailVariantSelector.vue'
import ProductCarbonRimAppearanceGuideLink from '~/components/shop/product-detail/ProductCarbonRimAppearanceGuideLink.vue'
import ProductRecommendations from '~/components/shop/ProductRecommendations.vue'
import ProductReviewsSection from '~/components/shop/ProductReviewsSection.vue'
import { isMadeToOrderFulfillment } from '~/utils/fulfillmentPresentation'
import { isCarbonRimSalesVariantSkuNameCustom } from '~/utils/productDetail/carbonRimSalesVariantOptionGroups'

const { t } = useI18n()
const localePath = useLocalePath()
const {
  slug,
  product,
  pending,
  shopProduct,
  metaTitle,
  productSummaryDescription,
  productImages,
  displayCurrency,
  locale,
} = await useProductDetailData()

const {
  selectedVariantId,
  activeVariants,
  selectedVariant,
  selectedVariantWeight,
  selectedCartTitle,
  variantOptionDefinitions,
  variantOptionGroups,
  customOptionGroups,
  customOptionsValid,
  selectCustomOption,
  selectedOptions,
  variantChoices,
  variantLabel,
  selectVariantOption,
  effectivePriceMinor,
  effectivePrice,
  currentCurrency,
  currentDisplayPrice,
  selectedAvailability,
  formattedPrice,
} = useProductDetailVariants(product, displayCurrency)

const {
  selectedMediaId,
  productGalleryItems,
  productMediaSlots,
  productMediaSlotsOverflowing,
  previewMedia,
  primaryMediaThumbnail,
  selectMedia,
  selectPreviousMedia,
  selectNextMedia,
} = useProductDetailMedia({
  product,
  selectedVariantId,
  metaTitle,
})

const {
  maxProductQuantity,
  selectedQuantity,
  setSelectedQuantity,
  decreaseSelectedQuantity,
  increaseSelectedQuantity,
  canAddToCart,
  canBuyNow,
  productBuyNowUnavailableLabel,
  selectedProductPaymentMethod,
  productPaymentOptions,
  paymentMethodsLoading,
  paymentMethodsError,
  selectProductPaymentMethod,
  stripeExpressCheckoutPublishableKey,
  stripeExpressCheckoutError,
  isStripeExpressCheckoutProcessing,
  stripeExpressCheckoutElementRef,
  stripeExpressCheckoutAmount,
  stripeExpressCheckoutLineItems,
  stripeExpressCheckoutAllowedShippingCountries,
  shouldPrepareStripeExpressCheckout,
  addSelectedToCart,
  checkoutSelectedWithPayment,
  handleStripeExpressCheckoutAvailability,
  handleStripeExpressCheckoutShippingAddressChange,
  handleStripeExpressCheckoutShippingRateChange,
  handleStripeExpressCheckoutConfirm,
  handleStripeExpressCheckoutError,
  cartCurrency,
} = useProductDetailPurchase({
  product,
  shopProduct,
  selectedVariant,
  selectedVariantWeight,
  selectedCartTitle,
  effectivePriceMinor,
  effectivePrice,
  currentCurrency,
  selectedAvailability,
  primaryMediaThumbnail,
  selectedOptions,
  customOptionsValid,
})

const {
  specGroups,
  productBreadcrumbItems,
} = useProductDetailPresentation({ product })

const spokeRepairKitModels = computed(() => (
  [...(product.value?.spoke_repair_kit_models || [])]
    .sort((left, right) => (
      Number(left.sort_order || 0) - Number(right.sort_order || 0)
        || String(left.brand_name || '').localeCompare(String(right.brand_name || ''))
        || String(left.wheelset_model_name || '').localeCompare(String(right.wheelset_model_name || ''))
    ))
))

const wheelsetSpokeSpecsLink = (model: {
  brand_slug: string
  wheelset_model_slug: string
}) => {
  const query = `?model=${encodeURIComponent(model.wheelset_model_slug)}`
  return `${localePath('/tools/brand-wheelset-spoke-specs')}${query}#wheelset-${model.brand_slug}-${model.wheelset_model_slug}`
}

const isMadeToOrder = computed(() => Boolean(
  isMadeToOrderFulfillment(shopProduct.value?.fulfillmentMode)
    || isMadeToOrderFulfillment(product.value?.fulfillment_mode)
    || selectedAvailability.value === 'made_to_order',
))

const productTypeBadgeLabel = computed(() => (
  product.value?.product_type === 'wheelset'
    ? product.value.product_category?.name || ''
    : product.value?.product_specification_template?.name || ''
))

useProductDetailSeo({
  product,
  slug,
  productImages,
  activeVariants,
  selectedVariant,
  selectedAvailability,
  currentDisplayPrice,
  variantOptionDefinitions,
  variantLabel,
  displayCurrency,
  breadcrumbItems: productBreadcrumbItems,
})

useProductDetailTracking({
  product,
  formattedPrice,
  primaryMediaThumbnail,
})
</script>

<style scoped>
.product-page {
  --product-control-pill-height: 2.125rem;
  --product-control-pill-radius: 999px;
  display: flex;
  flex-direction: column;
  gap: 2.5rem;
  color: var(--tz-text-primary);
  padding: 2rem 1rem 4rem;
}

.product-breadcrumb {
  overflow-x: auto;
}

.product-breadcrumb__list {
  display: flex;
  min-width: max-content;
  align-items: center;
  gap: 0.45rem;
  margin: 0;
  padding: 0;
  list-style: none;
  color: var(--tz-text-secondary);
  font-size: 14px;
}

.product-breadcrumb__item {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  white-space: nowrap;
}

.product-breadcrumb__separator {
  color: var(--tz-text-muted);
}

.product-breadcrumb__link {
  color: inherit;
  text-decoration: none;
}

.product-breadcrumb__link:hover,
.product-breadcrumb__link:focus-visible {
  color: var(--tz-site-accent);
}

.product-breadcrumb__current {
  color: var(--tz-text-primary);
  font-weight: 700;
}

.product-page--pending,
.product-page--error {
  padding: 4rem 1rem;
  color: var(--tz-text-secondary);
  text-align: center;
  font-size: 1.1rem;
}

.product-hero {
  display: grid;
  gap: 2rem;
  align-items: start;
}

.product-hero > * {
  min-width: 0;
}

@media (min-width: 900px) {
  .product-hero {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: clamp(2rem, 4vw, 4rem);
  }
}

.product-summary {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  min-width: 0;
  width: 100%;
}

.product-title {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.6rem, 2vw + 0.9rem, 2.4rem);
  font-weight: 600;
}

.product-description {
  color: var(--tz-text-secondary);
  line-height: 1.65;
}

.product-description :deep(p) {
  margin-bottom: 0.5rem;
}

.product-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  color: var(--tz-text-secondary);
  font-size: 1rem;
}

.product-price {
  color: #059669;
  font-weight: 600;
  font-size: 1.15rem;
}

.product-specification-template-pill {
  display: inline-flex;
  height: var(--product-control-pill-height);
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  border: 1px solid var(--tz-border-subtle);
  border-radius: var(--product-control-pill-radius);
  background: var(--tz-surface-subtle);
  color: var(--tz-text-secondary);
  font-size: 0.88rem;
  font-weight: 700;
  line-height: 1;
  padding: 0 0.72rem;
  white-space: nowrap;
}

.product-fulfillment-notice {
  display: grid;
  gap: 0.5rem;
  border: 1px solid rgb(245 158 11 / 0.35);
  border-left: 3px solid #f59e0b;
  border-radius: 0.55rem;
  background: rgb(245 158 11 / 0.08);
  padding: 0.9rem 1rem;
  color: var(--tz-text-secondary);
  font-size: 14px;
  line-height: 1.6;
}

.product-fulfillment-notice p,
.product-signature-note {
  margin: 0;
}

.product-fulfillment-notice__heading,
.product-signature-note {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
}

.product-fulfillment-notice__heading {
  color: var(--tz-text-primary);
}

.product-signature-note {
  color: var(--tz-text-muted);
  font-size: 14px;
  line-height: 1.5;
}

.product-spoke-repair-kit-coverage {
  display: grid;
  gap: 1.1rem;
  padding: clamp(1.1rem, 2vw, 1.6rem);
  border: 1px solid var(--tz-border-subtle);
  border-radius: 1rem;
  background: var(--tz-surface-subtle);
}

.product-spoke-repair-kit-coverage__header {
  display: grid;
  gap: 0.45rem;
}

.product-spoke-repair-kit-coverage__header p {
  margin: 0;
  color: var(--tz-text-secondary);
  font-size: 0.9rem;
  line-height: 1.6;
}

.product-spoke-repair-kit-coverage__eyebrow {
  color: var(--tz-site-accent) !important;
  font-size: 14px !important;
  font-weight: 800;
  letter-spacing: 0.16em;
  text-transform: uppercase;
}

.product-spoke-repair-kit-coverage__header h2 {
  margin: 0;
  color: var(--tz-text-primary);
  font-size: clamp(1.1rem, 1.2vw + 0.8rem, 1.45rem);
}

.product-spoke-repair-kit-coverage__list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.7rem;
  margin: 0;
  padding: 0;
  list-style: none;
}

.product-spoke-repair-kit-coverage__item {
  display: flex;
  min-width: 0;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
  padding: 0.8rem 0.9rem;
  border: 1px solid var(--tz-border-subtle);
  border-radius: 0.75rem;
  background: var(--tz-card-surface);
}

.product-spoke-repair-kit-coverage__model {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.35rem 0.55rem;
}

.product-spoke-repair-kit-coverage__brand {
  width: 100%;
  color: var(--tz-text-muted);
  font-size: 14px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.product-spoke-repair-kit-coverage__model strong {
  min-width: 0;
  overflow-wrap: anywhere;
  color: var(--tz-text-primary);
  font-size: 0.9rem;
}

.product-spoke-repair-kit-coverage__status {
  display: inline-flex;
  align-items: center;
  padding: 0.18rem 0.45rem;
  border-radius: 999px;
  background: rgb(5 150 105 / 0.1);
  color: #047857;
  font-size: 14px;
  font-weight: 800;
  line-height: 1.2;
  white-space: nowrap;
}

.product-spoke-repair-kit-coverage__status.is-legacy {
  background: rgb(100 116 139 / 0.12);
  color: var(--tz-text-secondary);
}

.product-spoke-repair-kit-coverage__link {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 0.25rem;
  color: var(--tz-site-accent);
  font-size: 14px;
  font-weight: 800;
  text-decoration: none;
  white-space: nowrap;
}

.product-spoke-repair-kit-coverage__link:hover,
.product-spoke-repair-kit-coverage__link:focus-visible {
  text-decoration: underline;
  text-underline-offset: 0.2em;
}

@media (max-width: 767px) {
  .product-page {
    padding-inline: 1rem;
  }

  .product-spoke-repair-kit-coverage__list {
    grid-template-columns: 1fr;
  }

  .product-spoke-repair-kit-coverage__item {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>

<template>
  <section class="account-tab-panel">
    <div class="tab-head">
      <div>
        <p>{{ t('accountSidebar.addresses.eyebrow', 'Shipping details') }}</p>
        <h3>{{ t('accountSidebar.addresses.title', 'Address') }}</h3>
      </div>
    </div>

    <div class="address-boundary">
      <Icon name="lucide:info" />
      <p>
        {{ t('accountSidebar.addresses.boundary', 'This edits the current checkout shipping address. A persistent account address book should connect to one backend source later.') }}
      </p>
    </div>

    <form class="address-form" @submit.prevent="saveAddress">
      <label>
        <span>{{ t('accountSidebar.addresses.fields.name', 'Name') }}</span>
        <input v-model.trim="form.name" autocomplete="name" />
      </label>
      <label>
        <span>{{ t('accountSidebar.addresses.fields.phone', 'Phone') }}</span>
        <input v-model.trim="form.phone" autocomplete="tel" />
      </label>
      <label class="address-form__wide">
        <span>{{ t('accountSidebar.addresses.fields.address', 'Address') }}</span>
        <input v-model.trim="form.address" autocomplete="street-address" />
      </label>
      <label>
        <span>{{ t('accountSidebar.addresses.fields.city', 'City') }}</span>
        <input v-model.trim="form.city" autocomplete="address-level2" />
      </label>
      <label>
        <span>{{ t('accountSidebar.addresses.fields.state', 'State / province') }}</span>
        <select
          v-if="selectedCheckoutStateProvinceOptions.length"
          v-model="form.state"
          autocomplete="address-level1"
          @change="normalizeSelectedCheckoutStateProvince"
        >
          <option value="">{{ t('accountSidebar.addresses.fields.selectStateProvince', 'Select state / province') }}</option>
          <option v-for="region in selectedCheckoutStateProvinceOptions" :key="region.code" :value="region.code">
            {{ region.name }} ({{ region.code }})
          </option>
        </select>
        <input
          v-else
          autocomplete="address-level1"
          disabled
          :placeholder="form.country
            ? t('accountSidebar.addresses.fields.selectStateProvince', 'Select state / province')
            : t('accountSidebar.addresses.fields.selectCountryFirst', 'Select country first')"
        />
      </label>
      <label>
        <span>{{ t('accountSidebar.addresses.fields.zip', 'Postal code') }}</span>
        <input v-model.trim="form.zip" autocomplete="postal-code" />
      </label>
      <label>
        <span>{{ t('accountSidebar.addresses.fields.country', 'Country') }}</span>
        <select v-model="form.country" autocomplete="country-name" @change="clearCheckoutStateProvinceAfterCountryChange">
          <option value="">{{ t('accountSidebar.addresses.fields.selectCountry', 'Select country') }}</option>
          <option v-for="country in COUNTRIES" :key="country.code" :value="country.code">
            {{ getCountryName(country.code, String(locale || 'en')) }} ({{ country.code }})
          </option>
        </select>
      </label>

      <div class="address-form__actions">
        <button type="submit">
          {{ t('accountSidebar.addresses.saveToCheckout', 'Use for checkout') }}
        </button>
      </div>
    </form>

    <p v-if="savedMessage" class="account-toast">
      {{ savedMessage }}
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from '#imports'
import { COUNTRIES, getCountryName } from '~/data/countries'
import {
  getCheckoutStateProvinceOptions,
  normalizeCheckoutStateProvinceCode,
} from '~/data/checkoutStateProvinceCatalog'
import { useAuth } from '~/composables/useAuth'
import { useCart, type ShippingAddress } from '~/composables/useCart'

const { t, locale } = useI18n()
const auth = useAuth()
const { shippingAddress, setShippingAddress } = useCart()

const emptyAddress = (): ShippingAddress => ({
  name: '',
  phone: '',
  address: '',
  city: '',
  state: '',
  zip: '',
  country: '',
})

const form = reactive<ShippingAddress>(emptyAddress())
const savedMessage = ref('')
const selectedCheckoutStateProvinceOptions = computed(() => getCheckoutStateProvinceOptions(form.country))

const resolveCheckoutCountryCodeFromSavedAddressValue = (countryValue: string): string => {
  const trimmedCountryValue = countryValue.trim()
  const uppercaseCountryValue = trimmedCountryValue.toUpperCase()
  const matchingCountry = COUNTRIES.find(country => (
    country.code.toUpperCase() === uppercaseCountryValue ||
    country.name.toLowerCase() === trimmedCountryValue.toLowerCase() ||
    country.nameZh === trimmedCountryValue
  ))
  return matchingCountry?.code || ''
}

const fillForm = (source: Partial<ShippingAddress> | null | undefined) => {
  const profile = auth.user.value?.profile || {}
  const sourceCountry = String(source?.country || profile.country || '')
  const countryCode = resolveCheckoutCountryCodeFromSavedAddressValue(sourceCountry)
  form.name = source?.name || profile.fullName || ''
  form.phone = source?.phone || profile.phone || ''
  form.address = source?.address || ''
  form.city = source?.city || ''
  form.state = normalizeCheckoutStateProvinceCode(countryCode, source?.state || '')
  form.zip = source?.zip || ''
  form.country = countryCode
}

const clearCheckoutStateProvinceAfterCountryChange = (): void => {
  form.state = ''
}

const normalizeSelectedCheckoutStateProvince = (): void => {
  form.state = normalizeCheckoutStateProvinceCode(form.country, form.state)
}

const flashSaved = () => {
  savedMessage.value = t('accountSidebar.addresses.saved', 'Checkout shipping address updated')
  if (typeof window === 'undefined') return
  window.setTimeout(() => {
    savedMessage.value = ''
  }, 2200)
}

const saveAddress = () => {
  setShippingAddress({ ...form })
  flashSaved()
}

watch(
  () => shippingAddress.value,
  (address) => fillForm(address),
  { immediate: true },
)
</script>

<style scoped>
.account-tab-panel {
  display: flex;
  min-height: 0;
  flex-direction: column;
  gap: 0.85rem;
}

.tab-head p,
.tab-head h3 {
  margin: 0;
}

.tab-head p {
  color: rgba(5, 150, 105, 0.9);
  font-size: var(--tz-type-micro-label);
  font-weight: 800;
  letter-spacing: 0.15em;
  text-transform: uppercase;
}

.tab-head h3 {
  margin-top: 0.18rem;
  color: #ffffff;
  font-size: 1.05rem;
  font-weight: 850;
}

.address-boundary {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.6rem;
  border-radius: 1rem;
  background: rgba(5, 150, 105, 0.1);
  padding: 0.75rem;
}

.address-boundary :deep(svg) {
  width: 1rem;
  height: 1rem;
  color: #059669;
  margin-top: 0.1rem;
}

.address-boundary p {
  margin: 0;
  color: rgba(232, 232, 232, 0.8);
  font-size: var(--tz-type-micro-label);
  line-height: 1.45;
}

.address-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.72rem;
}

.address-form label {
  min-width: 0;
}

.address-form span {
  display: block;
  margin-bottom: 0.32rem;
  color: rgba(232, 232, 232, 0.78);
  font-size: var(--tz-type-micro-label);
  font-weight: 750;
}

.address-form input,
.address-form select {
  width: 100%;
  min-height: 2.35rem;
  border: 1px solid rgba(255, 255, 255, 0.13);
  border-radius: 0.8rem;
  background: rgba(255, 255, 255, 0.065);
  color: #ffffff;
  outline: none;
  padding: 0 0.72rem;
  font-size: 14px;
}

.address-form input:focus,
.address-form select:focus {
  border-color: rgba(5, 150, 105, 0.7);
  box-shadow: 0 0 0 3px rgba(5, 150, 105, 0.12);
}

.address-form__wide,
.address-form__actions {
  grid-column: 1 / -1;
}

.address-form__actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.65rem;
  margin-top: 0.2rem;
}

.address-form__actions button {
  min-height: var(--tz-pill-button-min-height);
  border-radius: 999px;
  background: var(--tz-action-primary);
  color: var(--tz-action-primary-foreground);
  font-size: 14px;
  font-weight: 900;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  line-height: var(--tz-pill-button-line-height);
  padding-block: var(--tz-pill-button-padding-block);
}

.address-form__actions .address-form__ghost {
  border: 1px solid rgba(255, 255, 255, 0.16);
  background: rgba(255, 255, 255, 0.07);
  color: #ffffff;
}

.account-toast {
  margin: 0;
  border-radius: 999px;
  background: rgba(5, 150, 105, 0.12);
  color: #e7ffd1;
  padding: 0.6rem 0.8rem;
  text-align: center;
  font-size: 14px;
  font-weight: 800;
}

@media (max-width: 520px) {
  .address-form {
    grid-template-columns: 1fr;
  }

  .address-form__actions {
    grid-template-columns: 1fr;
  }
}
</style>


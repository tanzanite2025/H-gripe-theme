import { validateProductDeclarationIdentifiers } from '@/modules/product/productRequiredMerchantManufacturerAndOptionalStandardIdentifierValidation'
import { computed, reactive, ref } from 'vue'
import { getProductEditorProductTypeFormAdapter, getProductEditorProductTypeFormResetFields } from '@/modules/product/productEditorProductTypeFormAdapterRegistry'
import { toast } from 'vue-sonner'
import productApi from '@/api/products'
import { useProductMediaManager } from '@/composables/product/useProductMediaManager'
import { useProductEditorRequiredSystemCategories } from '@/composables/product/useProductEditorRequiredSystemCategories'
import { buildProductMediaFormValues } from '@/lib/productMedia'
import axios from '@/utils/axios'
import type { ProductFormRecord } from '@/modules/product/productEditorTypes'

type ProductEditorMode = 'create' | 'edit'

interface ProductEditorCallbackResult {
  keepDialogOpen?: boolean
}

export const useProductEditor = (options: Record<string, any> = {}) => {
  const refreshProducts = options.refreshProducts || (() => Promise.resolve())
  const resolveDefaultLocale = () => options.defaultLocale?.value || options.defaultLocale || ''
  const afterProductLoaded = options.afterProductLoaded as (
    product: any | null,
    mode: ProductEditorMode,
  ) => Promise<void> | void
  const afterProductSaved = options.afterProductSaved as (
    product: any,
    mode: ProductEditorMode,
  ) => Promise<ProductEditorCallbackResult | void> | ProductEditorCallbackResult | void
  const defaultPrimaryCurrency = 'USD'
  const minorUnitsForCurrency = (value: any): number => {
    const code = normalizeCurrencyCode(value)
    if (['BHD', 'IQD', 'JOD', 'KWD', 'LYD', 'OMR', 'TND'].includes(code)) return 3
    if (['BIF', 'CLP', 'DJF', 'GNF', 'JPY', 'KMF', 'KRW', 'MGA', 'PYG', 'RWF', 'UGX', 'VND', 'VUV', 'XAF', 'XOF', 'XPF'].includes(code)) return 0
    return 2
  }
  const majorFromMinor = (value: any, currency: any): string => {
    const minor = Number(value)
    if (!Number.isFinite(minor)) return ''
    const units = minorUnitsForCurrency(currency)
    return (minor / (10 ** units)).toFixed(units)
  }
  const minorFromMajor = (value: any, currency: any): number => {
    const major = Number(value)
    return Number.isFinite(major) ? Math.round(major * (10 ** minorUnitsForCurrency(currency))) : 0
  }
  const normalizeCurrencyCode = (value: any) => String(value || '').trim().toUpperCase()
  const validCurrencyCodeOrDefault = (value: any) => {
    const code = normalizeCurrencyCode(value)
    return /^[A-Z]{3}$/.test(code) ? code : defaultPrimaryCurrency
  }

  const {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    loadRequiredProductSystemCategory,
    getProductSystemCategoryDisplayPath,
  } = useProductEditorRequiredSystemCategories()
  const primaryCurrency = ref(defaultPrimaryCurrency)
  const currencyPolicyLoaded = ref(false)
  const dialogVisible = ref(false)
  const dialogMode = ref<'create' | 'edit'>('create')
  const submitting = ref(false)
  const productEditorSuccessfulSaveRevision = ref(0)
  const formErrors = reactive<Record<string, string>>({})

  const productForm = reactive<ProductFormRecord>({
    id: null,
    product_type: '',
    parent_id: null,
    product_category_id: null,
    brand_id: null,
    after_sales_template_id: null,
    packaging_template_id: null,
    customs_classification_profile_id: null,
    hs_code: '',
    cn_code: '',
    country_of_origin: '',
    customs_description: '',
    merchant_product_identifier: '',
    manufacturer_product_identifier: '',
    standard_product_identifier: '',
    name: '',
    slug: '',
    description: '',
    short_description: '',
    currency: primaryCurrency.value,
    status: 'active',
    locale: resolveDefaultLocale(),
    featured: false,
    variants: [],
    media: []
  })
  const initialProductTypeFormFields = getProductEditorProductTypeFormResetFields('')
  Object.assign(productForm, initialProductTypeFormFields)
  let activeProductTypeFormFieldKeys = new Set(Object.keys(initialProductTypeFormFields))

  const clearFormErrors = () => Object.keys(formErrors).forEach((key) => delete formErrors[key])
  const clearFieldError = (field: string) => { delete formErrors[field] }

  const addProductTypeFormFields = (fields: Record<string, any>) => {
    Object.assign(productForm, fields)
    Object.keys(fields).forEach((field) => activeProductTypeFormFieldKeys.add(field))
  }

  const {
    uploadingMedia,
    mediaTypeLabel,
    mediaRoleOptions,
    addMediaUrl,
    handleMediaUpload,
    setPrimaryMedia,
    moveMedia,
    removeMedia,
    normalizeFormMedia
  } = useProductMediaManager(productForm, { clearFieldError })

  const defaultVariantIndex = computed(() => {
    const index = productForm.variants.findIndex((variant: any) => variant.is_default)
    return index >= 0 ? index : 0
  })
  const productCategorySelectValue = computed(() => productForm.product_category_id == null ? '__none__' : String(productForm.product_category_id))
  const brandSelectValue = computed(() => productForm.brand_id == null ? '__none__' : String(productForm.brand_id))
  const afterSalesTemplateSelectValue = computed(() => productForm.after_sales_template_id == null ? '__none__' : String(productForm.after_sales_template_id))
  const packagingTemplateSelectValue = computed(() => productForm.packaging_template_id == null ? '__none__' : String(productForm.packaging_template_id))
  const setProductBrand = (value: string) => {
    productForm.brand_id = value === '__none__' ? null : Number(value)
    clearFieldError('brand_id')
  }
  const setProductCategory = (value: string) => {
    if (getProductEditorProductTypeFormAdapter(productForm.product_type)?.resolveRequiredSystemCategory) return
    productForm.product_category_id = value === '__none__' ? null : Number(value)
    clearFieldError('product_category_id')
  }
  const setProductInformationTemplate = (field: string, value: string) => {
    productForm[field] = value === '__none__' ? null : Number(value)
    clearFieldError(field)
  }
  const applyCustomsClassification = (profile: Record<string, any>) => {
    productForm.customs_classification_profile_id = profile?.id ? Number(profile.id) : null
    productForm.hs_code = String(profile?.hs_code || '')
    productForm.cn_code = String(profile?.cn_code || '')
    productForm.country_of_origin = String(profile?.country_of_origin || '').toUpperCase()
    productForm.customs_description = String(profile?.customs_description || '')
    ;['hs_code', 'cn_code', 'country_of_origin', 'customs_description'].forEach(clearFieldError)
  }
  const clearCustomsClassification = () => {
    productForm.customs_classification_profile_id = null
  }
  const primaryPriceCurrency = () => validCurrencyCodeOrDefault(primaryCurrency.value)

  const fetchPrimaryPricingCurrency = async (force = false) => {
    if (!force && currencyPolicyLoaded.value) return primaryPriceCurrency()
    try {
      const response = await axios.get('/api/admin/settings/currency-policy')
      primaryCurrency.value = validCurrencyCodeOrDefault(response.data?.policy?.primary_currency)
      currencyPolicyLoaded.value = true
    } catch (error) {
      console.error('Failed to fetch primary pricing currency:', error)
      primaryCurrency.value = defaultPrimaryCurrency
    }
    return primaryPriceCurrency()
  }

  const createEmptyVariant = (
    overrides: Record<string, any> = {},
    productType = productForm.product_type,
  ) => ({
    manufacturer_product_identifier: '', standard_product_identifier: '',
    shipping_template_ids: [],
    ...(getProductEditorProductTypeFormAdapter(productType)?.createEmptyProductVariantFormFields?.() || {}),
    id: null,
    sku: '',
    title: '',
    currency: primaryPriceCurrency(),
    price: '0.00',
    stock: 0,
    weight_grams: 0,
    is_default: false,
    is_active: true,
    sort_order: productForm.variants.length * 10,
    ...overrides
  })

  const getRequiredProductCategoryMismatchMessage = async (
    productType: string,
    productCategoryId: number | string | null | undefined,
    mode: 'edit' | 'submit',
  ): Promise<string> => {
    const adapter = getProductEditorProductTypeFormAdapter(productType)
    if (!adapter?.resolveRequiredSystemCategory) return ''
    const category = await loadRequiredProductSystemCategory(productType)
    if (!category || Number(productCategoryId) === category.id) return ''
    return adapter.getSystemCategoryMismatchMessage?.(mode, getProductSystemCategoryDisplayPath(productType)) || ''
  }

  const buildVariantFormValues = (product: any) => {
    const variants = (product.variants || []).map((variant: any, index: number) => createEmptyVariant({
      ...(getProductEditorProductTypeFormAdapter(product.product_type)?.createProductVariantFormFieldsFromProduct?.(variant) || {}),
      manufacturer_product_identifier: String(variant.manufacturer_product_identifier || ''),
      standard_product_identifier: String(variant.standard_product_identifier || ''),
      id: variant.id || null,
      shipping_template_ids: Array.isArray(variant.shipping_template_ids) ? [...variant.shipping_template_ids] : [],
      sku: variant.sku || '',
      title: variant.title || '',
      currency: validCurrencyCodeOrDefault(variant.currency || product.currency),
      price_minor: Number.isFinite(Number(variant.price_minor)) ? Number(variant.price_minor) : 0,
      price: majorFromMinor(Number.isFinite(Number(variant.price_minor)) ? Number(variant.price_minor) : 0, variant.currency || product.currency),
      stock: Number(variant.stock || 0),
      weight_grams: variant.weight_grams ?? variant.weight ?? 0,
      is_default: Boolean(variant.is_default),
      is_active: variant.is_active !== false,
      sort_order: variant.sort_order ?? index * 10
    }, product.product_type))
    if (variants.length === 0) variants.push(createEmptyVariant({ is_default: true }, product.product_type))
    if (!variants.some((variant: any) => variant.is_default)) variants[0].is_default = true
    return variants
  }

  const addVariant = () => {
    const restrictionMessage = getProductEditorProductTypeFormAdapter(productForm.product_type)?.getAddProductVariantRestriction?.(productForm)
    if (restrictionMessage) { toast.warning(restrictionMessage); return }
    productForm.variants.push(createEmptyVariant({ is_default: productForm.variants.length === 0 }))
    clearFieldError('variants')
  }

  const removeVariant = (index: number) => {
    const restrictionMessage = getProductEditorProductTypeFormAdapter(productForm.product_type)?.getRemoveProductVariantRestriction?.(productForm.variants[index])
    if (restrictionMessage) { toast.warning(restrictionMessage); return }
    if (productForm.variants.length <= 1) {
      toast.warning('至少保留一个变体')
      return
    }
    const wasDefault = productForm.variants[index]?.is_default
    productForm.variants.splice(index, 1)
    if (wasDefault) setDefaultVariant(0)
  }

  const setDefaultVariant = (index: number) => {
    productForm.variants.forEach((variant: any, currentIndex: number) => { variant.is_default = currentIndex === index })
  }

  const ensureDefaultVariantIsEnabled = () => {
    if (!productForm.variants.length) return
    const currentDefaultIndex = productForm.variants.findIndex((variant: any) => variant.is_default)
    if (productForm.status === 'inactive' && currentDefaultIndex >= 0) return
    const activeDefaultIndex = productForm.variants.findIndex((variant: any) => variant.is_default && variant.is_active !== false)
    if (activeDefaultIndex >= 0) return
    const firstActiveIndex = productForm.variants.findIndex((variant: any) => variant.is_active !== false)
    setDefaultVariant(firstActiveIndex >= 0 ? firstActiveIndex : 0)
  }

  const setVariantActive = (index: number, isActive: boolean) => {
    const variant = productForm.variants[index]
    if (!variant) return
    variant.is_active = Boolean(isActive)
    ensureDefaultVariantIsEnabled()
    clearFieldError('variants')
  }

  const normalizeFormVariants = () => {
    if (!productForm.variants.length) return []
    ensureDefaultVariantIsEnabled()
    if (!productForm.variants.some((variant: any) => variant.is_default)) productForm.variants[0].is_default = true
    return productForm.variants.map((variant: any, index: number) => ({
        ...(getProductEditorProductTypeFormAdapter(productForm.product_type)?.normalizeProductVariantFormFieldsForSubmission?.(variant) || {}),
        id: variant.id || undefined,
        shipping_template_ids: Array.from(new Set((Array.isArray(variant.shipping_template_ids) ? variant.shipping_template_ids : []).map((value: any) => Number(value)).filter((value: number) => Number.isInteger(value) && value > 0))),
        sku: String(variant.sku || '').trim(),
        title: String(variant.title || '').trim(),
        currency: validCurrencyCodeOrDefault(variant.currency || productForm.currency),
        price: String(variant.price ?? ''),
        price_minor: minorFromMajor(variant.price, variant.currency || productForm.currency),
        stock: Number(variant.stock || 0),
        weight_grams: Number(variant.weight_grams || 0),
        is_default: Boolean(variant.is_default),
        is_active: variant.is_active !== false,
        sort_order: Number(variant.sort_order ?? index * 10)
      }))
  }

  const buildProductTypeSpecificationsPayload = () => ({
    product_type: productForm.product_type || undefined,
    ...(getProductEditorProductTypeFormAdapter(productForm.product_type)?.normalizeProductFormFieldsForSubmission?.(productForm) || {}),
  })

  const buildProductBaseInformationPayload = () => ({
    id: productForm.id,
    product_category_id: productForm.product_category_id,
    brand_id: productForm.brand_id,
    name: productForm.name.trim(),
    slug: productForm.slug.trim(),
    description: productForm.description,
    short_description: productForm.short_description,
    currency: validCurrencyCodeOrDefault(productForm.currency),
    locale: productForm.locale,
  })

  const buildProductCustomsInformationPayload = () => ({
    customs_classification_profile_id: productForm.customs_classification_profile_id || null,
    hs_code: String(productForm.hs_code || '').trim(),
    cn_code: String(productForm.cn_code || '').trim(),
    country_of_origin: String(productForm.country_of_origin || '').trim().toUpperCase(),
    customs_description: String(productForm.customs_description || '').trim(),
    merchant_product_identifier: String(productForm.merchant_product_identifier || '').trim(),
    manufacturer_product_identifier: String(productForm.manufacturer_product_identifier || '').trim(),
    standard_product_identifier: String(productForm.standard_product_identifier || '').trim(),
  })

  const buildProductPublishingConfigurationPayload = () => ({
    after_sales_template_id: productForm.after_sales_template_id,
    packaging_template_id: productForm.packaging_template_id,
    status: productForm.status,
    featured: productForm.featured,
  })

  const buildProductSalesVariantsPayload = () => {
    const variants = normalizeFormVariants()
    const savedVariants = getProductEditorProductTypeFormAdapter(productForm.product_type)
      ?.filterProductVariantsForSubmission?.(productForm, variants) || variants
    return {
      variants: savedVariants,
    }
  }

  const buildProductMediaPayload = () => ({
    media: normalizeFormMedia(),
  })

  const buildProductPayload = () => ({
    ...buildProductTypeSpecificationsPayload(),
    ...buildProductBaseInformationPayload(),
    ...buildProductCustomsInformationPayload(),
    ...buildProductSalesVariantsPayload(),
    ...buildProductMediaPayload(),
    ...buildProductPublishingConfigurationPayload(),
  })

  const validateForm = (payload: any) => {
    clearFormErrors()
    const productTypeAdapter = getProductEditorProductTypeFormAdapter(payload.product_type)
    Object.assign(formErrors, validateProductDeclarationIdentifiers(
      payload,
      productTypeAdapter?.getProductDeclarationIdentifierValidationRules?.(payload),
    ))
    Object.assign(formErrors, productTypeAdapter?.validateProductSubmission?.(payload) || {})
    if (!payload.name) formErrors.name = '请输入商品名称'
    if (!payload.slug) formErrors.slug = '请输入 URL slug'
    if (!payload.locale) formErrors.locale = '请选择语言'
    if (!/^[A-Z]{3}$/.test(payload.currency)) formErrors.currency = '请选择商品主基准币种'
    if (payload.hs_code && !/^\d{6}$/.test(payload.hs_code)) formErrors.hs_code = 'HS Code 必须是 6 位数字'
    if (payload.cn_code && !/^\d{8}$/.test(payload.cn_code)) formErrors.cn_code = 'CN Code 必须是 8 位数字'
    if (payload.country_of_origin && !/^[A-Z]{2}$/.test(payload.country_of_origin)) formErrors.country_of_origin = '请输入 2 位国家代码，例如 CN'
    if (payload.customs_description.length > 255) formErrors.customs_description = '英文报关品名不能超过 255 个字符'
    const allowEmptyVariantList = payload.status === 'inactive' && Boolean(productTypeAdapter?.allowsEmptyVariantList?.(payload))
    const allowIncompleteVariantDraft = payload.status === 'inactive' && Boolean(productTypeAdapter?.allowsIncompleteVariantDraft?.(payload))
    if (!payload.variants.length && !allowEmptyVariantList) formErrors.variants = '请至少添加一个 SKU 变体'
    else if (payload.variants.some((variant: any) => !variant.sku)) formErrors.variants = '每个变体都必须填写 SKU'
    else if (new Set(payload.variants.map((variant: any) => variant.sku.toLowerCase())).size !== payload.variants.length) formErrors.variants = '变体 SKU 不能重复'
    else if (!allowIncompleteVariantDraft && payload.variants.some((variant: any) => Number(variant.price) <= 0)) formErrors.variants = '每个变体价格必须大于 0'
    else if (payload.variants.some((variant: any) => Number(variant.stock) < 0)) formErrors.variants = '变体库存不能为负数'
    else if (payload.status !== 'inactive' && payload.variants.length > 0 && !payload.variants.some((variant: any) => variant.is_active !== false)) formErrors.variants = '请至少启用一个 SKU 变体'
    if (productForm.media.some((item: any) => !String(item.url || '').trim())) formErrors.media = '媒体条目必须填写 URL，空条目请删除'
    else if (payload.media.filter((item: any) => item.media_type === 'image' && item.is_primary).length > 1) formErrors.media = '商品主图只能设置一张'
    if (Object.keys(formErrors).length > 0) {
      toast.error('请检查商品表单中的必填项')
      return false
    }
    return true
  }

  const resetForm = (productType = '') => {
    const productTypeFields = getProductEditorProductTypeFormResetFields(productType)
    activeProductTypeFormFieldKeys.forEach((field) => { delete productForm[field] })
    Object.assign(productForm, {
      id: null,
      product_type: productType,
      parent_id: null,
      product_category_id: null,
      brand_id: null,
      after_sales_template_id: null,
      packaging_template_id: null,
      customs_classification_profile_id: null,
      hs_code: '',
      cn_code: '',
      country_of_origin: '',
      customs_description: '',
      merchant_product_identifier: '',
      manufacturer_product_identifier: '',
      standard_product_identifier: '',
      name: '',
      slug: '',
      description: '',
      short_description: '',
      currency: primaryPriceCurrency(),
      status: 'active',
      locale: resolveDefaultLocale(),
      featured: false,
      variants: [],
      media: []
    })
    Object.assign(productForm, productTypeFields)
    activeProductTypeFormFieldKeys = new Set(Object.keys(productTypeFields))
    productForm.variants = [createEmptyVariant({ is_default: true })]
    clearFormErrors()
  }

  const notifyProductLoaded = async (product: any | null, mode: ProductEditorMode) => {
    if (!afterProductLoaded) return
    try {
      await afterProductLoaded(product, mode)
    } catch (error) {
      console.error('Failed to load independent product add-on data:', error)
    }
  }

  const notifyProductSaved = async (product: any, mode: ProductEditorMode): Promise<ProductEditorCallbackResult> => {
    if (!afterProductSaved) return {}
    try {
      return (await afterProductSaved(product, mode)) || {}
    } catch (error) {
      // Product persistence has already succeeded. Keep the dialog open so an
      // independent add-on failure can be retried without submitting again.
      console.error('Failed to save independent product add-on data:', error)
      return { keepDialogOpen: true }
    }
  }

  const showCreateDialog = async (productType = '') => {
    const productTypeAdapter = getProductEditorProductTypeFormAdapter(productType)
    let productCategoryId: number | null = null
    try {
      productCategoryId = (await loadRequiredProductSystemCategory(productType))?.id ?? null
    } catch (error) {
      toast.error(error instanceof Error ? error.message : productTypeAdapter?.systemCategoryLoadErrorMessage || '读取商品系统分类失败，请重试')
      return
    }
    await fetchPrimaryPricingCurrency()
    dialogMode.value = 'create'
    resetForm(productType)
    productForm.product_type = productType
    productForm.product_category_id = productCategoryId
    productForm.status = productTypeAdapter?.initialProductStatus || 'active'
    const initialVariantCount = productTypeAdapter?.initialProductVariantCount ?? 1
    productForm.variants = Array.from({ length: initialVariantCount }, (_, index) => (
      createEmptyVariant({ is_default: index === 0 }, productType)
    ))
    addProductTypeFormFields(productTypeAdapter?.createEmptyProductFormFields?.() || {})
    await notifyProductLoaded(null, 'create')
    dialogVisible.value = true
  }

  const showEditDialog = async (product: any) => {
    dialogMode.value = 'edit'
    let detail = product
    try {
      await fetchPrimaryPricingCurrency()
      detail = await productApi.get(product.id)
      const categoryMismatch = await getRequiredProductCategoryMismatchMessage(
        detail.product_type || '',
        detail.product_category_id,
        'edit',
      )
      if (categoryMismatch) throw new Error(categoryMismatch)
    } catch (error) {
      toast.error(error instanceof Error ? error.message : '获取商品详情失败，请重试后再编辑')
      return
    }
    const variants = buildVariantFormValues(detail)

    resetForm(detail.product_type || '')
    Object.assign(productForm, {
      product_type: detail.product_type || '',
      parent_id: detail.parent_id || null,
      id: detail.id,
      product_category_id: detail.product_category_id ?? detail.product_category?.id ?? null,
      brand_id: detail.brand_id ?? detail.brand?.id ?? null,
      after_sales_template_id: detail.after_sales_template_id ?? detail.after_sales_template?.id ?? null,
      packaging_template_id: detail.packaging_template_id ?? detail.packaging_template?.id ?? null,
      customs_classification_profile_id: detail.customs_classification_profile_id ?? detail.customs_classification_profile?.id ?? null,
      hs_code: String(detail.hs_code || ''),
      cn_code: String(detail.cn_code || ''),
      country_of_origin: String(detail.country_of_origin || ''),
      customs_description: String(detail.customs_description || ''),
      merchant_product_identifier: String(detail.merchant_product_identifier || ''),
      manufacturer_product_identifier: String(detail.manufacturer_product_identifier || ''),
      standard_product_identifier: String(detail.standard_product_identifier || ''),
      name: detail.name || '',
      slug: detail.slug || '',
      description: detail.description || '',
      short_description: detail.short_description || detail.short_desc || '',
      currency: validCurrencyCodeOrDefault(detail.currency),
      status: detail.status || 'active',
      locale: detail.locale || resolveDefaultLocale(),
      featured: Boolean(detail.featured),
      variants,
      media: buildProductMediaFormValues(detail)
    })
    addProductTypeFormFields(getProductEditorProductTypeFormAdapter(detail.product_type)?.createProductFormFieldsFromProduct?.(detail, variants) || {})
    clearFormErrors()
    await notifyProductLoaded(detail, 'edit')
    dialogVisible.value = true
  }

  const submitForm = async () => {
    if (submitting.value || uploadingMedia.value) return
    submitting.value = true
    try {
      const payload = buildProductPayload()
      const categoryMismatch = await getRequiredProductCategoryMismatchMessage(
        payload.product_type || '',
        payload.product_category_id,
        'submit',
      )
      if (categoryMismatch) {
        formErrors.product_category_id = categoryMismatch
        toast.error(categoryMismatch)
        return
      }
      if (!validateForm(payload)) return
      let savedProduct: any
      if (dialogMode.value === 'create') {
        savedProduct = await productApi.create(payload)
        toast.success('商品创建成功')
      } else {
        const { id, ...data } = payload
        savedProduct = await productApi.update(id, data)
        toast.success('商品更新成功')
      }
      const savedMode = dialogMode.value
      productForm.id = savedProduct.id
      dialogMode.value = 'edit'
      productForm.variants.forEach((variant: any) => {
        const saved = savedProduct.variants?.find((item: any) => item.sku === variant.sku)
        if (saved) variant.id = saved.id
      })
      productEditorSuccessfulSaveRevision.value += 1
      const afterSaveResult = await notifyProductSaved(savedProduct, savedMode)
      if (!afterSaveResult.keepDialogOpen) dialogVisible.value = false
      await refreshProducts()
    } catch (error: any) {
      formErrors.submit = error?.response?.data?.error || error?.message || '商品保存失败，请检查资料后重试'
      toast.error(formErrors.submit)
      console.error('Failed to save product:', error)
    } finally {
      submitting.value = false
    }
  }

  const closeDialog = () => {
    dialogVisible.value = false
  }

  return {
    carbonRimSystemCategoryDisplayPath,
    carbonSpokeSystemCategoryDisplayPath,
    bicycleTireSystemCategoryDisplayPath,
    wheelsetSystemCategoryDisplayPath,
    spokesSystemCategoryDisplayPath,
    spokeNipplesSystemCategoryDisplayPath,
    hubSystemCategoryDisplayPath,
    dialogVisible,
    dialogMode,
    submitting,
    productEditorSuccessfulSaveRevision,
    formErrors,
    productForm,
    uploadingMedia,
    defaultVariantIndex,
    productCategorySelectValue,
    brandSelectValue,
    afterSalesTemplateSelectValue,
    packagingTemplateSelectValue,
    setProductBrand,
    setProductCategory,
    setProductInformationTemplate,
    applyCustomsClassification,
    clearCustomsClassification,
    clearFieldError,
    addMediaUrl,
    mediaTypeLabel,
    mediaRoleOptions,
    handleMediaUpload,
    setPrimaryMedia,
    moveMedia,
    removeMedia,
    addVariant,
    removeVariant,
    setDefaultVariant,
    setVariantActive,
    showCreateDialog,
    showEditDialog,
    submitForm,
    closeDialog
  }
}

export default useProductEditor


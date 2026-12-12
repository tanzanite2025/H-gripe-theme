package service

import (
	"errors"
	"fmt"

	"commerce-platform/internal/domain/currency"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/safehtml"
	"commerce-platform/internal/repository"
)

type ProductMediaInput struct {
	ID                   *uint
	VariantID            *uint
	VariantOptionValueID *uint
	MediaAssetID         *uint
	MediaType            string
	Role                 string
	URL                  string
	ThumbnailURL         string
	PosterURL            string
	Alt                  string
	Title                string
	Locale               string
	SortOrder            int
	IsPrimary            bool
	IsVisible            *bool
}

type ProductVariantOptionValueInput struct {
	ID                        *uint
	SpecDefinitionID          uint
	TemplateOptionItemID      *uint
	SourceTemplateRevision    int
	ValueKey                  string
	Label                     string
	ColorHex                  string
	SwatchMediaAssetID        *uint
	SwatchURL                 string
	SortOrder                 int
	IsEnabled                 *bool
	PriceDeltaMinor           *int64
	WeightDeltaGrams          int
	PackagingWeightDeltaGrams int
	ProductionLeadTimeDays    int
	RequiresProduction        bool
	CancellationPolicy        string
	ReturnPolicy              string
	IsDefault                 bool
	InventoryPolicy           string
	ComponentVariantID        *uint
	ComponentQuantity         int
}

// ProductOptionValueRelationInput describes an explicit dependency between
// two already-materialized option values of one product. Relations are
// replace-all updates and therefore do not require an ID.
type ProductOptionValueRelationInput struct {
	ID                  *uint
	SourceOptionValueID uint
	TargetOptionValueID uint
	RelationType        string
}

type ProductCreateInput struct {
	MerchantProductIdentifier     string
	ManufacturerProductIdentifier string
	StandardProductIdentifier     string

	ProductType                    *string
	CarbonRimSpecification         *product.CarbonRimSpecification
	BicycleTireSpecification       *product.BicycleTireSpecification
	WheelsetSpecification          *product.WheelsetSpecification
	HubSpecification               *product.HubSpecification
	SpokeSpecification             *product.SpokesProductSpecification
	SpokeNippleSpecification       *product.SpokeNippleProductSpecification
	CarbonSpokeSpecification       *product.CarbonSpokeProductSpecification
	GenericProductSchema           *product.GenericProductSchema
	ProductSpecificationTemplateID *uint
	ProductCategoryID              *uint
	BrandID                        *uint
	AfterSalesTemplateID           *uint
	PackagingTemplateID            *uint
	CustomsClassificationProfileID *uint
	HSCode                         string
	CNCode                         string
	CountryOfOrigin                string
	CustomsDescription             string
	Name                           string
	Slug                           string
	Description                    string
	ShortDesc                      string
	Currency                       string
	FulfillmentMode                string
	Status                         string
	Locale                         string
	ParentID                       *uint
	Featured                       bool
	SpecValues                     map[string]string
	Variants                       []ProductVariantInput
	VariantOptionValues            []ProductVariantOptionValueInput
	Media                          []ProductMediaInput
	OptionValueRelations           []ProductOptionValueRelationInput
	SpokeRepairKitModelKeys        []string
}

type ProductUpdateInput struct {
	MerchantProductIdentifier           *string
	UpdateMerchantProductIdentifier     bool
	ManufacturerProductIdentifier       *string
	UpdateManufacturerProductIdentifier bool
	StandardProductIdentifier           *string
	UpdateStandardProductIdentifier     bool

	ProductType                          *string
	CarbonRimSpecification               *product.CarbonRimSpecification
	UpdateCarbonRimSpecification         bool
	BicycleTireSpecification             *product.BicycleTireSpecification
	UpdateBicycleTireSpecification       bool
	WheelsetSpecification                *product.WheelsetSpecification
	UpdateWheelsetSpecification          bool
	HubSpecification                     *product.HubSpecification
	UpdateHubSpecification               bool
	SpokeSpecification                   *product.SpokesProductSpecification
	UpdateSpokeSpecification             bool
	SpokeNippleSpecification             *product.SpokeNippleProductSpecification
	CarbonSpokeSpecification             *product.CarbonSpokeProductSpecification
	UpdateSpokeNippleSpecification       bool
	UpdateCarbonSpokeSpecification       bool
	GenericProductSchema                 *product.GenericProductSchema
	UpdateGenericProductSchema           bool
	ProductSpecificationTemplateID       *uint
	UpdateProductSpecificationTemplateID bool
	ProductCategoryID                    *uint
	UpdateProductCategoryID              bool
	BrandID                              *uint
	UpdateBrandID                        bool
	AfterSalesTemplateID                 *uint
	UpdateAfterSalesTemplateID           bool
	PackagingTemplateID                  *uint
	UpdatePackagingTemplateID            bool
	CustomsClassificationProfileID       *uint
	UpdateCustomsClassificationProfileID bool
	HSCode                               *string
	UpdateHSCode                         bool
	CNCode                               *string
	UpdateCNCode                         bool
	CountryOfOrigin                      *string
	UpdateCountryOfOrigin                bool
	CustomsDescription                   *string
	UpdateCustomsDescription             bool
	Name                                 *string
	Slug                                 *string
	Description                          *string
	ShortDesc                            *string
	Currency                             *string
	UpdateCurrency                       bool
	FulfillmentMode                      *string
	UpdateFulfillmentMode                bool
	Status                               *string
	Locale                               *string
	ParentID                             *uint
	UpdateParentID                       bool
	Featured                             *bool
	SpecValues                           map[string]string
	UpdateSpecValues                     bool
	Variants                             []ProductVariantInput
	UpdateVariants                       bool
	VariantOptionValues                  []ProductVariantOptionValueInput
	UpdateVariantOptionValues            bool
	Media                                []ProductMediaInput
	UpdateMedia                          bool
	OptionValueRelations                 []ProductOptionValueRelationInput
	UpdateOptionValueRelations           bool
	SpokeRepairKitModelKeys              []string
	UpdateSpokeRepairKitModelKeys        bool
}

func (s *ProductService) ListAdmin(page, pageSize int, status, locale, search, featured, customsStatus, categoryID string) ([]product.Product, int64, error) {
	products, total, err := s.productRepo.FindAllWithFilters(page, pageSize, status, locale, search, featured, customsStatus, categoryID)
	if err != nil {
		return nil, 0, err
	}
	if err := s.ListAdminTranslationGroups(products); err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (s *ProductService) GetAdminProduct(id uint) (*product.Product, error) {
	foundProduct, err := s.findProduct(id)
	if err != nil {
		return nil, err
	}
	return sanitizeProductHTML(foundProduct), nil
}

func (s *ProductService) GetStats() (map[string]interface{}, error) {
	return s.productRepo.GetStats()
}

func (s *ProductService) GetCustomsSummary(locale string) (repository.ProductCustomsSummary, error) {
	return s.productRepo.GetCustomsSummary(locale)
}

func (s *ProductService) ListFilterableSpecificationsWithDynamicValuesForCategory(categorySlug string) ([]repository.ProductCategoryFilterableSpecification, error) {
	if s == nil || s.productRepo == nil {
		return []repository.ProductCategoryFilterableSpecification{}, errors.New("product repository is not configured")
	}
	return s.productRepo.ListFilterableSpecificationsWithDynamicValuesForCategory(categorySlug)
}

func (s *ProductService) CreateAdminProduct(input ProductCreateInput) (*product.Product, error) {
	if err := s.rejectRetiredProductSpecificationTemplateUse(input.ProductSpecificationTemplateID, nil); err != nil {
		return nil, err
	}
	if len(input.SpecValues) > 0 {
		return nil, fmt.Errorf("%w: product specification values are retired; use dedicated product-level fields", ErrProductSpecInvalid)
	}
	if len(input.VariantOptionValues) > 0 {
		return nil, fmt.Errorf("%w: template option values are retired", ErrProductSpecInvalid)
	}
	if len(input.OptionValueRelations) > 0 {
		return nil, fmt.Errorf("%w: template option relations are retired", ErrProductOptionRelationInvalid)
	}
	for _, variant := range input.Variants {
		if len(variant.OptionValues) > 0 || len(variant.OptionGroupRules) > 0 || len(variant.OptionValueRules) > 0 {
			return nil, fmt.Errorf("%w: SKU options must be represented as independent SKU rows", ErrProductVariantInvalid)
		}
	}
	for _, media := range input.Media {
		if media.VariantOptionValueID != nil {
			return nil, fmt.Errorf("%w: product media cannot reference retired template option values", ErrProductSpecificationTemplateInvalid)
		}
	}
	if err := s.validateProductRidingUseCodes(productRidingUseCodesFromCreateInput(input), nil); err != nil {
		return nil, err
	}
	if err := validateDedicatedProductTypeCreation(input); err != nil {
		return nil, err
	}
	if err := validateGenericProductSchemaCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedBicycleTireCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedCarbonRimCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedWheelsetCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedHubCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedSpokeCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedSpokeNippleCreation(input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedCarbonSpokeCreation(input); err != nil {
		return nil, err
	}
	if len(input.OptionValueRelations) > 0 {
		return nil, fmt.Errorf("%w: save the product before configuring option value relations", ErrProductOptionRelationInvalid)
	}
	locale, err := requireSupportedLocale(input.Locale)
	if err != nil {
		return nil, err
	}
	slug, err := normalizeAdminProductSlug(input.Slug)
	if err != nil {
		return nil, err
	}
	description, err := safehtml.Sanitize(input.Description)
	if err != nil {
		return nil, err
	}
	shortDesc, err := safehtml.Sanitize(input.ShortDesc)
	if err != nil {
		return nil, err
	}

	// Resolve the product type before building generic specification values.
	// A spoke repair-kit product has no generic specification template, so the
	// dedicated type error must win even when the supplied template is missing
	// required fields.
	if err := s.validateAdminProductCategoryBinding(dedicatedProductTypeValue(input.ProductType), input.ProductCategoryID, nil); err != nil {
		return nil, err
	}
	if err := s.validateSpokeRepairKitProductCreationType(input.ProductCategoryID, input.ProductSpecificationTemplateID); err != nil {
		return nil, err
	}
	spokeRepairKitModels, err := s.buildSpokeRepairKitModels(input.ProductCategoryID, input.SpokeRepairKitModelKeys)
	if err != nil {
		return nil, err
	}

	if err := s.rejectRetiredProductSpecificationTemplateUse(input.ProductSpecificationTemplateID, nil); err != nil {
		return nil, err
	}
	specValues, err := s.buildSpecValues(input.ProductSpecificationTemplateID, input.SpecValues)
	if err != nil {
		return nil, err
	}

	priceCurrency, err := s.normalizeAdminProductPriceCurrency(input.Currency)
	if err != nil {
		return nil, err
	}
	fulfillmentMode, err := normalizeAdminProductFulfillmentMode(input.FulfillmentMode)
	if err != nil {
		return nil, err
	}

	optionValueInputs := input.VariantOptionValues
	if input.ProductSpecificationTemplateID != nil {
		defaults, materializeErr := s.materializeTemplateOptionValueInputs(input.ProductSpecificationTemplateID)
		if materializeErr != nil {
			return nil, materializeErr
		}
		optionValueInputs = mergeTemplateOptionValueInputs(defaults, optionValueInputs)
		if len(optionValueInputs) == 0 {
			optionValueInputs = nil
		}
	}
	optionValues, err := s.buildVariantOptionValues(input.ProductSpecificationTemplateID, optionValueInputs)
	if err != nil {
		return nil, err
	}
	variants, err := s.buildProductVariantsForDedicatedType(dedicatedProductTypeValue(input.ProductType), input.ProductSpecificationTemplateID, input.Variants, priceCurrency, optionValues, input.HubSpecification, input.Status == "inactive")
	if err != nil {
		return nil, err
	}
	if err := s.ensureVariantSKUsAvailable(variants, 0); err != nil {
		return nil, err
	}
	mediaItems, err := s.buildProductMedia(input.Media)
	if err != nil {
		return nil, err
	}
	if err := s.validateProductTranslationParent(input.ParentID, 0, locale); err != nil {
		return nil, err
	}
	if err := s.validateProductBrand(input.BrandID, false); err != nil {
		return nil, err
	}
	if err := s.validateInformationTemplate(input.AfterSalesTemplateID, product.ProductInformationTemplateKindAfterSales, locale, false); err != nil {
		return nil, err
	}
	if err := s.validateInformationTemplate(input.PackagingTemplateID, product.ProductInformationTemplateKindPackaging, locale, false); err != nil {
		return nil, err
	}
	customsInfo, err := s.resolveProductCustomsInfo(
		input.CustomsClassificationProfileID,
		input.HSCode,
		input.CNCode,
		input.CountryOfOrigin,
		input.CustomsDescription,
	)
	if err != nil {
		return nil, err
	}

	newProduct := &product.Product{
		MerchantProductIdentifier:     input.MerchantProductIdentifier,
		ManufacturerProductIdentifier: input.ManufacturerProductIdentifier,
		StandardProductIdentifier:     input.StandardProductIdentifier,

		ProductType:                    dedicatedProductTypeValue(input.ProductType),
		CarbonRimSpecification:         input.CarbonRimSpecification,
		BicycleTireSpecification:       input.BicycleTireSpecification,
		WheelsetSpecification:          input.WheelsetSpecification,
		HubSpecification:               input.HubSpecification,
		SpokeSpecification:             input.SpokeSpecification,
		SpokeNippleSpecification:       input.SpokeNippleSpecification,
		CarbonSpokeSpecification:       input.CarbonSpokeSpecification,
		GenericProductSchema:           input.GenericProductSchema,
		ProductSpecificationTemplateID: input.ProductSpecificationTemplateID,
		ProductCategoryID:              input.ProductCategoryID,
		BrandID:                        input.BrandID,
		AfterSalesTemplateID:           input.AfterSalesTemplateID,
		PackagingTemplateID:            input.PackagingTemplateID,
		CustomsClassificationProfileID: input.CustomsClassificationProfileID,
		HSCode:                         customsInfo.HSCode,
		CNCode:                         customsInfo.CNCode,
		CountryOfOrigin:                customsInfo.CountryOfOrigin,
		CustomsDescription:             customsInfo.CustomsDescription,
		SKU:                            defaultVariantSKU(variants),
		Name:                           input.Name,
		Slug:                           slug,
		Description:                    description,
		ShortDesc:                      shortDesc,
		Currency:                       priceCurrency,
		FulfillmentMode:                fulfillmentMode,
		Status:                         input.Status,
		Locale:                         locale,
		ParentID:                       input.ParentID,
		Featured:                       input.Featured,
	}

	if err := normalizeAndValidateRequiredProductIdentifiers(newProduct); err != nil {
		return nil, err
	}

	if s.txManager != nil {
		var createdProduct *product.Product
		err := s.txManager.WithinTx(func(tx repository.TxRepositories) error {
			if tx.Product == nil {
				return errors.New("transactional product repository is not configured")
			}
			if err := tx.Product.CreateWithSpecValuesVariantsOptionValuesAndMedia(newProduct, specValues, variants, optionValues, mediaItems); err != nil {
				return mapProductRepositoryMutationError(err)
			}
			for index := range variants {
				if err := tx.Product.ReplaceSkuShippingTemplateBindings(newProduct.ID, variants[index].ID, variants[index].ShippingTemplateIDs); err != nil {
					return err
				}
			}
			if err := tx.Product.ReplaceSpokeRepairKitModels(newProduct.ID, spokeRepairKitModels); err != nil {
				return err
			}
			var err error
			createdProduct, err = tx.Product.FindByID(newProduct.ID)
			if err != nil {
				return err
			}
			_, merchantEvents, err := s.transactionalProductPublishers(tx.Outbox)
			if err != nil {
				return err
			}
			if err := enqueueMerchantProductChangeWithPublisher(merchantEvents, createdProduct, "product_created"); err != nil {
				return requireMerchantEvent(err, createdProduct, "product_created")
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		s.invalidateStorefrontHTMLCache("admin product create")
		return createdProduct, nil
	}

	if err := s.productRepo.WithinTransaction(func(txProduct *repository.ProductRepository) error {
		if err := txProduct.CreateWithSpecValuesVariantsOptionValuesAndMedia(newProduct, specValues, variants, optionValues, mediaItems); err != nil {
			return mapProductRepositoryMutationError(err)
		}
		for index := range variants {
			if err := txProduct.ReplaceSkuShippingTemplateBindings(newProduct.ID, variants[index].ID, variants[index].ShippingTemplateIDs); err != nil {
				return err
			}
		}
		return txProduct.ReplaceSpokeRepairKitModels(newProduct.ID, spokeRepairKitModels)
	}); err != nil {
		return nil, err
	}

	s.invalidateStorefrontHTMLCache("admin product create")

	createdProduct, err := s.findProduct(newProduct.ID)
	if err != nil {
		return nil, err
	}
	if err := s.enqueueMerchantProductChange(createdProduct, "product_created"); err != nil {
		return nil, requireMerchantEvent(err, createdProduct, "product_created")
	}
	return createdProduct, nil
}

func (s *ProductService) UpdateAdminProduct(id uint, input ProductUpdateInput) (*product.Product, error) {
	existingProduct, err := s.findProduct(id)
	if err != nil {
		return nil, err
	}
	if err := s.validateProductRidingUseCodes(
		productRidingUseCodesFromUpdateInput(input),
		productRidingUseCodesFromProduct(existingProduct),
	); err != nil {
		return nil, err
	}
	if err := s.validateSpokeRepairKitProductUpdateType(existingProduct, input); err != nil {
		return nil, err
	}
	if err := s.rejectRetiredProductSpecificationTemplateUse(input.ProductSpecificationTemplateID, existingProduct.ProductSpecificationTemplateID); err != nil {
		return nil, err
	}
	if input.UpdateProductSpecificationTemplateID || input.UpdateSpecValues || input.UpdateVariantOptionValues || input.UpdateOptionValueRelations {
		if input.UpdateOptionValueRelations {
			return nil, fmt.Errorf("%w: template option relations are retired", ErrProductOptionRelationInvalid)
		}
		return nil, fmt.Errorf("%w: product specification values and template option configuration are retired", ErrProductSpecInvalid)
	}
	if input.UpdateVariants {
		for _, variant := range input.Variants {
			if len(variant.OptionValues) > 0 || len(variant.OptionGroupRules) > 0 || len(variant.OptionValueRules) > 0 {
				return nil, fmt.Errorf("%w: SKU options must be represented as independent SKU rows", ErrProductVariantInvalid)
			}
		}
	}
	if input.UpdateMedia {
		for _, media := range input.Media {
			if media.VariantOptionValueID != nil {
				return nil, fmt.Errorf("%w: product media cannot reference retired template option values", ErrProductSpecificationTemplateInvalid)
			}
		}
	}
	if err := validateDedicatedProductTypeUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := validateGenericProductSchemaUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	categoryID := existingProduct.ProductCategoryID
	if input.UpdateProductCategoryID {
		categoryID = input.ProductCategoryID
	}
	if err := s.validateAdminProductCategoryBinding(existingProduct.ProductType, categoryID, existingProduct.ProductCategoryID); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedBicycleTireUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedCarbonRimUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedWheelsetUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedHubUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedSpokeUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedSpokeNippleUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if err := s.validateDedicatedCarbonSpokeUpdate(existingProduct, &input); err != nil {
		return nil, err
	}
	if input.UpdateSpokeSpecification && s.txManager == nil {
		return nil, ErrTransactionalOutboxNotConfigured
	}
	if (input.UpdateSpokeNippleSpecification || input.UpdateCarbonSpokeSpecification) && s.txManager == nil {
		return nil, ErrTransactionalOutboxNotConfigured
	}
	cacheInvalidationProductIDs := []uint{existingProduct.ID}
	updatesSharedTranslationFacts := input.UpdateSpokeSpecification || input.UpdateSpokeNippleSpecification || input.UpdateCarbonSpokeSpecification || (existingProduct.ProductType == product.ProductTypeHub && existingProduct.ParentID == nil && (input.UpdateHubSpecification || input.UpdateVariants))
	var sharedSpecificationTranslationGroup []product.ProductTranslation
	if input.UpdateCarbonRimSpecification {
		existingProduct.CarbonRimSpecification = input.CarbonRimSpecification
		existingProduct.CarbonRimSpecificationDirty = true
	}
	if input.UpdateBicycleTireSpecification {
		existingProduct.BicycleTireSpecification = input.BicycleTireSpecification
		existingProduct.BicycleTireSpecificationDirty = true
	}
	if input.UpdateWheelsetSpecification {
		existingProduct.WheelsetSpecification = input.WheelsetSpecification
		existingProduct.WheelsetSpecificationDirty = true
	}
	if input.UpdateHubSpecification {
		existingProduct.HubSpecification = input.HubSpecification
		existingProduct.HubSpecificationDirty = true
	}
	if input.UpdateSpokeSpecification {
		existingProduct.SpokeSpecification = input.SpokeSpecification
		existingProduct.SpokeSpecificationDirty = true
	}
	if input.UpdateSpokeNippleSpecification {
		existingProduct.SpokeNippleSpecification = input.SpokeNippleSpecification
		existingProduct.SpokeNippleSpecificationDirty = true
	}
	if input.UpdateCarbonSpokeSpecification {
		existingProduct.CarbonSpokeSpecification = input.CarbonSpokeSpecification
		existingProduct.CarbonSpokeSpecificationDirty = true
	}
	if input.UpdateGenericProductSchema {
		existingProduct.GenericProductSchema = input.GenericProductSchema
		existingProduct.GenericProductSchemaDirty = true
	}
	previousProduct := *existingProduct
	previousAfterSalesTemplateID := existingProduct.AfterSalesTemplateID
	previousPackagingTemplateID := existingProduct.PackagingTemplateID
	previousCategoryID := existingProduct.ProductCategoryID

	if input.UpdateProductSpecificationTemplateID {
		existingProduct.ProductSpecificationTemplateID = input.ProductSpecificationTemplateID
	}
	if input.UpdateProductCategoryID {
		existingProduct.ProductCategoryID = input.ProductCategoryID
		existingProduct.ProductCategory = nil
	}
	if input.UpdateBrandID {
		allowDisabled := existingProduct.BrandID != nil && input.BrandID != nil && *existingProduct.BrandID == *input.BrandID
		if err := s.validateProductBrand(input.BrandID, allowDisabled); err != nil {
			return nil, err
		}
		existingProduct.BrandID = input.BrandID
	}
	if input.UpdateAfterSalesTemplateID {
		existingProduct.AfterSalesTemplateID = input.AfterSalesTemplateID
	}
	if input.UpdatePackagingTemplateID {
		existingProduct.PackagingTemplateID = input.PackagingTemplateID
	}
	if input.UpdateCustomsClassificationProfileID {
		customsInfo, err := s.resolveProductCustomsInfo(
			input.CustomsClassificationProfileID,
			existingProduct.HSCode,
			existingProduct.CNCode,
			existingProduct.CountryOfOrigin,
			existingProduct.CustomsDescription,
		)
		if err != nil {
			return nil, err
		}
		existingProduct.CustomsClassificationProfileID = input.CustomsClassificationProfileID
		existingProduct.HSCode = customsInfo.HSCode
		existingProduct.CNCode = customsInfo.CNCode
		existingProduct.CountryOfOrigin = customsInfo.CountryOfOrigin
		existingProduct.CustomsDescription = customsInfo.CustomsDescription
		// The existing product may have its previous profile preloaded. Keep the
		// foreign key update explicit and prevent Save from persisting that stale
		// belongs-to association.
		existingProduct.CustomsClassificationProfile = nil
	}
	if input.UpdateHSCode || input.UpdateCNCode || input.UpdateCountryOfOrigin || input.UpdateCustomsDescription {
		hsCode := existingProduct.HSCode
		cnCode := existingProduct.CNCode
		countryOfOrigin := existingProduct.CountryOfOrigin
		customsDescription := existingProduct.CustomsDescription
		if input.UpdateHSCode && input.HSCode != nil {
			hsCode = *input.HSCode
		}
		if input.UpdateCNCode && input.CNCode != nil {
			cnCode = *input.CNCode
		}
		if input.UpdateCountryOfOrigin && input.CountryOfOrigin != nil {
			countryOfOrigin = *input.CountryOfOrigin
		}
		if input.UpdateCustomsDescription && input.CustomsDescription != nil {
			customsDescription = *input.CustomsDescription
		}
		customsInfo, err := normalizeProductCustomsInfo(hsCode, cnCode, countryOfOrigin, customsDescription)
		if err != nil {
			return nil, err
		}
		existingProduct.HSCode = customsInfo.HSCode
		existingProduct.CNCode = customsInfo.CNCode
		existingProduct.CountryOfOrigin = customsInfo.CountryOfOrigin
		existingProduct.CustomsDescription = customsInfo.CustomsDescription
		if !input.UpdateCustomsClassificationProfileID {
			existingProduct.CustomsClassificationProfileID = nil
			existingProduct.CustomsClassificationProfile = nil
		}
	}
	if input.Name != nil {
		existingProduct.Name = *input.Name
	}
	if input.Slug != nil {
		slug, err := normalizeAdminProductSlug(*input.Slug)
		if err != nil {
			return nil, err
		}
		existingProduct.Slug = slug
	}
	if input.Description != nil {
		description, err := safehtml.Sanitize(*input.Description)
		if err != nil {
			return nil, err
		}
		existingProduct.Description = description
	}
	if input.ShortDesc != nil {
		shortDesc, err := safehtml.Sanitize(*input.ShortDesc)
		if err != nil {
			return nil, err
		}
		existingProduct.ShortDesc = shortDesc
	}
	priceCurrency := normalizeStoredProductPriceCurrency(existingProduct.Currency)
	if input.UpdateCurrency {
		requestedCurrency := priceCurrency
		if input.Currency != nil {
			requestedCurrency = currency.NormalizeCode(*input.Currency)
		}
		if requestedCurrency == "" {
			requestedCurrency = priceCurrency
		}
		if requestedCurrency != priceCurrency {
			priceCurrency, err = s.normalizeAdminProductPriceCurrency(requestedCurrency)
			if err != nil {
				return nil, err
			}
		}
		existingProduct.Currency = priceCurrency
	}
	if input.UpdateFulfillmentMode {
		fulfillmentMode := product.NormalizeFulfillmentMode("")
		if input.FulfillmentMode != nil {
			fulfillmentMode = *input.FulfillmentMode
		}
		normalizedFulfillmentMode, err := normalizeAdminProductFulfillmentMode(fulfillmentMode)
		if err != nil {
			return nil, err
		}
		existingProduct.FulfillmentMode = normalizedFulfillmentMode
	}
	if input.Status != nil {
		existingProduct.Status = *input.Status
	}
	if input.Locale != nil {
		locale, err := requireSupportedLocale(*input.Locale)
		if err != nil {
			return nil, err
		}
		currentLocale, err := requireSupportedLocale(existingProduct.Locale)
		if err != nil {
			return nil, err
		}
		if locale != currentLocale {
			return nil, ErrProductLocaleImmutable
		}
		existingProduct.Locale = locale
	}
	if input.Locale != nil || input.UpdateAfterSalesTemplateID {
		allowDisabled := sameProductInformationTemplateID(existingProduct.AfterSalesTemplateID, previousAfterSalesTemplateID)
		if err := s.validateInformationTemplate(existingProduct.AfterSalesTemplateID, product.ProductInformationTemplateKindAfterSales, existingProduct.Locale, allowDisabled); err != nil {
			return nil, err
		}
	}
	if input.Locale != nil || input.UpdatePackagingTemplateID {
		allowDisabled := sameProductInformationTemplateID(existingProduct.PackagingTemplateID, previousPackagingTemplateID)
		if err := s.validateInformationTemplate(existingProduct.PackagingTemplateID, product.ProductInformationTemplateKindPackaging, existingProduct.Locale, allowDisabled); err != nil {
			return nil, err
		}
	}
	if input.UpdateParentID {
		if err := s.validateProductTranslationParent(input.ParentID, existingProduct.ID, existingProduct.Locale); err != nil {
			return nil, err
		}
		existingProduct.ParentID = input.ParentID
	}
	if input.Featured != nil {
		existingProduct.Featured = *input.Featured
	}
	var specValues []product.ProductSpecValue
	if input.UpdateSpecValues {
		specValues, err = s.buildSpecValues(existingProduct.ProductSpecificationTemplateID, input.SpecValues)
		if err != nil {
			return nil, err
		}
	}

	var optionValues []product.ProductVariantOptionValue
	effectiveOptionValues := existingProduct.VariantOptionValues
	if input.UpdateVariantOptionValues {
		optionValues, err = s.buildVariantOptionValues(existingProduct.ProductSpecificationTemplateID, input.VariantOptionValues)
		if err != nil {
			return nil, err
		}
		effectiveOptionValues = optionValues
	}
	if input.UpdateOptionValueRelations {
		relations, relErr := s.buildOptionValueRelations(existingProduct.ID, effectiveOptionValues, input.OptionValueRelations)
		if relErr != nil {
			return nil, relErr
		}
		existingProduct.OptionValueRelations = relations
		existingProduct.OptionValueRelationsDirty = true
	}

	var variants []product.ProductVariant
	if input.UpdateVariants {
		variants, err = s.buildProductVariantsForDedicatedType(existingProduct.ProductType, existingProduct.ProductSpecificationTemplateID, input.Variants, priceCurrency, effectiveOptionValues, existingProduct.HubSpecification, existingProduct.Status == "inactive")
		if err != nil {
			return nil, err
		}
		if err := s.ensureVariantSKUsAvailable(variants, existingProduct.ID); err != nil {
			return nil, err
		}
	}

	var mediaItems []product.ProductMedia
	if input.UpdateMedia {
		mediaItems, err = s.buildProductMedia(input.Media)
		if err != nil {
			return nil, err
		}
	}

	updateSpokeRepairKitModels := input.UpdateSpokeRepairKitModelKeys || input.UpdateProductCategoryID
	var spokeRepairKitModels []product.SpokeRepairKitModel
	if updateSpokeRepairKitModels {
		keys := input.SpokeRepairKitModelKeys
		if !input.UpdateSpokeRepairKitModelKeys && input.UpdateProductCategoryID && previousCategoryID != nil && existingProduct.ProductCategoryID != nil && *previousCategoryID == *existingProduct.ProductCategoryID {
			keys = spokeRepairKitModelKeys(existingProduct.SpokeRepairKitModels)
		}
		spokeRepairKitModels, err = s.buildSpokeRepairKitModels(existingProduct.ProductCategoryID, keys)
		if err != nil {
			return nil, err
		}
	}

	if input.UpdateMerchantProductIdentifier {
		existingProduct.MerchantProductIdentifier = ""
		if input.MerchantProductIdentifier != nil {
			existingProduct.MerchantProductIdentifier = *input.MerchantProductIdentifier
		}
	}
	if input.UpdateManufacturerProductIdentifier {
		existingProduct.ManufacturerProductIdentifier = ""
		if input.ManufacturerProductIdentifier != nil {
			existingProduct.ManufacturerProductIdentifier = *input.ManufacturerProductIdentifier
		}
	}
	if input.UpdateStandardProductIdentifier {
		existingProduct.StandardProductIdentifier = ""
		if input.StandardProductIdentifier != nil {
			existingProduct.StandardProductIdentifier = *input.StandardProductIdentifier
		}
	}
	if err := normalizeAndValidateRequiredProductIdentifiers(existingProduct); err != nil {
		return nil, err
	}
	if existingProduct.ProductType == product.ProductTypeCarbonRim && previousProduct.Status != "active" && existingProduct.Status == "active" {
		activationCandidate := *existingProduct
		if input.UpdateVariants {
			activationCandidate.Variants = variants
		}
		if err := s.validateCarbonRimActivation(&activationCandidate); err != nil {
			return nil, err
		}
	}

	if s.txManager != nil {
		var updatedProduct *product.Product
		err := s.txManager.WithinTx(func(tx repository.TxRepositories) error {
			if tx.Product == nil {
				return errors.New("transactional product repository is not configured")
			}
			if err := tx.Product.UpdateWithSpecValuesVariantsOptionValuesAndMedia(existingProduct, specValues, input.UpdateSpecValues, variants, input.UpdateVariants, optionValues, input.UpdateVariantOptionValues, mediaItems, input.UpdateMedia, repository.ProductRichTextFieldMutation{UpdateDescription: input.Description != nil, UpdateShortDescription: input.ShortDesc != nil}); err != nil {
				return mapProductRepositoryMutationError(err)
			}
			if input.UpdateVariants {
				for index := range variants {
					if variants[index].ID == 0 {
						continue
					}
					if err := tx.Product.ReplaceSkuShippingTemplateBindings(existingProduct.ID, variants[index].ID, variants[index].ShippingTemplateIDs); err != nil {
						return err
					}
				}
			}
			if updateSpokeRepairKitModels {
				if err := tx.Product.ReplaceSpokeRepairKitModels(existingProduct.ID, spokeRepairKitModels); err != nil {
					return err
				}
			}
			var err error
			updatedProduct, err = tx.Product.FindByID(existingProduct.ID)
			if err != nil {
				return err
			}
			if updatesSharedTranslationFacts {
				rootID := productTranslationRootID(existingProduct)
				membersByRootID, err := tx.Product.FindTranslationGroupMembers([]uint{rootID})
				if err != nil {
					return err
				}
				sharedSpecificationTranslationGroup = membersByRootID[rootID]
				cacheInvalidationProductIDs = cacheInvalidationProductIDs[:0]
				for _, member := range sharedSpecificationTranslationGroup {
					cacheInvalidationProductIDs = append(cacheInvalidationProductIDs, member.ID)
				}
				cacheInvalidationProductIDs = uniqueUintIDs(cacheInvalidationProductIDs)
			}
			cacheEvents, merchantEvents, err := s.transactionalProductPublishers(tx.Outbox)
			if err != nil {
				return err
			}
			productIDsToInvalidate := uniqueUintIDs(append(cacheInvalidationProductIDs, previousProduct.ID, updatedProduct.ID))
			if err := enqueueProductCacheInvalidationByIDsWithPublisher(cacheEvents, productIDsToInvalidate, "admin product update"); err != nil {
				return err
			}
			if merchantProductUpdateAffectsChannel(input) {
				reason := merchantProductSourceChangeReason(input)
				if updatesSharedTranslationFacts {
					if err := enqueueMerchantProductTranslationGroupChangesWithPublisher(merchantEvents, sharedSpecificationTranslationGroup, reason); err != nil {
						return requireMerchantEvent(err, updatedProduct, reason)
					}
				} else if err := enqueueMerchantProductChangeWithPublisher(merchantEvents, updatedProduct, reason); err != nil {
					return requireMerchantEvent(err, updatedProduct, reason)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		s.clearProductCache(&previousProduct)
		s.clearProductCache(updatedProduct)
		if updatesSharedTranslationFacts {
			s.InvalidateProductCacheByIDs(cacheInvalidationProductIDs)
		}
		s.invalidateStorefrontHTMLCache("admin product update")
		return updatedProduct, nil
	}

	if err := s.productRepo.WithinTransaction(func(txProduct *repository.ProductRepository) error {
		if err := txProduct.UpdateWithSpecValuesVariantsOptionValuesAndMedia(existingProduct, specValues, input.UpdateSpecValues, variants, input.UpdateVariants, optionValues, input.UpdateVariantOptionValues, mediaItems, input.UpdateMedia, repository.ProductRichTextFieldMutation{UpdateDescription: input.Description != nil, UpdateShortDescription: input.ShortDesc != nil}); err != nil {
			return mapProductRepositoryMutationError(err)
		}
		if input.UpdateVariants {
			for index := range variants {
				if variants[index].ID == 0 {
					continue
				}
				if err := txProduct.ReplaceSkuShippingTemplateBindings(existingProduct.ID, variants[index].ID, variants[index].ShippingTemplateIDs); err != nil {
					return err
				}
			}
		}
		if updateSpokeRepairKitModels {
			if err := txProduct.ReplaceSpokeRepairKitModels(existingProduct.ID, spokeRepairKitModels); err != nil {
				return err
			}
		}
		if updatesSharedTranslationFacts {
			rootID := productTranslationRootID(existingProduct)
			membersByRootID, err := txProduct.FindTranslationGroupMembers([]uint{rootID})
			if err != nil {
				return err
			}
			sharedSpecificationTranslationGroup = membersByRootID[rootID]
			for _, member := range sharedSpecificationTranslationGroup {
				cacheInvalidationProductIDs = append(cacheInvalidationProductIDs, member.ID)
			}
			cacheInvalidationProductIDs = uniqueUintIDs(cacheInvalidationProductIDs)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	s.clearProductCache(&previousProduct)
	s.clearProductCache(existingProduct)
	productIDsToInvalidate := uniqueUintIDs(append(cacheInvalidationProductIDs, previousProduct.ID, existingProduct.ID))
	if err := s.enqueueProductCacheInvalidationByIDs(productIDsToInvalidate, "admin product update"); err != nil {
		return nil, err
	}
	if updatesSharedTranslationFacts {
		s.InvalidateProductCacheByIDs(cacheInvalidationProductIDs)
	}
	s.invalidateStorefrontHTMLCache("admin product update")

	updatedProduct, err := s.findProduct(existingProduct.ID)
	if err != nil {
		return nil, err
	}
	if merchantProductUpdateAffectsChannel(input) {
		reason := merchantProductSourceChangeReason(input)
		if updatesSharedTranslationFacts {
			if err := enqueueMerchantProductTranslationGroupChangesWithPublisher(s.merchantEvents, sharedSpecificationTranslationGroup, reason); err != nil {
				return nil, requireMerchantEvent(err, updatedProduct, reason)
			}
		} else if err := s.enqueueMerchantProductChange(updatedProduct, reason); err != nil {
			return nil, requireMerchantEvent(err, updatedProduct, reason)
		}
	}
	return updatedProduct, nil
}

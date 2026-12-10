package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/database"
	"commerce-platform/internal/pkg/safehtml"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"gorm.io/gorm"
)

const (
	verifiedSAPIMNippleBrandName       = "SAPIM"
	verifiedSAPIMNippleBrandSlug       = "sapim"
	verifiedSAPIMNippleBrandWebsiteURL = "https://sapim.eu/"
	verifiedSAPIMNippleSourceURL       = "https://sapim.eu/nipples/"
	verifiedSAPIMHexaNippleWrenchURL   = "https://sapim.eu/download/hexa-nipple-wrench-5-5/"
)

type verifiedSAPIMSpokeNippleProductSeed struct {
	Name          string
	Slug          string
	Description   string
	Specification product.SpokeNippleProductSpecification
}

func main() {
	if err := createVerifiedSAPIMSpokeNippleProductCatalog(); err != nil {
		log.Fatal(err)
	}
}

func createVerifiedSAPIMSpokeNippleProductCatalog() error {
	applicationConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("load application configuration: %w", err)
	}
	databaseConnection, err := database.Init(applicationConfig.Database)
	if err != nil {
		return fmt.Errorf("connect to the configured catalog database: %w", err)
	}
	sqlDatabase, err := databaseConnection.DB()
	if err != nil {
		return fmt.Errorf("get catalog database connection: %w", err)
	}
	defer func() {
		if err := sqlDatabase.Close(); err != nil {
			log.Printf("close catalog database: %v", err)
		}
	}()

	if err := database.RunSQLMigrations(sqlDatabase, &applicationConfig.Database); err != nil {
		return fmt.Errorf("apply pending catalog database migrations: %w", err)
	}

	brandRepository := repository.NewProductBrandRepository(databaseConnection)
	productRepository := repository.NewProductRepository(databaseConnection)
	outboxRepository := repository.NewOutboxRepository(databaseConnection)
	productCachePublisher := service.NewProductCacheOutboxPublisher(outboxRepository)
	merchantPublisher := service.NewMerchantOutboxPublisher(outboxRepository)
	transactionManager := repository.NewTxManager(
		databaseConnection,
		repository.NewOrderRepository(databaseConnection),
		productRepository,
		repository.NewCouponRepository(databaseConnection),
		repository.NewLoyaltyRepository(databaseConnection),
		repository.NewPaymentRepository(databaseConnection),
	)
	transactionManager.ConfigureOutboxRepository(outboxRepository)
	transactionManager.ConfigureProductBrandRepository(brandRepository)

	brandService := service.NewProductBrandService(brandRepository)
	brandService.ConfigureProductDependencies(productRepository, productCachePublisher, merchantPublisher)
	brandService.ConfigureTxManager(transactionManager)
	brand, err := findOrCreateVerifiedSAPIMNippleBrand(databaseConnection, brandService)
	if err != nil {
		return err
	}

	categoryRepository := repository.NewProductCategoryRepository(databaseConnection)
	category, err := categoryRepository.FindBySlug(product.SpokeNippleProductCategorySlug, false)
	if err != nil {
		return fmt.Errorf("find enabled spoke nipples system category: %w", err)
	}

	productService := service.NewProductService(productRepository, nil, 0)
	productService.ConfigureProductBrandRepository(brandRepository)
	productService.ConfigureProductCategoryRepository(categoryRepository)
	productService.ConfigureProductCacheEventPublisher(productCachePublisher)
	productService.ConfigureMerchantEventPublisher(merchantPublisher)
	productService.ConfigureTxManager(transactionManager)

	for _, seed := range verifiedSAPIMSpokeNippleProductSeeds() {
		created, alreadyPresent, err := createOrVerifySAPIMSpokeNippleProduct(
			productService,
			databaseConnection,
			seed,
			brand.ID,
			category.ID,
		)
		if err != nil {
			return err
		}
		if err := ensureSAPIMSpokeNippleProductWithdrawalEvent(databaseConnection, merchantPublisher, created.ID); err != nil {
			return err
		}
		state := "CREATED"
		if alreadyPresent {
			state = "VERIFIED"
		}
		fmt.Printf(
			"%s id=%d slug=%s model=%q product_type=%s status=%s variants=0 stock=0 price=unset\n",
			state,
			created.ID,
			created.Slug,
			seed.Specification.ModelName,
			created.ProductType,
			created.Status,
		)
	}
	return nil
}

func verifiedSAPIMSpokeNippleProductSeeds() []verifiedSAPIMSpokeNippleProductSeed {
	return []verifiedSAPIMSpokeNippleProductSeed{
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Polyax",
			"sapim-polyax-spoke-nipple",
			"Polyax",
			"",
			nil,
			"https://sapim.eu/download/polyax/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Polyax XL",
			"sapim-polyax-xl-spoke-nipple",
			"Polyax",
			"",
			nil,
			"https://sapim.eu/download/polyax-xl/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Hexa Polyax",
			"sapim-hexa-polyax-spoke-nipple",
			"Polyax",
			product.SpokeNippleDriveInterfaceExternalHex,
			spokeNippleToolSizeMeasurementPointer(5.5),
			"https://sapim.eu/download/hexa-polyax/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"High Hexa Polyax",
			"sapim-high-hexa-polyax-spoke-nipple",
			"Polyax",
			product.SpokeNippleDriveInterfaceExternalHex,
			spokeNippleToolSizeMeasurementPointer(5.5),
			"https://sapim.eu/download/high-hexa-polyax/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Double Square Polyax",
			"sapim-double-square-polyax-spoke-nipple",
			"Polyax",
			product.SpokeNippleDriveInterfaceDoubleSquare,
			nil,
			"https://sapim.eu/download/double-square-polyax/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Double Square XL",
			"sapim-double-square-xl-spoke-nipple",
			"Polyax",
			product.SpokeNippleDriveInterfaceDoubleSquare,
			nil,
			"https://sapim.eu/download/double-square-xl/",
		),
		newVerifiedSAPIMSpokeNippleProductSeed(
			"Inverted",
			"sapim-inverted-spoke-nipple",
			"Inverted nipples",
			"",
			nil,
			"https://sapim.eu/download/inverted/",
		),
	}
}

func newVerifiedSAPIMSpokeNippleProductSeed(
	modelName string,
	slug string,
	manufacturerFamily string,
	rimSideDriveInterface string,
	rimSideToolSizeMM *float64,
	modelSourceURL string,
) verifiedSAPIMSpokeNippleProductSeed {
	manufacturerClaims := []string{
		"SAPIM states that its nipple range is made from brass or aluminum and nipples are forged and drilled using calibrated machinery.",
		"SAPIM states that specialized machines are used for nipple quality control.",
		"SAPIM states that brass nipples are nickel-plated, resist corrosion, suit wheel-building robots, and are offered in silver and black. Model-specific availability is not stated.",
		"SAPIM states that its aluminum nipples use 7075 T6 and are anodized in silver, black, red, or blue. Model-specific availability is not stated.",
		"SAPIM describes Secure Lock as a patented nipple locking system with a standard locking resistance of 12 cNm. Model-specific availability is not stated.",
		"SAPIM describes T-Lock 360 as a compatible fastening treatment that adds approximately +/-15 cNm, doubles initial torque after 24 hours, supports re-truing with minimal torque loss, and has low friction under high tension for smooth, noise-free wheelbuilding. Model-specific availability is not stated.",
		"SAPIM describes T-Lock 360 resistance to water at 93 C, gasoline at 25 C, and oil at 148 C, and recommends holding the spoke during installation. Model-specific availability is not stated.",
		"SAPIM describes reduction nipples for matching 14G rim holes with 13G spokes, or 13G rim holes with 14G spokes. Model-specific availability is not stated.",
	}
	manufacturerOptions := []string{
		"Range-level brass option: nickel-plated, silver or black; applicability to this model is not stated.",
		"Range-level aluminum option: 7075 T6, anodized silver, black, red or blue; applicability to this model is not stated.",
		"Range-level anti-loosening option: Secure Lock; applicability to this model is not stated.",
		"Range-level fastening treatment: T-Lock 360; applicability to this model is not stated.",
		"Range-level spoke-size accommodation: reduction nipple for 14G rim holes with 13G spokes, or 13G rim holes with 14G spokes.",
	}
	sourceURLs := []string{modelSourceURL, verifiedSAPIMNippleSourceURL}
	if rimSideToolSizeMM != nil {
		sourceURLs = append(sourceURLs, verifiedSAPIMHexaNippleWrenchURL)
	}
	modelDescription := fmt.Sprintf(
		"SAPIM %s spoke nipple. The official model listing names this product. The public pages reviewed do not publish model-specific dimensions, thread, supported spoke gauge, material selection, or part number.",
		modelName,
	)

	return verifiedSAPIMSpokeNippleProductSeed{
		Name:        "SAPIM " + modelName + " Spoke Nipple",
		Slug:        slug,
		Description: modelDescription,
		Specification: product.SpokeNippleProductSpecification{
			SchemaVersion:         product.SpokeNippleProductSpecificationVersion,
			ModelName:             modelName,
			ManufacturerFamily:    manufacturerFamily,
			HeadType:              modelName,
			RimSideDriveInterface: rimSideDriveInterface,
			RimSideToolSizeMM:     rimSideToolSizeMM,
			ManufacturerOptions:   manufacturerOptions,
			ManufacturerDescription: "SAPIM's public nipple information provides range-level material and finish details. " +
				"Those options are recorded separately from model-specific fields because their availability for this model is not stated.",
			ManufacturerClaims: manufacturerClaims,
			SourceURLs:         sourceURLs,
		},
	}
}

func spokeNippleToolSizeMeasurementPointer(value float64) *float64 {
	return &value
}

func findOrCreateVerifiedSAPIMNippleBrand(
	databaseConnection *gorm.DB,
	brandService *service.ProductBrandService,
) (*product.ProductBrand, error) {
	var brand product.ProductBrand
	err := databaseConnection.Where("slug = ?", verifiedSAPIMNippleBrandSlug).First(&brand).Error
	if err == nil {
		if brand.Name != verifiedSAPIMNippleBrandName || brand.WebsiteURL != verifiedSAPIMNippleBrandWebsiteURL || !brand.IsEnabled {
			return nil, fmt.Errorf("SAPIM brand slug exists with a different or disabled identity; refusing to attach nipple products")
		}
		return &brand, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find SAPIM brand master data: %w", err)
	}
	createdBrand, err := brandService.Create(service.ProductBrandInput{
		Name:        verifiedSAPIMNippleBrandName,
		Slug:        verifiedSAPIMNippleBrandSlug,
		WebsiteURL:  verifiedSAPIMNippleBrandWebsiteURL,
		Description: "Official SAPIM manufacturer brand record.",
		IsEnabled:   true,
	})
	if err != nil {
		return nil, fmt.Errorf("create SAPIM brand master data: %w", err)
	}
	return createdBrand, nil
}

func createOrVerifySAPIMSpokeNippleProduct(
	productService *service.ProductService,
	databaseConnection *gorm.DB,
	seed verifiedSAPIMSpokeNippleProductSeed,
	brandID uint,
	categoryID uint,
) (*product.Product, bool, error) {
	expectedShortDescription, err := safehtml.Sanitize(seed.Description)
	if err != nil {
		return nil, false, fmt.Errorf("sanitize %s short description: %w", seed.Specification.ModelName, err)
	}
	expectedDescription, err := safehtml.Sanitize(seed.Description)
	if err != nil {
		return nil, false, fmt.Errorf("sanitize %s description: %w", seed.Specification.ModelName, err)
	}

	var existing product.Product
	err = databaseConnection.Where("slug = ? AND locale = ?", seed.Slug, "en").First(&existing).Error
	if err == nil {
		var variantCount int64
		if err := databaseConnection.Model(&product.ProductVariant{}).Where("product_id = ?", existing.ID).Count(&variantCount).Error; err != nil {
			return nil, false, fmt.Errorf("count variants for existing %s: %w", seed.Slug, err)
		}
		matches := existing.Name == seed.Name &&
			existing.ShortDesc == expectedShortDescription &&
			existing.Description == expectedDescription &&
			existing.ProductType == product.ProductTypeSpokeNipple &&
			existing.Status == "inactive" &&
			existing.BrandID != nil && *existing.BrandID == brandID &&
			existing.ProductCategoryID != nil && *existing.ProductCategoryID == categoryID &&
			existing.ProductSpecificationTemplateID == nil &&
			existing.ParentID == nil && existing.SKU == "" && variantCount == 0 &&
			existing.MerchantProductIdentifier == "" &&
			existing.ManufacturerProductIdentifier == "" &&
			existing.StandardProductIdentifier == "" &&
			equalSAPIMSpokeNippleProductSpecification(existing.SpokeNippleSpecification, &seed.Specification)
		if !matches {
			return nil, false, fmt.Errorf("product slug %q already exists with different data; refusing to overwrite it", seed.Slug)
		}
		return &existing, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, fmt.Errorf("check existing product slug %q: %w", seed.Slug, err)
	}

	spokeNippleType := product.ProductTypeSpokeNipple
	created, err := productService.CreateAdminProduct(service.ProductCreateInput{
		ProductType:              &spokeNippleType,
		SpokeNippleSpecification: &seed.Specification,
		ProductCategoryID:        &categoryID,
		BrandID:                  &brandID,
		Name:                     seed.Name,
		Slug:                     seed.Slug,
		ShortDesc:                seed.Description,
		Description:              seed.Description,
		Status:                   "inactive",
		Locale:                   "en",
	})
	if err != nil {
		return nil, false, fmt.Errorf("create SAPIM %s spoke nipple product: %w", seed.Specification.ModelName, err)
	}
	return created, false, nil
}

func ensureSAPIMSpokeNippleProductWithdrawalEvent(
	databaseConnection *gorm.DB,
	merchantPublisher *service.MerchantOutboxPublisher,
	productID uint,
) error {
	aggregateID := fmt.Sprint(productID)
	var existingEvents int64
	err := databaseConnection.Model(&outbox.Event{}).
		Where("event_type = ? AND aggregate_type = ? AND aggregate_id = ?", outbox.EventTypeMerchantProductWithdraw, outbox.AggregateTypeProduct, aggregateID).
		Count(&existingEvents).Error
	if err != nil {
		return fmt.Errorf("check Merchant withdrawal event for spoke nipple product %d: %w", productID, err)
	}
	if existingEvents > 0 {
		return nil
	}
	if err := merchantPublisher.EnqueueProductWithdraw(productID, "product_created"); err != nil {
		return fmt.Errorf("enqueue Merchant withdrawal event for inactive spoke nipple product %d: %w", productID, err)
	}
	return nil
}

func equalSAPIMSpokeNippleProductSpecification(
	actual *product.SpokeNippleProductSpecification,
	expected *product.SpokeNippleProductSpecification,
) bool {
	if actual == nil || expected == nil {
		return actual == expected
	}
	actualJSON, actualErr := json.Marshal(actual)
	expectedJSON, expectedErr := json.Marshal(expected)
	return actualErr == nil && expectedErr == nil && string(actualJSON) == string(expectedJSON)
}

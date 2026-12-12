package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
)

func createCarbonRimProductServiceTestInput(t *testing.T, db *gorm.DB) ProductCreateInput {
	t.Helper()
	root := seedProductCategoryForProductServiceTest(t, db, "Flagship Products", SystemProductCategoryWheelsetSlug, nil)
	category := seedProductCategoryForProductServiceTest(t, db, "Carbon Rim", SystemProductCategoryCarbonRimSlug, &root.ID)
	kind := product.ProductTypeCarbonRim
	tubeless := true
	asymmetricOffsetMM := 0.0
	return ProductCreateInput{
		MerchantProductIdentifier:     "TEST-MERCHANT-PRODUCT",
		ManufacturerProductIdentifier: "TEST-MANUFACTURER-PRODUCT",
		ProductType:                   &kind, ProductCategoryID: &category.ID, Name: "Carbon rim 45", Slug: "dedicated-carbon-rim-45", Locale: "en", Status: "active", Currency: "USD",
		CarbonRimSpecification: &product.CarbonRimSpecification{
			SchemaVersion: 1, Model: "R45", WheelSize: "700c", Material: "carbon_fiber", MaterialDetails: "T700 / T800", RidingUses: []string{"road", "gravel"}, BeadSeatDiameterMM: 622, DepthMM: 45, InternalWidthMM: 25, ExternalWidthMM: 32, BeadStructure: "hooked", TubelessReady: &tubeless, AsymmetricOffsetMM: &asymmetricOffsetMM,
			FinishOptions: []product.CarbonRimSelectableOption{{Value: "matte-black", ImageURL: "/images/matte-black.webp"}},
		},
		Variants: []ProductVariantInput{
			{SKU: "DEDICATED-R45-24", PriceMinor: 19900, Stock: 4, Weight: 430, IsDefault: true, CarbonRimSpecification: &product.CarbonRimVariantSpecification{SpokeHoleCount: 24, DrillingPattern: "uniform", FinishCode: "matte-black"}},
			{SKU: "DEDICATED-R45-28", PriceMinor: 20900, Stock: 8, Weight: 435, CarbonRimSpecification: &product.CarbonRimVariantSpecification{SpokeHoleCount: 28, DrillingPattern: "uniform", FinishCode: "matte-black"}},
		},
	}
}

func TestDedicatedCarbonRimCreationUpdateRoundTripAndOrderConfigurationEvidence(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Equal(t, product.ProductTypeCarbonRim, created.ProductType)
	require.Nil(t, created.ProductSpecificationTemplateID)
	require.Equal(t, input.CarbonRimSpecification, created.CarbonRimSpecification)
	require.Equal(t, "700c", created.CarbonRimSpecification.WheelSize)
	require.Equal(t, []string{"road", "gravel"}, created.CarbonRimSpecification.RidingUses)
	require.Len(t, created.Variants, 2)
	require.Equal(t, 28, created.Variants[1].CarbonRimSpecification.SpokeHoleCount)
	require.JSONEq(t, `{}`, created.Variants[0].OptionValues)
	require.Equal(t, "24H / uniform / matte-black", created.Variants[0].Title)

	newName := "Updated dedicated rim"
	updated, err := svc.UpdateAdminProduct(created.ID, ProductUpdateInput{Name: &newName})
	require.NoError(t, err)
	require.Equal(t, created.CarbonRimSpecification, updated.CarbonRimSpecification)
	require.Equal(t, created.Variants[1].CarbonRimSpecification, updated.Variants[1].CarbonRimSpecification)

	specification := *created.CarbonRimSpecification
	specification.DepthMM = 46
	updated, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateCarbonRimSpecification: true, CarbonRimSpecification: &specification})
	require.NoError(t, err)
	require.Equal(t, 46.0, updated.CarbonRimSpecification.DepthMM)
	variants := input.Variants
	for index := range variants {
		variants[index].ID = &created.Variants[index].ID
		variants[index].CarbonRimSpecification = nil
	}
	variants[0].Stock = 9
	updated, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateVariants: true, Variants: variants})
	require.NoError(t, err)
	require.Equal(t, 9, updated.Variants[0].Stock)
	require.Equal(t, 8, updated.Variants[1].Stock)
	require.NotNil(t, updated.Variants[0].CarbonRimSpecification)
	configuration, err := ResolveProductConfiguration(updated, &updated.Variants[0], nil)
	require.NoError(t, err)
	require.Equal(t, 46.0, configuration.Snapshot.CarbonRimSpecification.DepthMM)
	require.Equal(t, 24, configuration.Snapshot.CarbonRimVariantSpecification.SpokeHoleCount)
	_, err = ResolveProductConfiguration(updated, &updated.Variants[0], []SelectedOption{{GroupSlug: "made-up-option", ValueKeys: []string{"fake"}}})
	require.Error(t, err)
}

func TestDedicatedCarbonRimAllowsFreeformNamesAndDistinctLogoInventorySKUs(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	input.CarbonRimSpecification.DecalOptions = []product.CarbonRimSelectableOption{{Value: "诺贝尔黑", ImageURL: "/images/nobel-black.webp"}}
	input.Variants = []ProductVariantInput{
		{
			SKU:        "DEDICATED-R45-24-NOBEL",
			Title:      "垃圾",
			PriceMinor: 19900,
			Stock:      4,
			Weight:     430,
			IsDefault:  true,
			CarbonRimSpecification: &product.CarbonRimVariantSpecification{
				SpokeHoleCount:  24,
				DrillingPattern: "uniform",
				FinishCode:      "matte-black",
				DecalName:       "诺贝尔黑",
			},
		},
		{
			SKU:        "DEDICATED-R45-24-NO-DECAL",
			Title:      "垃圾",
			PriceMinor: 19900,
			Stock:      6,
			Weight:     430,
			CarbonRimSpecification: &product.CarbonRimVariantSpecification{
				SpokeHoleCount:  24,
				DrillingPattern: "uniform",
				FinishCode:      "matte-black",
			},
		},
	}

	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Len(t, created.Variants, 2)
	require.Equal(t, "垃圾", created.Variants[0].Title)
	require.Equal(t, "垃圾", created.Variants[1].Title)
	require.Equal(t, "诺贝尔黑", created.Variants[0].CarbonRimSpecification.DecalName)
	require.Empty(t, created.Variants[1].CarbonRimSpecification.DecalName)
	require.JSONEq(t, `{}`, created.Variants[0].OptionValues)
	require.JSONEq(t, `{}`, created.Variants[1].OptionValues)
}

func TestDedicatedCarbonRimRejectsDataLossAndCrossProductVariantMutation(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)

	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateCarbonRimSpecification: true})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
	templateID := uint(999)
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{ProductSpecificationTemplateID: &templateID, UpdateProductSpecificationTemplateID: true})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateVariants: true})
	require.ErrorIs(t, err, ErrProductVariantInvalid)
	for index := range input.Variants {
		input.Variants[index].ID = &created.Variants[index].ID
	}
	foreignID := uint(987654)
	input.Variants[0].ID = &foreignID
	newName := "Must not persist"
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{Name: &newName, UpdateVariants: true, Variants: input.Variants})
	require.ErrorIs(t, err, ErrProductVariantInvalid)
	var persisted product.Product
	require.NoError(t, db.First(&persisted, created.ID).Error)
	require.Equal(t, created.Name, persisted.Name)
	input.Variants[0].ID = &created.Variants[0].ID
	input.Variants[0].CarbonRimSpecification.SpokeHoleCount = 32
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateVariants: true, Variants: input.Variants})
	require.ErrorIs(t, err, ErrProductVariantInvalid)
}

func TestDedicatedCarbonRimAllowsExistingActiveSKUTopologySelectionToBeUpdated(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)

	updatedSpecification := *input.CarbonRimSpecification
	updatedSpecification.FinishOptions = append(updatedSpecification.FinishOptions, product.CarbonRimSelectableOption{Value: "ud-gloss", ImageURL: "/images/ud-gloss.webp"})
	updatedSpecification.DecalOptions = []product.CarbonRimSelectableOption{{Value: "诺贝尔黑", ImageURL: "/images/nobel-black.webp"}}
	for index := range input.Variants {
		input.Variants[index].ID = &created.Variants[index].ID
	}
	input.Variants[0].CarbonRimSpecification.DrillingPattern = "2-to-1"
	input.Variants[0].CarbonRimSpecification.FinishCode = "ud-gloss"
	input.Variants[0].CarbonRimSpecification.DecalName = "诺贝尔黑"
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateCarbonRimSpecification: true,
		CarbonRimSpecification:       &updatedSpecification,
		UpdateVariants:               true,
		Variants:                     input.Variants,
	})
	require.NoError(t, err)

	saved, err := svc.GetAdminProduct(created.ID)
	require.NoError(t, err)
	require.Equal(t, "2-to-1", saved.Variants[0].CarbonRimSpecification.DrillingPattern)
	require.Equal(t, "ud-gloss", saved.Variants[0].CarbonRimSpecification.FinishCode)
	require.Equal(t, "诺贝尔黑", saved.Variants[0].CarbonRimSpecification.DecalName)
}

func TestDedicatedCarbonRimOptionImagesBindRegisteredAssetsAndAppearInMediaReferenceScan(t *testing.T) {
	db, svc, _ := createProductMediaTransactionalBindingTestServices(t, false)
	input := createCarbonRimProductServiceTestInput(t, db)
	finishAsset := createRegisteredPublicImageForProductMediaBindingTest(t, db, "catalog/carbon-rim-finish.png")
	decalAsset := createRegisteredPublicImageForProductMediaBindingTest(t, db, "catalog/carbon-rim-decal.png")
	finishAssetID := finishAsset.ID
	decalAssetID := decalAsset.ID
	input.CarbonRimSpecification.FinishOptions[0].ImageURL = finishAsset.URL
	input.CarbonRimSpecification.FinishOptions[0].ImageMediaAssetID = &finishAssetID
	input.CarbonRimSpecification.DecalOptions = []product.CarbonRimSelectableOption{{
		Value: "nobel-black", ImageURL: decalAsset.URL, ImageMediaAssetID: &decalAssetID,
	}}

	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Equal(t, finishAsset.ID, *created.CarbonRimSpecification.FinishOptions[0].ImageMediaAssetID)
	require.Equal(t, finishAsset.URL, created.CarbonRimSpecification.FinishOptions[0].ImageURL)
	require.Equal(t, decalAsset.ID, *created.CarbonRimSpecification.DecalOptions[0].ImageMediaAssetID)

	mediaRepository := repository.NewMediaRepository(db)
	finishReferences, err := mediaRepository.FindAssetReferences(finishAsset)
	require.NoError(t, err)
	require.Len(t, finishReferences, 1)
	require.Equal(t, "carbon_rim_option_image", finishReferences[0].ResourceType)
	require.Contains(t, finishReferences[0].Field, "finish_options[0].image_media_asset_id")
	decalReferences, err := mediaRepository.FindAssetReferences(decalAsset)
	require.NoError(t, err)
	require.Len(t, decalReferences, 1)
	require.Contains(t, decalReferences[0].Field, "decal_options[0].image_media_asset_id")

	replacementAsset := createRegisteredPublicImageForProductMediaBindingTest(t, db, "catalog/carbon-rim-finish-replacement.png")
	replacementAssetID := replacementAsset.ID
	updatedSpecification := *created.CarbonRimSpecification
	updatedSpecification.FinishOptions = append([]product.CarbonRimSelectableOption(nil), created.CarbonRimSpecification.FinishOptions...)
	updatedSpecification.FinishOptions[0].ImageURL = replacementAsset.URL
	updatedSpecification.FinishOptions[0].ImageMediaAssetID = &replacementAssetID
	updated, err := svc.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateCarbonRimSpecification: true,
		CarbonRimSpecification:       &updatedSpecification,
	})
	require.NoError(t, err)
	require.Equal(t, replacementAsset.ID, *updated.CarbonRimSpecification.FinishOptions[0].ImageMediaAssetID)
	oldFinishReferences, err := mediaRepository.FindAssetReferences(finishAsset)
	require.NoError(t, err)
	require.Empty(t, oldFinishReferences)
}

func TestDedicatedCarbonRimRejectsInvalidCreationWithoutPersistingProduct(t *testing.T) {
	for _, scenario := range []string{"duplicate-configuration", "wrong-width", "missing-tubeless", "missing-sku-specification", "generic-type", "template-binding", "two-defaults", "missing-wheel-size", "wheel-size-bsd-conflict", "missing-riding-uses", "wrong-material"} {
		t.Run(scenario, func(t *testing.T) {
			db, svc := newTestProductService(t)
			input := createCarbonRimProductServiceTestInput(t, db)
			switch scenario {
			case "missing-wheel-size":
				input.CarbonRimSpecification.WheelSize = ""
			case "wheel-size-bsd-conflict":
				input.CarbonRimSpecification.WheelSize = "650b"
			case "missing-riding-uses":
				input.CarbonRimSpecification.RidingUses = nil
			case "wrong-material":
				input.CarbonRimSpecification.Material = "aluminum"
			case "duplicate-configuration":
				input.Variants[1].CarbonRimSpecification.SpokeHoleCount = 24
			case "wrong-width":
				input.CarbonRimSpecification.ExternalWidthMM = 20
			case "missing-tubeless":
				input.CarbonRimSpecification.TubelessReady = nil
			case "missing-sku-specification":
				input.Variants[1].CarbonRimSpecification = nil
			case "generic-type":
				input.ProductType = nil
			case "template-binding":
				id := uint(1)
				input.ProductSpecificationTemplateID = &id
			case "two-defaults":
				input.Variants[1].IsDefault = true
			}
			_, err := svc.CreateAdminProduct(input)
			require.Error(t, err)
			var count int64
			require.NoError(t, db.Model(&product.Product{}).Count(&count).Error)
			require.Zero(t, count)
		})
	}
}

func TestDedicatedCarbonRimTranslationUsesSourceEngineeringFactsAndMasterInventory(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	source, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)
	translated, _, err := svc.CopyAdminProductTranslation(source.ID, "fr")
	require.NoError(t, err)
	require.Equal(t, product.ProductTypeCarbonRim, translated.ProductType)
	require.Equal(t, source.CarbonRimSpecification, translated.CarbonRimSpecification)
	require.Equal(t, source.ProductCategoryID, translated.ProductCategoryID)
	require.NotNil(t, source.ProductCategoryID)
	var productCategories []product.ProductCategory
	require.NoError(t, db.Find(&productCategories).Error)
	categoriesByID := make(map[uint]product.ProductCategory, len(productCategories))
	for _, category := range productCategories {
		categoriesByID[category.ID] = category
	}
	currentCategory, categoryFound := categoriesByID[*source.ProductCategoryID]
	require.True(t, categoryFound)
	categorySlugs := []string{currentCategory.Slug}
	for range ProductCategoryMaxDepth {
		if currentCategory.ParentID == nil {
			break
		}
		currentCategory, categoryFound = categoriesByID[*currentCategory.ParentID]
		require.True(t, categoryFound)
		categorySlugs = append(categorySlugs, currentCategory.Slug)
	}
	for _, categorySlug := range categorySlugs {
		listed, total, searchErr := svc.SearchPublic(ProductSearchInput{Locale: "fr", CategorySlug: categorySlug, Page: 1, PageSize: 20})
		require.NoError(t, searchErr)
		require.EqualValues(t, 1, total)
		require.Equal(t, translated.ID, listed[0].ID)
	}
	require.Equal(t, source.Variants[0].ID, *translated.Variants[0].MasterVariantID)
	sourceSpecification := *source.CarbonRimSpecification
	sourceSpecification.DepthMM = 47
	for index := range input.Variants {
		input.Variants[index].ID = &source.Variants[index].ID
	}
	input.Variants[0].Stock = 12
	_, err = svc.UpdateAdminProduct(source.ID, ProductUpdateInput{UpdateCarbonRimSpecification: true, CarbonRimSpecification: &sourceSpecification, UpdateVariants: true, Variants: input.Variants})
	require.NoError(t, err)
	translated, err = svc.GetAdminProduct(translated.ID)
	require.NoError(t, err)
	require.Equal(t, 47.0, translated.CarbonRimSpecification.DepthMM)
	require.Equal(t, 12, translated.Variants[0].Stock)
	changed := *translated.CarbonRimSpecification
	changed.DepthMM = 50
	_, err = svc.UpdateAdminProduct(translated.ID, ProductUpdateInput{UpdateCarbonRimSpecification: true, CarbonRimSpecification: &changed})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
}

func TestDedicatedCarbonRimLateVariantDatabaseFailureRollsBackProductAndSpecifications(t *testing.T) {
	db, svc := newTestProductService(t)
	input := createCarbonRimProductServiceTestInput(t, db)
	created, err := svc.CreateAdminProduct(input)
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TRIGGER reject_carbon_rim_variant_update BEFORE UPDATE ON product_variants BEGIN SELECT RAISE(ABORT, 'simulated late variant write failure'); END`).Error)
	for index := range input.Variants {
		input.Variants[index].ID = &created.Variants[index].ID
	}
	input.Variants[0].Stock = 99
	changedSpecification := *created.CarbonRimSpecification
	changedSpecification.DepthMM = 48
	changedName := "Must be rolled back"
	_, err = svc.UpdateAdminProduct(created.ID, ProductUpdateInput{Name: &changedName, UpdateCarbonRimSpecification: true, CarbonRimSpecification: &changedSpecification, UpdateVariants: true, Variants: input.Variants})
	require.ErrorContains(t, err, "simulated late variant write failure")
	persisted, err := svc.GetAdminProduct(created.ID)
	require.NoError(t, err)
	require.Equal(t, created.Name, persisted.Name)
	require.Equal(t, created.CarbonRimSpecification, persisted.CarbonRimSpecification)
	require.Equal(t, created.Variants[0].Stock, persisted.Variants[0].Stock)
}

func TestDedicatedCarbonRimAllowsSavingInactiveProductWithAllSalesVariantsDisabled(t *testing.T) {
	db, productService := newTestProductService(t)
	createdProduct, err := productService.CreateAdminProduct(createCarbonRimProductServiceTestInput(t, db))
	require.NoError(t, err)
	require.Len(t, createdProduct.Variants, 2)

	inactiveStatus := "inactive"
	disabled := false
	variants := make([]ProductVariantInput, 0, len(createdProduct.Variants))
	for index := range createdProduct.Variants {
		variant := createdProduct.Variants[index]
		variants = append(variants, ProductVariantInput{
			ID:                     &variant.ID,
			SKU:                    variant.SKU,
			PriceMinor:             variant.PriceMinor,
			Stock:                  variant.Stock,
			Weight:                 variant.Weight,
			IsDefault:              variant.IsDefault,
			IsActive:               &disabled,
			CarbonRimSpecification: variant.CarbonRimSpecification,
		})
	}

	updatedProduct, err := productService.UpdateAdminProduct(createdProduct.ID, ProductUpdateInput{
		Status:         &inactiveStatus,
		Variants:       variants,
		UpdateVariants: true,
	})
	require.NoError(t, err)
	require.NotNil(t, updatedProduct)
	require.Equal(t, "inactive", updatedProduct.Status)
	require.Len(t, updatedProduct.Variants, 2)
	for _, variant := range updatedProduct.Variants {
		require.False(t, variant.IsActive)
	}
}

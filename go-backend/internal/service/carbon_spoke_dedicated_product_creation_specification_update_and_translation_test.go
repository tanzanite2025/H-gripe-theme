package service

import (
	"encoding/json"
	"testing"

	"commerce-platform/internal/domain/product"

	"github.com/stretchr/testify/require"
)

func TestDedicatedCarbonSpokeCreationSpecificationUpdateAndTranslationRoundTrip(t *testing.T) {
	db, productService := newTestProductService(t)
	flagshipCategory := seedProductCategoryForProductServiceTest(t, db, "Flagship Products", "flagship-products", nil)
	carbonSpokeCategory := seedProductCategoryForProductServiceTest(t, db, "Carbon Fiber Spokes", product.CarbonSpokeProductCategorySlug, &flagshipCategory.ID)

	productType := product.ProductTypeCarbonSpoke
	lengthMM := 280.0
	specification := &product.CarbonSpokeProductSpecification{
		SchemaVersion: product.CarbonSpokeProductSpecificationVersion,
		Model:         "CS-280",
		BodyMaterial:  product.CarbonSpokeBodyMaterialCarbonFiber,
		LengthMM:      &lengthMM,
	}
	input := ProductCreateInput{
		ProductType:                   &productType,
		ProductCategoryID:             &flagshipCategory.ID,
		CarbonSpokeSpecification:      specification,
		MerchantProductIdentifier:     "CS-MERCHANT-280",
		ManufacturerProductIdentifier: "CS-280",
		Name:                          "Carbon Fiber Spoke",
		Slug:                          "carbon-spoke-test",
		Locale:                        "en",
		Status:                        "active",
		Currency:                      "USD",
		Variants: []ProductVariantInput{{
			SKU: "CS-280-SINGLE", PriceMinor: 1400, Stock: 3, IsDefault: true,
		}},
	}
	_, err := productService.CreateAdminProduct(input)
	require.ErrorIs(t, err, ErrProductCategoryInvalid)

	input.ProductCategoryID = &carbonSpokeCategory.ID
	created, err := productService.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Equal(t, productType, created.ProductType)
	require.Equal(t, specification, created.CarbonSpokeSpecification)
	require.Len(t, created.Variants, 1)
	require.Equal(t, "CS-280-SINGLE", created.Variants[0].SKU)

	ordinaryProductInput := input
	ordinaryProductInput.ProductType = nil
	ordinaryProductInput.CarbonSpokeSpecification = nil
	ordinaryProductInput.Name = "Spoke packaging"
	ordinaryProductInput.Slug = "spoke-packaging-test"
	ordinaryProductInput.MerchantProductIdentifier = "PACKAGING-MERCHANT"
	ordinaryProductInput.ManufacturerProductIdentifier = "PACKAGING"
	ordinaryProductInput.Variants = []ProductVariantInput{{
		SKU: "PACKAGING-SINGLE", PriceMinor: 400, Stock: 3, IsDefault: true,
	}}
	ordinaryProduct, err := productService.CreateAdminProduct(ordinaryProductInput)
	require.NoError(t, err)
	require.Equal(t, &carbonSpokeCategory.ID, ordinaryProduct.ProductCategoryID)
	require.Empty(t, ordinaryProduct.ProductType)
	require.Nil(t, ordinaryProduct.CarbonSpokeSpecification)

	configureSpokeProductTranslationTransactionalOutboxForTest(t, db, productService)
	translated, _, err := productService.CopyAdminProductTranslation(created.ID, "fr")
	require.NoError(t, err)
	require.Equal(t, specification, translated.CarbonSpokeSpecification)

	update := *specification
	midsectionWidthMM, midsectionThicknessMM := 4.2, 1.2
	update.MidsectionProfile = product.CarbonSpokeMidsectionProfileBladed
	update.BodyWidthMM = &midsectionWidthMM
	update.BodyThicknessMM = &midsectionThicknessMM
	update.HubEndInterface = "Straight-pull"
	update.HubEndMaterial = product.CarbonSpokeEndFittingMaterialTitaniumAlloy
	update.RimEndInterface = "Threaded end"
	update.RimEndMaterial = product.CarbonSpokeEndFittingMaterialStainlessSteel
	update.HubCompatibility = product.CarbonSpokeHubCompatibilityDedicatedHubRequired
	update.HubCompatibilityNotes = "Fits hub model A only"
	_, err = productService.UpdateAdminProduct(translated.ID, ProductUpdateInput{
		UpdateCarbonSpokeSpecification: true,
		CarbonSpokeSpecification:       &update,
	})
	require.ErrorIs(t, err, ErrProductSpecInvalid)

	updated, err := productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateCarbonSpokeSpecification: true,
		CarbonSpokeSpecification:       &update,
	})
	require.NoError(t, err)
	require.Equal(t, &update, updated.CarbonSpokeSpecification)

	var persistedTranslationJSON string
	require.NoError(t, db.Raw("SELECT carbon_spoke_specification FROM products WHERE id = ?", translated.ID).Scan(&persistedTranslationJSON).Error)
	var persistedTranslation product.CarbonSpokeProductSpecification
	require.NoError(t, json.Unmarshal([]byte(persistedTranslationJSON), &persistedTranslation))
	require.Equal(t, update, persistedTranslation)

	invalidUpdate := update
	invalidUpdate.HubCompatibility = "all_hubs"
	_, err = productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateCarbonSpokeSpecification: true,
		CarbonSpokeSpecification:       &invalidUpdate,
	})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
	require.ErrorContains(t, err, "hub_compatibility")

	invalidUpdate = update
	invalidUpdate.RimEndMaterial = product.CarbonSpokeEndFittingMaterialOther
	_, err = productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateCarbonSpokeSpecification: true,
		CarbonSpokeSpecification:       &invalidUpdate,
	})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
	require.ErrorContains(t, err, "rim_end_material_detail")
}

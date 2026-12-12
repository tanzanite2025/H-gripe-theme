package service

import (
	"testing"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/testfixtures"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func createHubDedicatedProductServiceTestInput(t *testing.T, db *gorm.DB) ProductCreateInput {
	t.Helper()
	testfixtures.SeedVerifiedBicycleAxleInterfaceStandardCatalogForProductTests(t, db)
	wheelComponents := seedProductCategoryForProductServiceTest(t, db, "Wheel Components", SystemProductCategoryWheelComponentsSlug, nil)
	hubCategory := seedProductCategoryForProductServiceTest(t, db, "Hubs", SystemProductCategoryHubSlug, &wheelComponents.ID)
	productType := product.ProductTypeHub
	return ProductCreateInput{
		ProductType:               &productType,
		ProductCategoryID:         &hubCategory.ID,
		HubSpecification:          &product.HubSpecification{SchemaVersion: 2, SeriesName: "  Dynamo H1  "},
		Name:                      "Dynamo Front Hub H1",
		Slug:                      "dynamo-front-hub-h1",
		MerchantProductIdentifier: "HUB-MERCHANT-H1",
		Currency:                  "USD",
		Locale:                    "en",
		Status:                    "active",
		Variants: []ProductVariantInput{{
			ManufacturerProductIdentifier: "HUB-MANUFACTURER-H1",
			StandardProductIdentifier:     "4006381333931",
			SKU:                           "DYNAMO-H1-12X100-24H",
			Title:                         "Front 12x100 / center_lock /  / 24H / j_bend",
			PriceMinor:                    18500,
			Stock:                         5,
			IsDefault:                     true,
			IsActive:                      boolPtr(true),
			HubVariantSpecification: &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: product.HubSalesUnitFrontHub, Model: " Dynamo Front H1 ", RidingUses: []string{"road", "gravel"},
				FrontHub: &product.HubVariantPositionConfiguration{
					Material: " aluminum ", BearingType: " sealed cartridge ",
					AxleInterfaceStandardCodes: []string{"front_ta_12x100"},
					BrakeInterface:             " CENTER_LOCK ",
					SpokeHoleCount:             24,
					SpokeHoleDistribution:      " UNIFORM ",
					SpokeHeadStyle:             " J_BEND ",
					WeightG:                    hubDedicatedTestFloat64Pointer(140),
				},
			},
		}},
	}
}

func hubDedicatedTestFloat64Pointer(value float64) *float64 {
	return &value
}

func countHubDedicatedProductServiceTestProducts(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var count int64
	require.NoError(t, db.Model(&product.Product{}).Count(&count).Error)
	return count
}

func TestDedicatedHubProductAndSKUSpecificationsCreateUpdateAndReadBack(t *testing.T) {
	db, productService := newTestProductService(t)
	input := createHubDedicatedProductServiceTestInput(t, db)
	rear := &product.HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"rear_ta_12x142"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend", DriveInterface: "freehub", FreehubBody: "HG"}
	input.Variants = append(input.Variants,
		ProductVariantInput{SKU: "DYNAMO-REAR", PriceMinor: 25000, Stock: 3, ManufacturerProductIdentifier: "REAR-MPN", HubVariantSpecification: &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: product.HubSalesUnitRearHub, Model: "Rear", RidingUses: []string{"gravel"}, RearHub: rear}},
		ProductVariantInput{SKU: "DYNAMO-SET", PriceMinor: 40000, Stock: 2, ManufacturerProductIdentifier: "SET-MPN", HubVariantSpecification: &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: product.HubSalesUnitHubset, Model: "Set", RidingUses: []string{"road"}, FrontHub: input.Variants[0].HubVariantSpecification.FrontHub, RearHub: rear}})
	created, err := productService.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Equal(t, "Dynamo H1", created.HubSpecification.SeriesName)
	require.Empty(t, created.ManufacturerProductIdentifier)
	require.Len(t, created.Variants, 3)
	require.Equal(t, product.HubSalesUnitFrontHub, created.Variants[0].HubVariantSpecification.SalesUnit)
	require.Equal(t, product.HubSalesUnitRearHub, created.Variants[1].HubVariantSpecification.SalesUnit)
	require.Equal(t, product.HubSalesUnitHubset, created.Variants[2].HubVariantSpecification.SalesUnit)
	require.Equal(t, "aluminum", created.Variants[0].HubVariantSpecification.FrontHub.Material)
	require.Equal(t, "4006381333931", created.Variants[0].StandardProductIdentifier)
	translated, _, err := productService.CopyAdminProductTranslation(created.ID, "zh_cn")
	require.NoError(t, err)
	require.Equal(t, created.HubSpecification, translated.HubSpecification)
	require.Len(t, translated.Variants, 3)
	for index := range created.Variants {
		require.Equal(t, created.Variants[index].HubVariantSpecification, translated.Variants[index].HubVariantSpecification)
		require.Equal(t, created.Variants[index].ManufacturerProductIdentifier, translated.Variants[index].ManufacturerProductIdentifier)
		require.Equal(t, created.Variants[index].ID, *translated.Variants[index].MasterVariantID)
	}
	updated, err := productService.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateHubSpecification: true, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Dynamo revised series"}})
	require.NoError(t, err)
	require.Equal(t, "Dynamo revised series", updated.HubSpecification.SeriesName)
	translatedReadback, err := productService.GetAdminProduct(translated.ID)
	require.NoError(t, err)
	require.Equal(t, updated.HubSpecification, translatedReadback.HubSpecification)
	reloaded, err := productService.GetAdminProduct(created.ID)
	require.NoError(t, err)
	require.Len(t, reloaded.Variants, 3)
	for index := range created.Variants {
		require.Equal(t, created.Variants[index].HubVariantSpecification, reloaded.Variants[index].HubVariantSpecification)
		require.Equal(t, created.Variants[index].Stock, reloaded.Variants[index].Stock)
	}
	changes := make([]ProductVariantInput, 0, 3)
	for _, variant := range reloaded.Variants {
		changes = append(changes, ProductVariantInput{ID: &variant.ID, SKU: variant.SKU, PriceMinor: variant.PriceMinor, Stock: variant.Stock, IsDefault: variant.IsDefault, IsActive: boolPtr(true), HubVariantSpecification: variant.HubVariantSpecification, ManufacturerProductIdentifier: variant.ManufacturerProductIdentifier, StandardProductIdentifier: variant.StandardProductIdentifier})
	}
	changes[0].HubVariantSpecification.FrontHub.BrakeInterface = "6_bolt"
	_, err = productService.UpdateAdminProduct(created.ID, ProductUpdateInput{UpdateVariants: true, Variants: changes})
	require.ErrorContains(t, err, "mechanical configuration is immutable")
	persisted, err := productService.GetAdminProduct(created.ID)
	require.NoError(t, err)
	require.Equal(t, "center_lock", persisted.Variants[0].HubVariantSpecification.FrontHub.BrakeInterface)
}

func TestDedicatedHubAllowsSavingInactiveProductWithAllSalesVariantsDisabled(t *testing.T) {
	db, productService := newTestProductService(t)
	createdProduct, err := productService.CreateAdminProduct(createHubDedicatedProductServiceTestInput(t, db))
	require.NoError(t, err)
	require.Len(t, createdProduct.Variants, 1)

	inactiveStatus := "inactive"
	disabled := false
	variant := createdProduct.Variants[0]
	updatedProduct, err := productService.UpdateAdminProduct(createdProduct.ID, ProductUpdateInput{
		Status: &inactiveStatus,
		Variants: []ProductVariantInput{{
			ID:                            &variant.ID,
			SKU:                           variant.SKU,
			PriceMinor:                    variant.PriceMinor,
			Stock:                         variant.Stock,
			Weight:                        variant.Weight,
			IsDefault:                     true,
			IsActive:                      &disabled,
			ManufacturerProductIdentifier: variant.ManufacturerProductIdentifier,
			StandardProductIdentifier:     variant.StandardProductIdentifier,
			HubVariantSpecification:       variant.HubVariantSpecification,
		}},
		UpdateVariants: true,
	})

	require.NoError(t, err)
	require.NotNil(t, updatedProduct)
	require.Equal(t, "inactive", updatedProduct.Status)
	require.Len(t, updatedProduct.Variants, 1)
	require.False(t, updatedProduct.Variants[0].IsActive)
	require.True(t, updatedProduct.Variants[0].IsDefault)
}

func TestDedicatedHubProductCreationRejectsInvalidProductAndSKUBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*ProductCreateInput)
	}{
		{"product-level manufacturer code", func(input *ProductCreateInput) { input.ManufacturerProductIdentifier = "wrong-scope" }},
		{"invalid SKU GTIN", func(input *ProductCreateInput) { input.Variants[0].StandardProductIdentifier = "4006381333932" }},
		{"missing riding use", func(input *ProductCreateInput) { input.Variants[0].HubVariantSpecification.RidingUses = nil }},
		{"missing matching sales position", func(input *ProductCreateInput) { input.Variants[0].HubVariantSpecification.FrontHub = nil }},
		{"missing SKU configuration", func(input *ProductCreateInput) { input.Variants[0].HubVariantSpecification = nil }},
		{"front SKU with rear drive fields", func(input *ProductCreateInput) {
			input.Variants[0].HubVariantSpecification.FrontHub.DriveInterface = "freehub"
		}},
		{"unknown brake interface", func(input *ProductCreateInput) {
			input.Variants[0].HubVariantSpecification.FrontHub.BrakeInterface = "six_bolt"
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, productService := newTestProductService(t)
			input := createHubDedicatedProductServiceTestInput(t, db)
			test.mutate(&input)
			_, err := productService.CreateAdminProduct(input)
			require.Error(t, err)
			require.Zero(t, countHubDedicatedProductServiceTestProducts(t, db))
		})
	}
}

func TestHubSystemCategoryIsReservedForDedicatedHubProducts(t *testing.T) {
	db, productService := newTestProductService(t)
	input := createHubDedicatedProductServiceTestInput(t, db)
	input.ProductType = nil
	input.HubSpecification = nil
	input.Variants = nil
	_, err := productService.CreateAdminProduct(input)
	require.ErrorIs(t, err, ErrProductCategoryInvalid)
	require.Zero(t, countHubDedicatedProductServiceTestProducts(t, db))
}

package service

import (
	"testing"

	"commerce-platform/internal/domain/product"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func createHubDedicatedProductServiceTestInput(t *testing.T, db *gorm.DB) ProductCreateInput {
	t.Helper()
	wheelComponents := seedProductCategoryForProductServiceTest(t, db, "Wheel Components", SystemProductCategoryWheelComponentsSlug, nil)
	hubCategory := seedProductCategoryForProductServiceTest(t, db, "Hubs", SystemProductCategoryHubSlug, &wheelComponents.ID)
	productType := product.ProductTypeHub
	return ProductCreateInput{
		ProductType:       &productType,
		ProductCategoryID: &hubCategory.ID,
		HubSpecification: &product.HubSpecification{
			SchemaVersion: 1,
			SalesUnit:     product.HubSalesUnitFrontHub,
			Model:         "  Dynamo Front H1  ",
			RidingUses:    []string{"road", "gravel"},
			FrontHub:      &product.HubProductPositionFacts{Material: " aluminum ", BearingType: " sealed cartridge "},
		},
		Name:                          "Dynamo Front Hub H1",
		Slug:                          "dynamo-front-hub-h1",
		MerchantProductIdentifier:     "HUB-MERCHANT-H1",
		ManufacturerProductIdentifier: "HUB-MANUFACTURER-H1",
		Currency:                      "USD",
		Locale:                        "en",
		Status:                        "active",
		Variants: []ProductVariantInput{{
			SKU:        "DYNAMO-H1-12X100-24H",
			Title:      "Front 12x100 / center_lock /  / 24H / j_bend",
			PriceMinor: 18500,
			Stock:      5,
			IsDefault:  true,
			IsActive:   boolPtr(true),
			HubVariantSpecification: &product.HubVariantSpecification{
				FrontHub: &product.HubVariantPositionConfiguration{
					AxleType:              " THRU_AXLE ",
					AxleStandard:          " 12x100 mm ",
					AxleSpacingMM:         100,
					BrakeInterface:        " CENTER_LOCK ",
					SpokeHoleCount:        24,
					SpokeHoleDistribution: " UNIFORM ",
					SpokeHeadStyle:        " J_BEND ",
					WeightG:               hubDedicatedTestFloat64Pointer(140),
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
	created, err := productService.CreateAdminProduct(input)
	require.NoError(t, err)
	require.Equal(t, product.ProductTypeHub, created.ProductType)
	require.Equal(t, "Dynamo Front H1", created.HubSpecification.Model)
	require.Equal(t, []string{"road", "gravel"}, created.HubSpecification.RidingUses)
	require.Equal(t, "aluminum", created.HubSpecification.FrontHub.Material)
	require.Nil(t, created.ProductSpecificationTemplateID)
	require.Len(t, created.Variants, 1)
	require.Equal(t, "thru_axle", created.Variants[0].HubVariantSpecification.FrontHub.AxleType)
	require.Equal(t, "center_lock", created.Variants[0].HubVariantSpecification.FrontHub.BrakeInterface)
	require.Equal(t, "j_bend", created.Variants[0].HubVariantSpecification.FrontHub.SpokeHeadStyle)
	require.Equal(t, 140.0, *created.Variants[0].HubVariantSpecification.FrontHub.WeightG)

	translated, _, err := productService.CopyAdminProductTranslation(created.ID, "zh_cn")
	require.NoError(t, err)
	require.Equal(t, created.HubSpecification, translated.HubSpecification)
	require.Len(t, translated.Variants, 1)
	require.Equal(t, created.Variants[0].HubVariantSpecification, translated.Variants[0].HubVariantSpecification)

	changedSalesUnit := *created.HubSpecification
	changedSalesUnit.SalesUnit = product.HubSalesUnitRearHub
	changedSalesUnit.FrontHub = nil
	changedSalesUnit.RearHub = &product.HubProductPositionFacts{Material: "aluminum"}
	_, err = productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateHubSpecification: true,
		HubSpecification:       &changedSalesUnit,
	})
	require.ErrorIs(t, err, ErrProductSpecInvalid)
	require.ErrorContains(t, err, "sales_unit is product identity")

	updatedSpecification := *created.HubSpecification
	updatedSpecification.FrontHub = &product.HubProductPositionFacts{Material: "aluminum alloy", BearingType: "sealed cartridge"}
	updated, err := productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateHubSpecification: true,
		HubSpecification:       &updatedSpecification,
	})
	require.NoError(t, err)
	require.Equal(t, "aluminum alloy", updated.HubSpecification.FrontHub.Material)

	reloaded, err := productService.GetAdminProduct(created.ID)
	require.NoError(t, err)
	require.Equal(t, "aluminum alloy", reloaded.HubSpecification.FrontHub.Material)
	require.Equal(t, "12x100 mm", reloaded.Variants[0].HubVariantSpecification.FrontHub.AxleStandard)

	changedConfiguration := reloaded.Variants[0].HubVariantSpecification
	changedConfiguration.FrontHub.AxleStandard = "15x100 mm"
	_, err = productService.UpdateAdminProduct(created.ID, ProductUpdateInput{
		UpdateVariants: true,
		Variants: []ProductVariantInput{{
			ID:                      &reloaded.Variants[0].ID,
			SKU:                     reloaded.Variants[0].SKU,
			PriceMinor:              reloaded.Variants[0].PriceMinor,
			Stock:                   reloaded.Variants[0].Stock,
			IsDefault:               true,
			IsActive:                boolPtr(true),
			HubVariantSpecification: changedConfiguration,
		}},
	})
	require.ErrorIs(t, err, ErrProductVariantInvalid)
	require.ErrorContains(t, err, "mechanical configuration is immutable")
	var persisted product.Product
	require.NoError(t, db.First(&persisted, created.ID).Error)
	require.Equal(t, "aluminum alloy", persisted.HubSpecification.FrontHub.Material)
}

func TestDedicatedHubProductCreationRejectsInvalidProductAndSKUBoundaries(t *testing.T) {
	for _, test := range []struct {
		name   string
		mutate func(*ProductCreateInput)
	}{
		{"missing riding use", func(input *ProductCreateInput) { input.HubSpecification.RidingUses = nil }},
		{"missing matching sales position", func(input *ProductCreateInput) { input.HubSpecification.FrontHub = nil }},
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

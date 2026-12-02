package service

import (
	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/repository"
	"github.com/stretchr/testify/require"
	"strconv"
	"testing"
)

func TestHubSalesVariantCatalogRejectsUnknownWrongPositionDuplicateDraftAndWithdrawnCodes(t *testing.T) {
	for _, scenario := range []struct {
		name   string
		codes  []string
		status string
	}{
		{"unknown", []string{"unknown_catalog_code"}, ""},
		{"wrong position", []string{"rear_ta_12x142"}, ""},
		{"duplicate", []string{"front_ta_12x100", "front_ta_12x100"}, ""},
		{"draft", []string{"front_ta_12x100"}, "draft"},
		{"withdrawn", []string{"front_ta_12x100"}, "withdrawn"},
		{"retired new selection", []string{"front_ta_12x100"}, "retired"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			database, service := newTestProductService(t)
			input := createHubDedicatedProductServiceTestInput(t, database)
			input.Variants[0].HubVariantSpecification.FrontHub.AxleInterfaceStandardCodes = scenario.codes
			if scenario.status != "" {
				require.NoError(t, database.Table("bicycle_axle_interface_standards").Where("standard_code = ?", "front_ta_12x100").Update("lifecycle_status", scenario.status).Error)
			}
			_, err := service.CreateAdminProduct(input)
			require.Error(t, err)
			require.Zero(t, countHubDedicatedProductServiceTestProducts(t, database), "invalid reference must not partially create a product")
		})
	}
}

func TestAxleCatalogLifecycleChangesInvalidateSourceAndTranslatedProductCaches(t *testing.T) {
	database, products := newTestProductService(t)
	created, err := products.CreateAdminProduct(createHubDedicatedProductServiceTestInput(t, database))
	require.NoError(t, err)
	translated, _, err := products.CopyAdminProductTranslation(created.ID, "zh_cn")
	require.NoError(t, err)
	cache := &recordingProductDetailCache{}
	products.productCacheInvalidator = NewProductDetailCacheInvalidator(products.productRepo, cache)
	catalogRepository := repository.NewBicycleAxleInterfaceStandardRepository(database)
	catalog := NewBicycleAxleInterfaceStandardService(catalogRepository)
	catalog.ConfigureProductReferenceCacheInvalidation(products)
	var standard axleinterfacecatalog.BicycleAxleInterfaceStandard
	require.NoError(t, database.Where("standard_code = ?", "front_ta_12x100").First(&standard).Error)
	_, err = catalog.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{LifecycleStatus: axleinterfacecatalog.LifecycleStatusRetired, ChangedByUserID: 1, Reason: "Stop accepting new selections"})
	require.NoError(t, err)
	require.Contains(t, cache.deletedKeys, "product:"+strconv.FormatUint(uint64(created.ID), 10))
	require.Contains(t, cache.deletedKeys, "product:"+strconv.FormatUint(uint64(translated.ID), 10))
}

func TestHubSalesVariantCatalogPreservesRetiredReferencesAndUpdatesReviewedCodeSelections(t *testing.T) {
	database, service := newTestProductService(t)
	created, err := service.CreateAdminProduct(createHubDedicatedProductServiceTestInput(t, database))
	require.NoError(t, err)
	variant := created.Variants[0]
	require.NoError(t, database.Table("bicycle_axle_interface_standards").Where("standard_code = ?", "front_ta_12x100").Update("lifecycle_status", "retired").Error)
	input := ProductUpdateInput{UpdateVariants: true, Variants: []ProductVariantInput{{ID: &variant.ID, SKU: variant.SKU, PriceMinor: variant.PriceMinor, Stock: variant.Stock, IsDefault: true, IsActive: boolPtr(true), HubVariantSpecification: variant.HubVariantSpecification}}}
	_, err = service.UpdateAdminProduct(created.ID, input)
	require.NoError(t, err, "saving an existing retired reference must remain possible")
	input.Variants[0].HubVariantSpecification.FrontHub.AxleInterfaceStandardCodes = []string{"front_ta_15x100"}
	updated, err := service.UpdateAdminProduct(created.ID, input)
	require.NoError(t, err)
	require.Equal(t, []string{"front_ta_15x100"}, updated.Variants[0].HubVariantSpecification.FrontHub.AxleInterfaceStandardCodes)
	require.Equal(t, product.ProductTypeHub, updated.ProductType)
}

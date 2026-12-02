package repository

import (
	"testing"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/testfixtures"

	"github.com/stretchr/testify/require"
)

func TestHubMixedSalesVariantAxleSearchCannotCombineSeparateFrontAndRearRows(t *testing.T) {
	database := newProductQueryTestDB(t)
	testfixtures.SeedVerifiedBicycleAxleInterfaceStandardCatalogForProductTests(t, database)
	item := product.Product{Name: "Mixed hub series", Slug: "mixed-hub-series", Locale: "en", Status: "active", Currency: "USD", PriceMinor: 10000, ProductType: product.ProductTypeHub, HubSpecification: &product.HubSpecification{SchemaVersion: 2, SeriesName: "Mixed series"}}
	require.NoError(t, database.Create(&item).Error)
	front := &product.HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"front_ta_12x100"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend"}
	rear := &product.HubVariantPositionConfiguration{AxleInterfaceStandardCodes: []string{"rear_ta_12x142"}, BrakeInterface: "center_lock", SpokeHoleCount: 24, SpokeHeadStyle: "j_bend", DriveInterface: "freehub", FreehubBody: "HG"}
	for index, unit := range []product.HubSalesUnit{product.HubSalesUnitFrontHub, product.HubSalesUnitRearHub} {
		specification := &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: unit, Model: string(unit), RidingUses: []string{"road"}}
		if index == 0 {
			specification.FrontHub = front
		} else {
			specification.RearHub = rear
		}
		row := product.ProductVariant{ProductID: item.ID, SKU: "MIXED-" + string(unit), Currency: "USD", PriceMinor: 10000, Stock: 2, IsActive: true, HubVariantSpecification: specification}
		require.NoError(t, database.Create(&row).Error)
	}
	repository := NewProductRepository(database)
	query := ProductQuickBuyCandidateQuery{Locale: "en", Limit: 10, SpecFilters: map[string][]string{"front_axle": {"front_ta_12x100"}, "rear_axle": {"rear_ta_12x142"}}}
	_, count, err := repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Zero(t, count, "separate front and rear sales items must not become an invented hubset")
	set := product.ProductVariant{ProductID: item.ID, SKU: "MIXED-HUBSET", Currency: "USD", PriceMinor: 18000, Stock: 1, IsActive: true, HubVariantSpecification: &product.HubVariantSpecification{SchemaVersion: 3, SalesUnit: product.HubSalesUnitHubset, Model: "Set", RidingUses: []string{"road"}, FrontHub: front, RearHub: rear}}
	require.NoError(t, database.Create(&set).Error)
	results, count, err := repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, results, 1)
	require.Len(t, results[0].Variants, 1)
	require.Equal(t, set.ID, results[0].Variants[0].ID)
	require.Equal(t, product.HubSalesUnitHubset, results[0].Variants[0].HubVariantSpecification.SalesUnit)
	results, count, err = repository.SearchPublic(ProductSearchQuery{Locale: "en", Status: "active", Limit: 10, SpecFilters: query.SpecFilters})
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, results[0].Variants, 1)
	require.Equal(t, set.ID, results[0].Variants[0].ID)
	query.SpecFilters = map[string][]string{"rear_axle": {"rear_ta_12x142"}}
	results, count, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	require.Len(t, results[0].Variants, 2)
	for _, variant := range results[0].Variants {
		require.NotEqual(t, product.HubSalesUnitFrontHub, variant.HubVariantSpecification.SalesUnit)
	}
	query.SpecFilters["wheel_size"] = []string{"29"}
	_, count, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Zero(t, count, "wheelset-specific filters cannot recommend a hub as a wheelset")
}

package repository

import (
	"strings"
	"testing"

	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/testfixtures"
	"github.com/stretchr/testify/require"
)

func TestPublicBicycleTireFiltersUseETRTODiameterAndRecordedRidingUses(t *testing.T) {
	db := newProductQueryTestDB(t)
	repo := NewProductRepository(db)
	require.NoError(t, db.AutoMigrate(&product.ProductCategory{}))
	category := product.ProductCategory{
		Slug: product.BicycleTireProductCategorySlug, Name: "Tires", Depth: 1, IsEnabled: true,
	}
	require.NoError(t, db.Create(&category).Error)

	emptyOptions, err := repo.ListPublicProductCategoryFilterOptions(category.Slug)
	require.NoError(t, err)
	require.Equal(t, []string{product.WheelsetFilterKeyWheelSize, bicycleTireTubelessSupportFilterSlug}, findFilterSlugs(emptyOptions.Specifications))
	require.Equal(t, product.ProductBicycleTireWheelSizeFilterOptions(), emptyOptions.WheelSizeOptions)
	wheelSizeOptionsByKey := make(map[string]product.ProductWheelSizeFilterOption, len(emptyOptions.WheelSizeOptions))
	for _, wheelSizeOption := range emptyOptions.WheelSizeOptions {
		wheelSizeOptionsByKey[wheelSizeOption.Key] = wheelSizeOption
		require.NotEmpty(t, product.BicycleTireWheelDiameterFilterValues(wheelSizeOption.Values), wheelSizeOption.Key)
	}
	require.Contains(t, wheelSizeOptionsByKey["700c"].Values, "622")
	require.NotContains(t, wheelSizeOptionsByKey["29"].Values, "622")
	for wheelSize, diameters := range map[string][]string{
		"20": {"406", "451"}, "24": {"507"}, "26": {"559"}, "27.5": {"584"},
		"650C": {"571"}, "29": {"622"}, "700C": {"622"}, "622": {"622"},
	} {
		require.Equal(t, diameters, product.BicycleTireWheelDiameterFilterValues([]string{wheelSize}), wheelSize)
	}

	createTire := func(slug, etrto, seal, status string, ridingUses []string) uint {
		t.Helper()
		item := product.Product{
			Slug: slug, Name: slug, ProductType: product.ProductTypeBicycleTire,
			Status: status, Locale: "en", ProductCategoryID: &category.ID,
			BicycleTireSpecification: &product.BicycleTireSpecification{
				SchemaVersion: 1, ETRTO: etrto, Seal: seal, RidingUses: ridingUses,
			},
		}
		require.NoError(t, db.Create(&item).Error)
		require.NoError(t, db.Create(&product.ProductVariant{
			ProductID: item.ID, SKU: strings.ToUpper(slug), IsActive: true,
		}).Error)
		return item.ID
	}
	roadTireID := createTire("road-tire", " 32-622 ", " TLE ", "active", []string{"road"})
	gravelTireID := createTire("gravel-tire", "45-622", "tlr", "active", []string{"gravel"})
	tubeTireID := createTire("tube-tire", "32-622", "Tube", "active", nil)
	unrecordedSealTireID := createTire("unrecorded-seal-tire", "32-622", "", "active", nil)
	tubelessReadyTireID := createTire("old-tire", "57-584", "tubeless-ready", "active", nil)
	createTire("invalid-tire", "see table-622", "TLE", "active", nil)
	createTire("hidden-tire", "50-559", "TLR", "inactive", []string{"trail"})
	translatedRoadTireID := createTire("translated-road-tire", "50-559", "Tube", "active", nil)
	require.NoError(t, db.Model(&product.Product{}).Where("id = ?", translatedRoadTireID).
		Updates(map[string]any{"parent_id": roadTireID, "locale": "zh_cn"}).Error)

	options, err := repo.ListPublicProductCategoryFilterOptions(category.Slug)
	require.NoError(t, err)
	require.Equal(t, []string{product.WheelsetFilterKeyWheelSize, bicycleTireTubelessSupportFilterSlug}, findFilterSlugs(options.Specifications))
	require.Equal(t, []string{"true"}, options.Specifications[1].Options)
	require.Equal(t, product.ProductBicycleTireWheelSizeFilterOptions(), options.WheelSizeOptions)
	require.Equal(t, []string{"gravel", "road"}, options.RidingUseCodes)

	for _, test := range []struct {
		ridingUse       string
		tubelessSupport []string
		wantIDs         []uint
	}{
		{"", nil, []uint{roadTireID, gravelTireID, tubeTireID, unrecordedSealTireID, translatedRoadTireID}},
		{"road", nil, []uint{roadTireID, translatedRoadTireID}},
		{"", []string{"true"}, []uint{roadTireID, gravelTireID, translatedRoadTireID}},
		{"road", []string{"true"}, []uint{roadTireID, translatedRoadTireID}},
		{"", []string{"false"}, nil},
	} {
		query, err := applyPublicProductSearchFilters(db.Model(&product.Product{}), ProductSearchQuery{
			CategorySlug: category.Slug, Status: "active", RidingUse: test.ridingUse,
			SpecFilters: map[string][]string{
				"wheel_size": {"622"}, bicycleTireTubelessSupportFilterSlug: test.tubelessSupport,
			},
		}, db.Name())
		require.NoError(t, err)
		var matchingIDs []uint
		require.NoError(t, query.Pluck("products.id", &matchingIDs).Error)
		require.ElementsMatch(t, test.wantIDs, matchingIDs)
	}
	for _, wheelSize := range []string{"700C", "700c", "28-inch", "29", "29-inch"} {
		query, err := applyPublicProductSearchFilters(db.Model(&product.Product{}), ProductSearchQuery{
			CategorySlug: category.Slug, Status: "active",
			SpecFilters: map[string][]string{"wheel_size": {wheelSize}},
		}, db.Name())
		require.NoError(t, err)
		var matchingIDs []uint
		require.NoError(t, query.Pluck("products.id", &matchingIDs).Error)
		require.ElementsMatch(t, []uint{roadTireID, gravelTireID, tubeTireID, unrecordedSealTireID, translatedRoadTireID}, matchingIDs)
	}
	query, err := applyPublicProductSearchFilters(db.Model(&product.Product{}), ProductSearchQuery{
		CategorySlug: category.Slug, Status: "active",
		SpecFilters: map[string][]string{"wheel_size": {"27.5", "650B"}, bicycleTireTubelessSupportFilterSlug: {"true"}},
	}, db.Name())
	require.NoError(t, err)
	var matchingIDs []uint
	require.NoError(t, query.Pluck("products.id", &matchingIDs).Error)
	require.Equal(t, []uint{tubelessReadyTireID}, matchingIDs)
}

func TestListPublicFilterOptionsIncludesWheelsetAndCarbonRimWheelSizesAcrossCategoryRoutes(t *testing.T) {
	db := newProductQueryTestDB(t)
	repo := NewProductRepository(db)
	require.NoError(t, db.AutoMigrate(&product.ProductCategory{}))

	flagshipCategory := product.ProductCategory{
		Name:      "Flagship Products",
		Slug:      "flagship-products",
		Depth:     1,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&flagshipCategory).Error)
	wheelsetCategory := product.ProductCategory{
		ParentID:        &flagshipCategory.ID,
		Name:            "Carbon Wheelsets",
		Slug:            product.ProductTypeWheelset,
		PublicRouteSlug: "carbon-wheelset",
		Depth:           2,
		IsEnabled:       true,
	}
	require.NoError(t, db.Create(&wheelsetCategory).Error)
	carbonRimCategory := product.ProductCategory{
		ParentID:  &flagshipCategory.ID,
		Name:      "Carbon Rims",
		Slug:      product.CarbonRimProductCategorySlug,
		Depth:     2,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&carbonRimCategory).Error)

	carbonWheelset := seedDedicatedWheelsetFilterProduct(t, db, "Carbon Wheelset", "carbon-wheelset", "29", wheelsetCategory.ID)
	carbonRim := product.Product{
		ProductType:       product.ProductTypeCarbonRim,
		Name:              "700C Carbon Rim",
		Slug:              "700c-carbon-rim",
		Status:            "active",
		Locale:            "en",
		ProductCategoryID: &carbonRimCategory.ID,
		CarbonRimSpecification: &product.CarbonRimSpecification{
			SchemaVersion: 1,
			Model:         "CR-700",
			WheelSize:     "700c",
		},
	}
	require.NoError(t, db.Create(&carbonRim).Error)
	require.NoError(t, db.Create(&product.ProductVariant{
		ProductID: carbonRim.ID,
		SKU:       "700C-CARBON-RIM-VARIANT",
		IsActive:  true,
	}).Error)

	globalOptions, err := repo.ListPublicProductCategoryFilterOptions("")
	require.NoError(t, err)
	require.NotEmpty(t, globalOptions.WheelSizeOptions)
	require.ElementsMatch(t, []string{"29", "700c"}, findFilterValuesBySlug(globalOptions.Specifications, product.WheelsetFilterKeyWheelSize))

	hubCategory := product.ProductCategory{Name: "Hubs", Slug: product.ProductTypeHub, Depth: 1, IsEnabled: true}
	require.NoError(t, db.Create(&hubCategory).Error)
	hub := product.Product{
		ProductType: product.ProductTypeHub, Name: "Hub", Slug: "filter-test-hub",
		Status: "active", Locale: "en", ProductCategoryID: &hubCategory.ID,
	}
	require.NoError(t, db.Create(&hub).Error)
	require.NoError(t, db.Create(&product.ProductVariant{
		ProductID: hub.ID, SKU: "FILTER-TEST-HUB-VARIANT", IsActive: true,
	}).Error)

	for _, search := range []struct {
		category string
		expected []uint
	}{
		{category: "", expected: []uint{carbonRim.ID}},
		{category: product.ProductTypeHub},
		{category: product.ProductTypeHub + "," + product.CarbonRimProductCategorySlug, expected: []uint{carbonRim.ID}},
	} {
		query, err := applyPublicProductSearchFilters(
			db.Model(&product.Product{}),
			ProductSearchQuery{CategorySlug: search.category, SpecFilters: map[string][]string{product.WheelsetFilterKeyWheelSize: {"700C"}}},
			db.Name(),
		)
		require.NoError(t, err)
		var matchedProductIDs []uint
		require.NoError(t, query.Pluck("products.id", &matchedProductIDs).Error)
		require.ElementsMatch(t, search.expected, matchedProductIDs)
	}

	for _, categorySlug := range []string{"flagship-products", "carbon-wheelset"} {
		options, err := repo.ListPublicProductCategoryFilterOptions(categorySlug)
		require.NoError(t, err)
		filters := options.Specifications
		require.NotEmpty(t, options.WheelSizeOptions)
		wheelSizes := findFilterValuesBySlug(filters, product.WheelsetFilterKeyWheelSize)
		require.Contains(t, wheelSizes, "29")
		require.Contains(t, findFilterValuesBySlug(filters, product.WheelsetFilterKeyFrontAxle), "front_ta_15x110")
		require.Contains(t, findFilterValuesBySlug(filters, product.WheelsetFilterKeyRearAxle), "rear_ta_12x148")
	}

	carbonRimFilters, err := repo.ListPublicFilterableSpecificationsWithDynamicValuesForCategory("carbon-rim")
	require.NoError(t, err)
	require.Equal(t, []string{"700c"}, findFilterValuesBySlug(carbonRimFilters, product.WheelsetFilterKeyWheelSize))

	carbonRimWheelSizeQuery, err := applyProductSpecFilters(
		db.Model(&product.Product{}),
		map[string][]string{product.WheelsetFilterKeyWheelSize: {"700C"}},
		db.Name(),
	)
	require.NoError(t, err)
	var matchingCarbonRimIDs []uint
	require.NoError(t, carbonRimWheelSizeQuery.Pluck("products.id", &matchingCarbonRimIDs).Error)
	require.Equal(t, []uint{carbonRim.ID}, matchingCarbonRimIDs)

	wheelsetWheelSizeQuery, err := applyProductSpecFilters(
		db.Model(&product.Product{}),
		map[string][]string{product.WheelsetFilterKeyWheelSize: {"29"}},
		db.Name(),
	)
	require.NoError(t, err)
	var matchingWheelsetIDs []uint
	require.NoError(t, wheelsetWheelSizeQuery.Pluck("products.id", &matchingWheelsetIDs).Error)
	require.Equal(t, []uint{carbonWheelset.ID}, matchingWheelsetIDs)
}

func TestListPublicFilterOptionsKeepsCategoryFiltersWhenNoProductsAreActive(t *testing.T) {
	db := newProductQueryTestDB(t)
	repo := NewProductRepository(db)
	require.NoError(t, db.AutoMigrate(&product.ProductCategory{}))

	flagshipCategory := product.ProductCategory{
		Name:      "Flagship Products",
		Slug:      "flagship-products",
		Depth:     1,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&flagshipCategory).Error)
	wheelsetCategory := product.ProductCategory{
		ParentID:        &flagshipCategory.ID,
		Name:            "Carbon Wheelsets",
		Slug:            product.ProductTypeWheelset,
		PublicRouteSlug: "carbon-wheelset",
		Depth:           2,
		IsEnabled:       true,
	}
	require.NoError(t, db.Create(&wheelsetCategory).Error)
	carbonRimCategory := product.ProductCategory{
		ParentID:  &flagshipCategory.ID,
		Name:      "Carbon Rims",
		Slug:      product.CarbonRimProductCategorySlug,
		Depth:     2,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&carbonRimCategory).Error)
	wheelComponentsCategory := product.ProductCategory{
		Name:      "Wheel Components",
		Slug:      "wheel-components",
		Depth:     1,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&wheelComponentsCategory).Error)
	hubCategory := product.ProductCategory{
		ParentID:  &wheelComponentsCategory.ID,
		Name:      "Hubs",
		Slug:      product.ProductTypeHub,
		Depth:     2,
		IsEnabled: true,
	}
	require.NoError(t, db.Create(&hubCategory).Error)
	testfixtures.SeedVerifiedBicycleAxleInterfaceStandardCatalogForProductTests(t, db)
	require.NoError(t, db.Table("bicycle_axle_interface_standards").
		Where("standard_code = ?", "front_ta_15x100").Update("lifecycle_status", "retired").Error)
	require.NoError(t, db.Table("bicycle_axle_interface_standards").
		Where("standard_code = ?", "front_ta_12x100").Update("lifecycle_status", "withdrawn").Error)

	for _, categorySlug := range []string{"flagship-products", "carbon-wheelset"} {
		filters, err := repo.ListPublicFilterableSpecificationsWithDynamicValuesForCategory(categorySlug)
		require.NoError(t, err)
		require.Len(t, filters, len(product.WheelsetProductLevelSpecificationFilterDefinitions()))
		require.Contains(t, findFilterSlugs(filters), product.WheelsetFilterKeyWheelSize)
		require.Contains(t, findFilterSlugs(filters), product.WheelsetFilterKeyFrontAxle)
		require.Contains(t, findFilterSlugs(filters), product.WheelsetFilterKeyRearAxle)
	}
	wheelsetOptions, err := repo.ListPublicProductCategoryFilterOptions("carbon-wheelset")
	require.NoError(t, err)
	require.Equal(t, product.ProductWheelSizeFilterOptions(), wheelsetOptions.WheelSizeOptions)
	require.Equal(t, []string{"front_ta_15x100", "front_ta_15x110"}, findFilterValuesBySlug(wheelsetOptions.Specifications, product.WheelsetFilterKeyFrontAxle))
	require.Equal(t, []string{"rear_ta_12x142", "rear_ta_12x148"}, findFilterValuesBySlug(wheelsetOptions.Specifications, product.WheelsetFilterKeyRearAxle))

	carbonRimOptions, err := repo.ListPublicProductCategoryFilterOptions("carbon-rim")
	require.NoError(t, err)
	require.Equal(t, []string{product.WheelsetFilterKeyWheelSize}, findFilterSlugs(carbonRimOptions.Specifications))
	require.NotEmpty(t, carbonRimOptions.WheelSizeOptions)

	for _, categorySlug := range []string{"wheel-components", "hub"} {
		options, err := repo.ListPublicProductCategoryFilterOptions(categorySlug)
		require.NoError(t, err)
		require.Equal(t, []string{product.WheelsetFilterKeyFrontAxle, product.WheelsetFilterKeyRearAxle}, findFilterSlugs(options.Specifications))
		require.Equal(t, []product.ProductWheelSizeFilterOption{}, options.WheelSizeOptions)
		require.Equal(t, []string{"front_ta_15x100", "front_ta_15x110"}, findFilterValuesBySlug(options.Specifications, product.WheelsetFilterKeyFrontAxle))
		require.Equal(t, []string{"rear_ta_12x142", "rear_ta_12x148"}, findFilterValuesBySlug(options.Specifications, product.WheelsetFilterKeyRearAxle))
	}
}

func TestListPublicRidingUseCodesIncludesAllSupportedProductsInCategoryTree(t *testing.T) {
	db := newProductQueryTestDB(t)
	repo := NewProductRepository(db)
	require.NoError(t, db.AutoMigrate(&product.ProductCategory{}))

	flagshipCategory := product.ProductCategory{Name: "Flagship Products", Slug: "flagship-products", Depth: 1, IsEnabled: true}
	require.NoError(t, db.Create(&flagshipCategory).Error)
	wheelsetCategory := product.ProductCategory{ParentID: &flagshipCategory.ID, Name: "Wheelsets", Slug: product.ProductTypeWheelset, Depth: 2, IsEnabled: true}
	require.NoError(t, db.Create(&wheelsetCategory).Error)
	carbonRimCategory := product.ProductCategory{ParentID: &flagshipCategory.ID, Name: "Carbon Rims", Slug: product.CarbonRimProductCategorySlug, Depth: 2, IsEnabled: true}
	require.NoError(t, db.Create(&carbonRimCategory).Error)
	hubCategory := product.ProductCategory{ParentID: &flagshipCategory.ID, Name: "Hubs", Slug: product.ProductTypeHub, Depth: 2, IsEnabled: true}
	require.NoError(t, db.Create(&hubCategory).Error)

	wheelsetProduct := seedDedicatedWheelsetFilterProduct(t, db, "Road Wheelset", "road-wheelset", "700c", wheelsetCategory.ID)
	wheelsetProduct.WheelsetSpecification.RidingUses = []string{"road"}
	require.NoError(t, db.Save(&wheelsetProduct).Error)

	carbonRimProduct := product.Product{
		ProductType:       product.ProductTypeCarbonRim,
		ProductCategoryID: &carbonRimCategory.ID,
		Name:              "Gravel Carbon Rim",
		Slug:              "gravel-carbon-rim",
		Status:            "active",
		Locale:            "en",
		CarbonRimSpecification: &product.CarbonRimSpecification{
			SchemaVersion: 1,
			Model:         "CR-Gravel",
			RidingUses:    []string{"gravel"},
		},
	}
	require.NoError(t, db.Create(&carbonRimProduct).Error)
	require.NoError(t, db.Create(&product.ProductVariant{
		ProductID: carbonRimProduct.ID,
		SKU:       "GRAVEL-CARBON-RIM-VARIANT",
		IsActive:  true,
	}).Error)

	hubProduct := product.Product{
		ProductType:       product.ProductTypeHub,
		ProductCategoryID: &hubCategory.ID,
		Name:              "Downhill Hub",
		Slug:              "downhill-hub",
		Status:            "active",
		Locale:            "en",
	}
	require.NoError(t, db.Create(&hubProduct).Error)
	require.NoError(t, db.Create(&product.ProductVariant{
		ProductID: hubProduct.ID,
		SKU:       "DOWNHILL-HUB-VARIANT",
		IsActive:  true,
		HubVariantSpecification: &product.HubVariantSpecification{
			SchemaVersion: 3,
			SalesUnit:     product.HubSalesUnitRearHub,
			Model:         "Downhill Hub",
			RidingUses:    []string{"downhill", "road"},
		},
	}).Error)
	inactiveHubVariant := product.ProductVariant{
		ProductID: hubProduct.ID,
		SKU:       "INACTIVE-BMX-HUB-VARIANT",
		IsActive:  false,
		HubVariantSpecification: &product.HubVariantSpecification{
			SchemaVersion: 3,
			SalesUnit:     product.HubSalesUnitRearHub,
			Model:         "Inactive BMX Hub",
			RidingUses:    []string{"bmx"},
		},
	}
	require.NoError(t, db.Create(&inactiveHubVariant).Error)
	require.NoError(t, db.Model(&product.ProductVariant{}).Where("id = ?", inactiveHubVariant.ID).Update("is_active", false).Error)

	for _, categorySlug := range []string{"", "flagship-products", "wheelset", "carbon-rim", "hub"} {
		ridingUseCodes, err := repo.ListPublicRidingUseCodesForCategory(categorySlug)
		require.NoError(t, err)
		switch categorySlug {
		case "", "flagship-products":
			require.Equal(t, []string{"downhill", "gravel", "road"}, ridingUseCodes)
		case "wheelset":
			require.Equal(t, []string{"road"}, ridingUseCodes)
		case "carbon-rim":
			require.Equal(t, []string{"gravel"}, ridingUseCodes)
		case "hub":
			require.Equal(t, []string{"downhill", "road"}, ridingUseCodes)
		}
	}
}

func findFilterValuesBySlug(filters []ProductCategoryFilterableSpecification, slug string) []string {
	for _, filter := range filters {
		if filter.Slug == slug {
			return filter.Values
		}
	}
	return nil
}

func findFilterSlugs(filters []ProductCategoryFilterableSpecification) []string {
	slugs := make([]string, 0, len(filters))
	for _, filter := range filters {
		slugs = append(slugs, filter.Slug)
	}
	return slugs
}

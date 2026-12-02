package repository

import (
	"testing"

	"commerce-platform/internal/domain/product"

	"github.com/stretchr/testify/require"
)

func TestWheelsetAxleCatalogSearchRequiresBothPositionsOnTheSameSKUAndPreservesItsIdentity(t *testing.T) {
	database := newProductQueryTestDB(t)
	repository := NewProductRepository(database)
	item := seedDedicatedWheelsetFilterProduct(t, database, "Multiple axle configurations", "multiple-axle-configurations", "29")
	var original product.ProductVariant
	require.NoError(t, database.Where("product_id = ?", item.ID).First(&original).Error)
	original.WheelsetVariantSpecification.FrontWheel.AxleInterfaceStandardCodes = []string{"front_ta_12x100"}
	original.WheelsetVariantSpecification.RearWheel.AxleInterfaceStandardCodes = []string{"rear_ta_12x142"}
	require.NoError(t, database.Save(&original).Error)
	alternative := product.ProductVariant{ProductID: item.ID, SKU: "ALTERNATIVE-15X100-12X148", Stock: 2, IsActive: true, WheelsetVariantSpecification: &product.WheelsetVariantSpecification{SchemaVersion: 2, FrontWheel: product.WheelsetVariantAxleInterfaceConfiguration{AxleInterfaceStandardCodes: []string{"front_ta_15x100"}}, RearWheel: product.WheelsetVariantAxleInterfaceConfiguration{AxleInterfaceStandardCodes: []string{"rear_ta_12x148"}}}}
	require.NoError(t, database.Create(&alternative).Error)
	query := ProductQuickBuyCandidateQuery{Locale: "en", Limit: 10, SpecFilters: map[string][]string{"front_axle": {"front_ta_12x100"}, "rear_axle": {"rear_ta_12x148"}}}
	results, total, err := repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Zero(t, total)
	require.Empty(t, results, "front and rear axle facts from separate SKUs must never be combined")
	query.SpecFilters["front_axle"] = []string{"front_ta_15x100"}
	results, total, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, results[0].Variants, 1)
	require.Equal(t, alternative.ID, results[0].Variants[0].ID)
	require.Len(t, results[0].Variants[0].AxleInterfaceStandards, 2)
	require.NoError(t, database.Model(&product.ProductVariant{}).Where("id = ?", alternative.ID).Update("stock", 0).Error)
	_, total, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Zero(t, total, "stock on another configuration cannot make the matching SKU purchasable")
	require.NoError(t, database.Model(&product.ProductVariant{}).Where("id = ?", alternative.ID).Update("stock", 2).Error)
	require.NoError(t, database.Table("bicycle_axle_interface_standards").Where("standard_code = ?", "front_ta_15x100").Update("lifecycle_status", "retired").Error)
	_, total, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Equal(t, int64(1), total, "existing retired standard references remain matchable")
	require.NoError(t, database.Table("bicycle_axle_interface_standards").Where("standard_code = ?", "front_ta_15x100").Update("lifecycle_status", "withdrawn").Error)
	_, total, err = repository.ListQuickBuyCandidates(query)
	require.NoError(t, err)
	require.Zero(t, total, "withdrawn catalog definitions cannot match")
}

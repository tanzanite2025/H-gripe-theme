package service

import (
	"testing"

	productdomain "commerce-platform/internal/domain/product"
	spokedomain "commerce-platform/internal/domain/spoke"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestSpokeCatalogExportsRealHubModelsAndTheirBuildPresets(t *testing.T) {
	database, spokeService := newSpokeServiceWithRealHubModelCatalog(t)

	export, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{
			ID:   "test-rims",
			Name: "Test rims",
			Items: []spokedomain.RimModel{{
				ID:   "test-rim",
				Name: "Test rim",
				ERD:  spokeCatalogTestFloatPointer(598),
			}},
		}},
		Hubs: []spokedomain.HubBrand{{
			ID:   "test-hubs",
			Name: "Test hub brand",
			Items: []spokedomain.HubModel{{
				ID:   "test-rear-hub",
				Name: "Rear hub model",
				Rear: &spokedomain.HubGeometry{LeftFlange: spokeCatalogTestFloatPointer(33), RightFlange: spokeCatalogTestFloatPointer(20), LeftFlangePCD: spokeCatalogTestFloatPointer(46), RightFlangePCD: spokeCatalogTestFloatPointer(46)},
			}},
		}},
		Presets: []spokedomain.WheelBuildPreset{{
			ID:            "rear-build",
			Name:          "Rear wheel build",
			RimBrandID:    "test-rims",
			RimModelID:    "test-rim",
			HubBrandID:    "test-hubs",
			HubModelID:    "test-rear-hub",
			WheelPosition: "rear",
			SpokeCount:    24,
			Crossing:      2,
			NippleType:    "standard",
		}},
	})
	require.NoError(t, err)
	require.Len(t, export.Hubs, 1)
	require.Equal(t, "test-hubs", export.Hubs[0].ID)
	require.Len(t, export.Hubs[0].Items, 1)
	require.Equal(t, "test-rear-hub", export.Hubs[0].Items[0].ID)
	require.Equal(t, 33.0, *export.Hubs[0].Items[0].Rear.LeftFlange)
	require.Len(t, export.Presets, 1)
	require.Equal(t, "test-hubs", export.Presets[0].HubBrandID)
	require.Equal(t, "test-rear-hub", export.Presets[0].HubModelID)

	var storedHubModelCount int64
	require.NoError(t, database.Model(&spokedomain.CatalogHubModel{}).Count(&storedHubModelCount).Error)
	require.EqualValues(t, 1, storedHubModelCount)
}

func TestSpokeBuildPresetResolvesItsReferencedRealHubModel(t *testing.T) {
	_, spokeService := newSpokeServiceWithRealHubModelCatalog(t)
	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{
			ID: "test-rims", Name: "Test rims", Items: []spokedomain.RimModel{{ID: "test-rim", Name: "Test rim", ERD: spokeCatalogTestFloatPointer(598)}},
		}},
		Hubs: []spokedomain.HubBrand{{
			ID: "test-hubs", Name: "Test hub brand", Items: []spokedomain.HubModel{{
				ID: "test-rear-hub", Name: "Rear hub model",
				Rear: &spokedomain.HubGeometry{
					LeftFlange: spokeCatalogTestFloatPointer(33), RightFlange: spokeCatalogTestFloatPointer(20),
					LeftFlangePCD: spokeCatalogTestFloatPointer(46), RightFlangePCD: spokeCatalogTestFloatPointer(46),
				},
			}},
		}},
		Presets: []spokedomain.WheelBuildPreset{{
			ID: "rear-build", Name: "Rear wheel build", RimBrandID: "test-rims", RimModelID: "test-rim",
			HubBrandID: "test-hubs", HubModelID: "test-rear-hub", WheelPosition: "rear", SpokeCount: 24, Crossing: 2, NippleType: "standard",
		}},
	})
	require.NoError(t, err)

	export, err := spokeService.GetExport()
	require.NoError(t, err)
	require.Len(t, export.Presets, 1)
	require.Equal(t, "test-hubs", export.Presets[0].HubBrandID)
	require.Equal(t, "test-rear-hub", export.Presets[0].HubModelID)
}

func newSpokeServiceWithRealHubModelCatalog(t *testing.T) (*gorm.DB, *SpokeService) {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDatabase, err := database.DB()
	require.NoError(t, err)
	sqlDatabase.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDatabase.Close() })
	require.NoError(t, database.AutoMigrate(
		&productdomain.ProductBrand{},
		&spokedomain.CatalogRimBrand{},
		&spokedomain.CatalogRimModel{},
		&spokedomain.CatalogHubBrand{},
		&spokedomain.CatalogHubModel{},
		&spokedomain.CatalogBuildPreset{},
	))
	brand := productdomain.ProductBrand{Name: "Test rim brand", Slug: "test-rims", IsEnabled: true}
	require.NoError(t, database.Create(&brand).Error)
	spokeRepository := repository.NewSpokeRepository(database)
	spokeRepository.ConfigureProductBrandRepository(repository.NewProductBrandRepository(database))
	return database, NewSpokeService(spokeRepository)
}

func spokeCatalogTestFloatPointer(value float64) *float64 {
	return &value
}

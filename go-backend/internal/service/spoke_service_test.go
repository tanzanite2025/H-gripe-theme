package service

import (
	"math"
	"testing"

	productdomain "commerce-platform/internal/domain/product"
	spokedomain "commerce-platform/internal/domain/spoke"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestSpokeServiceListUserHistoryFiltersByOwner(t *testing.T) {
	db, spokeService := newTestSpokeService(t)

	userID := uint(7)
	otherUserID := uint(8)
	rimModel := "R 460"
	otherRimModel := "Hidden"

	require.NoError(t, db.Create(&spokedomain.History{
		UserID:   &userID,
		RimModel: &rimModel,
	}).Error)
	require.NoError(t, db.Create(&spokedomain.History{
		UserID:   &otherUserID,
		RimModel: &otherRimModel,
	}).Error)

	items, total, err := spokeService.ListUserHistory(userID, "", 1, 10)
	require.NoError(t, err)
	assert.EqualValues(t, 1, total)
	require.Len(t, items, 1)
	require.NotNil(t, items[0].RimModel)
	assert.Equal(t, rimModel, *items[0].RimModel)
}

func TestSpokeServiceCalculateAppliesHiddenNippleAndPersistsHistory(t *testing.T) {
	db, spokeService := newTestSpokeService(t)
	erd := 598.0
	left := 22.5
	right := 35.6
	pcd := 44.0
	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.RimModel{{ID: "rr411_db", Name: "RR 411 db", ERD: &erd}}}},
		Hubs: []spokedomain.HubBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.HubModel{{ID: "hub", Name: "Hub", Front: &spokedomain.HubGeometry{LeftFlange: &left, RightFlange: &right, LeftFlangePCD: &pcd, RightFlangePCD: &pcd}}}}},
	})
	require.NoError(t, err)

	standard, err := spokeService.Calculate(SpokeCalculationInput{RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2, NippleType: "standard"})
	require.NoError(t, err)
	nippleLength := 12.0
	userID := uint(7)
	hidden, err := spokeService.Calculate(SpokeCalculationInput{RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2, NippleType: "hidden", NippleLengthMM: &nippleLength, UserID: &userID})
	require.NoError(t, err)
	require.InDelta(t, 10.5, hidden.LeftLengthMM-standard.LeftLengthMM, 0.01)
	require.InDelta(t, 10.5, hidden.RightLengthMM-standard.RightLengthMM, 0.01)

	var histories []spokedomain.History
	require.NoError(t, db.Order("id ASC").Find(&histories).Error)
	require.Len(t, histories, 2)
	require.Equal(t, userID, *histories[1].UserID)
	require.Equal(t, hidden.LeftLengthMM, *histories[1].LeftLengthMM)
}

func TestSpokeServiceCalculateAppliesPhysicalBuildCorrections(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	erd := 598.0
	left := 22.5
	right := 35.6
	pcd := 44.0
	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.RimModel{{ID: "rr411_db", Name: "RR 411 db", ERD: &erd}}}},
		Hubs: []spokedomain.HubBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.HubModel{{ID: "hub", Name: "Hub", Front: &spokedomain.HubGeometry{LeftFlange: &left, RightFlange: &right, LeftFlangePCD: &pcd, RightFlangePCD: &pcd}}}}},
	})
	require.NoError(t, err)

	base, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0), Interlacing: false,
	})
	require.NoError(t, err)
	holeDiameter := 2.6
	holeCorrected, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: &holeDiameter, Interlacing: false,
	})
	require.NoError(t, err)
	require.InDelta(t, 1.3, base.LeftLengthMM-holeCorrected.LeftLengthMM, 0.01)
	require.InDelta(t, 1.3, base.RightLengthMM-holeCorrected.RightLengthMM, 0.01)

	tangentOffset := 2.0
	straightPullBase, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "straight_pull", SpokeHoleDiameterMM: floatPtrForTest(0), StraightPullTangentOffsetMM: &tangentOffset, Interlacing: false,
	})
	require.NoError(t, err)
	holeCorrectedStraightPull, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "straight_pull", SpokeHoleDiameterMM: &holeDiameter, StraightPullTangentOffsetMM: &tangentOffset, Interlacing: false,
	})
	require.NoError(t, err)
	straightPull := holeCorrectedStraightPull
	assert.Equal(t, "straight_pull", straightPull.Debug.SpokeHeadType)
	assert.NotEqual(t, base.LeftLengthMM, straightPull.LeftLengthMM)
	assert.InDelta(t, 1.3, straightPullBase.LeftLengthMM-straightPull.LeftLengthMM, 0.01)
	assert.InDelta(t, 1.3, straightPullBase.RightLengthMM-straightPull.RightLengthMM, 0.01)
	assert.InDelta(t, 1.3, straightPull.Debug.SpokeHoleCorrectionMM, 0.01)

	targetTension := 1200.0
	stretched, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0),
		SpokeProfile: "bladed_0_9x2_2", TargetTensionN: &targetTension, Interlacing: false,
	})
	require.NoError(t, err)
	assert.Greater(t, stretched.Debug.StretchLeftMM, 0.0)
	assert.Less(t, stretched.LeftLengthMM, base.LeftLengthMM)

	manualElongation := 1.18
	manualCompensated, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0),
		SpokeProfile: "bladed_0_9x2_2", TargetTensionN: &targetTension,
		SpokeElongationCompensationMM: &manualElongation, Interlacing: false,
	})
	require.NoError(t, err)
	assert.InDelta(t, manualElongation, manualCompensated.Debug.StretchLeftMM, 0.001)
	assert.InDelta(t, manualElongation, manualCompensated.Debug.StretchRightMM, 0.001)
	assert.InDelta(t, manualElongation, base.LeftLengthMM-manualCompensated.LeftLengthMM, 0.01)
	assert.InDelta(t, manualElongation, base.RightLengthMM-manualCompensated.RightLengthMM, 0.01)

	interlace := 0.45
	interlaced, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 3,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0),
		Interlacing: true, InterlaceCompensationMM: &interlace,
	})
	require.NoError(t, err)
	withoutInterlace, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 3,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0), Interlacing: false,
	})
	require.NoError(t, err)
	require.InDelta(t, interlace, interlaced.LeftLengthMM-withoutInterlace.LeftLengthMM, 0.01)
	withoutMeasuredCompensation, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 3,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0), Interlacing: true,
	})
	require.NoError(t, err)
	assert.InDelta(t, withoutInterlace.LeftLengthMM, withoutMeasuredCompensation.LeftLengthMM, 0.01)
	assert.InDelta(t, withoutInterlace.RightLengthMM, withoutMeasuredCompensation.RightLengthMM, 0.01)

	alternating := 1.0
	withAlternatingOffset, err := spokeService.Calculate(SpokeCalculationInput{
		RimID: "rr411_db", HubID: "hub", WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		SpokeHeadType: "j_bend", SpokeHoleDiameterMM: floatPtrForTest(0),
		AlternatingDrillingOffsetMM: &alternating, Interlacing: false,
	})
	require.NoError(t, err)
	assert.NotEqual(t, base.LeftLengthMM, withAlternatingOffset.LeftLengthMM)
}

func floatPtrForTest(value float64) *float64 {
	return &value
}

func TestSpokeServiceRejectsNonFiniteGeometry(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	nan := math.NaN()
	value := 35.0
	pcd := 50.0
	_, err := spokeService.Calculate(SpokeCalculationInput{
		WheelPosition: "front", SpokeCount: 24, Crossing: 2,
		ERDMM: &nan, LeftFlangeMM: &value, RightFlangeMM: &value,
		LeftFlangePCDMM: &pcd, RightFlangePCDMM: &pcd,
	})
	require.ErrorIs(t, err, ErrInvalidSpokeCalculation)
}

func TestSpokeServicePublicExportRedactsProprietaryGeometry(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	erd := 598.0
	left := 22.5
	right := 35.6
	pcd := 44.0
	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.RimModel{{ID: "rr411_db", Name: "RR 411 db", ERD: &erd}}}},
		Hubs: []spokedomain.HubBrand{{ID: "dt_swiss", Name: "DT Swiss", Items: []spokedomain.HubModel{{ID: "hub", Name: "Hub", Front: &spokedomain.HubGeometry{LeftFlange: &left, RightFlange: &right, LeftFlangePCD: &pcd, RightFlangePCD: &pcd}}}}},
	})
	require.NoError(t, err)
	public, err := spokeService.GetPublicExport()
	require.NoError(t, err)
	require.Nil(t, public.Rims[0].Items[0].ERD)
	require.Nil(t, public.Hubs[0].Items[0].Front)
}

func TestSpokeServicePublicRecordedResultsProjectsOnlyMeasuredPresets(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	frontLeft := 282.0
	rearRight := 284.0
	nippleLength := 14.0

	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{
			ID: "dt_swiss", Name: "DT Swiss",
			Items: []spokedomain.RimModel{{ID: "rr411_db", Name: "RR 411 db"}},
		}},
		Hubs: []spokedomain.HubBrand{{
			ID: "dt_swiss", Name: "DT Swiss",
			Items: []spokedomain.HubModel{{ID: "hub", Name: "Hub"}},
		}},
		Presets: []spokedomain.WheelBuildPreset{
			{
				ID: "measured-build", Name: "Measured build", Keywords: []string{"verified"},
				RimBrandID: "dt_swiss", RimModelID: "rr411_db", HubBrandID: "dt_swiss", HubModelID: "hub",
				SpokeCount: 24, Crossing: 2, NippleType: "standard", NippleLength: &nippleLength,
				ActualLengths: &spokedomain.WheelBuildActualLengths{
					FrontLeft: &frontLeft, RearRight: &rearRight, Notes: "internal import note",
				},
			},
			{
				ID: "unmeasured-build", Name: "Unmeasured build",
				RimBrandID: "dt_swiss", RimModelID: "rr411_db", HubBrandID: "dt_swiss", HubModelID: "hub",
				SpokeCount: 24, Crossing: 2, NippleType: "standard",
			},
		},
	})
	require.NoError(t, err)

	results, err := spokeService.GetPublicRecordedResults()
	require.NoError(t, err)
	require.Len(t, results.Presets, 1)
	result := results.Presets[0]
	assert.Equal(t, "measured-build", result.ID)
	assert.Equal(t, []string{"verified"}, result.Keywords)
	assert.Equal(t, frontLeft, *result.ActualLengths.FrontLeft)
	assert.Nil(t, result.ActualLengths.FrontRight)
	assert.Equal(t, rearRight, *result.ActualLengths.RearRight)
}

func TestSpokeServiceReplaceCatalogAllowsMissingGeometry(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	frontLeft := 282.0
	rearRight := 284.0

	export, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{
			{
				ID:   "dt_swiss",
				Name: "DT Swiss",
				Items: []spokedomain.RimModel{
					{ID: "unknown_erd", Name: "Unknown ERD", ERD: nil},
				},
			},
		},
		Hubs: []spokedomain.HubBrand{
			{
				ID:   "custom_hubs",
				Name: "Custom Hubs",
				Items: []spokedomain.HubModel{
					{ID: "partial_hub", Name: "Partial Hub", Front: &spokedomain.HubGeometry{}},
				},
			},
		},
		Presets: []spokedomain.WheelBuildPreset{
			{
				ID:            "partial_build",
				Name:          "Partial Build",
				RimBrandID:    "dt_swiss",
				RimModelID:    "unknown_erd",
				HubBrandID:    "custom_hubs",
				HubModelID:    "partial_hub",
				WheelPosition: "auto",
				SpokeCount:    24,
				Crossing:      2,
				NippleType:    "standard",
				ActualLengths: &spokedomain.WheelBuildActualLengths{
					FrontLeft: &frontLeft,
					RearRight: &rearRight,
					Notes:     "verified bench build",
				},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, export.Rims, 1)
	require.Len(t, export.Rims[0].Items, 1)
	assert.Nil(t, export.Rims[0].Items[0].ERD)
	require.NotEmpty(t, export.Options.SpokeCounts)
	require.Len(t, export.Presets, 1)
	require.NotNil(t, export.Presets[0].ActualLengths)
	assert.Equal(t, frontLeft, *export.Presets[0].ActualLengths.FrontLeft)
	assert.Nil(t, export.Presets[0].ActualLengths.FrontRight)
	assert.Equal(t, rearRight, *export.Presets[0].ActualLengths.RearRight)
	assert.Equal(t, "verified bench build", export.Presets[0].ActualLengths.Notes)
}

func TestSpokeServiceUsesGlobalProductBrandIdentityForRims(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	erd := 598.0

	export, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{{
			ID:   "dt_swiss",
			Name: "Local name must be ignored",
			Items: []spokedomain.RimModel{{
				ID:   "rr411_db",
				Name: "RR 411 db",
				ERD:  &erd,
			}},
		}},
	})
	require.NoError(t, err)
	require.Len(t, export.Rims, 1)
	assert.Equal(t, "dt_swiss", export.Rims[0].ID)
	assert.Equal(t, "DT Swiss", export.Rims[0].Name)

	reloaded, err := spokeService.GetExport()
	require.NoError(t, err)
	require.Len(t, reloaded.Rims, 1)
	assert.Equal(t, "dt_swiss", reloaded.Rims[0].ID)
	assert.Equal(t, "DT Swiss", reloaded.Rims[0].Name)
}

func TestSpokeServiceReplaceCatalogRejectsPresetOptionsOutsideCalculatorOptions(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	erd := 598.0
	left := 22.5
	right := 35.6
	pcd := 44.0

	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{
			{
				ID:   "dt_swiss",
				Name: "DT Swiss",
				Items: []spokedomain.RimModel{
					{ID: "rr", Name: "RR", ERD: &erd},
				},
			},
		},
		Hubs: []spokedomain.HubBrand{
			{
				ID:   "custom_hubs",
				Name: "Custom Hubs",
				Items: []spokedomain.HubModel{
					{
						ID:   "hub",
						Name: "Hub",
						Front: &spokedomain.HubGeometry{
							LeftFlange:     &left,
							RightFlange:    &right,
							LeftFlangePCD:  &pcd,
							RightFlangePCD: &pcd,
						},
					},
				},
			},
		},
		Presets: []spokedomain.WheelBuildPreset{
			{
				ID:            "bad_build",
				Name:          "Bad Build",
				RimBrandID:    "dt_swiss",
				RimModelID:    "rr",
				HubBrandID:    "custom_hubs",
				HubModelID:    "hub",
				WheelPosition: "front",
				SpokeCount:    30,
				Crossing:      2,
				NippleType:    "standard",
			},
		},
	})
	require.ErrorIs(t, err, ErrInvalidSpokeCatalog)
}

func TestSpokeServiceReplaceCatalogRejectsInvalidActualLengths(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	erd := 598.0
	left := 22.5
	right := 35.6
	pcd := 44.0
	badLength := 0.0

	_, err := spokeService.ReplaceCatalog(spokedomain.ExportResponse{
		Rims: []spokedomain.RimBrand{
			{
				ID:   "dt_swiss",
				Name: "DT Swiss",
				Items: []spokedomain.RimModel{
					{ID: "rr", Name: "RR", ERD: &erd},
				},
			},
		},
		Hubs: []spokedomain.HubBrand{
			{
				ID:   "custom_hubs",
				Name: "Custom Hubs",
				Items: []spokedomain.HubModel{
					{
						ID:   "hub",
						Name: "Hub",
						Front: &spokedomain.HubGeometry{
							LeftFlange:     &left,
							RightFlange:    &right,
							LeftFlangePCD:  &pcd,
							RightFlangePCD: &pcd,
						},
					},
				},
			},
		},
		Presets: []spokedomain.WheelBuildPreset{
			{
				ID:            "bad_actual_length",
				Name:          "Bad Actual Length",
				RimBrandID:    "dt_swiss",
				RimModelID:    "rr",
				HubBrandID:    "custom_hubs",
				HubModelID:    "hub",
				WheelPosition: "front",
				SpokeCount:    24,
				Crossing:      2,
				NippleType:    "standard",
				ActualLengths: &spokedomain.WheelBuildActualLengths{
					FrontLeft: &badLength,
				},
			},
		},
	})
	require.ErrorIs(t, err, ErrInvalidSpokeCatalog)
}

func newTestSpokeService(t *testing.T) (*gorm.DB, *SpokeService) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	require.NoError(t, db.AutoMigrate(
		&productdomain.ProductBrand{},
		&spokedomain.CatalogRimBrand{},
		&spokedomain.CatalogRimModel{},
		&spokedomain.CatalogHubBrand{},
		&spokedomain.CatalogHubModel{},
		&spokedomain.CatalogBuildPreset{},
		&spokedomain.History{},
	))

	seedSpokeProductBrands(t, db)
	spokeRepo := repository.NewSpokeRepository(db)
	spokeRepo.ConfigureProductBrandRepository(repository.NewProductBrandRepository(db))
	return db, NewSpokeService(spokeRepo)
}

func seedSpokeProductBrands(t *testing.T, db *gorm.DB) {
	t.Helper()

	require.NoError(t, db.Create(&productdomain.ProductBrand{
		Name:      "DT Swiss",
		Slug:      "dt_swiss",
		IsEnabled: true,
		SortOrder: 0,
	}).Error)
	require.NoError(t, db.Create(&productdomain.ProductBrand{
		Name:      "Mavic",
		Slug:      "mavic",
		IsEnabled: true,
		SortOrder: 1,
	}).Error)
	require.NoError(t, db.Create(&productdomain.ProductBrand{
		Name:      "Kinlin",
		Slug:      "kinlin",
		IsEnabled: true,
		SortOrder: 2,
	}).Error)
}

func TestSpokeServiceEngineeringMetadataUsesBackendFormulaVersion(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	metadata := spokeService.GetSpokeCalculatorEngineeringMetadata()
	if metadata.ModelVersion == "" || metadata.FormulaVersion == "" || metadata.KnowledgeAsOf == "" {
		t.Fatalf("metadata is incomplete: %#v", metadata)
	}
	if metadata.CalculationStatus != "production_calculation_endpoint" {
		t.Fatalf("unexpected calculation status: %q", metadata.CalculationStatus)
	}
	if len(metadata.Limitations) == 0 {
		t.Fatal("metadata must expose calculation limitations")
	}
}

func TestSpokeServiceUsesSharedTopologyMappingsForSymmetricAndTwoToOneBuilds(t *testing.T) {
	_, spokeService := newTestSpokeService(t)

	for _, testCase := range []struct {
		topologyID string
		holeCount  int
		sideACount int
		sideBCount int
		detailed   bool
	}{
		{topologyID: "24h-symmetric-1to1-2x", holeCount: 24, sideACount: 12, sideBCount: 12, detailed: false},
		{topologyID: "24h-uniform-2to1", holeCount: 24, sideACount: 16, sideBCount: 8, detailed: true},
		{topologyID: "18h-uniform-2to1", holeCount: 18, sideACount: 12, sideBCount: 6, detailed: true},
		{topologyID: "21h-g3-2to1", holeCount: 21, sideACount: 14, sideBCount: 7, detailed: true},
	} {
		t.Run(testCase.topologyID, func(t *testing.T) {
			result, err := spokeService.Calculate(sharedTopologyCalculationInput(testCase.topologyID, "front", testCase.holeCount))
			require.NoError(t, err)
			require.Equal(t, testCase.topologyID, result.TopologyID)
			if testCase.detailed {
				require.Len(t, result.SpokeLengths, testCase.holeCount)
			} else {
				require.Empty(t, result.SpokeLengths)
			}

			logicalCounts := map[string]int{}
			physicalCounts := map[string]int{}
			for _, spoke := range result.SpokeLengths {
				logicalCounts[spoke.Side]++
				physicalCounts[spoke.PhysicalSide]++
			}
			if testCase.detailed {
				assert.Equal(t, testCase.sideACount, logicalCounts["A"])
				assert.Equal(t, testCase.sideBCount, logicalCounts["B"])
				assert.Equal(t, testCase.sideACount, physicalCounts["left"])
				assert.Equal(t, testCase.sideBCount, physicalCounts["right"])

				leftBracingSineSum, rightBracingSineSum := 0.0, 0.0
				for _, spoke := range result.SpokeLengths {
					bracingDistanceMM := 22.5
					if spoke.PhysicalSide == "right" {
						bracingDistanceMM = 35.6
					}
					// This fixture uses the default 2.5 mm flange-hole input;
					// add back its 1.25 mm cut-length edge correction to recover
					// the spoke centerline length used for the bracing angle.
					bracingSine := bracingDistanceMM / (spoke.LengthMM + 1.25)
					if spoke.PhysicalSide == "left" {
						leftBracingSineSum += bracingSine
					} else {
						rightBracingSineSum += bracingSine
					}
				}
				assert.InDelta(
					t,
					rightBracingSineSum/leftBracingSineSum,
					result.TensionRatio.LeftToRight,
					0.001,
					"per-spoke tension ratio should balance summed lateral force contributions",
				)
			}
		})
	}
}

func TestSpokeServiceMapsRearDriveSideToPhysicalRightSide(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	result, err := spokeService.Calculate(sharedTopologyCalculationInput("24h-uniform-2to1", "rear", 24))
	require.NoError(t, err)

	physicalCountsByLogicalSide := map[string]map[string]int{}
	for _, spoke := range result.SpokeLengths {
		if physicalCountsByLogicalSide[spoke.Side] == nil {
			physicalCountsByLogicalSide[spoke.Side] = map[string]int{}
		}
		physicalCountsByLogicalSide[spoke.Side][spoke.PhysicalSide]++
	}
	assert.Equal(t, 16, physicalCountsByLogicalSide["A"]["right"])
	assert.Equal(t, 8, physicalCountsByLogicalSide["B"]["left"])
}

func TestSpokeServiceG3SpacingChangesMappedSpokeLengths(t *testing.T) {
	_, spokeService := newTestSpokeService(t)
	baseInput := sharedTopologyCalculationInput("21h-g3-2to1", "rear", 21)
	defaultResult, err := spokeService.Calculate(baseInput)
	require.NoError(t, err)

	customInput := baseInput
	customInput.G3RimHoleSpacingAToBDegrees = 2.5
	customInput.G3RimHoleSpacingBToADegrees = 8.5
	customInput.G3RimHoleSpacingAToNextGroupADegrees = 40.4285714286
	customResult, err := spokeService.Calculate(customInput)
	require.NoError(t, err)
	require.Len(t, defaultResult.SpokeLengths, 21)
	require.Len(t, customResult.SpokeLengths, 21)

	changed := false
	for index := range defaultResult.SpokeLengths {
		if defaultResult.SpokeLengths[index].LengthMM != customResult.SpokeLengths[index].LengthMM {
			changed = true
			break
		}
	}
	assert.True(t, changed, "custom G3 group spacing must change at least one mapped spoke length")
}

func sharedTopologyCalculationInput(topologyID, wheelPosition string, spokeCount int) SpokeCalculationInput {
	erd := 598.0
	leftFlange := 22.5
	rightFlange := 35.6
	leftPCD := 44.0
	rightPCD := 44.0
	return SpokeCalculationInput{
		WheelPosition:    wheelPosition,
		TopologyID:       topologyID,
		SpokeCount:       spokeCount,
		Crossing:         2,
		ERDMM:            &erd,
		LeftFlangeMM:     &leftFlange,
		RightFlangeMM:    &rightFlange,
		LeftFlangePCDMM:  &leftPCD,
		RightFlangePCDMM: &rightPCD,
		SpokeHeadType:    spokeHeadTypeJBend,
		NippleType:       "standard",
	}
}

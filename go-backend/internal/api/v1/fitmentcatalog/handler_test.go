package fitmentcatalog

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestPublicBicycleWheelsetOptionsArePairedAndFilteredByBackend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	database := newPublicFitmentCatalogTestDB(t)
	frameService, forkService, standardService := newPublicFitmentCatalogServicesForTest(database)
	rear := createPublicAxleInterfaceStandard(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	front := createPublicAxleInterfaceStandard(t, standardService, "front_ta_12x100", axleinterfacecatalog.PositionFront, 100, 12)
	yearFrom := 2025
	yearTo := 2027
	year2026 := 2026

	frame, err := frameService.Create(service.FrameFitmentEntryInput{
		BrandName:                "Trek",
		ModelName:                "Madone SLR 9 AXS Gen 8",
		SeriesName:               "Madone",
		GenerationName:           "SLR Gen 8",
		YearMode:                 fitmentcatalogdomain.YearModeRange,
		YearFrom:                 &yearFrom,
		YearTo:                   &yearTo,
		MarketCode:               "US",
		WheelSize:                "700C",
		AxleInterfaceStandardIDs: []uint{rear.ID},
	})
	require.NoError(t, err)
	addVerifiedFrameEvidenceForPublicTest(t, database, frameService, frame.ID)
	_, err = frameService.UpdateStatus(frame.ID, true)
	require.NoError(t, err)

	createVerifiedFork := func(market string, from, to *int, mode fitmentcatalogdomain.YearMode) {
		t.Helper()
		fork, createErr := forkService.Create(service.ForkFitmentEntryInput{
			BrandName:                "Trek",
			ModelName:                "Madone SLR 9 AXS Gen 8",
			SeriesName:               "Madone",
			GenerationName:           "SLR Gen 8",
			YearMode:                 mode,
			YearFrom:                 from,
			YearTo:                   to,
			MarketCode:               market,
			WheelSize:                "700C",
			AxleInterfaceStandardIDs: []uint{front.ID},
		})
		require.NoError(t, createErr)
		addVerifiedForkEvidenceForPublicTest(t, database, forkService, fork.ID)
		_, createErr = forkService.UpdateStatus(fork.ID, true)
		require.NoError(t, createErr)
	}
	createVerifiedFork("US", &yearFrom, &yearTo, fitmentcatalogdomain.YearModeRange)
	createVerifiedFork("TW", &yearFrom, &yearTo, fitmentcatalogdomain.YearModeRange)
	createVerifiedFork("US", &year2026, nil, fitmentcatalogdomain.YearModeSingle)

	incompleteFrame, err := frameService.Create(service.FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road Disc Frame",
		YearMode:                 fitmentcatalogdomain.YearModeSingle,
		YearFrom:                 &year2026,
		MarketCode:               "US",
		AxleInterfaceStandardIDs: []uint{rear.ID},
	})
	require.NoError(t, err)
	addVerifiedFrameEvidenceForPublicTest(t, database, frameService, incompleteFrame.ID)
	_, err = frameService.UpdateStatus(incompleteFrame.ID, true)
	require.NoError(t, err)
	incompleteFork, err := forkService.Create(service.ForkFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road Disc Frame",
		YearMode:                 fitmentcatalogdomain.YearModeSingle,
		YearFrom:                 &year2026,
		MarketCode:               "US",
		AxleInterfaceStandardIDs: []uint{front.ID},
	})
	require.NoError(t, err)
	addVerifiedForkEvidenceForPublicTest(t, database, forkService, incompleteFork.ID)
	_, err = forkService.UpdateStatus(incompleteFork.ID, true)
	require.NoError(t, err)

	handler := NewHandler(
		frameService,
		forkService,
		standardService,
		service.NewBicycleModelWheelsetFitmentService(frameService, forkService),
	)
	router := gin.New()
	handler.RegisterRoutes(router.Group("/api/v1/fitment-catalog"))
	response := performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/bicycle-wheelset-options")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"requires_refined_search":false`)
	require.Contains(t, response.Body.String(), `"brand_name":"Trek"`)
	require.NotContains(t, response.Body.String(), `"brand_name":"Example"`)
	require.NotContains(t, response.Body.String(), `"selection_status":"incomplete"`)
	require.NotContains(t, response.Body.String(), `"rear_wheel_size_unverified"`)
	require.NotContains(t, response.Body.String(), `"front_wheel_size_unverified"`)
	require.Equal(t, 1, strings.Count(response.Body.String(), `"wheelset_product_query"`))
	require.Contains(t, response.Body.String(), `"front_wheel_size":["700C"]`)
	require.Contains(t, response.Body.String(), `"rear_wheel_size":["700C"]`)
	require.Contains(t, response.Body.String(), `"front_axle":["front_ta_12x100"]`)
	require.Contains(t, response.Body.String(), `"rear_axle":["rear_ta_12x142"]`)
	require.Contains(t, response.Body.String(), `"latest_current_verified_at":`)

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/bicycle-wheelset-options?search=Madone")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"brand_name":"Trek"`)
	require.NotContains(t, response.Body.String(), `"brand_name":"Example"`)

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/bicycle-wheelset-options?search=M")
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
}

func TestPublicFitmentCatalogProjectsOnlyUsableRearStandardsForEnabledFrames(t *testing.T) {
	gin.SetMode(gin.TestMode)
	database := newPublicFitmentCatalogTestDB(t)
	frameService, forkService, standardService := newPublicFitmentCatalogServicesForTest(database)
	activeRear := createPublicAxleInterfaceStandard(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	withdrawnRear := createPublicAxleInterfaceStandard(t, standardService, "rear_qr_10x135", axleinterfacecatalog.PositionRear, 135, 10)
	frame, err := frameService.Create(service.FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road X",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		WheelSize:                "700C",
		AxleInterfaceStandardIDs: []uint{activeRear.ID, withdrawnRear.ID},
	})
	require.NoError(t, err)
	addVerifiedFrameEvidenceForPublicTest(t, database, frameService, frame.ID)
	_, err = frameService.UpdateStatus(frame.ID, true)
	require.NoError(t, err)
	_, err = standardService.UpdateLifecycleStatus(withdrawnRear.ID, service.BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusWithdrawn,
		ChangedByUserID: 1,
		Reason:          "Test withdrawal.",
	})
	require.NoError(t, err)

	yearFrom := 2020
	yearTo := 2024
	rangeFrame, err := frameService.Create(service.FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Range Bike",
		YearMode:                 fitmentcatalogdomain.YearModeRange,
		YearFrom:                 &yearFrom,
		YearTo:                   &yearTo,
		AxleInterfaceStandardIDs: []uint{activeRear.ID},
	})
	require.NoError(t, err)
	addVerifiedFrameEvidenceForPublicTest(t, database, frameService, rangeFrame.ID)
	_, err = frameService.UpdateStatus(rangeFrame.ID, true)
	require.NoError(t, err)
	_, err = frameService.Create(service.FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Hidden Bike",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{activeRear.ID},
	})
	require.NoError(t, err)

	router := newPublicFitmentCatalogTestRouter(frameService, forkService, standardService)
	response := performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/frame-entries?search=Example&page_size=100")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"page_size":20`)
	require.Contains(t, response.Body.String(), `"model_name":"Road X"`)
	require.Contains(t, response.Body.String(), `"wheel_size":"700C"`)
	require.Contains(t, response.Body.String(), `"standard_code":"rear_ta_12x142"`)
	require.Contains(t, response.Body.String(), `"hub_over_locknut_dimension_mm":142`)
	require.Contains(t, response.Body.String(), `"axle_interface_standard_count":1`)
	require.Contains(t, response.Body.String(), `"created_at":`)
	require.Contains(t, response.Body.String(), `"updated_at":`)
	require.Contains(t, response.Body.String(), `"latest_current_verified_at":`)
	require.NotContains(t, response.Body.String(), "Hidden Bike")
	require.NotContains(t, response.Body.String(), "rear_qr_10x135")
	require.NotContains(t, response.Body.String(), "is_enabled")

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/frame-entries?search=Range&year=2022")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"model_name":"Range Bike"`)

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/frame-entries?search=Range&year=2025")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.NotContains(t, response.Body.String(), "Range Bike")
	_ = standardService
}

func TestPublicFitmentCatalogProjectsFrontStandardsForForksAndRemovesLegacyHubRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	database := newPublicFitmentCatalogTestDB(t)
	frameService, forkService, standardService := newPublicFitmentCatalogServicesForTest(database)
	activeFront := createPublicAxleInterfaceStandard(t, standardService, "front_ta_12x100", axleinterfacecatalog.PositionFront, 100, 12)
	withdrawnFront := createPublicAxleInterfaceStandard(t, standardService, "front_qr_9x100", axleinterfacecatalog.PositionFront, 100, 9)
	fork, err := forkService.Create(service.ForkFitmentEntryInput{
		BrandName:                "RockShox",
		ModelName:                "SID SL",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		WheelSize:                "29 in",
		AxleInterfaceStandardIDs: []uint{activeFront.ID, withdrawnFront.ID},
	})
	require.NoError(t, err)
	addVerifiedForkEvidenceForPublicTest(t, database, forkService, fork.ID)
	_, err = forkService.UpdateStatus(fork.ID, true)
	require.NoError(t, err)
	_, err = standardService.UpdateLifecycleStatus(withdrawnFront.ID, service.BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusWithdrawn,
		ChangedByUserID: 1,
		Reason:          "Test withdrawal.",
	})
	require.NoError(t, err)

	router := newPublicFitmentCatalogTestRouter(frameService, forkService, standardService)
	response := performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/fork-entries?search=SID")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"model_name":"SID SL"`)
	require.Contains(t, response.Body.String(), `"wheel_size":"29 in"`)
	require.Contains(t, response.Body.String(), `"standard_code":"front_ta_12x100"`)
	require.Contains(t, response.Body.String(), `"latest_current_verified_at":`)
	require.NotContains(t, response.Body.String(), "front_qr_9x100")

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/hub-specifications")
	require.Equal(t, http.StatusNotFound, response.Code)

	response = performPublicFitmentCatalogGET(router, "/api/v1/fitment-catalog/frame-entries?year=not-a-year")
	require.Equal(t, http.StatusBadRequest, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), "year must be an integer")
}

func newPublicFitmentCatalogTestRouter(
	frameService *service.FrameFitmentEntryService,
	forkService *service.ForkFitmentEntryService,
	standardService *service.BicycleAxleInterfaceStandardService,
) *gin.Engine {
	router := gin.New()
	NewHandler(
		frameService,
		forkService,
		standardService,
		service.NewBicycleModelWheelsetFitmentService(frameService, forkService),
	).RegisterRoutes(router.Group("/api/v1/fitment-catalog"))
	return router
}

func performPublicFitmentCatalogGET(router *gin.Engine, path string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	router.ServeHTTP(response, request)
	return response
}

func newPublicFitmentCatalogServicesForTest(
	database *gorm.DB,
) (*service.FrameFitmentEntryService, *service.ForkFitmentEntryService, *service.BicycleAxleInterfaceStandardService) {
	standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(database)
	return service.NewFrameFitmentEntryService(
			repository.NewFrameFitmentEntryRepository(database),
			standardRepository,
			repository.NewFitmentFrameAxleInterfaceStandardRepository(database),
		),
		service.NewForkFitmentEntryService(
			repository.NewForkFitmentEntryRepository(database),
			standardRepository,
			repository.NewFitmentForkAxleInterfaceStandardRepository(database),
		),
		service.NewBicycleAxleInterfaceStandardService(standardRepository)
}

func newPublicFitmentCatalogTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDatabase, err := database.DB()
	require.NoError(t, err)
	sqlDatabase.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(
		&fitmentcatalogdomain.FrameFitmentEntry{},
		&fitmentcatalogdomain.ForkFitmentEntry{},
		&axleinterfacecatalog.BicycleAxleInterfaceStandard{},
		&axleinterfacecatalog.BicycleAxleInterfaceSource{},
		&axleinterfacecatalog.StandardStatusEvent{},
		&fitmentcatalogdomain.FrameAxleInterfaceStandard{},
		&fitmentcatalogdomain.ForkAxleInterfaceStandard{},
		&fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence{},
		&fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence{},
		&fitmentcatalogdomain.FrameAxleInterfaceStandardEvidenceReviewEvent{},
		&fitmentcatalogdomain.ForkAxleInterfaceStandardEvidenceReviewEvent{},
	))
	return database
}

func addVerifiedFrameEvidenceForPublicTest(t *testing.T, database *gorm.DB, frameService *service.FrameFitmentEntryService, frameEntryID uint) {
	t.Helper()
	relationRepository := repository.NewFitmentFrameAxleInterfaceStandardRepository(database)
	evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(
		frameService,
		nil,
		relationRepository,
		nil,
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	var relations []fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Where("frame_entry_id = ? AND is_active", frameEntryID).Find(&relations).Error)
	for _, relation := range relations {
		source, err := evidenceService.CreateFrameEvidence(frameEntryID, relation.ID, 1, service.FitmentSourceEvidenceInput{
			SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
			PublisherName:      "Test manufacturer",
			DocumentTitle:      "Frame technical manual",
			SourceURL:          "https://example.test/frame-manual.pdf",
			ApplicabilityScope: "All frame sizes for the listed model and year scope.",
		})
		require.NoError(t, err)
		reviewedFields := append([]string(nil), fitmentcatalogdomain.RequiredEvidenceReviewedFields...)
		frame, err := frameService.Get(frameEntryID)
		require.NoError(t, err)
		if frame.WheelSize != "" {
			reviewedFields = append(reviewedFields, fitmentcatalogdomain.EvidenceReviewedWheelSize)
		}
		_, err = evidenceService.ReviewFrameEvidence(frameEntryID, source.ID, 1, service.FitmentEvidenceReviewInput{
			ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
			ReviewedFields: reviewedFields,
			ReviewNotes:    "Confirmed against the manufacturer manual.",
		})
		require.NoError(t, err)
	}
}

func addVerifiedForkEvidenceForPublicTest(t *testing.T, database *gorm.DB, forkService *service.ForkFitmentEntryService, forkEntryID uint) {
	t.Helper()
	relationRepository := repository.NewFitmentForkAxleInterfaceStandardRepository(database)
	evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(
		nil,
		forkService,
		nil,
		relationRepository,
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	var relations []fitmentcatalogdomain.ForkAxleInterfaceStandard
	require.NoError(t, database.Where("fork_entry_id = ? AND is_active", forkEntryID).Find(&relations).Error)
	for _, relation := range relations {
		source, err := evidenceService.CreateForkEvidence(forkEntryID, relation.ID, 1, service.FitmentSourceEvidenceInput{
			SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
			PublisherName:      "Test manufacturer",
			DocumentTitle:      "Fork technical manual",
			SourceURL:          "https://example.test/fork-manual.pdf",
			ApplicabilityScope: "All variants for the listed model and year scope.",
		})
		require.NoError(t, err)
		reviewedFields := append([]string(nil), fitmentcatalogdomain.RequiredEvidenceReviewedFields...)
		fork, err := forkService.Get(forkEntryID)
		require.NoError(t, err)
		if fork.WheelSize != "" {
			reviewedFields = append(reviewedFields, fitmentcatalogdomain.EvidenceReviewedWheelSize)
		}
		_, err = evidenceService.ReviewForkEvidence(forkEntryID, source.ID, 1, service.FitmentEvidenceReviewInput{
			ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
			ReviewedFields: reviewedFields,
			ReviewNotes:    "Confirmed against the manufacturer manual.",
		})
		require.NoError(t, err)
	}
}

func createPublicAxleInterfaceStandard(
	t *testing.T,
	standardService *service.BicycleAxleInterfaceStandardService,
	standardCode string,
	position axleinterfacecatalog.Position,
	spacingMM int,
	diameterMM float64,
) *axleinterfacecatalog.BicycleAxleInterfaceStandard {
	t.Helper()
	standard, err := standardService.Create(service.BicycleAxleInterfaceStandardInput{
		StandardCode:               standardCode,
		DisplayName:                standardCode,
		Position:                   position,
		AxleType:                   axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  spacingMM,
		DropoutInterfaceDiameterMM: &diameterMM,
	})
	require.NoError(t, err)
	standard, err = standardService.AddSource(standard.ID, service.BicycleAxleInterfaceSourceInput{
		SourceType:    axleinterfacecatalog.SourceTypeFormalStandard,
		PublisherName: "Test publisher",
		DocumentTitle: "Test axle interface dimensions",
		SourceURL:     "https://example.test/axle-interface",
	})
	require.NoError(t, err)
	standard, err = standardService.ReviewSource(standard.ID, standard.Sources[0].ID, service.BicycleAxleInterfaceSourceReviewInput{
		ReviewStatus:   axleinterfacecatalog.SourceReviewStatusVerified,
		ReviewedFields: []string{"position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"},
		ReviewNotes:    "Verified for public API test.",
		ReviewerUserID: 1,
	})
	require.NoError(t, err)
	standard, err = standardService.UpdateLifecycleStatus(standard.ID, service.BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive,
		ChangedByUserID: 1,
		Reason:          "Verified for public API test.",
	})
	require.NoError(t, err)
	return standard
}

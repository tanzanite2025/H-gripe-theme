package service

import (
	"testing"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestFrameFitmentEntryServicePersistsRearAxleStandardsAndEnablesOnlyWithUsableStandards(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, _, standardService := newFitmentCatalogServicesForTest(database)
	rearStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)

	frame, err := frameService.Create(FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road X",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		IsEnabled:                true,
		AxleInterfaceStandardIDs: []uint{rearStandard.ID},
	})
	require.NoError(t, err)
	require.False(t, frame.IsEnabled)
	require.Len(t, frame.AxleInterfaceStandards, 1)
	require.Equal(t, rearStandard.ID, frame.AxleInterfaceStandards[0].ID)

	var links []fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Find(&links).Error)
	require.Len(t, links, 1)
	require.Equal(t, frame.ID, links[0].FrameEntryID)
	require.Equal(t, rearStandard.ID, links[0].StandardID)
	_, err = frameService.UpdateStatus(frame.ID, true)
	require.ErrorIs(t, err, ErrFrameFitmentEntryInvalid)
	addVerifiedFrameFitmentSourceForTest(t, database, frameService, frame.ID, links[0].ID)

	enabledFrame, err := frameService.UpdateStatus(frame.ID, true)
	require.NoError(t, err)
	require.True(t, enabledFrame.IsEnabled)

	list, total, err := frameService.List(FrameFitmentEntryListInput{Page: 1, PageSize: 20})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, list, 1)
	require.Equal(t, 1, list[0].AxleInterfaceStandardCount)
}

func TestFrameFitmentEntryServiceRejectsFrontAndDraftAxleStandards(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, _, standardService := newFitmentCatalogServicesForTest(database)
	frontStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "front_ta_15x100", axleinterfacecatalog.PositionFront, 100, 15)
	draftRearStandard, err := standardService.Create(BicycleAxleInterfaceStandardInput{
		StandardCode:               "rear_draft_12x148",
		DisplayName:                "Rear draft 12 x 148 mm",
		Position:                   axleinterfacecatalog.PositionRear,
		AxleType:                   axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  148,
		DropoutInterfaceDiameterMM: fitmentCatalogTestFloatPointer(12),
	})
	require.NoError(t, err)

	for _, standardID := range []uint{frontStandard.ID, draftRearStandard.ID} {
		_, err := frameService.Create(FrameFitmentEntryInput{
			BrandName:                "Example",
			ModelName:                "Invalid match",
			YearMode:                 fitmentcatalogdomain.YearModeUnknown,
			AxleInterfaceStandardIDs: []uint{standardID},
		})
		require.ErrorIs(t, err, ErrFrameFitmentEntryInvalid)
	}
}

func TestFrameFitmentEntryServiceUpdatesStandardAssociationsAtomically(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, _, standardService := newFitmentCatalogServicesForTest(database)
	firstStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	secondStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x148", axleinterfacecatalog.PositionRear, 148, 12)

	frame, err := frameService.Create(FrameFitmentEntryInput{
		BrandName: "Example",
		ModelName: "Road X",
		YearMode:  fitmentcatalogdomain.YearModeAll,
	})
	require.NoError(t, err)

	updated, err := frameService.Update(frame.ID, FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road X",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{firstStandard.ID, secondStandard.ID},
	})
	require.NoError(t, err)
	require.Len(t, updated.AxleInterfaceStandards, 2)

	updated, err = frameService.Update(frame.ID, FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road X",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{secondStandard.ID},
	})
	require.NoError(t, err)
	require.Len(t, updated.AxleInterfaceStandards, 1)
	require.Equal(t, secondStandard.ID, updated.AxleInterfaceStandards[0].ID)

	var links []fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Find(&links).Error)
	require.Len(t, links, 2)
	require.False(t, links[0].IsActive)
	require.True(t, links[1].IsActive)
	require.Equal(t, secondStandard.ID, links[1].StandardID)
	retainedRelationID := links[0].ID

	_, err = frameService.Update(frame.ID, FrameFitmentEntryInput{
		BrandName:                "Example",
		ModelName:                "Road X",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{firstStandard.ID},
	})
	require.NoError(t, err)
	var reactivated fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Where("frame_entry_id = ? AND standard_id = ? AND is_active", frame.ID, firstStandard.ID).First(&reactivated).Error)
	require.Equal(t, retainedRelationID, reactivated.ID)
}

func TestForkFitmentEntryServicePersistsFrontAxleStandards(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	_, forkService, standardService := newFitmentCatalogServicesForTest(database)
	frontStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "front_ta_12x100", axleinterfacecatalog.PositionFront, 100, 12)

	fork, err := forkService.Create(ForkFitmentEntryInput{
		BrandName:                "Fox",
		ModelName:                "32 Step-Cast",
		YearMode:                 fitmentcatalogdomain.YearModeAll,
		IsEnabled:                true,
		AxleInterfaceStandardIDs: []uint{frontStandard.ID},
	})
	require.NoError(t, err)
	require.False(t, fork.IsEnabled)
	require.Len(t, fork.AxleInterfaceStandards, 1)
	require.Equal(t, frontStandard.ID, fork.AxleInterfaceStandards[0].ID)

	var links []fitmentcatalogdomain.ForkAxleInterfaceStandard
	require.NoError(t, database.Find(&links).Error)
	require.Len(t, links, 1)
	require.Equal(t, fork.ID, links[0].ForkEntryID)
	require.Equal(t, frontStandard.ID, links[0].StandardID)
	_, err = forkService.UpdateStatus(fork.ID, true)
	require.ErrorIs(t, err, ErrForkFitmentEntryInvalid)
	addVerifiedForkFitmentSourceForTest(t, database, forkService, fork.ID, links[0].ID)

	enabledFork, err := forkService.UpdateStatus(fork.ID, true)
	require.NoError(t, err)
	require.True(t, enabledFork.IsEnabled)
}

func TestFrameAndForkFitmentServicesPersistWheelSizeForPublicReadback(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, forkService, _ := newFitmentCatalogServicesForTest(database)

	frame, err := frameService.Create(FrameFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
	})
	require.NoError(t, err)
	fork, err := forkService.Create(ForkFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
	})
	require.NoError(t, err)

	_, err = frameService.Update(frame.ID, FrameFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
		WheelSize: "700C",
	})
	require.NoError(t, err)
	_, err = forkService.Update(fork.ID, ForkFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
		WheelSize: "700C",
	})
	require.NoError(t, err)

	reloadedFrame, err := frameService.Get(frame.ID)
	require.NoError(t, err)
	require.Equal(t, "700C", reloadedFrame.WheelSize)
	reloadedFork, err := forkService.Get(fork.ID)
	require.NoError(t, err)
	require.Equal(t, "700C", reloadedFork.WheelSize)
}

func TestFrameSourceCannotBeVerifiedAfterItsRecordedModelScopeChanges(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, _, standardService := newFitmentCatalogServicesForTest(database)
	standard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	frame, err := frameService.Create(FrameFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{standard.ID},
	})
	require.NoError(t, err)
	var relation fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Where("frame_entry_id = ? AND is_active", frame.ID).First(&relation).Error)
	evidenceService := NewFitmentAxleInterfaceStandardEvidenceService(
		frameService, nil,
		repository.NewFitmentFrameAxleInterfaceStandardRepository(database), nil,
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	source, err := evidenceService.CreateFrameEvidence(frame.ID, relation.ID, 1, FitmentSourceEvidenceInput{
		SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
		PublisherName: "Example", DocumentTitle: "Road X manual",
		SourceURL: "https://example.test/road-x.pdf", ApplicabilityScope: "Model scope in manual.",
	})
	require.NoError(t, err)
	_, err = frameService.Update(frame.ID, FrameFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X Revised", YearMode: fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{standard.ID},
	})
	require.NoError(t, err)
	_, err = evidenceService.ReviewFrameEvidence(frame.ID, source.ID, 1, FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
	})
	require.ErrorIs(t, err, ErrFitmentEvidenceInvalid)
}

func TestFitmentSourceEvidenceRejectsWithdrawnAxleStandards(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	frameService, _, standardService := newFitmentCatalogServicesForTest(database)
	standard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	frame, err := frameService.Create(FrameFitmentEntryInput{
		BrandName: "Example", ModelName: "Road X", YearMode: fitmentcatalogdomain.YearModeAll,
		AxleInterfaceStandardIDs: []uint{standard.ID},
	})
	require.NoError(t, err)
	var relation fitmentcatalogdomain.FrameAxleInterfaceStandard
	require.NoError(t, database.Where("frame_entry_id = ? AND is_active", frame.ID).First(&relation).Error)
	_, err = standardService.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusWithdrawn,
		ChangedByUserID: 1,
		Reason:          "Withdrawn for fitment evidence review test.",
	})
	require.NoError(t, err)
	evidenceService := NewFitmentAxleInterfaceStandardEvidenceService(
		frameService, nil,
		repository.NewFitmentFrameAxleInterfaceStandardRepository(database), nil,
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	_, err = evidenceService.CreateFrameEvidence(frame.ID, relation.ID, 1, FitmentSourceEvidenceInput{
		SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
		PublisherName: "Example", DocumentTitle: "Road X manual",
		SourceURL: "https://example.test/road-x.pdf", ApplicabilityScope: "Model scope in manual.",
	})
	require.ErrorIs(t, err, ErrFitmentEvidenceInvalid)
}

func TestForkFitmentEntryServiceRejectsRearAndDraftAxleStandards(t *testing.T) {
	database := newFitmentCatalogServiceTestDB(t)
	_, forkService, standardService := newFitmentCatalogServicesForTest(database)
	rearStandard := createActiveAxleInterfaceStandardForFitmentTest(t, standardService, "rear_ta_12x142", axleinterfacecatalog.PositionRear, 142, 12)
	draftFrontStandard, err := standardService.Create(BicycleAxleInterfaceStandardInput{
		StandardCode:               "front_draft_15x110",
		DisplayName:                "Front draft 15 x 110 mm",
		Position:                   axleinterfacecatalog.PositionFront,
		AxleType:                   axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  110,
		DropoutInterfaceDiameterMM: fitmentCatalogTestFloatPointer(15),
	})
	require.NoError(t, err)

	for _, standardID := range []uint{rearStandard.ID, draftFrontStandard.ID} {
		_, err := forkService.Create(ForkFitmentEntryInput{
			BrandName:                "Fox",
			ModelName:                "Invalid match",
			YearMode:                 fitmentcatalogdomain.YearModeUnknown,
			AxleInterfaceStandardIDs: []uint{standardID},
		})
		require.ErrorIs(t, err, ErrForkFitmentEntryInvalid)
	}
}

func newFitmentCatalogServicesForTest(
	database *gorm.DB,
) (*FrameFitmentEntryService, *ForkFitmentEntryService, *BicycleAxleInterfaceStandardService) {
	standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(database)
	return NewFrameFitmentEntryService(
			repository.NewFrameFitmentEntryRepository(database),
			standardRepository,
			repository.NewFitmentFrameAxleInterfaceStandardRepository(database),
		),
		NewForkFitmentEntryService(
			repository.NewForkFitmentEntryRepository(database),
			standardRepository,
			repository.NewFitmentForkAxleInterfaceStandardRepository(database),
		),
		NewBicycleAxleInterfaceStandardService(standardRepository)
}

func newFitmentCatalogServiceTestDB(t *testing.T) *gorm.DB {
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

func addVerifiedFrameFitmentSourceForTest(t *testing.T, database *gorm.DB, frameService *FrameFitmentEntryService, frameEntryID, relationID uint) {
	t.Helper()
	evidenceService := NewFitmentAxleInterfaceStandardEvidenceService(
		frameService,
		nil,
		repository.NewFitmentFrameAxleInterfaceStandardRepository(database),
		nil,
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	source, err := evidenceService.CreateFrameEvidence(frameEntryID, relationID, 1, FitmentSourceEvidenceInput{
		SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
		PublisherName:      "Test manufacturer",
		DocumentTitle:      "Road frame technical manual",
		SourceURL:          "https://example.test/road-frame-manual.pdf",
		ApplicabilityScope: "All frame sizes for the listed model and year scope.",
	})
	require.NoError(t, err)
	_, err = evidenceService.ReviewFrameEvidence(frameEntryID, source.ID, 1, FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    "Confirmed against the manufacturer manual.",
	})
	require.NoError(t, err)
}

func addVerifiedForkFitmentSourceForTest(t *testing.T, database *gorm.DB, forkService *ForkFitmentEntryService, forkEntryID, relationID uint) {
	t.Helper()
	evidenceService := NewFitmentAxleInterfaceStandardEvidenceService(
		nil,
		forkService,
		nil,
		repository.NewFitmentForkAxleInterfaceStandardRepository(database),
		repository.NewFitmentAxleInterfaceStandardEvidenceRepository(database),
	)
	source, err := evidenceService.CreateForkEvidence(forkEntryID, relationID, 1, FitmentSourceEvidenceInput{
		SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
		PublisherName:      "Test manufacturer",
		DocumentTitle:      "Fork technical manual",
		SourceURL:          "https://example.test/fork-manual.pdf",
		ApplicabilityScope: "All fork variants for the listed model and year scope.",
	})
	require.NoError(t, err)
	_, err = evidenceService.ReviewForkEvidence(forkEntryID, source.ID, 1, FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    "Confirmed against the manufacturer manual.",
	})
	require.NoError(t, err)
}

func createActiveAxleInterfaceStandardForFitmentTest(
	t *testing.T,
	standardService *BicycleAxleInterfaceStandardService,
	standardCode string,
	position axleinterfacecatalog.Position,
	spacingMM int,
	diameterMM float64,
) *axleinterfacecatalog.BicycleAxleInterfaceStandard {
	t.Helper()
	standard, err := standardService.Create(BicycleAxleInterfaceStandardInput{
		StandardCode:               standardCode,
		DisplayName:                standardCode,
		Position:                   position,
		AxleType:                   axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  spacingMM,
		DropoutInterfaceDiameterMM: &diameterMM,
	})
	require.NoError(t, err)
	standard, err = standardService.AddSource(standard.ID, BicycleAxleInterfaceSourceInput{
		SourceType:    axleinterfacecatalog.SourceTypeFormalStandard,
		PublisherName: "Test publisher",
		DocumentTitle: "Test axle interface dimensions",
		SourceURL:     "https://example.test/axle-interface",
	})
	require.NoError(t, err)
	standard, err = standardService.ReviewSource(standard.ID, standard.Sources[0].ID, BicycleAxleInterfaceSourceReviewInput{
		ReviewStatus:   axleinterfacecatalog.SourceReviewStatusVerified,
		ReviewedFields: []string{"position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"},
		ReviewNotes:    "Verified for service test.",
		ReviewerUserID: 1,
	})
	require.NoError(t, err)
	standard, err = standardService.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive,
		ChangedByUserID: 1,
		Reason:          "Verified for service test.",
	})
	require.NoError(t, err)
	return standard
}

func fitmentCatalogTestFloatPointer(value float64) *float64 {
	return &value
}

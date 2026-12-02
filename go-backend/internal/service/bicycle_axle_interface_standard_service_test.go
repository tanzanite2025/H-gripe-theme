package service

import (
	"testing"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/repository"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestBicycleAxleInterfaceStandardServiceRequiresReviewedSourcesBeforeActivation(t *testing.T) {
	service, db := newBicycleAxleInterfaceStandardServiceForTest(t)
	standard, err := service.Create(BicycleAxleInterfaceStandardInput{
		StandardCode:               " FRONT_TA_15X100 ",
		DisplayName:                " Front 15 x 100 mm thru axle ",
		Position:                   axleinterfacecatalog.PositionFront,
		AxleType:                   axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM:  100,
		DropoutInterfaceDiameterMM: bicycleAxleInterfaceTestFloatPointer(15),
	})
	require.NoError(t, err)
	require.Equal(t, "front_ta_15x100", standard.StandardCode)
	require.Equal(t, axleinterfacecatalog.LifecycleStatusDraft, standard.LifecycleStatus)

	_, err = service.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive,
		ChangedByUserID: 5,
		Reason:          "approved source review",
	})
	require.ErrorIs(t, err, ErrBicycleAxleInterfaceStandardInvalid)

	standard, err = service.AddSource(standard.ID, BicycleAxleInterfaceSourceInput{
		SourceType:    axleinterfacecatalog.SourceTypeManufacturerDocument,
		PublisherName: "Example Manufacturer",
		DocumentTitle: "Front hub specification",
		SourceURL:     "https://example.com/front-hub.pdf",
	})
	require.NoError(t, err)
	require.Len(t, standard.Sources, 1)
	sourceID := standard.Sources[0].ID

	standard, err = service.ReviewSource(standard.ID, sourceID, BicycleAxleInterfaceSourceReviewInput{
		ReviewStatus:   axleinterfacecatalog.SourceReviewStatusVerified,
		ReviewedFields: []string{"position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm"},
		ReviewNotes:    "Verified against manufacturer dimensions table.",
		ReviewerUserID: 5,
	})
	require.NoError(t, err)
	require.Equal(t, axleinterfacecatalog.SourceReviewStatusVerified, standard.Sources[0].ReviewStatus)

	standard, err = service.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive,
		ChangedByUserID: 5,
		Reason:          "source and physical dimensions reviewed",
	})
	require.NoError(t, err)
	require.Equal(t, axleinterfacecatalog.LifecycleStatusActive, standard.LifecycleStatus)
	require.Len(t, standard.StatusEvents, 1)

	_, err = service.UpdateDraft(standard.ID, BicycleAxleInterfaceStandardInput{
		StandardCode:               standard.StandardCode,
		DisplayName:                standard.DisplayName,
		Position:                   standard.Position,
		AxleType:                   standard.AxleType,
		HubOverLocknutDimensionMM:  110,
		DropoutInterfaceDiameterMM: standard.DropoutInterfaceDiameterMM,
	})
	require.ErrorIs(t, err, ErrBicycleAxleInterfaceStandardInvalid)

	_, err = service.UpdateLifecycleStatus(standard.ID, BicycleAxleInterfaceStandardLifecycleInput{
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusRetired,
		ChangedByUserID: 5,
		Reason:          "manufacturer no longer sells this interface",
	})
	require.NoError(t, err)
	var statusEventCount int64
	require.NoError(t, db.Model(&axleinterfacecatalog.StandardStatusEvent{}).Where("standard_id = ?", standard.ID).Count(&statusEventCount).Error)
	require.EqualValues(t, 2, statusEventCount)
}

func newBicycleAxleInterfaceStandardServiceForTest(
	t *testing.T,
) (*BicycleAxleInterfaceStandardService, *gorm.DB) {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDatabase, err := database.DB()
	require.NoError(t, err)
	sqlDatabase.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDatabase.Close() })
	require.NoError(t, database.AutoMigrate(
		&axleinterfacecatalog.BicycleAxleInterfaceStandard{},
		&axleinterfacecatalog.BicycleAxleInterfaceSource{},
		&axleinterfacecatalog.StandardStatusEvent{},
	))
	return NewBicycleAxleInterfaceStandardService(repository.NewBicycleAxleInterfaceStandardRepository(database)), database
}

func bicycleAxleInterfaceTestFloatPointer(value float64) *float64 {
	return &value
}

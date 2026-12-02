package main

import (
	"testing"

	"commerce-platform/internal/domain/axleinterfacecatalog"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openBicycleAxleCatalogDatabaseForImportTest(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDatabase, err := database.DB()
	require.NoError(t, err)
	sqlDatabase.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDatabase.Close() })
	require.NoError(t, database.AutoMigrate(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}, &axleinterfacecatalog.BicycleAxleInterfaceSource{}, &axleinterfacecatalog.StandardStatusEvent{}))
	return database
}

func TestCommonBicycleAxleCatalogImportDryRunWritesNothingAndApplyPreservesLifecycleOnRerun(t *testing.T) {
	database := openBicycleAxleCatalogDatabaseForImportTest(t)
	seeds := verifiedCommonBicycleAxleInterfaceStandardSourceCatalog()
	err := database.Transaction(func(transaction *gorm.DB) error {
		planned, existing, err := importVerifiedCommonBicycleAxleInterfaceStandards(transaction, seeds, 1, false)
		require.Len(t, planned, 13)
		require.Empty(t, existing)
		return err
	})
	require.NoError(t, err)
	var standards int64
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).Count(&standards).Error)
	require.Zero(t, standards)
	require.NoError(t, database.Transaction(func(transaction *gorm.DB) error {
		_, _, err := importVerifiedCommonBicycleAxleInterfaceStandards(transaction, seeds, 1, true)
		return err
	}))
	var originalSources, originalEvents int64
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceSource{}).Count(&originalSources).Error)
	require.NoError(t, database.Model(&axleinterfacecatalog.StandardStatusEvent{}).Count(&originalEvents).Error)
	require.EqualValues(t, 13, originalEvents)
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).Where("standard_code = ?", seeds[0].Standard.StandardCode).Update("lifecycle_status", "retired").Error)
	require.NoError(t, database.Transaction(func(transaction *gorm.DB) error {
		created, preserved, err := importVerifiedCommonBicycleAxleInterfaceStandards(transaction, seeds, 1, true)
		require.Empty(t, created)
		require.Len(t, preserved, 13)
		return err
	}))
	var retired axleinterfacecatalog.BicycleAxleInterfaceStandard
	require.NoError(t, database.Where("standard_code = ?", seeds[0].Standard.StandardCode).First(&retired).Error)
	require.Equal(t, axleinterfacecatalog.LifecycleStatusRetired, retired.LifecycleStatus)
	var repeatedSources, repeatedEvents int64
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceSource{}).Count(&repeatedSources).Error)
	require.NoError(t, database.Model(&axleinterfacecatalog.StandardStatusEvent{}).Count(&repeatedEvents).Error)
	require.Equal(t, originalSources, repeatedSources)
	require.Equal(t, originalEvents, repeatedEvents)
}

func TestCommonBicycleAxleCatalogImportRollsBackEarlierEntriesOnConflictingPhysicalFacts(t *testing.T) {
	database := openBicycleAxleCatalogDatabaseForImportTest(t)
	seeds := verifiedCommonBicycleAxleInterfaceStandardSourceCatalog()
	wrongDiameter := 15.0
	conflict := axleinterfacecatalog.BicycleAxleInterfaceStandard{
		StandardCode: seeds[1].Standard.StandardCode, DisplayName: "Existing conflicting record",
		Position: axleinterfacecatalog.PositionFront, AxleType: axleinterfacecatalog.AxleTypeThruAxle,
		HubOverLocknutDimensionMM: 100, DropoutInterfaceDiameterMM: &wrongDiameter,
		LifecycleStatus: axleinterfacecatalog.LifecycleStatusDraft,
	}
	require.NoError(t, database.Create(&conflict).Error)
	err := database.Transaction(func(transaction *gorm.DB) error {
		_, _, err := importVerifiedCommonBicycleAxleInterfaceStandards(transaction, seeds, 1, true)
		return err
	})
	require.ErrorContains(t, err, "different physical facts")
	var standards, sources, events int64
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).Count(&standards).Error)
	require.NoError(t, database.Model(&axleinterfacecatalog.BicycleAxleInterfaceSource{}).Count(&sources).Error)
	require.NoError(t, database.Model(&axleinterfacecatalog.StandardStatusEvent{}).Count(&events).Error)
	require.EqualValues(t, 1, standards)
	require.Zero(t, sources)
	require.Zero(t, events)
}

func TestCommonBicycleAxleCatalogImportDoesNotInventEvidenceAndDistinguishesFront20mmInterfaces(t *testing.T) {
	database := openBicycleAxleCatalogDatabaseForImportTest(t)
	seeds := verifiedCommonBicycleAxleInterfaceStandardSourceCatalog()
	require.Equal(t, seeds[4].Standard.HubOverLocknutDimensionMM, seeds[5].Standard.HubOverLocknutDimensionMM)
	require.NotEqual(t, seeds[4].Standard.InterfaceVariant, seeds[5].Standard.InterfaceVariant)
	seeds[0].Sources = nil
	_, _, err := importVerifiedCommonBicycleAxleInterfaceStandards(database, seeds[:1], 1, false)
	require.ErrorContains(t, err, "requires explicit interface dimensions and source evidence")
}

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := runVerifiedCommonBicycleAxleInterfaceStandardImport(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedCommonBicycleAxleInterfaceStandardImport() error {
	applyImport := flag.Bool("apply", false, "Write the catalog; default only validates and previews changes")
	reviewerUserID := flag.Uint("reviewer-user-id", 0, "Existing administrator accountable for the authorized source import")
	expectedDatabaseName := flag.String("expected-database-name", "", "Required database name, checked before any writes")
	flag.Parse()
	if *reviewerUserID == 0 || *expectedDatabaseName == "" {
		return errors.New("--reviewer-user-id and --expected-database-name are required")
	}
	databaseURL := os.Getenv("BICYCLE_AXLE_CATALOG_IMPORT_DATABASE_URL")
	if databaseURL == "" {
		return errors.New("BICYCLE_AXLE_CATALOG_IMPORT_DATABASE_URL must identify the intended PostgreSQL database")
	}
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("connect to the intended catalog database: %w", err)
	}
	sqlDatabase, err := database.DB()
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := sqlDatabase.Close(); closeErr != nil {
			log.Printf("close catalog import database: %v", closeErr)
		}
	}()
	var actualDatabaseName string
	if err := database.Raw("SELECT current_database()").Scan(&actualDatabaseName).Error; err != nil {
		return err
	}
	if actualDatabaseName != *expectedDatabaseName {
		return fmt.Errorf("database name mismatch: expected %q, got %q", *expectedDatabaseName, actualDatabaseName)
	}
	var migration struct {
		Version uint
		Dirty   bool
	}
	if err := database.Table("schema_migrations").Take(&migration).Error; err != nil {
		return err
	}
	if migration.Dirty || migration.Version < 456 {
		return errors.New("catalog import requires clean migration version 456 or later")
	}
	var eligibleAdministrators int64
	if err := database.Table("users").Where("id = ? AND role = 'admin' AND status = 'active' AND deleted_at IS NULL", *reviewerUserID).Count(&eligibleAdministrators).Error; err != nil {
		return err
	}
	if eligibleAdministrators != 1 {
		return errors.New("source import actor must be an existing active administrator")
	}
	var createdCodes, preservedCodes []string
	err = database.Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(4561202)").Error; err != nil {
			return err
		}
		var importError error
		createdCodes, preservedCodes, importError = importVerifiedCommonBicycleAxleInterfaceStandards(transaction, verifiedCommonBicycleAxleInterfaceStandardSourceCatalog(), *reviewerUserID, *applyImport)
		return importError
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]interface{}{
		"catalog_version": verifiedCommonBicycleAxleCatalogVersion, "database": actualDatabaseName,
		"applied": *applyImport, "new_standard_codes": createdCodes, "preserved_standard_codes": preservedCodes,
	})
}

// The caller owns the transaction: conflicts and any failed review/activation roll
// back the entire import. Existing lifecycle decisions are never changed on rerun.
func importVerifiedCommonBicycleAxleInterfaceStandards(database *gorm.DB, seeds []verifiedCommonBicycleAxleInterfaceStandardSeed, actorUserID uint, applyImport bool) ([]string, []string, error) {
	if actorUserID == 0 {
		return nil, nil, errors.New("an accountable source import actor is required")
	}
	catalogService := service.NewBicycleAxleInterfaceStandardService(repository.NewBicycleAxleInterfaceStandardRepository(database))
	createdCodes, preservedCodes := []string{}, []string{}
	for _, seed := range seeds {
		validatedStandard := axleinterfacecatalog.BicycleAxleInterfaceStandard{
			StandardCode: seed.Standard.StandardCode, DisplayName: seed.Standard.DisplayName,
			Position: seed.Standard.Position, AxleType: seed.Standard.AxleType,
			HubOverLocknutDimensionMM:  seed.Standard.HubOverLocknutDimensionMM,
			DropoutInterfaceDiameterMM: seed.Standard.DropoutInterfaceDiameterMM,
			InterfaceVariant:           seed.Standard.InterfaceVariant, LifecycleStatus: axleinterfacecatalog.LifecycleStatusDraft,
		}
		if err := validatedStandard.Validate(); err != nil {
			return nil, nil, err
		}
		if seed.Standard.DropoutInterfaceDiameterMM == nil || len(seed.Sources) == 0 || seed.Evidence == "" {
			return nil, nil, fmt.Errorf("standard %s requires explicit interface dimensions and source evidence", seed.Standard.StandardCode)
		}
		for _, sourceInput := range seed.Sources {
			source := axleinterfacecatalog.BicycleAxleInterfaceSource{
				SourceType: sourceInput.SourceType, PublisherName: sourceInput.PublisherName,
				DocumentTitle: sourceInput.DocumentTitle, SourceURL: sourceInput.SourceURL,
				ReviewStatus: axleinterfacecatalog.SourceReviewStatusSubmitted,
			}
			if err := source.Validate(); err != nil {
				return nil, nil, err
			}
		}
		var existing axleinterfacecatalog.BicycleAxleInterfaceStandard
		err := database.Where("standard_code = ?", seed.Standard.StandardCode).Take(&existing).Error
		if err == nil {
			if existing.Position != seed.Standard.Position || existing.AxleType != seed.Standard.AxleType || existing.HubOverLocknutDimensionMM != seed.Standard.HubOverLocknutDimensionMM || existing.DropoutInterfaceDiameterMM == nil || *existing.DropoutInterfaceDiameterMM != *seed.Standard.DropoutInterfaceDiameterMM || existing.InterfaceVariant != seed.Standard.InterfaceVariant {
				return nil, nil, fmt.Errorf("standard %s already exists with different physical facts; refusing to overwrite", seed.Standard.StandardCode)
			}
			preservedCodes = append(preservedCodes, existing.StandardCode)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, err
		}
		createdCodes = append(createdCodes, seed.Standard.StandardCode)
		if !applyImport {
			continue
		}
		standard, err := catalogService.Create(seed.Standard)
		if err != nil {
			return nil, nil, err
		}
		for _, sourceInput := range seed.Sources {
			standard, err = catalogService.AddSource(standard.ID, sourceInput)
			if err != nil {
				return nil, nil, err
			}
		}
		// Each evidence record is part of this explicitly documented source bundle.
		// Review notes identify automated verification, not a claimed human review.
		for _, source := range standard.Sources {
			_, err = catalogService.ReviewSource(standard.ID, source.ID, service.BicycleAxleInterfaceSourceReviewInput{
				ReviewStatus:   axleinterfacecatalog.SourceReviewStatusVerified,
				ReviewedFields: []string{"position", "axle_type", "hub_over_locknut_dimension_mm", "dropout_interface_diameter_mm", "interface_variant"},
				ReviewerUserID: actorUserID,
				ReviewNotes:    "Codex inspected the manufacturer source bundle on " + verifiedCommonBicycleAxleCatalogVersion + "; automated import authorized by the local DEV administrator. Evidence bundle: " + seed.Evidence,
			})
			if err != nil {
				return nil, nil, err
			}
		}
		_, err = catalogService.UpdateLifecycleStatus(standard.ID, service.BicycleAxleInterfaceStandardLifecycleInput{
			LifecycleStatus: axleinterfacecatalog.LifecycleStatusActive, ChangedByUserID: actorUserID,
			Reason: "Authorized manufacturer-source catalog import " + verifiedCommonBicycleAxleCatalogVersion + "; common interfaces available for product dropdown selection.",
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return createdCodes, preservedCodes, nil
}

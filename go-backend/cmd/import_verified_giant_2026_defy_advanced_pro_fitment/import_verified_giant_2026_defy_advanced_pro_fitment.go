package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/repository"
	"commerce-platform/internal/service"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const giantDefyAdvancedPro2026OfficialSourceURL = "https://www.giant-bicycles.com/tw/defy-advanced-pro-0"

func main() {
	if err := runVerifiedGiant2026DefyAdvancedProFitmentImport(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedGiant2026DefyAdvancedProFitmentImport() error {
	applyImport := flag.Bool("apply", false, "Write the verified fitment records; default only validates the target")
	reviewerUserID := flag.Uint("reviewer-user-id", 0, "Existing active administrator accountable for the source review")
	expectedDatabaseName := flag.String("expected-database-name", "", "Required PostgreSQL database name")
	databaseURL := flag.String("database-url", os.Getenv("FITMENT_CATALOG_IMPORT_DATABASE_URL"), "PostgreSQL URL; defaults to FITMENT_CATALOG_IMPORT_DATABASE_URL")
	flag.Parse()
	if *reviewerUserID == 0 || *expectedDatabaseName == "" || *databaseURL == "" {
		return errors.New("--reviewer-user-id, --expected-database-name and FITMENT_CATALOG_IMPORT_DATABASE_URL/--database-url are required")
	}
	database, err := gorm.Open(postgres.Open(*databaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("connect to fitment catalog database: %w", err)
	}
	sqlDatabase, err := database.DB()
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := sqlDatabase.Close(); closeErr != nil {
			log.Printf("close fitment catalog database: %v", closeErr)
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
	if migration.Dirty || migration.Version < 460 {
		return errors.New("fitment import requires clean migration version 460 or later")
	}
	var administratorCount int64
	if err := database.Table("users").Where("id = ? AND role = 'admin' AND status = 'active' AND deleted_at IS NULL", *reviewerUserID).Count(&administratorCount).Error; err != nil {
		return err
	}
	if administratorCount != 1 {
		return errors.New("source reviewer must be an existing active administrator")
	}
	return database.Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(46020261204)").Error; err != nil {
			return err
		}
		standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(transaction)
		rearStandard, err := findGiantStandardByCode(standardRepository, "rear_ta_12x142")
		if err != nil {
			return err
		}
		frontStandard, err := findGiantStandardByCode(standardRepository, "front_ta_12x100")
		if err != nil {
			return err
		}
		if rearStandard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive || frontStandard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
			return errors.New("required front/rear axle standards must be active before fitment import")
		}
		frameRepository := repository.NewFrameFitmentEntryRepository(transaction)
		forkRepository := repository.NewForkFitmentEntryRepository(transaction)
		frameRelations := repository.NewFitmentFrameAxleInterfaceStandardRepository(transaction)
		forkRelations := repository.NewFitmentForkAxleInterfaceStandardRepository(transaction)
		evidenceRepository := repository.NewFitmentAxleInterfaceStandardEvidenceRepository(transaction)
		if !*applyImport {
			log.Printf("validated seeds: Giant Defy Advanced Pro 0 frame -> %s; fork -> %s", rearStandard.StandardCode, frontStandard.StandardCode)
			return nil
		}
		frameService := service.NewFrameFitmentEntryService(frameRepository, standardRepository, frameRelations)
		forkService := service.NewForkFitmentEntryService(forkRepository, standardRepository, forkRelations)
		frame, err := frameService.Create(service.FrameFitmentEntryInput{
			BrandName: "Giant", ModelName: "Defy Advanced Pro 0", SeriesName: "Defy", GenerationName: "Advanced Pro",
			YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: giantYearPointer(), MarketCode: "TW",
			AxleInterfaceStandardIDs: []uint{rearStandard.ID},
		})
		if err != nil {
			return err
		}
		fork, err := forkService.Create(service.ForkFitmentEntryInput{
			BrandName: "Giant", ModelName: "Defy Advanced Pro 0", SeriesName: "Defy", GenerationName: "Advanced Pro",
			YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: giantYearPointer(), MarketCode: "TW",
			AxleInterfaceStandardIDs: []uint{frontStandard.ID},
		})
		if err != nil {
			return err
		}
		frameEvidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(frameService, nil, frameRelations, nil, evidenceRepository)
		frameRelation, err := frameRelations.FindRelationByStandardID(frame.ID, rearStandard.ID)
		if err != nil {
			return err
		}
		frameEvidence, err := frameEvidenceService.CreateFrameEvidence(frame.ID, frameRelation.ID, *reviewerUserID, giantSourceEvidenceInput("Frame", "Advanced-grade Composite, 12x142mm thru-axle, disc"))
		if err != nil {
			return err
		}
		if _, err := frameEvidenceService.ReviewFrameEvidence(frame.ID, frameEvidence.ID, *reviewerUserID, giantVerifiedReviewInput()); err != nil {
			return err
		}
		if _, err := frameService.UpdateStatus(frame.ID, true); err != nil {
			return err
		}
		forkEvidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(nil, forkService, nil, forkRelations, evidenceRepository)
		forkRelation, err := forkRelations.FindRelationByStandardID(fork.ID, frontStandard.ID)
		if err != nil {
			return err
		}
		forkEvidence, err := forkEvidenceService.CreateForkEvidence(fork.ID, forkRelation.ID, *reviewerUserID, giantSourceEvidenceInput("Fork", "Advanced SL-grade Composite, full-composite OverDrive Aero steerer, 12x100mm thru-axle, disc"))
		if err != nil {
			return err
		}
		if _, err := forkEvidenceService.ReviewForkEvidence(fork.ID, forkEvidence.ID, *reviewerUserID, giantVerifiedReviewInput()); err != nil {
			return err
		}
		_, err = forkService.UpdateStatus(fork.ID, true)
		return err
	})
}

func findGiantStandardByCode(standardRepository *repository.BicycleAxleInterfaceStandardRepository, code string) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	standards, _, err := standardRepository.List(1, 100, repository.BicycleAxleInterfaceStandardFilter{Search: code})
	if err != nil {
		return nil, err
	}
	for index := range standards {
		if standards[index].StandardCode == code {
			return &standards[index], nil
		}
	}
	return nil, fmt.Errorf("required axle standard %q was not found", code)
}

func giantSourceEvidenceInput(component, specification string) service.FitmentSourceEvidenceInput {
	return service.FitmentSourceEvidenceInput{
		SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerProductPage,
		PublisherName:      "Giant Bicycles",
		DocumentTitle:      "Defy Advanced Pro 0 (2026) official specifications",
		SourceURL:          giantDefyAdvancedPro2026OfficialSourceURL,
		SourceVersion:      "Official page inspected 2026-12-03",
		ApplicabilityScope: fmt.Sprintf("Official 2026 TW product page; listed sizes XS, S, M and M/L. %s specification: %s.", component, specification),
	}
}

func giantVerifiedReviewInput() service.FitmentEvidenceReviewInput {
	return service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    "Official Giant 2026 product page inspected; listed size range and component axle specification match this fitment claim.",
	}
}

func giantYearPointer() *int {
	year := 2026
	return &year
}

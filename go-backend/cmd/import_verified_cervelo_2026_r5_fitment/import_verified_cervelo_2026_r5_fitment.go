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

const cerveloR52026TechnicalGuideURL = "https://www.cervelo.com/cdn/shop/files/R5_SN_166_Technical_Guide.pdf?v=9686319747390122522"

func main() {
	if err := runVerifiedCervelo2026R5FitmentImport(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedCervelo2026R5FitmentImport() error {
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
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(46020261206)").Error; err != nil {
			return err
		}
		standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(transaction)
		rearStandard, err := findCerveloStandardByCode(standardRepository, "rear_ta_12x142")
		if err != nil {
			return err
		}
		frontStandard, err := findCerveloStandardByCode(standardRepository, "front_ta_12x100")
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
			log.Printf("validated seeds: Cervelo R5 (2026, US) frame -> %s; fork -> %s", rearStandard.StandardCode, frontStandard.StandardCode)
			return nil
		}
		frameService := service.NewFrameFitmentEntryService(frameRepository, standardRepository, frameRelations)
		forkService := service.NewForkFitmentEntryService(forkRepository, standardRepository, forkRelations)
		frame, err := frameService.Create(service.FrameFitmentEntryInput{
			BrandName: "Cervélo", ModelName: "R5", SeriesName: "R5", GenerationName: "SN166 / FM166",
			YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: cerveloR52026YearPointer(), MarketCode: "US",
			AxleInterfaceStandardIDs: []uint{rearStandard.ID},
		})
		if err != nil {
			return err
		}
		fork, err := forkService.Create(service.ForkFitmentEntryInput{
			BrandName: "Cervélo", ModelName: "R5", SeriesName: "R5", GenerationName: "SN166 / FM166",
			YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: cerveloR52026YearPointer(), MarketCode: "US",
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
		frameEvidence, err := frameEvidenceService.CreateFrameEvidence(frame.ID, frameRelation.ID, *reviewerUserID, cerveloR52026SourceEvidenceInput(
			"Frame", "Rear Thru-Axle Dimensions: 169 mm length, M12 x 1, 142 x 12 spacing, 13 mm thread length; rear brake mount type: flat mount disc",
		))
		if err != nil {
			return err
		}
		if _, err := frameEvidenceService.ReviewFrameEvidence(frame.ID, frameEvidence.ID, *reviewerUserID, cerveloR52026VerifiedReviewInput()); err != nil {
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
		forkEvidence, err := forkEvidenceService.CreateForkEvidence(fork.ID, forkRelation.ID, *reviewerUserID, cerveloR52026SourceEvidenceInput(
			"Fork", "Front Thru-Axle Dimensions: 122 mm length, M12 x 1.5, 100 x 12 spacing, 9.5 mm thread length; front brake mount type: direct mount disc for flat mount caliper",
		))
		if err != nil {
			return err
		}
		if _, err := forkEvidenceService.ReviewForkEvidence(fork.ID, forkEvidence.ID, *reviewerUserID, cerveloR52026VerifiedReviewInput()); err != nil {
			return err
		}
		_, err = forkService.UpdateStatus(fork.ID, true)
		return err
	})
}

func findCerveloStandardByCode(standardRepository *repository.BicycleAxleInterfaceStandardRepository, code string) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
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

func cerveloR52026SourceEvidenceInput(component, specification string) service.FitmentSourceEvidenceInput {
	return service.FitmentSourceEvidenceInput{
		SourceType:         fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
		PublisherName:      "Cervélo",
		DocumentTitle:      "R5 SN 166 Technical Guide (2026 R5)",
		SourceURL:          cerveloR52026TechnicalGuideURL,
		DocumentIdentifier: "R5_SN_166_Technical_Guide.pdf",
		PageReference:      "Technical Guide pp. 2-3",
		SourceVersion:      "Technical Guide dated 2025-08-12, inspected 2026-12-04",
		ApplicabilityScope: fmt.Sprintf("Official Cervélo R5 2026 product support lists frame sizes 48, 51, 54, 56, 58 and 61; Technical Guide identifies frame code FM166 and serial number code SN166. %s specification: %s.", component, specification),
	}
}

func cerveloR52026VerifiedReviewInput() service.FitmentEvidenceReviewInput {
	return service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    "Official Cervélo R5 SN166 Technical Guide inspected; frame code, 2026 model scope, US market context and component axle specification match this fitment claim.",
	}
}

func cerveloR52026YearPointer() *int {
	year := 2026
	return &year
}

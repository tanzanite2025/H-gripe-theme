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

const (
	trekMadoneSLRGen8OfficialProductPageURL = "https://www.trekbikes.com/us/en_US/bikes/road-bikes/performance-road-bikes/madone/f/F213/madone-slr-9-axs-gen-8/46151/"
	trekOfficialManualsIndexURL             = "https://www.trekbikes.com/us/en_US/manuals/"
	trekMadoneSLRGen8ServiceManualFile      = "TK_MadoneSL-SLR_Gen8_MY25_ServiceManual_EN-US_Rev12_Dec2025.pdf"
	trekMadoneSLRGen8ProductCode            = "46151"
	trekMadoneSLRGen8FirstModelYear         = 2025
	trekMadoneSLRGen8LastModelYear          = 2027
)

type verifiedTrekMadoneSLRGen8YearRangeFitmentSeed struct {
	EntryType          string
	StandardCode       string
	ManualScope        string
	ProductListingName string
}

func main() {
	if err := runVerifiedTrekMadoneSLRGen8YearRangeFitmentImport(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedTrekMadoneSLRGen8YearRangeFitmentImport() error {
	applyImport := flag.Bool("apply", false, "Write verified Trek Madone Gen 8 frame and fork fitments; default validates and previews")
	reviewerUserID := flag.Uint("reviewer-user-id", 0, "Existing active administrator accountable for source review")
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
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(46020261207)").Error; err != nil {
			return err
		}
		var existingFrames, existingForks int64
		if err := transaction.Model(&fitmentcatalogdomain.FrameFitmentEntry{}).
			Where("brand_name = ? AND model_name = ? AND series_name = ? AND generation_name = ? AND year_mode = ? AND year_from = ? AND year_to = ? AND market_code = ?",
				"Trek", "Madone SLR 9 AXS Gen 8", "Madone", "SLR Gen 8", fitmentcatalogdomain.YearModeRange,
				trekMadoneSLRGen8FirstModelYear, trekMadoneSLRGen8LastModelYear, "US").Count(&existingFrames).Error; err != nil {
			return err
		}
		if err := transaction.Model(&fitmentcatalogdomain.ForkFitmentEntry{}).
			Where("brand_name = ? AND model_name = ? AND series_name = ? AND generation_name = ? AND year_mode = ? AND year_from = ? AND year_to = ? AND market_code = ?",
				"Trek", "Madone SLR 9 AXS Gen 8", "Madone", "SLR Gen 8", fitmentcatalogdomain.YearModeRange,
				trekMadoneSLRGen8FirstModelYear, trekMadoneSLRGen8LastModelYear, "US").Count(&existingForks).Error; err != nil {
			return err
		}
		if existingFrames > 0 || existingForks > 0 {
			return fmt.Errorf("trek Madone SLR 9 AXS Gen 8 fitment already exists (frames=%d, forks=%d); refusing duplicate or partial import", existingFrames, existingForks)
		}

		standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(transaction)
		rearStandard, err := findTrekMadoneSLRGen8ActiveAxleStandard(standardRepository, "rear_ta_12x142")
		if err != nil {
			return err
		}
		frontStandard, err := findTrekMadoneSLRGen8ActiveAxleStandard(standardRepository, "front_ta_12x100")
		if err != nil {
			return err
		}

		seeds := verifiedTrekMadoneSLRGen8YearRangeFitmentSeeds()
		if !*applyImport {
			for _, seed := range seeds {
				log.Printf("validated seed: Trek %s %s (%d-%d, US) -> %s; sources: official product listing and MY25 Gen 8 service manual",
					seed.EntryType, seed.ProductListingName, trekMadoneSLRGen8FirstModelYear, trekMadoneSLRGen8LastModelYear, seed.StandardCode)
			}
			return nil
		}

		frameRepository := repository.NewFrameFitmentEntryRepository(transaction)
		forkRepository := repository.NewForkFitmentEntryRepository(transaction)
		frameRelations := repository.NewFitmentFrameAxleInterfaceStandardRepository(transaction)
		forkRelations := repository.NewFitmentForkAxleInterfaceStandardRepository(transaction)
		evidenceRepository := repository.NewFitmentAxleInterfaceStandardEvidenceRepository(transaction)
		frameService := service.NewFrameFitmentEntryService(frameRepository, standardRepository, frameRelations)
		forkService := service.NewForkFitmentEntryService(forkRepository, standardRepository, forkRelations)
		for _, seed := range seeds {
			if seed.EntryType == "frame" {
				if err := createAndVerifyTrekMadoneSLRGen8FrameFitment(seed, *reviewerUserID, frameService, frameRelations, evidenceRepository, rearStandard.ID); err != nil {
					return err
				}
				continue
			}
			if err := createAndVerifyTrekMadoneSLRGen8ForkFitment(seed, *reviewerUserID, forkService, forkRelations, evidenceRepository, frontStandard.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func verifiedTrekMadoneSLRGen8YearRangeFitmentSeeds() []verifiedTrekMadoneSLRGen8YearRangeFitmentSeed {
	return []verifiedTrekMadoneSLRGen8YearRangeFitmentSeed{
		{
			EntryType: "frame", ProductListingName: "Madone SLR 9 AXS Gen 8", StandardCode: "rear_ta_12x142",
			ManualScope: "The Madone SL/SLR Gen 8 manual lists rear Hub OLD 142 mm on printed page 30 (PDF page 31), and identifies the rear axle as M12 x 166 mm on printed page 26 (PDF page 27).",
		},
		{
			EntryType: "fork", ProductListingName: "Madone SLR 9 AXS Gen 8", StandardCode: "front_ta_12x100",
			ManualScope: "The Madone SL/SLR Gen 8 manual lists front Hub OLD 100 mm on printed page 30 (PDF page 31), and identifies the front axle as M12 x 119.5 mm on printed page 26 (PDF page 27).",
		},
	}
}

func findTrekMadoneSLRGen8ActiveAxleStandard(standardRepository *repository.BicycleAxleInterfaceStandardRepository, code string) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	standards, _, err := standardRepository.List(1, 100, repository.BicycleAxleInterfaceStandardFilter{Search: code})
	if err != nil {
		return nil, err
	}
	for index := range standards {
		if standards[index].StandardCode == code {
			if standards[index].LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
				return nil, fmt.Errorf("required Trek axle standard %q is not active", code)
			}
			return &standards[index], nil
		}
	}
	return nil, fmt.Errorf("required Trek axle standard %q was not found", code)
}

func createAndVerifyTrekMadoneSLRGen8FrameFitment(
	seed verifiedTrekMadoneSLRGen8YearRangeFitmentSeed,
	reviewerUserID uint,
	frameService *service.FrameFitmentEntryService,
	frameRelations *repository.FitmentFrameAxleInterfaceStandardRepository,
	evidenceRepository *repository.FitmentAxleInterfaceStandardEvidenceRepository,
	standardID uint,
) error {
	frameEntry, err := frameService.Create(service.FrameFitmentEntryInput{
		BrandName: "Trek", ModelName: "Madone SLR 9 AXS Gen 8", SeriesName: "Madone", GenerationName: "SLR Gen 8",
		YearMode: fitmentcatalogdomain.YearModeRange, YearFrom: trekMadoneSLRGen8FirstYearPointer(), YearTo: trekMadoneSLRGen8LastYearPointer(),
		MarketCode: "US", AxleInterfaceStandardIDs: []uint{standardID},
	})
	if err != nil {
		return err
	}
	relation, err := frameRelations.FindRelationByStandardID(frameEntry.ID, standardID)
	if err != nil {
		return err
	}
	evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(frameService, nil, frameRelations, nil, evidenceRepository)
	for _, sourceInput := range trekMadoneSLRGen8EvidenceInputs(seed) {
		evidence, err := evidenceService.CreateFrameEvidence(frameEntry.ID, relation.ID, reviewerUserID, sourceInput)
		if err != nil {
			return err
		}
		if _, err := evidenceService.ReviewFrameEvidence(frameEntry.ID, evidence.ID, reviewerUserID, verifiedTrekMadoneSLRGen8EvidenceReviewInput()); err != nil {
			return err
		}
	}
	if _, err := frameService.UpdateStatus(frameEntry.ID, true); err != nil {
		return err
	}
	log.Printf("created and verified Trek frame fitment %d for %s", frameEntry.ID, seed.StandardCode)
	return nil
}

func createAndVerifyTrekMadoneSLRGen8ForkFitment(
	seed verifiedTrekMadoneSLRGen8YearRangeFitmentSeed,
	reviewerUserID uint,
	forkService *service.ForkFitmentEntryService,
	forkRelations *repository.FitmentForkAxleInterfaceStandardRepository,
	evidenceRepository *repository.FitmentAxleInterfaceStandardEvidenceRepository,
	standardID uint,
) error {
	forkEntry, err := forkService.Create(service.ForkFitmentEntryInput{
		BrandName: "Trek", ModelName: "Madone SLR 9 AXS Gen 8", SeriesName: "Madone", GenerationName: "SLR Gen 8",
		YearMode: fitmentcatalogdomain.YearModeRange, YearFrom: trekMadoneSLRGen8FirstYearPointer(), YearTo: trekMadoneSLRGen8LastYearPointer(),
		MarketCode: "US", AxleInterfaceStandardIDs: []uint{standardID},
	})
	if err != nil {
		return err
	}
	relation, err := forkRelations.FindRelationByStandardID(forkEntry.ID, standardID)
	if err != nil {
		return err
	}
	evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(nil, forkService, nil, forkRelations, evidenceRepository)
	for _, sourceInput := range trekMadoneSLRGen8EvidenceInputs(seed) {
		evidence, err := evidenceService.CreateForkEvidence(forkEntry.ID, relation.ID, reviewerUserID, sourceInput)
		if err != nil {
			return err
		}
		if _, err := evidenceService.ReviewForkEvidence(forkEntry.ID, evidence.ID, reviewerUserID, verifiedTrekMadoneSLRGen8EvidenceReviewInput()); err != nil {
			return err
		}
	}
	if _, err := forkService.UpdateStatus(forkEntry.ID, true); err != nil {
		return err
	}
	log.Printf("created and verified Trek fork fitment %d for %s", forkEntry.ID, seed.StandardCode)
	return nil
}

func trekMadoneSLRGen8EvidenceInputs(seed verifiedTrekMadoneSLRGen8YearRangeFitmentSeed) []service.FitmentSourceEvidenceInput {
	return []service.FitmentSourceEvidenceInput{
		{
			SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerProductPage,
			PublisherName: "Trek Bicycle Corporation", DocumentTitle: fmt.Sprintf("Madone SLR 9 AXS Gen 8 US product listing, code %s", trekMadoneSLRGen8ProductCode),
			SourceURL:          trekMadoneSLRGen8OfficialProductPageURL,
			SourceVersion:      "Official Trek US product listing; modelYearRange 2025-2027; inspected 2026-12-04",
			ApplicabilityScope: fmt.Sprintf("Official Trek US product card code %s names Madone SLR 9 AXS Gen 8, reports modelYearRange 2025-2027, and lists sizes XS, S, M, ML, L and XL. The current product code and year range identify this entry; the Gen 8 service manual supplies component axle facts. Component claim: %s uses %s.", trekMadoneSLRGen8ProductCode, seed.EntryType, seed.StandardCode),
		},
		{
			SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
			PublisherName: "Trek Bicycle Corporation", DocumentTitle: "Service manual - Madone Gen 8",
			SourceURL: trekOfficialManualsIndexURL, DocumentIdentifier: trekMadoneSLRGen8ServiceManualFile,
			PageReference:      "Printed pp. 26, 30 (PDF pp. 27, 31)",
			SourceVersion:      "MY25 Service Manual, Rev. 12, Dec 2025; inspected 2026-12-04",
			ApplicabilityScope: "Trek's service manual identifies Madone SL/SLR Gen 8. Its specifications table gives front Hub OLD 100 mm and rear Hub OLD 142 mm; its axle parts list identifies front M12 x 119.5 mm and rear M12 x 166 mm. " + seed.ManualScope,
		},
	}
}

func verifiedTrekMadoneSLRGen8EvidenceReviewInput() service.FitmentEvidenceReviewInput {
	return service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    fmt.Sprintf("Inspected the official Trek US product card code %s and the Trek Madone Gen 8 MY25 Service Manual Rev. 12. The product card establishes the 2025-2027 US model range and size list; the manual identifies the Gen 8 model's all-size axle specification. The matching shared axle interface standard is attached only to its corresponding frame or fork record.", trekMadoneSLRGen8ProductCode),
	}
}

func trekMadoneSLRGen8FirstYearPointer() *int {
	year := trekMadoneSLRGen8FirstModelYear
	return &year
}

func trekMadoneSLRGen8LastYearPointer() *int {
	year := trekMadoneSLRGen8LastModelYear
	return &year
}

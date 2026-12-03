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

const specializedRoubaixFramesetOfficialSourceURL = "https://www.specialized.com/us/en/s-works-roubaix-sl8-frameset-fact-12r-carbon/p/216947"

type specializedRoubaixFitmentSeed struct {
	EntryType          string
	BrandName          string
	ModelName          string
	SeriesName         string
	GenerationName     string
	StandardCode       string
	ApplicabilityScope string
}

func main() {
	if err := runVerifiedSpecialized2026RoadDiscFitmentImport(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedSpecialized2026RoadDiscFitmentImport() error {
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
	seeds := []specializedRoubaixFitmentSeed{
		{
			EntryType: "frame", BrandName: "Specialized", ModelName: "S-Works Roubaix SL8 Frameset",
			SeriesName: "Roubaix", GenerationName: "SL8", StandardCode: "rear_ta_12x142",
			ApplicabilityScope: "Official 2026 US frameset page: Frameset / Frame lists FACT 12R, Rider First Engineered, threaded BB, 12x142mm thru-axle and flat-mount disc.",
		},
		{
			EntryType: "fork", BrandName: "Specialized", ModelName: "S-Works Roubaix SL8 Frameset",
			SeriesName: "Roubaix", GenerationName: "SL8", StandardCode: "front_ta_12x100",
			ApplicabilityScope: "Official 2026 US frameset page: Suspension / Fork lists Future Shock 3.3, FACT Carbon 12x100mm thru-axle and flat-mount disc.",
		},
	}
	return database.Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(46020261203)").Error; err != nil {
			return err
		}
		standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(transaction)
		standard, err := findStandardByCode(standardRepository, "rear_ta_12x142")
		if err != nil {
			return err
		}
		frontStandard, err := findStandardByCode(standardRepository, "front_ta_12x100")
		if err != nil {
			return err
		}
		if standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive || frontStandard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
			return errors.New("required front/rear axle standards must be active before fitment import")
		}
		frameRepository := repository.NewFrameFitmentEntryRepository(transaction)
		forkRepository := repository.NewForkFitmentEntryRepository(transaction)
		frameRelations := repository.NewFitmentFrameAxleInterfaceStandardRepository(transaction)
		forkRelations := repository.NewFitmentForkAxleInterfaceStandardRepository(transaction)
		evidenceRepository := repository.NewFitmentAxleInterfaceStandardEvidenceRepository(transaction)
		standardIDs := map[string]uint{"rear_ta_12x142": standard.ID, "front_ta_12x100": frontStandard.ID}
		for _, seed := range seeds {
			if !*applyImport {
				log.Printf("validated seed: %s %s %s -> %s", seed.EntryType, seed.BrandName, seed.ModelName, seed.StandardCode)
				continue
			}
			standardID := standardIDs[seed.StandardCode]
			if seed.EntryType == "frame" {
				frameService := service.NewFrameFitmentEntryService(frameRepository, standardRepository, frameRelations)
				entry, err := frameService.Create(service.FrameFitmentEntryInput{
					BrandName: seed.BrandName, ModelName: seed.ModelName, SeriesName: seed.SeriesName, GenerationName: seed.GenerationName,
					YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: intPointer(2026), MarketCode: "US",
					AxleInterfaceStandardIDs: []uint{standardID},
				})
				if err != nil {
					return err
				}
				evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(frameService, nil, frameRelations, nil, evidenceRepository)
				relation, err := frameRelations.FindRelationByStandardID(entry.ID, standardID)
				if err != nil {
					return err
				}
				source, err := evidenceService.CreateFrameEvidence(entry.ID, relation.ID, *reviewerUserID, service.FitmentSourceEvidenceInput{
					SourceType: fitmentcatalogdomain.EvidenceSourceManufacturerProductPage, PublisherName: "Specialized",
					DocumentTitle: "S-Works Roubaix SL8 Frameset - FACT 12R Carbon (2026)", SourceURL: specializedRoubaixFramesetOfficialSourceURL,
					SourceVersion: "Official page inspected 2026-12-03", ApplicabilityScope: seed.ApplicabilityScope,
				})
				if err != nil {
					return err
				}
				if _, err := evidenceService.ReviewFrameEvidence(entry.ID, source.ID, *reviewerUserID, verifiedReviewInput()); err != nil {
					return err
				}
				if _, err := frameService.UpdateStatus(entry.ID, true); err != nil {
					return err
				}
				continue
			}
			forkService := service.NewForkFitmentEntryService(forkRepository, standardRepository, forkRelations)
			entry, err := forkService.Create(service.ForkFitmentEntryInput{
				BrandName: seed.BrandName, ModelName: seed.ModelName, SeriesName: seed.SeriesName, GenerationName: seed.GenerationName,
				YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: intPointer(2026), MarketCode: "US",
				AxleInterfaceStandardIDs: []uint{standardID},
			})
			if err != nil {
				return err
			}
			evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(nil, forkService, nil, forkRelations, evidenceRepository)
			relation, err := forkRelations.FindRelationByStandardID(entry.ID, standardID)
			if err != nil {
				return err
			}
			source, err := evidenceService.CreateForkEvidence(entry.ID, relation.ID, *reviewerUserID, service.FitmentSourceEvidenceInput{
				SourceType: fitmentcatalogdomain.EvidenceSourceManufacturerProductPage, PublisherName: "Specialized",
				DocumentTitle: "S-Works Roubaix SL8 Frameset - FACT 12R Carbon (2026)", SourceURL: specializedRoubaixFramesetOfficialSourceURL,
				SourceVersion: "Official page inspected 2026-12-03", ApplicabilityScope: seed.ApplicabilityScope,
			})
			if err != nil {
				return err
			}
			if _, err := evidenceService.ReviewForkEvidence(entry.ID, source.ID, *reviewerUserID, verifiedReviewInput()); err != nil {
				return err
			}
			if _, err := forkService.UpdateStatus(entry.ID, true); err != nil {
				return err
			}
		}
		return nil
	})
}

func findStandardByCode(standardRepository *repository.BicycleAxleInterfaceStandardRepository, code string) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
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

func verifiedReviewInput() service.FitmentEvidenceReviewInput {
	return service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: fitmentcatalogdomain.RequiredEvidenceReviewedFields,
		ReviewNotes:    "Official 2026 Specialized product page inspected; frame/fork axle fields match the submitted applicability scope.",
	}
}

func intPointer(value int) *int {
	return &value
}

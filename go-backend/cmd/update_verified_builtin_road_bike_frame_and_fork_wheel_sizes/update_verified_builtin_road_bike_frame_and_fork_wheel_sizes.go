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
	giantDefyAdvancedPro2026OfficialWheelSourceURL = "https://www.giant-bicycles.com/tw/defy-advanced-pro-0"
	trekMadoneGen8OfficialManualsIndexURL          = "https://www.trekbikes.com/us/en_US/manuals/"
	trekMadoneGen8ServiceManualFile                = "TK_MadoneSL-SLR_Gen8_MY25_ServiceManual_EN-US_Rev12_Dec2025.pdf"
)

type verifiedBuiltinRoadBikeWheelSizeSeed struct {
	BrandName      string
	ModelName      string
	SeriesName     string
	GenerationName string
	YearMode       fitmentcatalogdomain.YearMode
	YearFrom       *int
	YearTo         *int
	MarketCode     string
	WheelSize      string
	FrameStandard  string
	ForkStandard   string
	FrameSource    service.FitmentSourceEvidenceInput
	ForkSource     service.FitmentSourceEvidenceInput
	ReviewNotes    string
}

func main() {
	if err := runVerifiedBuiltinRoadBikeWheelSizeUpdate(); err != nil {
		log.Fatal(err)
	}
}

func runVerifiedBuiltinRoadBikeWheelSizeUpdate() error {
	applyUpdate := flag.Bool("apply", false, "Write the reviewed frame and fork wheel-size facts; default validates and previews")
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
	if migration.Dirty || migration.Version < 463 {
		return errors.New("wheel-size fitment update requires clean migration version 463 or later")
	}
	var administratorCount int64
	if err := database.Table("users").Where("id = ? AND role = 'admin' AND status = 'active' AND deleted_at IS NULL", *reviewerUserID).Count(&administratorCount).Error; err != nil {
		return err
	}
	if administratorCount != 1 {
		return errors.New("wheel-size source reviewer must be an existing active administrator")
	}

	return database.Transaction(func(transaction *gorm.DB) error {
		if err := transaction.Exec("SELECT pg_advisory_xact_lock(46320261204)").Error; err != nil {
			return err
		}
		standardRepository := repository.NewBicycleAxleInterfaceStandardRepository(transaction)
		frameRepository := repository.NewFrameFitmentEntryRepository(transaction)
		forkRepository := repository.NewForkFitmentEntryRepository(transaction)
		frameRelations := repository.NewFitmentFrameAxleInterfaceStandardRepository(transaction)
		forkRelations := repository.NewFitmentForkAxleInterfaceStandardRepository(transaction)
		evidenceRepository := repository.NewFitmentAxleInterfaceStandardEvidenceRepository(transaction)
		frameService := service.NewFrameFitmentEntryService(frameRepository, standardRepository, frameRelations)
		forkService := service.NewForkFitmentEntryService(forkRepository, standardRepository, forkRelations)
		evidenceService := service.NewFitmentAxleInterfaceStandardEvidenceService(
			frameService, forkService, frameRelations, forkRelations, evidenceRepository,
		)

		seeds := verifiedBuiltinRoadBikeWheelSizeSeeds()
		for _, seed := range seeds {
			frame, err := findExistingBuiltinRoadBikeFrame(transaction, frameService, seed)
			if err != nil {
				return err
			}
			fork, err := findExistingBuiltinRoadBikeFork(transaction, forkService, seed)
			if err != nil {
				return err
			}
			if err := validateBuiltinRoadBikeWheelSizeTarget(frame, fork, seed); err != nil {
				return err
			}
			if frame.WheelSize == seed.WheelSize && fork.WheelSize == seed.WheelSize {
				frameHasCurrentEvidence, err := frameService.HasCurrentVerifiedEvidence(frame.ID)
				if err != nil {
					return err
				}
				forkHasCurrentEvidence, err := forkService.HasCurrentVerifiedEvidence(fork.ID)
				if err != nil {
					return err
				}
				if !frameHasCurrentEvidence || !forkHasCurrentEvidence {
					return fmt.Errorf("%s %s has wheel-size data without current verified evidence", seed.BrandName, seed.ModelName)
				}
				log.Printf("already verified: %s %s -> frame/fork wheel size %s", seed.BrandName, seed.ModelName, seed.WheelSize)
				continue
			}
			if frame.WheelSize != "" || fork.WheelSize != "" {
				return fmt.Errorf("%s %s has a partial or different wheel-size update; frame=%q fork=%q", seed.BrandName, seed.ModelName, frame.WheelSize, fork.WheelSize)
			}
			if !*applyUpdate {
				log.Printf("validated wheel-size seed: %s %s (%s, %s) -> frame rear %s / fork front %s; source: %s and %s",
					seed.BrandName, seed.ModelName, formatWheelSizeSeedYearRange(seed), seed.MarketCode,
					seed.WheelSize, seed.WheelSize, seed.FrameSource.DocumentTitle, seed.ForkSource.DocumentTitle)
				continue
			}
			if !frame.IsEnabled || !fork.IsEnabled {
				return fmt.Errorf("%s %s frame and fork must both be enabled before wheel-size update", seed.BrandName, seed.ModelName)
			}
			frameHasCurrentEvidence, err := frameService.HasCurrentVerifiedEvidence(frame.ID)
			if err != nil {
				return err
			}
			forkHasCurrentEvidence, err := forkService.HasCurrentVerifiedEvidence(fork.ID)
			if err != nil {
				return err
			}
			if !frameHasCurrentEvidence || !forkHasCurrentEvidence {
				return fmt.Errorf("%s %s has no complete current axle-source evidence before the wheel-size update", seed.BrandName, seed.ModelName)
			}
			if _, err := frameService.UpdateStatus(frame.ID, false); err != nil {
				return err
			}
			if _, err := forkService.UpdateStatus(fork.ID, false); err != nil {
				return err
			}
			frame, err = frameService.Update(frame.ID, frameInputWithWheelSize(frame, seed.WheelSize))
			if err != nil {
				return err
			}
			fork, err = forkService.Update(fork.ID, forkInputWithWheelSize(fork, seed.WheelSize))
			if err != nil {
				return err
			}
			if err := addAndReviewBuiltinFrameWheelSizeEvidence(frame, seed, *reviewerUserID, evidenceService, frameRelations); err != nil {
				return err
			}
			if err := addAndReviewBuiltinForkWheelSizeEvidence(fork, seed, *reviewerUserID, evidenceService, forkRelations); err != nil {
				return err
			}
			if _, err := frameService.UpdateStatus(frame.ID, true); err != nil {
				return err
			}
			if _, err := forkService.UpdateStatus(fork.ID, true); err != nil {
				return err
			}
			log.Printf("verified wheel size %s for %s %s frame=%d fork=%d", seed.WheelSize, seed.BrandName, seed.ModelName, frame.ID, fork.ID)
		}
		if !*applyUpdate {
			return nil
		}
		return nil
	})
}

func verifiedBuiltinRoadBikeWheelSizeSeeds() []verifiedBuiltinRoadBikeWheelSizeSeed {
	giantYear := 2026
	trekFirstYear, trekLastYear := 2025, 2027
	giantSource := func(component, axleSpecification string) service.FitmentSourceEvidenceInput {
		return service.FitmentSourceEvidenceInput{
			SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerProductPage,
			PublisherName: "Giant Bicycles", DocumentTitle: "Defy Advanced Pro 0 (2026) official specifications",
			SourceURL:          giantDefyAdvancedPro2026OfficialWheelSourceURL,
			SourceVersion:      "Official TW product page inspected 2026-12-04",
			ApplicabilityScope: fmt.Sprintf("The official 2026 TW product specifications list CADEX Classics tubeless tires as 700x32c (33.5 mm) and specify %s. This entry records the manufacturer nominal wheel-size label 700C and the %s axle interface.", axleSpecification, component),
		}
	}
	trekSource := func(component, hubOLD, axleSpecification string) service.FitmentSourceEvidenceInput {
		return service.FitmentSourceEvidenceInput{
			SourceType:    fitmentcatalogdomain.EvidenceSourceManufacturerDocument,
			PublisherName: "Trek Bicycle Corporation", DocumentTitle: "Service manual - Madone Gen 8",
			SourceURL: trekMadoneGen8OfficialManualsIndexURL, DocumentIdentifier: trekMadoneGen8ServiceManualFile,
			PageReference:      "Printed p. 30 (PDF p. 31); axle parts list printed p. 26 (PDF p. 27)",
			SourceVersion:      "MY25 Service Manual, Rev. 12, Dec 2025; inspected 2026-12-04",
			ApplicabilityScope: fmt.Sprintf("The manual identifies Madone SL/SLR Gen 8 for the 2025-2027 US product range. Printed page 30 lists the 700c maximum tire-size specification (32 mm), Hub OLD %s mm, and printed page 26 specifies the %s axle as %s. This entry records manufacturer nominal wheel size 700C and the %s axle interface.", hubOLD, component, axleSpecification, component),
		}
	}
	return []verifiedBuiltinRoadBikeWheelSizeSeed{
		{
			BrandName: "Giant", ModelName: "Defy Advanced Pro 0", SeriesName: "Defy", GenerationName: "Advanced Pro",
			YearMode: fitmentcatalogdomain.YearModeSingle, YearFrom: &giantYear, MarketCode: "TW", WheelSize: "700C",
			FrameStandard: "rear_ta_12x142", ForkStandard: "front_ta_12x100",
			FrameSource: giantSource("frame", "12x142 mm thru-axle"),
			ForkSource:  giantSource("fork", "12x100 mm thru-axle"),
			ReviewNotes: "Verified the official 2026 Taiwan specifications for CADEX Classics tubeless tires (700x32c) and the respective frame/fork thru-axle interfaces. The wheel-size claim stores the maker-stated 700C label only and does not derive an ISO bead-seat diameter.",
		},
		{
			BrandName: "Trek", ModelName: "Madone SLR 9 AXS Gen 8", SeriesName: "Madone", GenerationName: "SLR Gen 8",
			YearMode: fitmentcatalogdomain.YearModeRange, YearFrom: &trekFirstYear, YearTo: &trekLastYear, MarketCode: "US", WheelSize: "700C",
			FrameStandard: "rear_ta_12x142", ForkStandard: "front_ta_12x100",
			FrameSource: trekSource("rear", "142", "M12 x 166 mm"),
			ForkSource:  trekSource("front", "100", "M12 x 119.5 mm"),
			ReviewNotes: "Verified against the Trek Madone Gen 8 MY25 Service Manual Rev. 12. The manual lists the maximum tire-size specification as 700c 32 mm and gives distinct front and rear Hub OLD and axle dimensions. The wheel-size claim records 700C only and does not derive an ISO bead-seat diameter.",
		},
	}
}

func findExistingBuiltinRoadBikeFrame(
	transaction *gorm.DB,
	frameService *service.FrameFitmentEntryService,
	seed verifiedBuiltinRoadBikeWheelSizeSeed,
) (*fitmentcatalogdomain.FrameFitmentEntry, error) {
	var entries []fitmentcatalogdomain.FrameFitmentEntry
	if transaction == nil || frameService == nil {
		return nil, errors.New("frame fitment update service is unavailable")
	}
	if err := transaction.Model(&fitmentcatalogdomain.FrameFitmentEntry{}).Where(
		"brand_name = ? AND model_name = ? AND series_name = ? AND generation_name = ? AND year_mode = ? AND year_from IS NOT DISTINCT FROM ? AND year_to IS NOT DISTINCT FROM ? AND market_code = ?",
		seed.BrandName, seed.ModelName, seed.SeriesName, seed.GenerationName, seed.YearMode, seed.YearFrom, seed.YearTo, seed.MarketCode,
	).Find(&entries).Error; err != nil {
		return nil, err
	}
	if len(entries) != 1 {
		return nil, fmt.Errorf("expected exactly one existing %s %s frame fitment, found %d", seed.BrandName, seed.ModelName, len(entries))
	}
	return frameService.Get(entries[0].ID)
}

func findExistingBuiltinRoadBikeFork(
	transaction *gorm.DB,
	forkService *service.ForkFitmentEntryService,
	seed verifiedBuiltinRoadBikeWheelSizeSeed,
) (*fitmentcatalogdomain.ForkFitmentEntry, error) {
	var entries []fitmentcatalogdomain.ForkFitmentEntry
	if transaction == nil || forkService == nil {
		return nil, errors.New("fork fitment update service is unavailable")
	}
	if err := transaction.Model(&fitmentcatalogdomain.ForkFitmentEntry{}).Where(
		"brand_name = ? AND model_name = ? AND series_name = ? AND generation_name = ? AND year_mode = ? AND year_from IS NOT DISTINCT FROM ? AND year_to IS NOT DISTINCT FROM ? AND market_code = ?",
		seed.BrandName, seed.ModelName, seed.SeriesName, seed.GenerationName, seed.YearMode, seed.YearFrom, seed.YearTo, seed.MarketCode,
	).Find(&entries).Error; err != nil {
		return nil, err
	}
	if len(entries) != 1 {
		return nil, fmt.Errorf("expected exactly one existing %s %s fork fitment, found %d", seed.BrandName, seed.ModelName, len(entries))
	}
	return forkService.Get(entries[0].ID)
}

func validateBuiltinRoadBikeWheelSizeTarget(
	frame *fitmentcatalogdomain.FrameFitmentEntry,
	fork *fitmentcatalogdomain.ForkFitmentEntry,
	seed verifiedBuiltinRoadBikeWheelSizeSeed,
) error {
	if frame == nil || fork == nil || frame.ID == 0 || fork.ID == 0 {
		return errors.New("existing frame and fork fitment entries are required")
	}
	if !frame.IsEnabled || !fork.IsEnabled {
		return fmt.Errorf("%s %s frame and fork must both be enabled", seed.BrandName, seed.ModelName)
	}
	if !frameContainsActiveStandard(frame, seed.FrameStandard) {
		return fmt.Errorf("frame for %s %s is missing active standard %q", seed.BrandName, seed.ModelName, seed.FrameStandard)
	}
	if !forkContainsActiveStandard(fork, seed.ForkStandard) {
		return fmt.Errorf("fork for %s %s is missing active standard %q", seed.BrandName, seed.ModelName, seed.ForkStandard)
	}
	return nil
}

func frameContainsActiveStandard(entry *fitmentcatalogdomain.FrameFitmentEntry, code string) bool {
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.StandardCode == code && standard.Position == axleinterfacecatalog.PositionRear && standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusActive {
			return true
		}
	}
	return false
}

func forkContainsActiveStandard(entry *fitmentcatalogdomain.ForkFitmentEntry, code string) bool {
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.StandardCode == code && standard.Position == axleinterfacecatalog.PositionFront && standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusActive {
			return true
		}
	}
	return false
}

func frameInputWithWheelSize(entry *fitmentcatalogdomain.FrameFitmentEntry, wheelSize string) service.FrameFitmentEntryInput {
	standardIDs := make([]uint, 0, len(entry.AxleInterfaceStandards))
	for _, standard := range entry.AxleInterfaceStandards {
		standardIDs = append(standardIDs, standard.ID)
	}
	return service.FrameFitmentEntryInput{
		BrandName: entry.BrandName, ModelName: entry.ModelName, SeriesName: entry.SeriesName, GenerationName: entry.GenerationName,
		YearMode: entry.YearMode, YearFrom: entry.YearFrom, YearTo: entry.YearTo, MarketCode: entry.MarketCode,
		WheelSize: wheelSize, Notes: entry.Notes, IsEnabled: false, SortOrder: entry.SortOrder,
		AxleInterfaceStandardIDs: standardIDs,
	}
}

func forkInputWithWheelSize(entry *fitmentcatalogdomain.ForkFitmentEntry, wheelSize string) service.ForkFitmentEntryInput {
	standardIDs := make([]uint, 0, len(entry.AxleInterfaceStandards))
	for _, standard := range entry.AxleInterfaceStandards {
		standardIDs = append(standardIDs, standard.ID)
	}
	return service.ForkFitmentEntryInput{
		BrandName: entry.BrandName, ModelName: entry.ModelName, SeriesName: entry.SeriesName, GenerationName: entry.GenerationName,
		YearMode: entry.YearMode, YearFrom: entry.YearFrom, YearTo: entry.YearTo, MarketCode: entry.MarketCode,
		WheelSize: wheelSize, Notes: entry.Notes, IsEnabled: false, SortOrder: entry.SortOrder,
		AxleInterfaceStandardIDs: standardIDs,
	}
}

func addAndReviewBuiltinFrameWheelSizeEvidence(
	entry *fitmentcatalogdomain.FrameFitmentEntry,
	seed verifiedBuiltinRoadBikeWheelSizeSeed,
	reviewerUserID uint,
	evidenceService *service.FitmentAxleInterfaceStandardEvidenceService,
	relations *repository.FitmentFrameAxleInterfaceStandardRepository,
) error {
	standardID := standardIDForFrameCode(entry, seed.FrameStandard)
	if standardID == 0 {
		return fmt.Errorf("frame is missing expected wheel-size evidence standard %q", seed.FrameStandard)
	}
	relation, err := relations.FindRelationByStandardID(entry.ID, standardID)
	if err != nil {
		return err
	}
	evidence, err := evidenceService.CreateFrameEvidence(entry.ID, relation.ID, reviewerUserID, seed.FrameSource)
	if err != nil {
		return err
	}
	reviewedFields := append([]string(nil), fitmentcatalogdomain.RequiredEvidenceReviewedFields...)
	reviewedFields = append(reviewedFields, fitmentcatalogdomain.EvidenceReviewedWheelSize)
	_, err = evidenceService.ReviewFrameEvidence(entry.ID, evidence.ID, reviewerUserID, service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: reviewedFields,
		ReviewNotes:    seed.ReviewNotes,
	})
	return err
}

func addAndReviewBuiltinForkWheelSizeEvidence(
	entry *fitmentcatalogdomain.ForkFitmentEntry,
	seed verifiedBuiltinRoadBikeWheelSizeSeed,
	reviewerUserID uint,
	evidenceService *service.FitmentAxleInterfaceStandardEvidenceService,
	relations *repository.FitmentForkAxleInterfaceStandardRepository,
) error {
	standardID := standardIDForForkCode(entry, seed.ForkStandard)
	if standardID == 0 {
		return fmt.Errorf("fork is missing expected wheel-size evidence standard %q", seed.ForkStandard)
	}
	relation, err := relations.FindRelationByStandardID(entry.ID, standardID)
	if err != nil {
		return err
	}
	evidence, err := evidenceService.CreateForkEvidence(entry.ID, relation.ID, reviewerUserID, seed.ForkSource)
	if err != nil {
		return err
	}
	reviewedFields := append([]string(nil), fitmentcatalogdomain.RequiredEvidenceReviewedFields...)
	reviewedFields = append(reviewedFields, fitmentcatalogdomain.EvidenceReviewedWheelSize)
	_, err = evidenceService.ReviewForkEvidence(entry.ID, evidence.ID, reviewerUserID, service.FitmentEvidenceReviewInput{
		ReviewStatus:   fitmentcatalogdomain.EvidenceReviewVerified,
		ReviewedFields: reviewedFields,
		ReviewNotes:    seed.ReviewNotes,
	})
	return err
}

func standardIDForFrameCode(entry *fitmentcatalogdomain.FrameFitmentEntry, code string) uint {
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.StandardCode == code {
			return standard.ID
		}
	}
	return 0
}

func standardIDForForkCode(entry *fitmentcatalogdomain.ForkFitmentEntry, code string) uint {
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.StandardCode == code {
			return standard.ID
		}
	}
	return 0
}

func formatWheelSizeSeedYearRange(seed verifiedBuiltinRoadBikeWheelSizeSeed) string {
	if seed.YearMode == fitmentcatalogdomain.YearModeRange && seed.YearFrom != nil && seed.YearTo != nil {
		return fmt.Sprintf("%d-%d", *seed.YearFrom, *seed.YearTo)
	}
	if seed.YearMode == fitmentcatalogdomain.YearModeSingle && seed.YearFrom != nil {
		return fmt.Sprint(*seed.YearFrom)
	}
	return string(seed.YearMode)
}

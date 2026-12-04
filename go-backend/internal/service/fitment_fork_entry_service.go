package service

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrForkFitmentEntryNotFound  = errors.New("fork fitment entry not found")
	ErrForkFitmentEntryInvalid   = errors.New("fork fitment entry is invalid")
	ErrForkFitmentEntryDuplicate = errors.New("fork fitment entry already exists")
)

type ForkFitmentEntryService struct {
	repo            *repository.ForkFitmentEntryRepository
	standardRepo    *repository.BicycleAxleInterfaceStandardRepository
	associationRepo *repository.FitmentForkAxleInterfaceStandardRepository
}

type ForkFitmentEntryListInput struct {
	Page                           int
	PageSize                       int
	Search                         string
	IsEnabled                      *bool
	Year                           *int
	RequireCurrentVerifiedEvidence bool
}

type ForkFitmentEntryInput struct {
	BrandName                string
	ModelName                string
	SeriesName               string
	GenerationName           string
	YearMode                 fitmentcatalogdomain.YearMode
	YearFrom                 *int
	YearTo                   *int
	MarketCode               string
	WheelSize                string
	Notes                    string
	IsEnabled                bool
	SortOrder                int
	AxleInterfaceStandardIDs []uint
}

func NewForkFitmentEntryService(
	repo *repository.ForkFitmentEntryRepository,
	standardRepo *repository.BicycleAxleInterfaceStandardRepository,
	associationRepo *repository.FitmentForkAxleInterfaceStandardRepository,
) *ForkFitmentEntryService {
	return &ForkFitmentEntryService{
		repo:            repo,
		standardRepo:    standardRepo,
		associationRepo: associationRepo,
	}
}

func (s *ForkFitmentEntryService) List(input ForkFitmentEntryListInput) ([]fitmentcatalogdomain.ForkFitmentEntry, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, errors.New("fork fitment service is unavailable")
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 || input.PageSize > 100 {
		input.PageSize = 20
	}
	if len(strings.TrimSpace(input.Search)) > 120 {
		return nil, 0, fmt.Errorf("%w: search is too long", ErrForkFitmentEntryInvalid)
	}
	if err := validateFitmentYearFilter(input.Year, ErrForkFitmentEntryInvalid); err != nil {
		return nil, 0, err
	}

	entries, total, err := s.repo.List(input.Page, input.PageSize, repository.ForkFitmentEntryFilter{
		Search:                         input.Search,
		IsEnabled:                      input.IsEnabled,
		Year:                           input.Year,
		RequireCurrentVerifiedEvidence: input.RequireCurrentVerifiedEvidence,
	})
	if err != nil {
		return nil, 0, err
	}
	if s.associationRepo == nil || len(entries) == 0 {
		for index := range entries {
			entries[index].AxleInterfaceStandards = []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
		}
		return entries, total, nil
	}

	ids := make([]uint, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	counts, err := s.associationRepo.CountForkReferencesByForkIDs(ids)
	if err != nil {
		return nil, 0, err
	}
	for index := range entries {
		entries[index].AxleInterfaceStandardCount = counts[entries[index].ID]
		entries[index].AxleInterfaceStandards = []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
	}
	return entries, total, nil
}

func (s *ForkFitmentEntryService) Get(id uint) (*fitmentcatalogdomain.ForkFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("fork fitment service is unavailable")
	}
	entry, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrForkFitmentEntryNotFound
	}
	if err != nil {
		return nil, err
	}
	if s.associationRepo != nil {
		standards, loadErr := s.associationRepo.ListForFork(id)
		if loadErr != nil {
			return nil, loadErr
		}
		entry.AxleInterfaceStandards = standards
		if entry.AxleInterfaceStandards == nil {
			entry.AxleInterfaceStandards = []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
		}
		entry.AxleInterfaceStandardCount = len(standards)
	}
	return entry, err
}

func (s *ForkFitmentEntryService) Create(input ForkFitmentEntryInput) (*fitmentcatalogdomain.ForkFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("fork fitment service is unavailable")
	}

	entry := forkFitmentEntryFromInput(input)
	entry.IsEnabled = false
	if err := validateForkFitmentEntry(entry); err != nil {
		return nil, err
	}
	standardIDs, err := normalizeAxleInterfaceStandardIDs(input.AxleInterfaceStandardIDs, ErrForkFitmentEntryInvalid)
	if err != nil {
		return nil, err
	}
	if err := s.validateForkAxleInterfaceStandards(entry.IsEnabled, nil, standardIDs); err != nil {
		return nil, err
	}

	if err := s.repo.Transaction(func(tx *gorm.DB) error {
		forkRepo := s.repo.WithTx(tx)
		if _, err := forkRepo.FindDuplicate(entry, 0); err == nil {
			return ErrForkFitmentEntryDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := forkRepo.Create(entry); err != nil {
			if isUniqueViolation(err) {
				return ErrForkFitmentEntryDuplicate
			}
			return err
		}
		if s.associationRepo == nil {
			return nil
		}
		associationRepo := s.associationRepo.WithTx(tx)
		if err := associationRepo.ReplaceForkStandards(entry.ID, standardIDs); err != nil {
			return err
		}
		if entry.IsEnabled {
			verified, err := associationRepo.HasCurrentVerifiedEvidence(entry.ID)
			if err != nil {
				return err
			}
			if !verified {
				return fmt.Errorf("%w: every active front axle relationship requires current verified source evidence", ErrForkFitmentEntryInvalid)
			}
		}
		return nil
	}); err != nil {
		if errors.Is(err, ErrForkFitmentEntryDuplicate) || isUniqueViolation(err) {
			return nil, ErrForkFitmentEntryDuplicate
		}
		return nil, err
	}
	return s.Get(entry.ID)
}

func (s *ForkFitmentEntryService) Update(id uint, input ForkFitmentEntryInput) (*fitmentcatalogdomain.ForkFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("fork fitment service is unavailable")
	}

	existing, err := s.Get(id)
	if err != nil {
		return nil, err
	}

	entry := forkFitmentEntryFromInput(input)
	entry.ID = id
	if err := validateForkFitmentEntry(entry); err != nil {
		return nil, err
	}
	standardIDs, err := normalizeAxleInterfaceStandardIDs(input.AxleInterfaceStandardIDs, ErrForkFitmentEntryInvalid)
	if err != nil {
		return nil, err
	}
	existingStandardIDs := axleInterfaceStandardIDsFromForkEntry(existing)
	if err := s.validateForkAxleInterfaceStandards(entry.IsEnabled, existingStandardIDs, standardIDs); err != nil {
		return nil, err
	}
	if entry.IsEnabled {
		if forkFitmentClaimScopeChanged(existing, entry) || !axleInterfaceStandardIDSetMatches(existingStandardIDs, standardIDs) {
			return nil, fmt.Errorf("%w: disable the fork record before changing its identity, year, market, wheel size, or axle standards", ErrForkFitmentEntryInvalid)
		}
		if s.associationRepo == nil {
			return nil, fmt.Errorf("%w: axle relationship repository is unavailable", ErrForkFitmentEntryInvalid)
		}
		verified, err := s.associationRepo.HasCurrentVerifiedEvidence(id)
		if err != nil {
			return nil, err
		}
		if !verified {
			return nil, fmt.Errorf("%w: every active front axle relationship requires current verified source evidence", ErrForkFitmentEntryInvalid)
		}
	}

	if err := s.repo.Transaction(func(tx *gorm.DB) error {
		forkRepo := s.repo.WithTx(tx)
		if _, err := forkRepo.FindDuplicate(entry, id); err == nil {
			return ErrForkFitmentEntryDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := forkRepo.Update(entry); err != nil {
			if isUniqueViolation(err) {
				return ErrForkFitmentEntryDuplicate
			}
			return err
		}
		if s.associationRepo == nil {
			return nil
		}
		return s.associationRepo.WithTx(tx).ReplaceForkStandards(id, standardIDs)
	}); err != nil {
		if errors.Is(err, ErrForkFitmentEntryDuplicate) || isUniqueViolation(err) {
			return nil, ErrForkFitmentEntryDuplicate
		}
		return nil, err
	}
	return s.Get(id)
}

func (s *ForkFitmentEntryService) UpdateStatus(id uint, enabled bool) (*fitmentcatalogdomain.ForkFitmentEntry, error) {
	entry, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if enabled {
		if err := validateForkFitmentEntry(entry); err != nil {
			return nil, fmt.Errorf("%w: cannot enable incomplete entry: %v", ErrForkFitmentEntryInvalid, err)
		}
		standardIDs := axleInterfaceStandardIDListFromForkEntry(entry)
		if err := s.validateForkAxleInterfaceStandards(true, axleInterfaceStandardIDsFromForkEntry(entry), standardIDs); err != nil {
			return nil, err
		}
		if s.associationRepo == nil {
			return nil, fmt.Errorf("%w: axle relationship repository is unavailable", ErrForkFitmentEntryInvalid)
		}
		verified, err := s.associationRepo.HasCurrentVerifiedEvidence(id)
		if err != nil {
			return nil, err
		}
		if !verified {
			return nil, fmt.Errorf("%w: every active front axle relationship requires current verified source evidence", ErrForkFitmentEntryInvalid)
		}
	}
	if err := s.repo.UpdateStatus(id, enabled); err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *ForkFitmentEntryService) HasCurrentVerifiedEvidence(id uint) (bool, error) {
	if s == nil || s.associationRepo == nil {
		return false, errors.New("fork axle interface standard repository is unavailable")
	}
	return s.associationRepo.HasCurrentVerifiedEvidence(id)
}

func (s *ForkFitmentEntryService) LatestCurrentVerifiedEvidenceAt(id uint) (*time.Time, error) {
	if s == nil || s.associationRepo == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	return s.associationRepo.LatestCurrentVerifiedEvidenceAt(id)
}

func (s *ForkFitmentEntryService) Delete(id uint) error {
	if s == nil || s.repo == nil {
		return errors.New("fork fitment service is unavailable")
	}
	if _, err := s.Get(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

func forkFitmentEntryFromInput(input ForkFitmentEntryInput) *fitmentcatalogdomain.ForkFitmentEntry {
	return &fitmentcatalogdomain.ForkFitmentEntry{
		BrandName:      input.BrandName,
		ModelName:      input.ModelName,
		SeriesName:     input.SeriesName,
		GenerationName: input.GenerationName,
		YearMode:       input.YearMode,
		YearFrom:       input.YearFrom,
		YearTo:         input.YearTo,
		MarketCode:     input.MarketCode,
		WheelSize:      input.WheelSize,
		Notes:          input.Notes,
		IsEnabled:      input.IsEnabled,
		SortOrder:      input.SortOrder,
	}
}

func validateForkFitmentEntry(entry *fitmentcatalogdomain.ForkFitmentEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrForkFitmentEntryInvalid, err)
	}
	return nil
}

func (s *ForkFitmentEntryService) validateForkAxleInterfaceStandards(
	forkEnabled bool,
	existingStandardIDs map[uint]struct{},
	standardIDs []uint,
) error {
	if len(standardIDs) == 0 {
		if forkEnabled {
			return fmt.Errorf("%w: at least one usable front axle interface standard is required", ErrForkFitmentEntryInvalid)
		}
		return nil
	}
	if s.standardRepo == nil {
		return fmt.Errorf("%w: axle interface standard repository is unavailable", ErrForkFitmentEntryInvalid)
	}

	standards, err := s.standardRepo.FindByIDs(standardIDs)
	if err != nil {
		return err
	}
	if len(standards) != len(standardIDs) {
		return fmt.Errorf("%w: one or more axle interface standards do not exist", ErrForkFitmentEntryInvalid)
	}

	usableStandardCount := 0
	for _, standard := range standards {
		if standard.Position != axleinterfacecatalog.PositionFront {
			return fmt.Errorf("%w: fork entries can only use front axle interface standards", ErrForkFitmentEntryInvalid)
		}
		if standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusActive ||
			standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusRetired {
			usableStandardCount++
		}
		if standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
			if _, wasAlreadyAssociated := existingStandardIDs[standard.ID]; !wasAlreadyAssociated {
				return fmt.Errorf("%w: only active axle interface standards can be newly selected", ErrForkFitmentEntryInvalid)
			}
		}
	}
	if forkEnabled && usableStandardCount == 0 {
		return fmt.Errorf("%w: enabled fork entries require an active or retired front axle interface standard", ErrForkFitmentEntryInvalid)
	}

	return nil
}

func axleInterfaceStandardIDsFromForkEntry(entry *fitmentcatalogdomain.ForkFitmentEntry) map[uint]struct{} {
	ids := make(map[uint]struct{})
	if entry == nil {
		return ids
	}
	for _, standard := range entry.AxleInterfaceStandards {
		ids[standard.ID] = struct{}{}
	}
	return ids
}

func forkFitmentClaimScopeChanged(existing, updated *fitmentcatalogdomain.ForkFitmentEntry) bool {
	if existing == nil || updated == nil {
		return true
	}
	return existing.BrandName != updated.BrandName ||
		existing.ModelName != updated.ModelName ||
		existing.SeriesName != updated.SeriesName ||
		existing.GenerationName != updated.GenerationName ||
		existing.YearMode != updated.YearMode ||
		!reflect.DeepEqual(existing.YearFrom, updated.YearFrom) ||
		!reflect.DeepEqual(existing.YearTo, updated.YearTo) ||
		existing.MarketCode != updated.MarketCode ||
		existing.WheelSize != updated.WheelSize
}

func axleInterfaceStandardIDListFromForkEntry(entry *fitmentcatalogdomain.ForkFitmentEntry) []uint {
	if entry == nil || len(entry.AxleInterfaceStandards) == 0 {
		return []uint{}
	}
	ids := make([]uint, 0, len(entry.AxleInterfaceStandards))
	for _, standard := range entry.AxleInterfaceStandards {
		ids = append(ids, standard.ID)
	}
	return ids
}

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
	ErrFrameFitmentEntryNotFound  = errors.New("frame fitment entry not found")
	ErrFrameFitmentEntryInvalid   = errors.New("frame fitment entry is invalid")
	ErrFrameFitmentEntryDuplicate = errors.New("frame fitment entry already exists")
)

type FrameFitmentEntryService struct {
	repo            *repository.FrameFitmentEntryRepository
	standardRepo    *repository.BicycleAxleInterfaceStandardRepository
	associationRepo *repository.FitmentFrameAxleInterfaceStandardRepository
}

type FrameFitmentEntryListInput struct {
	Page                           int
	PageSize                       int
	Search                         string
	IsEnabled                      *bool
	Year                           *int
	RequireCurrentVerifiedEvidence bool
}

type FrameFitmentEntryInput struct {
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

func NewFrameFitmentEntryService(
	repo *repository.FrameFitmentEntryRepository,
	standardRepo *repository.BicycleAxleInterfaceStandardRepository,
	associationRepo *repository.FitmentFrameAxleInterfaceStandardRepository,
) *FrameFitmentEntryService {
	return &FrameFitmentEntryService{
		repo:            repo,
		standardRepo:    standardRepo,
		associationRepo: associationRepo,
	}
}

func (s *FrameFitmentEntryService) List(input FrameFitmentEntryListInput) ([]fitmentcatalogdomain.FrameFitmentEntry, int64, error) {
	if s == nil || s.repo == nil {
		return nil, 0, errors.New("frame fitment service is unavailable")
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 || input.PageSize > 100 {
		input.PageSize = 20
	}
	if len(strings.TrimSpace(input.Search)) > 120 {
		return nil, 0, fmt.Errorf("%w: search is too long", ErrFrameFitmentEntryInvalid)
	}
	if err := validateFitmentYearFilter(input.Year, ErrFrameFitmentEntryInvalid); err != nil {
		return nil, 0, err
	}

	entries, total, err := s.repo.List(input.Page, input.PageSize, repository.FrameFitmentEntryFilter{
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
	counts, err := s.associationRepo.CountFrameReferencesByFrameIDs(ids)
	if err != nil {
		return nil, 0, err
	}
	for index := range entries {
		entries[index].AxleInterfaceStandardCount = counts[entries[index].ID]
		entries[index].AxleInterfaceStandards = []axleinterfacecatalog.BicycleAxleInterfaceStandard{}
	}
	return entries, total, nil
}

func (s *FrameFitmentEntryService) Get(id uint) (*fitmentcatalogdomain.FrameFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("frame fitment service is unavailable")
	}
	entry, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrFrameFitmentEntryNotFound
	}
	if err != nil {
		return nil, err
	}
	if s.associationRepo != nil {
		standards, loadErr := s.associationRepo.ListForFrame(id)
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

func (s *FrameFitmentEntryService) Create(input FrameFitmentEntryInput) (*fitmentcatalogdomain.FrameFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("frame fitment service is unavailable")
	}

	entry := frameFitmentEntryFromInput(input)
	entry.IsEnabled = false
	if err := validateFrameFitmentEntry(entry); err != nil {
		return nil, err
	}
	standardIDs, err := normalizeAxleInterfaceStandardIDs(input.AxleInterfaceStandardIDs, ErrFrameFitmentEntryInvalid)
	if err != nil {
		return nil, err
	}
	if err := s.validateFrameAxleInterfaceStandards(entry.IsEnabled, nil, standardIDs); err != nil {
		return nil, err
	}

	if err := s.repo.Transaction(func(tx *gorm.DB) error {
		frameRepo := s.repo.WithTx(tx)
		if _, err := frameRepo.FindDuplicate(entry, 0); err == nil {
			return ErrFrameFitmentEntryDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := frameRepo.Create(entry); err != nil {
			if isUniqueViolation(err) {
				return ErrFrameFitmentEntryDuplicate
			}
			return err
		}
		if s.associationRepo == nil {
			return nil
		}
		associationRepo := s.associationRepo.WithTx(tx)
		if err := associationRepo.ReplaceFrameStandards(entry.ID, standardIDs); err != nil {
			return err
		}
		if entry.IsEnabled {
			verified, err := associationRepo.HasCurrentVerifiedEvidence(entry.ID)
			if err != nil {
				return err
			}
			if !verified {
				return fmt.Errorf("%w: every active rear axle relationship requires current verified source evidence", ErrFrameFitmentEntryInvalid)
			}
		}
		return nil
	}); err != nil {
		if errors.Is(err, ErrFrameFitmentEntryDuplicate) || isUniqueViolation(err) {
			return nil, ErrFrameFitmentEntryDuplicate
		}
		return nil, err
	}
	return s.Get(entry.ID)
}

func (s *FrameFitmentEntryService) Update(id uint, input FrameFitmentEntryInput) (*fitmentcatalogdomain.FrameFitmentEntry, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("frame fitment service is unavailable")
	}

	existing, err := s.Get(id)
	if err != nil {
		return nil, err
	}

	entry := frameFitmentEntryFromInput(input)
	entry.ID = id
	if err := validateFrameFitmentEntry(entry); err != nil {
		return nil, err
	}
	standardIDs, err := normalizeAxleInterfaceStandardIDs(input.AxleInterfaceStandardIDs, ErrFrameFitmentEntryInvalid)
	if err != nil {
		return nil, err
	}
	existingStandardIDs := axleInterfaceStandardIDsFromFrameEntry(existing)
	if err := s.validateFrameAxleInterfaceStandards(entry.IsEnabled, existingStandardIDs, standardIDs); err != nil {
		return nil, err
	}
	if entry.IsEnabled {
		if frameFitmentClaimScopeChanged(existing, entry) || !axleInterfaceStandardIDSetMatches(existingStandardIDs, standardIDs) {
			return nil, fmt.Errorf("%w: disable the frame record before changing its identity, year, market, wheel size, or axle standards", ErrFrameFitmentEntryInvalid)
		}
		if s.associationRepo == nil {
			return nil, fmt.Errorf("%w: axle relationship repository is unavailable", ErrFrameFitmentEntryInvalid)
		}
		verified, err := s.associationRepo.HasCurrentVerifiedEvidence(id)
		if err != nil {
			return nil, err
		}
		if !verified {
			return nil, fmt.Errorf("%w: every active rear axle relationship requires current verified source evidence", ErrFrameFitmentEntryInvalid)
		}
	}

	if err := s.repo.Transaction(func(tx *gorm.DB) error {
		frameRepo := s.repo.WithTx(tx)
		if _, err := frameRepo.FindDuplicate(entry, id); err == nil {
			return ErrFrameFitmentEntryDuplicate
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := frameRepo.Update(entry); err != nil {
			if isUniqueViolation(err) {
				return ErrFrameFitmentEntryDuplicate
			}
			return err
		}
		if s.associationRepo == nil {
			return nil
		}
		return s.associationRepo.WithTx(tx).ReplaceFrameStandards(id, standardIDs)
	}); err != nil {
		if errors.Is(err, ErrFrameFitmentEntryDuplicate) || isUniqueViolation(err) {
			return nil, ErrFrameFitmentEntryDuplicate
		}
		return nil, err
	}
	return s.Get(id)
}

func (s *FrameFitmentEntryService) UpdateStatus(id uint, enabled bool) (*fitmentcatalogdomain.FrameFitmentEntry, error) {
	entry, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if enabled {
		if err := validateFrameFitmentEntry(entry); err != nil {
			return nil, fmt.Errorf("%w: cannot enable incomplete entry: %v", ErrFrameFitmentEntryInvalid, err)
		}
		standardIDs := axleInterfaceStandardIDListFromFrameEntry(entry)
		if err := s.validateFrameAxleInterfaceStandards(true, axleInterfaceStandardIDsFromFrameEntry(entry), standardIDs); err != nil {
			return nil, err
		}
		if s.associationRepo == nil {
			return nil, fmt.Errorf("%w: axle relationship repository is unavailable", ErrFrameFitmentEntryInvalid)
		}
		verified, err := s.associationRepo.HasCurrentVerifiedEvidence(id)
		if err != nil {
			return nil, err
		}
		if !verified {
			return nil, fmt.Errorf("%w: every active rear axle relationship requires current verified source evidence", ErrFrameFitmentEntryInvalid)
		}
	}
	if err := s.repo.UpdateStatus(id, enabled); err != nil {
		return nil, err
	}
	return s.Get(id)
}

func (s *FrameFitmentEntryService) HasCurrentVerifiedEvidence(id uint) (bool, error) {
	if s == nil || s.associationRepo == nil {
		return false, errors.New("frame axle interface standard repository is unavailable")
	}
	return s.associationRepo.HasCurrentVerifiedEvidence(id)
}

func (s *FrameFitmentEntryService) LatestCurrentVerifiedEvidenceAt(id uint) (*time.Time, error) {
	if s == nil || s.associationRepo == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	return s.associationRepo.LatestCurrentVerifiedEvidenceAt(id)
}

func (s *FrameFitmentEntryService) Delete(id uint) error {
	if s == nil || s.repo == nil {
		return errors.New("frame fitment service is unavailable")
	}
	if _, err := s.Get(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

func frameFitmentEntryFromInput(input FrameFitmentEntryInput) *fitmentcatalogdomain.FrameFitmentEntry {
	return &fitmentcatalogdomain.FrameFitmentEntry{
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

func validateFrameFitmentEntry(entry *fitmentcatalogdomain.FrameFitmentEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrFrameFitmentEntryInvalid, err)
	}
	return nil
}

func validateFitmentYearFilter(year *int, invalidErr error) error {
	if year == nil {
		return nil
	}
	if *year < 1800 || *year > 2200 {
		return fmt.Errorf("%w: year must be between 1800 and 2200", invalidErr)
	}
	return nil
}

func (s *FrameFitmentEntryService) validateFrameAxleInterfaceStandards(
	frameEnabled bool,
	existingStandardIDs map[uint]struct{},
	standardIDs []uint,
) error {
	if len(standardIDs) == 0 {
		if frameEnabled {
			return fmt.Errorf("%w: at least one usable rear axle interface standard is required", ErrFrameFitmentEntryInvalid)
		}
		return nil
	}
	if s.standardRepo == nil {
		return fmt.Errorf("%w: axle interface standard repository is unavailable", ErrFrameFitmentEntryInvalid)
	}

	standards, err := s.standardRepo.FindByIDs(standardIDs)
	if err != nil {
		return err
	}
	if len(standards) != len(standardIDs) {
		return fmt.Errorf("%w: one or more axle interface standards do not exist", ErrFrameFitmentEntryInvalid)
	}

	usableStandardCount := 0
	for _, standard := range standards {
		if standard.Position != axleinterfacecatalog.PositionRear {
			return fmt.Errorf("%w: frame entries can only use rear axle interface standards", ErrFrameFitmentEntryInvalid)
		}
		if standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusActive ||
			standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusRetired {
			usableStandardCount++
		}
		if standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
			if _, wasAlreadyAssociated := existingStandardIDs[standard.ID]; !wasAlreadyAssociated {
				return fmt.Errorf("%w: only active axle interface standards can be newly selected", ErrFrameFitmentEntryInvalid)
			}
		}
	}
	if frameEnabled && usableStandardCount == 0 {
		return fmt.Errorf("%w: enabled frame entries require an active or retired rear axle interface standard", ErrFrameFitmentEntryInvalid)
	}

	return nil
}

func normalizeAxleInterfaceStandardIDs(ids []uint, invalidErr error) ([]uint, error) {
	if len(ids) == 0 {
		return []uint{}, nil
	}

	normalized := make([]uint, 0, len(ids))
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, fmt.Errorf("%w: axle interface standard IDs must be positive", invalidErr)
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized, nil
}

func axleInterfaceStandardIDsFromFrameEntry(entry *fitmentcatalogdomain.FrameFitmentEntry) map[uint]struct{} {
	ids := make(map[uint]struct{})
	if entry == nil {
		return ids
	}
	for _, standard := range entry.AxleInterfaceStandards {
		ids[standard.ID] = struct{}{}
	}
	return ids
}

func axleInterfaceStandardIDListFromFrameEntry(entry *fitmentcatalogdomain.FrameFitmentEntry) []uint {
	if entry == nil || len(entry.AxleInterfaceStandards) == 0 {
		return []uint{}
	}
	ids := make([]uint, 0, len(entry.AxleInterfaceStandards))
	for _, standard := range entry.AxleInterfaceStandards {
		ids = append(ids, standard.ID)
	}
	return ids
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique")
}

func axleInterfaceStandardIDSetMatches(existing map[uint]struct{}, requested []uint) bool {
	if len(existing) != len(requested) {
		return false
	}
	for _, standardID := range requested {
		if _, ok := existing[standardID]; !ok {
			return false
		}
	}
	return true
}

func frameFitmentClaimScopeChanged(existing, updated *fitmentcatalogdomain.FrameFitmentEntry) bool {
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

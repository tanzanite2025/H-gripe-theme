package service

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"
)

const PublicBicycleModelWheelsetFitmentMaximumResults = 20

type BicycleModelWheelsetSelectionStatus string

const (
	BicycleModelWheelsetSelectionStatusAvailable  BicycleModelWheelsetSelectionStatus = "available"
	BicycleModelWheelsetSelectionStatusIncomplete BicycleModelWheelsetSelectionStatus = "incomplete"
)

var ErrBicycleModelWheelsetFitmentInvalid = errors.New("bicycle model wheelset fitment is invalid")

type BicycleModelWheelsetFitmentService struct {
	frames *FrameFitmentEntryService
	forks  *ForkFitmentEntryService
}

type BicycleModelWheelsetFitmentListInput struct {
	Search string
	Year   *int
}

type BicycleModelWheelsetFitmentListResult struct {
	BrandGroups           []BicycleModelWheelsetFitmentBrandGroup
	RequiresRefinedSearch bool
}

type BicycleModelWheelsetFitmentBrandGroup struct {
	BrandName string
	Options   []BicycleModelWheelsetFitmentOption
}

type BicycleModelWheelsetFitmentOption struct {
	Frame                      *fitmentcatalogdomain.FrameFitmentEntry
	Fork                       *fitmentcatalogdomain.ForkFitmentEntry
	FrameLatestVerifiedAt      *time.Time
	ForkLatestVerifiedAt       *time.Time
	SelectionStatus            BicycleModelWheelsetSelectionStatus
	UnavailabilityReasons      []string
	WheelsetProductSpecFilters map[string][]string
}

type bicycleModelFitmentIdentity struct {
	brandName      string
	modelName      string
	seriesName     string
	generationName string
	yearMode       fitmentcatalogdomain.YearMode
	yearFrom       int
	yearTo         int
	marketCode     string
}

func NewBicycleModelWheelsetFitmentService(
	frames *FrameFitmentEntryService,
	forks *ForkFitmentEntryService,
) *BicycleModelWheelsetFitmentService {
	return &BicycleModelWheelsetFitmentService{frames: frames, forks: forks}
}

func (s *BicycleModelWheelsetFitmentService) ListBicycleWheelsetOptions(input BicycleModelWheelsetFitmentListInput) (*BicycleModelWheelsetFitmentListResult, error) {
	if s == nil || s.frames == nil || s.forks == nil {
		return nil, errors.New("bicycle model wheelset fitment service is unavailable")
	}
	input.Search = strings.TrimSpace(input.Search)
	if input.Search != "" && len([]rune(input.Search)) < 2 {
		return nil, fmt.Errorf("%w: search must contain at least two characters", ErrBicycleModelWheelsetFitmentInvalid)
	}
	if len([]rune(input.Search)) > 120 {
		return nil, fmt.Errorf("%w: search is too long", ErrBicycleModelWheelsetFitmentInvalid)
	}

	enabled := true
	frameEntries, frameTotal, err := s.frames.List(FrameFitmentEntryListInput{
		Page:                           1,
		PageSize:                       PublicBicycleModelWheelsetFitmentMaximumResults,
		Search:                         input.Search,
		IsEnabled:                      &enabled,
		Year:                           input.Year,
		RequireCurrentVerifiedEvidence: true,
	})
	if err != nil {
		return nil, err
	}
	forkEntries, forkTotal, err := s.forks.List(ForkFitmentEntryListInput{
		Page:                           1,
		PageSize:                       PublicBicycleModelWheelsetFitmentMaximumResults,
		Search:                         input.Search,
		IsEnabled:                      &enabled,
		Year:                           input.Year,
		RequireCurrentVerifiedEvidence: true,
	})
	if err != nil {
		return nil, err
	}
	if frameTotal > PublicBicycleModelWheelsetFitmentMaximumResults || forkTotal > PublicBicycleModelWheelsetFitmentMaximumResults {
		return &BicycleModelWheelsetFitmentListResult{BrandGroups: []BicycleModelWheelsetFitmentBrandGroup{}, RequiresRefinedSearch: true}, nil
	}

	forksByIdentity := make(map[bicycleModelFitmentIdentity][]fitmentcatalogdomain.ForkFitmentEntry, len(forkEntries))
	for _, fork := range forkEntries {
		identity := bicycleModelIdentityFromFork(fork)
		forksByIdentity[identity] = append(forksByIdentity[identity], fork)
	}

	result := &BicycleModelWheelsetFitmentListResult{
		BrandGroups: make([]BicycleModelWheelsetFitmentBrandGroup, 0),
	}
	brandGroupIndexes := make(map[string]int)
	for _, frame := range frameEntries {
		matchingForks := forksByIdentity[bicycleModelIdentityFromFrame(frame)]
		if len(matchingForks) != 1 {
			continue
		}
		option, validPair, err := s.loadBicycleModelWheelsetOption(frame.ID, matchingForks[0].ID)
		if err != nil {
			return nil, err
		}
		if !validPair {
			continue
		}

		brandKey := strings.ToLower(strings.TrimSpace(option.Frame.BrandName))
		brandGroupIndex, exists := brandGroupIndexes[brandKey]
		if !exists {
			brandGroupIndex = len(result.BrandGroups)
			brandGroupIndexes[brandKey] = brandGroupIndex
			result.BrandGroups = append(result.BrandGroups, BicycleModelWheelsetFitmentBrandGroup{
				BrandName: option.Frame.BrandName,
				Options:   make([]BicycleModelWheelsetFitmentOption, 0),
			})
		}
		result.BrandGroups[brandGroupIndex].Options = append(result.BrandGroups[brandGroupIndex].Options, option)
	}

	sort.Slice(result.BrandGroups, func(left, right int) bool {
		return strings.ToLower(result.BrandGroups[left].BrandName) < strings.ToLower(result.BrandGroups[right].BrandName)
	})
	for groupIndex := range result.BrandGroups {
		sort.Slice(result.BrandGroups[groupIndex].Options, func(left, right int) bool {
			leftOption := result.BrandGroups[groupIndex].Options[left]
			rightOption := result.BrandGroups[groupIndex].Options[right]
			leftLabel := bicycleModelWheelsetOptionSortKey(leftOption)
			rightLabel := bicycleModelWheelsetOptionSortKey(rightOption)
			if leftLabel != rightLabel {
				return leftLabel < rightLabel
			}
			if leftOption.Frame.ID != rightOption.Frame.ID {
				return leftOption.Frame.ID < rightOption.Frame.ID
			}
			return leftOption.Fork.ID < rightOption.Fork.ID
		})
	}
	return result, nil
}

func bicycleModelWheelsetOptionSortKey(option BicycleModelWheelsetFitmentOption) string {
	entry := option.Frame
	return strings.ToLower(strings.TrimSpace(strings.Join([]string{
		entry.ModelName,
		entry.SeriesName,
		entry.GenerationName,
		string(entry.YearMode),
		strconv.Itoa(bicycleModelFitmentYearValue(entry.YearFrom)),
		strconv.Itoa(bicycleModelFitmentYearValue(entry.YearTo)),
		entry.MarketCode,
	}, " ")))
}

func (s *BicycleModelWheelsetFitmentService) loadBicycleModelWheelsetOption(
	frameID uint,
	forkID uint,
) (BicycleModelWheelsetFitmentOption, bool, error) {
	frame, err := s.frames.Get(frameID)
	if err != nil {
		return BicycleModelWheelsetFitmentOption{}, false, err
	}
	fork, err := s.forks.Get(forkID)
	if err != nil {
		return BicycleModelWheelsetFitmentOption{}, false, err
	}
	if frame == nil || fork == nil || !frame.IsEnabled || !fork.IsEnabled ||
		bicycleModelIdentityFromFrame(*frame) != bicycleModelIdentityFromFork(*fork) {
		return BicycleModelWheelsetFitmentOption{}, false, nil
	}

	frameLatestVerifiedAt, err := s.frames.LatestCurrentVerifiedEvidenceAt(frame.ID)
	if err != nil {
		return BicycleModelWheelsetFitmentOption{}, false, err
	}
	forkLatestVerifiedAt, err := s.forks.LatestCurrentVerifiedEvidenceAt(fork.ID)
	if err != nil {
		return BicycleModelWheelsetFitmentOption{}, false, err
	}
	if frameLatestVerifiedAt == nil || forkLatestVerifiedAt == nil {
		return BicycleModelWheelsetFitmentOption{}, false, nil
	}

	rearAxleCodes := activeAxleStandardCodes(frame.AxleInterfaceStandards, axleinterfacecatalog.PositionRear)
	frontAxleCodes := activeAxleStandardCodes(fork.AxleInterfaceStandards, axleinterfacecatalog.PositionFront)
	option := BicycleModelWheelsetFitmentOption{
		Frame:                 frame,
		Fork:                  fork,
		FrameLatestVerifiedAt: frameLatestVerifiedAt,
		ForkLatestVerifiedAt:  forkLatestVerifiedAt,
		SelectionStatus:       BicycleModelWheelsetSelectionStatusAvailable,
		UnavailabilityReasons: make([]string, 0),
	}
	if strings.TrimSpace(fork.WheelSize) == "" {
		option.UnavailabilityReasons = append(option.UnavailabilityReasons, "front_wheel_size_unverified")
	}
	if strings.TrimSpace(frame.WheelSize) == "" {
		option.UnavailabilityReasons = append(option.UnavailabilityReasons, "rear_wheel_size_unverified")
	}
	if len(frontAxleCodes) == 0 {
		option.UnavailabilityReasons = append(option.UnavailabilityReasons, "front_axle_standard_unavailable")
	}
	if len(rearAxleCodes) == 0 {
		option.UnavailabilityReasons = append(option.UnavailabilityReasons, "rear_axle_standard_unavailable")
	}
	if len(option.UnavailabilityReasons) > 0 {
		option.SelectionStatus = BicycleModelWheelsetSelectionStatusIncomplete
		return option, true, nil
	}

	option.WheelsetProductSpecFilters = map[string][]string{
		"front_wheel_size": {strings.TrimSpace(fork.WheelSize)},
		"rear_wheel_size":  {strings.TrimSpace(frame.WheelSize)},
		"front_axle":       frontAxleCodes,
		"rear_axle":        rearAxleCodes,
	}
	return option, true, nil
}

func bicycleModelIdentityFromFrame(entry fitmentcatalogdomain.FrameFitmentEntry) bicycleModelFitmentIdentity {
	return bicycleModelFitmentIdentity{
		brandName:      strings.ToLower(strings.TrimSpace(entry.BrandName)),
		modelName:      strings.ToLower(strings.TrimSpace(entry.ModelName)),
		seriesName:     strings.ToLower(strings.TrimSpace(entry.SeriesName)),
		generationName: strings.ToLower(strings.TrimSpace(entry.GenerationName)),
		yearMode:       entry.YearMode,
		yearFrom:       bicycleModelFitmentYearValue(entry.YearFrom),
		yearTo:         bicycleModelFitmentYearValue(entry.YearTo),
		marketCode:     strings.ToUpper(strings.TrimSpace(entry.MarketCode)),
	}
}

func bicycleModelIdentityFromFork(entry fitmentcatalogdomain.ForkFitmentEntry) bicycleModelFitmentIdentity {
	return bicycleModelFitmentIdentity{
		brandName:      strings.ToLower(strings.TrimSpace(entry.BrandName)),
		modelName:      strings.ToLower(strings.TrimSpace(entry.ModelName)),
		seriesName:     strings.ToLower(strings.TrimSpace(entry.SeriesName)),
		generationName: strings.ToLower(strings.TrimSpace(entry.GenerationName)),
		yearMode:       entry.YearMode,
		yearFrom:       bicycleModelFitmentYearValue(entry.YearFrom),
		yearTo:         bicycleModelFitmentYearValue(entry.YearTo),
		marketCode:     strings.ToUpper(strings.TrimSpace(entry.MarketCode)),
	}
}

func bicycleModelFitmentYearValue(year *int) int {
	if year == nil {
		return 0
	}
	return *year
}

func activeAxleStandardCodes(
	standards []axleinterfacecatalog.BicycleAxleInterfaceStandard,
	position axleinterfacecatalog.Position,
) []string {
	codes := make([]string, 0, len(standards))
	for _, standard := range standards {
		if standard.Position != position || standard.LifecycleStatus != axleinterfacecatalog.LifecycleStatusActive {
			continue
		}
		code := strings.TrimSpace(standard.StandardCode)
		if code != "" {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	return codes
}

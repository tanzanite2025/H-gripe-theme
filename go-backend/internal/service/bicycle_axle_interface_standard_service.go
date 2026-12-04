package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrBicycleAxleInterfaceStandardNotFound  = errors.New("bicycle axle interface standard not found")
	ErrBicycleAxleInterfaceStandardDuplicate = errors.New("bicycle axle interface standard already exists")
	ErrBicycleAxleInterfaceStandardInvalid   = errors.New("bicycle axle interface standard is invalid")
	ErrBicycleAxleInterfaceStandardInUse     = errors.New("bicycle axle interface standard is in use")
)

type BicycleAxleInterfaceStandardService struct {
	repository     *repository.BicycleAxleInterfaceStandardRepository
	productService *ProductService
}

func (service *BicycleAxleInterfaceStandardService) ConfigureProductReferenceCacheInvalidation(products *ProductService) {
	service.productService = products
}

func (service *BicycleAxleInterfaceStandardService) invalidateReferencedProductCaches(standardCode string) error {
	if service.productService == nil {
		return nil
	}
	ids, err := service.productService.productRepo.FindProductIDsReferencingAxleInterfaceStandardCode(standardCode)
	if err != nil {
		return err
	}
	if err := service.productService.enqueueProductCacheInvalidationByIDs(ids, "axle_interface_standard_changed"); err != nil {
		return err
	}
	if _, err := service.productService.InvalidateProductCacheByIDsWithSource(ids, "axle_interface_standard_changed"); err != nil {
		return err
	}
	service.productService.invalidateStorefrontHTMLCache("axle interface standard changed")
	return nil
}

type BicycleAxleInterfaceStandardListInput struct {
	Page                 int
	PageSize             int
	Search               string
	Position             axleinterfacecatalog.Position
	AxleType             axleinterfacecatalog.AxleType
	LifecycleStatus      axleinterfacecatalog.LifecycleStatus
	IncludeReviewHistory bool
}

type BicycleAxleInterfaceStandardInput struct {
	StandardCode               string
	DisplayName                string
	Position                   axleinterfacecatalog.Position
	AxleType                   axleinterfacecatalog.AxleType
	HubOverLocknutDimensionMM  int
	DropoutInterfaceDiameterMM *float64
	InterfaceVariant           string
	Notes                      string
	SortOrder                  int
}

type BicycleAxleInterfaceSourceInput struct {
	SourceType         axleinterfacecatalog.SourceType
	PublisherName      string
	DocumentTitle      string
	SourceURL          string
	DocumentIdentifier string
	PageReference      string
	PublishedAt        *time.Time
	SourceVersion      string
}

type BicycleAxleInterfaceSourceReviewInput struct {
	ReviewStatus   axleinterfacecatalog.SourceReviewStatus
	ReviewedFields []string
	ReviewNotes    string
	ReviewerUserID uint
}

type BicycleAxleInterfaceStandardLifecycleInput struct {
	LifecycleStatus axleinterfacecatalog.LifecycleStatus
	ChangedByUserID uint
	Reason          string
}

func NewBicycleAxleInterfaceStandardService(
	standardRepository *repository.BicycleAxleInterfaceStandardRepository,
) *BicycleAxleInterfaceStandardService {
	return &BicycleAxleInterfaceStandardService{repository: standardRepository}
}

func (service *BicycleAxleInterfaceStandardService) List(
	input BicycleAxleInterfaceStandardListInput,
) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, int64, error) {
	if service == nil || service.repository == nil {
		return nil, 0, errors.New("bicycle axle interface standard service is unavailable")
	}
	if input.Page < 1 {
		input.Page = 1
	}
	if input.PageSize < 1 || input.PageSize > 100 {
		input.PageSize = 20
	}
	input.Search = strings.TrimSpace(input.Search)
	if len(input.Search) > 120 {
		return nil, 0, fmt.Errorf("%w: search exceeds 120 bytes", ErrBicycleAxleInterfaceStandardInvalid)
	}
	if input.Position != "" && input.Position != axleinterfacecatalog.PositionFront && input.Position != axleinterfacecatalog.PositionRear {
		return nil, 0, fmt.Errorf("%w: unsupported position %q", ErrBicycleAxleInterfaceStandardInvalid, input.Position)
	}
	if input.AxleType != "" && !isSupportedBicycleAxleInterfaceType(input.AxleType) {
		return nil, 0, fmt.Errorf("%w: unsupported axle_type %q", ErrBicycleAxleInterfaceStandardInvalid, input.AxleType)
	}
	if input.LifecycleStatus != "" && !isSupportedBicycleAxleInterfaceLifecycleStatus(input.LifecycleStatus) {
		return nil, 0, fmt.Errorf("%w: unsupported lifecycle_status %q", ErrBicycleAxleInterfaceStandardInvalid, input.LifecycleStatus)
	}
	var position *axleinterfacecatalog.Position
	if input.Position != "" {
		position = &input.Position
	}
	var axleType *axleinterfacecatalog.AxleType
	if input.AxleType != "" {
		axleType = &input.AxleType
	}
	var status *axleinterfacecatalog.LifecycleStatus
	if input.LifecycleStatus != "" {
		status = &input.LifecycleStatus
	}
	standards, total, err := service.repository.List(input.Page, input.PageSize, repository.BicycleAxleInterfaceStandardFilter{
		Search:               input.Search,
		Position:             position,
		AxleType:             axleType,
		LifecycleStatus:      status,
		IncludeReviewHistory: input.IncludeReviewHistory,
	})
	if err != nil {
		return nil, 0, err
	}
	for index := range standards {
		normalizeAxleInterfaceStandardAssociations(&standards[index])
	}
	return standards, total, nil
}

func (service *BicycleAxleInterfaceStandardService) Get(
	id uint,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if service == nil || service.repository == nil {
		return nil, errors.New("bicycle axle interface standard service is unavailable")
	}
	standard, err := service.repository.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBicycleAxleInterfaceStandardNotFound
	}
	if err == nil {
		normalizeAxleInterfaceStandardAssociations(standard)
	}
	return standard, err
}

func (service *BicycleAxleInterfaceStandardService) Create(
	input BicycleAxleInterfaceStandardInput,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if service == nil || service.repository == nil {
		return nil, errors.New("bicycle axle interface standard service is unavailable")
	}
	standard := bicycleAxleInterfaceStandardFromInput(input)
	standard.LifecycleStatus = axleinterfacecatalog.LifecycleStatusDraft
	if err := standard.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBicycleAxleInterfaceStandardInvalid, err)
	}
	if err := service.repository.Create(standard); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrBicycleAxleInterfaceStandardDuplicate
		}
		return nil, err
	}
	return service.Get(standard.ID)
}

func (service *BicycleAxleInterfaceStandardService) UpdateDraft(
	id uint,
	input BicycleAxleInterfaceStandardInput,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	existing, err := service.Get(id)
	if err != nil {
		return nil, err
	}
	if existing.LifecycleStatus != axleinterfacecatalog.LifecycleStatusDraft {
		return nil, fmt.Errorf("%w: only draft standards can change interface facts", ErrBicycleAxleInterfaceStandardInvalid)
	}
	for _, source := range existing.Sources {
		if source.ReviewStatus == axleinterfacecatalog.SourceReviewStatusVerified {
			return nil, fmt.Errorf("%w: interface facts cannot change after source verification", ErrBicycleAxleInterfaceStandardInvalid)
		}
	}
	standard := bicycleAxleInterfaceStandardFromInput(input)
	standard.ID = id
	standard.LifecycleStatus = existing.LifecycleStatus
	if err := standard.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBicycleAxleInterfaceStandardInvalid, err)
	}
	if err := service.repository.UpdateDraft(standard); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrBicycleAxleInterfaceStandardDuplicate
		}
		return nil, err
	}
	return service.Get(id)
}

func (service *BicycleAxleInterfaceStandardService) AddSource(
	standardID uint,
	input BicycleAxleInterfaceSourceInput,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	standard, err := service.Get(standardID)
	if err != nil {
		return nil, err
	}
	if standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusWithdrawn {
		return nil, fmt.Errorf("%w: withdrawn standards cannot receive new evidence", ErrBicycleAxleInterfaceStandardInvalid)
	}
	source := &axleinterfacecatalog.BicycleAxleInterfaceSource{
		StandardID:         standardID,
		SourceType:         input.SourceType,
		PublisherName:      input.PublisherName,
		DocumentTitle:      input.DocumentTitle,
		SourceURL:          input.SourceURL,
		DocumentIdentifier: input.DocumentIdentifier,
		PageReference:      input.PageReference,
		PublishedAt:        input.PublishedAt,
		SourceVersion:      input.SourceVersion,
		ReviewedFields:     []string{},
		ReviewStatus:       axleinterfacecatalog.SourceReviewStatusSubmitted,
	}
	if err := source.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBicycleAxleInterfaceStandardInvalid, err)
	}
	if err := service.repository.AddSource(source); err != nil {
		return nil, err
	}
	return service.Get(standardID)
}

func (service *BicycleAxleInterfaceStandardService) ReviewSource(
	standardID uint,
	sourceID uint,
	input BicycleAxleInterfaceSourceReviewInput,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	standard, err := service.Get(standardID)
	if err != nil {
		return nil, err
	}
	if standard.LifecycleStatus == axleinterfacecatalog.LifecycleStatusWithdrawn {
		return nil, fmt.Errorf("%w: withdrawn standards cannot change source review", ErrBicycleAxleInterfaceStandardInvalid)
	}
	source, err := service.repository.FindSource(standardID, sourceID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBicycleAxleInterfaceStandardNotFound
	}
	if err != nil {
		return nil, err
	}
	if source.ReviewStatus != axleinterfacecatalog.SourceReviewStatusSubmitted {
		return nil, fmt.Errorf("%w: only submitted source evidence can be reviewed", ErrBicycleAxleInterfaceStandardInvalid)
	}
	if input.ReviewStatus != axleinterfacecatalog.SourceReviewStatusVerified &&
		input.ReviewStatus != axleinterfacecatalog.SourceReviewStatusRejected {
		return nil, fmt.Errorf("%w: source review must verify or reject the submitted evidence", ErrBicycleAxleInterfaceStandardInvalid)
	}
	source.ReviewStatus = input.ReviewStatus
	source.ReviewedFields = input.ReviewedFields
	source.ReviewNotes = strings.TrimSpace(input.ReviewNotes)
	if input.ReviewStatus == axleinterfacecatalog.SourceReviewStatusVerified {
		if input.ReviewerUserID == 0 {
			return nil, fmt.Errorf("%w: reviewer identity is required", ErrBicycleAxleInterfaceStandardInvalid)
		}
		verifiedAt := time.Now().UTC()
		source.VerifiedAt = &verifiedAt
		source.VerifiedByUserID = &input.ReviewerUserID
	} else {
		if source.ReviewNotes == "" {
			return nil, fmt.Errorf("%w: rejecting source evidence requires review notes", ErrBicycleAxleInterfaceStandardInvalid)
		}
		source.VerifiedAt = nil
		source.VerifiedByUserID = nil
	}
	if err := source.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBicycleAxleInterfaceStandardInvalid, err)
	}
	if err := service.repository.UpdateSourceReview(
		source.ID,
		source.ReviewStatus,
		source.ReviewedFields,
		source.ReviewNotes,
		source.VerifiedAt,
		source.VerifiedByUserID,
	); err != nil {
		return nil, err
	}
	if err := service.invalidateReferencedProductCaches(standard.StandardCode); err != nil {
		return nil, err
	}
	return service.Get(standardID)
}

func (service *BicycleAxleInterfaceStandardService) UpdateLifecycleStatus(
	id uint,
	input BicycleAxleInterfaceStandardLifecycleInput,
) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	standard, err := service.Get(id)
	if err != nil {
		return nil, err
	}
	if input.ChangedByUserID == 0 {
		return nil, fmt.Errorf("%w: status change actor is required", ErrBicycleAxleInterfaceStandardInvalid)
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if !canChangeAxleInterfaceStandardStatus(standard.LifecycleStatus, input.LifecycleStatus) {
		return nil, fmt.Errorf("%w: lifecycle transition %s -> %s is not allowed", ErrBicycleAxleInterfaceStandardInvalid, standard.LifecycleStatus, input.LifecycleStatus)
	}
	if input.Reason == "" {
		return nil, fmt.Errorf("%w: every lifecycle change requires an audit reason", ErrBicycleAxleInterfaceStandardInvalid)
	}
	if input.LifecycleStatus == axleinterfacecatalog.LifecycleStatusActive {
		if standard.DropoutInterfaceDiameterMM == nil || !hasCompleteVerifiedAxleInterfaceSource(standard) {
			return nil, fmt.Errorf("%w: activation requires complete verified source evidence", ErrBicycleAxleInterfaceStandardInvalid)
		}
	}
	if err := service.repository.UpdateLifecycleStatus(
		id,
		standard.LifecycleStatus,
		input.LifecycleStatus,
		input.ChangedByUserID,
		input.Reason,
	); err != nil {
		return nil, err
	}
	if err := service.invalidateReferencedProductCaches(standard.StandardCode); err != nil {
		return nil, err
	}
	return service.Get(id)
}

func bicycleAxleInterfaceStandardFromInput(
	input BicycleAxleInterfaceStandardInput,
) *axleinterfacecatalog.BicycleAxleInterfaceStandard {
	return &axleinterfacecatalog.BicycleAxleInterfaceStandard{
		StandardCode:               input.StandardCode,
		DisplayName:                input.DisplayName,
		Position:                   input.Position,
		AxleType:                   input.AxleType,
		HubOverLocknutDimensionMM:  input.HubOverLocknutDimensionMM,
		DropoutInterfaceDiameterMM: input.DropoutInterfaceDiameterMM,
		InterfaceVariant:           input.InterfaceVariant,
		LifecycleStatus:            axleinterfacecatalog.LifecycleStatusDraft,
		Notes:                      input.Notes,
		SortOrder:                  input.SortOrder,
	}
}

func normalizeAxleInterfaceStandardAssociations(standard *axleinterfacecatalog.BicycleAxleInterfaceStandard) {
	if standard.Sources == nil {
		standard.Sources = []axleinterfacecatalog.BicycleAxleInterfaceSource{}
	}
	if standard.StatusEvents == nil {
		standard.StatusEvents = []axleinterfacecatalog.StandardStatusEvent{}
	}
}

func hasCompleteVerifiedAxleInterfaceSource(standard *axleinterfacecatalog.BicycleAxleInterfaceStandard) bool {
	if standard == nil {
		return false
	}
	for index := range standard.Sources {
		source := &standard.Sources[index]
		if source.ReviewStatus != axleinterfacecatalog.SourceReviewStatusVerified || !source.CoversAllInterfaceFields() {
			continue
		}
		if standard.InterfaceVariant != "" && !source.ReviewedField("interface_variant") {
			continue
		}
		return true
	}
	return false
}

func canChangeAxleInterfaceStandardStatus(
	current axleinterfacecatalog.LifecycleStatus,
	next axleinterfacecatalog.LifecycleStatus,
) bool {
	switch current {
	case axleinterfacecatalog.LifecycleStatusDraft:
		return next == axleinterfacecatalog.LifecycleStatusActive || next == axleinterfacecatalog.LifecycleStatusWithdrawn
	case axleinterfacecatalog.LifecycleStatusActive:
		return next == axleinterfacecatalog.LifecycleStatusRetired || next == axleinterfacecatalog.LifecycleStatusWithdrawn
	case axleinterfacecatalog.LifecycleStatusRetired:
		return next == axleinterfacecatalog.LifecycleStatusActive || next == axleinterfacecatalog.LifecycleStatusWithdrawn
	default:
		return false
	}
}

func isSupportedBicycleAxleInterfaceType(axleType axleinterfacecatalog.AxleType) bool {
	switch axleType {
	case axleinterfacecatalog.AxleTypeQuickRelease,
		axleinterfacecatalog.AxleTypeThruAxle,
		axleinterfacecatalog.AxleTypeBoltOn,
		axleinterfacecatalog.AxleTypeOther:
		return true
	default:
		return false
	}
}

func isSupportedBicycleAxleInterfaceLifecycleStatus(status axleinterfacecatalog.LifecycleStatus) bool {
	switch status {
	case axleinterfacecatalog.LifecycleStatusDraft,
		axleinterfacecatalog.LifecycleStatusActive,
		axleinterfacecatalog.LifecycleStatusRetired,
		axleinterfacecatalog.LifecycleStatusWithdrawn:
		return true
	default:
		return false
	}
}

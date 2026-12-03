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
	ErrFitmentEvidenceInvalid  = errors.New("fitment source evidence is invalid")
	ErrFitmentEvidenceNotFound = errors.New("fitment source evidence not found")
)

type FitmentAxleInterfaceStandardEvidenceService struct {
	frameEntries   *FrameFitmentEntryService
	forkEntries    *ForkFitmentEntryService
	frameRelations *repository.FitmentFrameAxleInterfaceStandardRepository
	forkRelations  *repository.FitmentForkAxleInterfaceStandardRepository
	evidenceRepo   *repository.FitmentAxleInterfaceStandardEvidenceRepository
}

type FitmentSourceEvidenceInput struct {
	SourceType         fitmentcatalogdomain.EvidenceSourceType
	PublisherName      string
	DocumentTitle      string
	SourceURL          string
	DocumentIdentifier string
	PageReference      string
	PublishedAt        *time.Time
	SourceVersion      string
	ApplicabilityScope string
}

type FitmentEvidenceReviewInput struct {
	ReviewStatus   fitmentcatalogdomain.EvidenceReviewStatus
	ReviewedFields []string
	ReviewNotes    string
}

func NewFitmentAxleInterfaceStandardEvidenceService(
	frameEntries *FrameFitmentEntryService,
	forkEntries *ForkFitmentEntryService,
	frameRelations *repository.FitmentFrameAxleInterfaceStandardRepository,
	forkRelations *repository.FitmentForkAxleInterfaceStandardRepository,
	evidenceRepo *repository.FitmentAxleInterfaceStandardEvidenceRepository,
) *FitmentAxleInterfaceStandardEvidenceService {
	return &FitmentAxleInterfaceStandardEvidenceService{
		frameEntries:   frameEntries,
		forkEntries:    forkEntries,
		frameRelations: frameRelations,
		forkRelations:  forkRelations,
		evidenceRepo:   evidenceRepo,
	}
}

func (s *FitmentAxleInterfaceStandardEvidenceService) ListFrameEvidence(frameEntryID uint) ([]repository.FrameFitmentEvidenceRelationBundle, error) {
	if s == nil || s.frameEntries == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if _, err := s.frameEntries.Get(frameEntryID); err != nil {
		return nil, err
	}
	bundles, err := s.evidenceRepo.ListFrameEvidenceBundles(frameEntryID)
	if bundles == nil && err == nil {
		bundles = []repository.FrameFitmentEvidenceRelationBundle{}
	}
	return bundles, err
}

func (s *FitmentAxleInterfaceStandardEvidenceService) ListForkEvidence(forkEntryID uint) ([]repository.ForkFitmentEvidenceRelationBundle, error) {
	if s == nil || s.forkEntries == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if _, err := s.forkEntries.Get(forkEntryID); err != nil {
		return nil, err
	}
	bundles, err := s.evidenceRepo.ListForkEvidenceBundles(forkEntryID)
	if bundles == nil && err == nil {
		bundles = []repository.ForkFitmentEvidenceRelationBundle{}
	}
	return bundles, err
}

func (s *FitmentAxleInterfaceStandardEvidenceService) CreateFrameEvidence(frameEntryID, relationID, submitterUserID uint, input FitmentSourceEvidenceInput) (*fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence, error) {
	if s == nil || s.frameEntries == nil || s.frameRelations == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if submitterUserID == 0 {
		return nil, fmt.Errorf("%w: authenticated submitter is required", ErrFitmentEvidenceInvalid)
	}
	entry, err := s.frameEntries.Get(frameEntryID)
	if err != nil {
		return nil, err
	}
	relation, err := s.frameRelations.FindRelation(frameEntryID, relationID)
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && !relation.IsActive {
		return nil, ErrFitmentEvidenceNotFound
	}
	if err != nil {
		return nil, err
	}
	standardCode, lifecycleStatus, ok := frameStandardReference(entry, relation.StandardID)
	if !ok || (lifecycleStatus != axleinterfacecatalog.LifecycleStatusActive && lifecycleStatus != axleinterfacecatalog.LifecycleStatusRetired) {
		return nil, fmt.Errorf("%w: only active or retired axle standards can receive frame evidence", ErrFitmentEvidenceInvalid)
	}
	source := &fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence{
		RelationID: relationID,
		AxleInterfaceStandardEvidenceFields: fitmentcatalogdomain.AxleInterfaceStandardEvidenceFields{
			SourceType:            input.SourceType,
			PublisherName:         input.PublisherName,
			DocumentTitle:         input.DocumentTitle,
			SourceURL:             input.SourceURL,
			DocumentIdentifier:    input.DocumentIdentifier,
			PageReference:         input.PageReference,
			PublishedAt:           input.PublishedAt,
			SourceVersion:         input.SourceVersion,
			ApplicabilityScope:    input.ApplicabilityScope,
			ApplicabilitySnapshot: fitmentcatalogdomain.NewFrameFitmentClaimSnapshot(entry, standardCode),
			ReviewStatus:          fitmentcatalogdomain.EvidenceReviewSubmitted,
			SubmittedByUserID:     &submitterUserID,
		},
	}
	if err := source.ValidateForSubmission(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFitmentEvidenceInvalid, err)
	}
	if err := s.evidenceRepo.CreateFrameEvidence(source); err != nil {
		return nil, err
	}
	return source, nil
}

func (s *FitmentAxleInterfaceStandardEvidenceService) CreateForkEvidence(forkEntryID, relationID, submitterUserID uint, input FitmentSourceEvidenceInput) (*fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence, error) {
	if s == nil || s.forkEntries == nil || s.forkRelations == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if submitterUserID == 0 {
		return nil, fmt.Errorf("%w: authenticated submitter is required", ErrFitmentEvidenceInvalid)
	}
	entry, err := s.forkEntries.Get(forkEntryID)
	if err != nil {
		return nil, err
	}
	relation, err := s.forkRelations.FindRelation(forkEntryID, relationID)
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && !relation.IsActive {
		return nil, ErrFitmentEvidenceNotFound
	}
	if err != nil {
		return nil, err
	}
	standardCode, lifecycleStatus, ok := forkStandardReference(entry, relation.StandardID)
	if !ok || (lifecycleStatus != axleinterfacecatalog.LifecycleStatusActive && lifecycleStatus != axleinterfacecatalog.LifecycleStatusRetired) {
		return nil, fmt.Errorf("%w: only active or retired axle standards can receive fork evidence", ErrFitmentEvidenceInvalid)
	}
	source := &fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence{
		RelationID: relationID,
		AxleInterfaceStandardEvidenceFields: fitmentcatalogdomain.AxleInterfaceStandardEvidenceFields{
			SourceType:            input.SourceType,
			PublisherName:         input.PublisherName,
			DocumentTitle:         input.DocumentTitle,
			SourceURL:             input.SourceURL,
			DocumentIdentifier:    input.DocumentIdentifier,
			PageReference:         input.PageReference,
			PublishedAt:           input.PublishedAt,
			SourceVersion:         input.SourceVersion,
			ApplicabilityScope:    input.ApplicabilityScope,
			ApplicabilitySnapshot: fitmentcatalogdomain.NewForkFitmentClaimSnapshot(entry, standardCode),
			ReviewStatus:          fitmentcatalogdomain.EvidenceReviewSubmitted,
			SubmittedByUserID:     &submitterUserID,
		},
	}
	if err := source.ValidateForSubmission(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFitmentEvidenceInvalid, err)
	}
	if err := s.evidenceRepo.CreateForkEvidence(source); err != nil {
		return nil, err
	}
	return source, nil
}

func (s *FitmentAxleInterfaceStandardEvidenceService) ReviewFrameEvidence(frameEntryID, evidenceID, reviewerUserID uint, input FitmentEvidenceReviewInput) (*fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence, error) {
	if s == nil || s.frameEntries == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if reviewerUserID == 0 {
		return nil, fmt.Errorf("%w: authenticated reviewer is required", ErrFitmentEvidenceInvalid)
	}
	entry, err := s.frameEntries.Get(frameEntryID)
	if err != nil {
		return nil, err
	}
	input, err = validateEvidenceReviewInput(input)
	if err != nil {
		return nil, err
	}
	var reviewed *fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence
	err = s.evidenceRepo.Transaction(func(tx *gorm.DB) error {
		repo := s.evidenceRepo.WithTx(tx)
		source, err := repo.FindFrameEvidenceForUpdate(frameEntryID, evidenceID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrFitmentEvidenceNotFound
		}
		if err != nil {
			return err
		}
		if err := validateEvidenceTransition(source.ReviewStatus, input.ReviewStatus); err != nil {
			return err
		}
		if input.ReviewStatus == fitmentcatalogdomain.EvidenceReviewVerified {
			relation, err := s.frameRelations.WithTx(tx).FindRelation(frameEntryID, source.RelationID)
			if err != nil {
				return ErrFitmentEvidenceNotFound
			}
			standardCode, lifecycleStatus, ok := frameStandardReference(entry, relation.StandardID)
			if lifecycleStatus != axleinterfacecatalog.LifecycleStatusActive && lifecycleStatus != axleinterfacecatalog.LifecycleStatusRetired {
				return fmt.Errorf("%w: withdrawn axle standards cannot be used to verify frame evidence", ErrFitmentEvidenceInvalid)
			}
			if !ok || !reflect.DeepEqual(source.ApplicabilitySnapshot, fitmentcatalogdomain.NewFrameFitmentClaimSnapshot(entry, standardCode)) {
				return fmt.Errorf("%w: evidence does not cover the current frame identity and scope; submit a new source record", ErrFitmentEvidenceInvalid)
			}
			if err := source.ValidateVerification(input.ReviewedFields); err != nil {
				return fmt.Errorf("%w: %v", ErrFitmentEvidenceInvalid, err)
			}
			source.VerifiedAt = fitmentEvidenceTimePointer(time.Now().UTC())
			source.VerifiedByUserID = &reviewerUserID
		} else {
			source.VerifiedAt = nil
			source.VerifiedByUserID = nil
		}
		previousStatus := source.ReviewStatus
		source.ReviewStatus = input.ReviewStatus
		event := &fitmentcatalogdomain.FrameAxleInterfaceStandardEvidenceReviewEvent{
			EvidenceID: source.ID,
			EvidenceReviewEventFields: fitmentcatalogdomain.EvidenceReviewEventFields{
				PreviousStatus: previousStatus,
				NewStatus:      input.ReviewStatus,
				ReviewerUserID: reviewerUserID,
				ReviewedFields: input.ReviewedFields,
				ReviewNotes:    input.ReviewNotes,
				CreatedAt:      time.Now().UTC(),
			},
		}
		if err := repo.CreateFrameReviewEvent(event); err != nil {
			return err
		}
		if err := repo.UpdateFrameEvidenceReview(source); err != nil {
			return err
		}
		reviewed = source
		return nil
	})
	return reviewed, err
}

func (s *FitmentAxleInterfaceStandardEvidenceService) ReviewForkEvidence(forkEntryID, evidenceID, reviewerUserID uint, input FitmentEvidenceReviewInput) (*fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence, error) {
	if s == nil || s.forkEntries == nil || s.evidenceRepo == nil {
		return nil, errors.New("fitment source evidence service is unavailable")
	}
	if reviewerUserID == 0 {
		return nil, fmt.Errorf("%w: authenticated reviewer is required", ErrFitmentEvidenceInvalid)
	}
	entry, err := s.forkEntries.Get(forkEntryID)
	if err != nil {
		return nil, err
	}
	input, err = validateEvidenceReviewInput(input)
	if err != nil {
		return nil, err
	}
	var reviewed *fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence
	err = s.evidenceRepo.Transaction(func(tx *gorm.DB) error {
		repo := s.evidenceRepo.WithTx(tx)
		source, err := repo.FindForkEvidenceForUpdate(forkEntryID, evidenceID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrFitmentEvidenceNotFound
		}
		if err != nil {
			return err
		}
		if err := validateEvidenceTransition(source.ReviewStatus, input.ReviewStatus); err != nil {
			return err
		}
		if input.ReviewStatus == fitmentcatalogdomain.EvidenceReviewVerified {
			relation, err := s.forkRelations.WithTx(tx).FindRelation(forkEntryID, source.RelationID)
			if err != nil {
				return ErrFitmentEvidenceNotFound
			}
			standardCode, lifecycleStatus, ok := forkStandardReference(entry, relation.StandardID)
			if lifecycleStatus != axleinterfacecatalog.LifecycleStatusActive && lifecycleStatus != axleinterfacecatalog.LifecycleStatusRetired {
				return fmt.Errorf("%w: withdrawn axle standards cannot be used to verify fork evidence", ErrFitmentEvidenceInvalid)
			}
			if !ok || !reflect.DeepEqual(source.ApplicabilitySnapshot, fitmentcatalogdomain.NewForkFitmentClaimSnapshot(entry, standardCode)) {
				return fmt.Errorf("%w: evidence does not cover the current fork identity and scope; submit a new source record", ErrFitmentEvidenceInvalid)
			}
			if err := source.ValidateVerification(input.ReviewedFields); err != nil {
				return fmt.Errorf("%w: %v", ErrFitmentEvidenceInvalid, err)
			}
			source.VerifiedAt = fitmentEvidenceTimePointer(time.Now().UTC())
			source.VerifiedByUserID = &reviewerUserID
		} else {
			source.VerifiedAt = nil
			source.VerifiedByUserID = nil
		}
		previousStatus := source.ReviewStatus
		source.ReviewStatus = input.ReviewStatus
		event := &fitmentcatalogdomain.ForkAxleInterfaceStandardEvidenceReviewEvent{
			EvidenceID: source.ID,
			EvidenceReviewEventFields: fitmentcatalogdomain.EvidenceReviewEventFields{
				PreviousStatus: previousStatus,
				NewStatus:      input.ReviewStatus,
				ReviewerUserID: reviewerUserID,
				ReviewedFields: input.ReviewedFields,
				ReviewNotes:    input.ReviewNotes,
				CreatedAt:      time.Now().UTC(),
			},
		}
		if err := repo.CreateForkReviewEvent(event); err != nil {
			return err
		}
		if err := repo.UpdateForkEvidenceReview(source); err != nil {
			return err
		}
		reviewed = source
		return nil
	})
	return reviewed, err
}

func validateEvidenceReviewInput(input FitmentEvidenceReviewInput) (FitmentEvidenceReviewInput, error) {
	input.ReviewNotes = strings.TrimSpace(input.ReviewNotes)
	switch input.ReviewStatus {
	case fitmentcatalogdomain.EvidenceReviewVerified:
		if len(input.ReviewedFields) == 0 {
			input.ReviewedFields = []string{}
		}
	case fitmentcatalogdomain.EvidenceReviewRejected, fitmentcatalogdomain.EvidenceReviewWithdrawn:
		if input.ReviewNotes == "" {
			return input, fmt.Errorf("%w: review_notes are required for rejection or withdrawal", ErrFitmentEvidenceInvalid)
		}
		input.ReviewedFields = []string{}
	default:
		return input, fmt.Errorf("%w: review_status must be verified, rejected, or withdrawn", ErrFitmentEvidenceInvalid)
	}
	return input, nil
}

func validateEvidenceTransition(current, next fitmentcatalogdomain.EvidenceReviewStatus) error {
	if current == fitmentcatalogdomain.EvidenceReviewSubmitted {
		if next == fitmentcatalogdomain.EvidenceReviewVerified || next == fitmentcatalogdomain.EvidenceReviewRejected || next == fitmentcatalogdomain.EvidenceReviewWithdrawn {
			return nil
		}
	}
	if (current == fitmentcatalogdomain.EvidenceReviewVerified || current == fitmentcatalogdomain.EvidenceReviewRejected) && next == fitmentcatalogdomain.EvidenceReviewWithdrawn {
		return nil
	}
	return fmt.Errorf("%w: review transition %q to %q is not allowed", ErrFitmentEvidenceInvalid, current, next)
}

func frameStandardReference(entry *fitmentcatalogdomain.FrameFitmentEntry, standardID uint) (string, axleinterfacecatalog.LifecycleStatus, bool) {
	if entry == nil {
		return "", "", false
	}
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.ID == standardID {
			return standard.StandardCode, standard.LifecycleStatus, true
		}
	}
	return "", "", false
}

func forkStandardReference(entry *fitmentcatalogdomain.ForkFitmentEntry, standardID uint) (string, axleinterfacecatalog.LifecycleStatus, bool) {
	if entry == nil {
		return "", "", false
	}
	for _, standard := range entry.AxleInterfaceStandards {
		if standard.ID == standardID {
			return standard.StandardCode, standard.LifecycleStatus, true
		}
	}
	return "", "", false
}

func fitmentEvidenceTimePointer(value time.Time) *time.Time {
	return &value
}

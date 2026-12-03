package repository

import (
	"errors"
	"time"

	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FitmentAxleInterfaceStandardEvidenceRepository struct {
	db *gorm.DB
}

type FrameFitmentEvidenceRelationBundle struct {
	RelationID   uint                                                      `json:"relation_id"`
	StandardID   uint                                                      `json:"standard_id"`
	StandardCode string                                                    `json:"standard_code"`
	DisplayName  string                                                    `json:"display_name"`
	IsActive     bool                                                      `json:"is_active"`
	Evidence     []fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence `json:"evidence"`
}

type ForkFitmentEvidenceRelationBundle struct {
	RelationID   uint                                                     `json:"relation_id"`
	StandardID   uint                                                     `json:"standard_id"`
	StandardCode string                                                   `json:"standard_code"`
	DisplayName  string                                                   `json:"display_name"`
	IsActive     bool                                                     `json:"is_active"`
	Evidence     []fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence `json:"evidence"`
}

func NewFitmentAxleInterfaceStandardEvidenceRepository(db *gorm.DB) *FitmentAxleInterfaceStandardEvidenceRepository {
	return &FitmentAxleInterfaceStandardEvidenceRepository{db: db}
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) WithTx(tx *gorm.DB) *FitmentAxleInterfaceStandardEvidenceRepository {
	return &FitmentAxleInterfaceStandardEvidenceRepository{db: tx}
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) ListFrameEvidenceBundles(frameEntryID uint) ([]FrameFitmentEvidenceRelationBundle, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fitment source evidence repository is unavailable")
	}
	var bundles []FrameFitmentEvidenceRelationBundle
	err := repository.db.Table("fitment_frame_axle_interface_standards relation").
		Select("relation.id AS relation_id, relation.standard_id, relation.is_active, standard.standard_code, standard.display_name").
		Joins("JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id").
		Where("relation.frame_entry_id = ?", frameEntryID).
		Order("relation.id ASC").
		Scan(&bundles).Error
	if err != nil {
		return nil, err
	}
	for index := range bundles {
		bundles[index].Evidence, err = repository.listFrameEvidenceForRelation(bundles[index].RelationID)
		if err != nil {
			return nil, err
		}
		if bundles[index].Evidence == nil {
			bundles[index].Evidence = []fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence{}
		}
	}
	return bundles, nil
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) ListForkEvidenceBundles(forkEntryID uint) ([]ForkFitmentEvidenceRelationBundle, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fitment source evidence repository is unavailable")
	}
	var bundles []ForkFitmentEvidenceRelationBundle
	err := repository.db.Table("fitment_fork_axle_interface_standards relation").
		Select("relation.id AS relation_id, relation.standard_id, relation.is_active, standard.standard_code, standard.display_name").
		Joins("JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id").
		Where("relation.fork_entry_id = ?", forkEntryID).
		Order("relation.id ASC").
		Scan(&bundles).Error
	if err != nil {
		return nil, err
	}
	for index := range bundles {
		bundles[index].Evidence, err = repository.listForkEvidenceForRelation(bundles[index].RelationID)
		if err != nil {
			return nil, err
		}
		if bundles[index].Evidence == nil {
			bundles[index].Evidence = []fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence{}
		}
	}
	return bundles, nil
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) listFrameEvidenceForRelation(relationID uint) ([]fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence, error) {
	var sources []fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence
	err := repository.db.Where("relation_id = ?", relationID).Order("id DESC").Find(&sources).Error
	if err != nil || len(sources) == 0 {
		return sources, err
	}
	ids := make([]uint, 0, len(sources))
	for _, source := range sources {
		ids = append(ids, source.ID)
	}
	var events []fitmentcatalogdomain.FrameAxleInterfaceStandardEvidenceReviewEvent
	if err := repository.db.Where("evidence_id IN ?", ids).Order("id DESC").Find(&events).Error; err != nil {
		return nil, err
	}
	byEvidenceID := make(map[uint][]fitmentcatalogdomain.EvidenceReviewEventFields, len(sources))
	for _, event := range events {
		byEvidenceID[event.EvidenceID] = append(byEvidenceID[event.EvidenceID], event.EvidenceReviewEventFields)
	}
	for index := range sources {
		sources[index].ReviewEvents = byEvidenceID[sources[index].ID]
		if sources[index].ReviewEvents == nil {
			sources[index].ReviewEvents = []fitmentcatalogdomain.EvidenceReviewEventFields{}
		}
	}
	return sources, nil
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) listForkEvidenceForRelation(relationID uint) ([]fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence, error) {
	var sources []fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence
	err := repository.db.Where("relation_id = ?", relationID).Order("id DESC").Find(&sources).Error
	if err != nil || len(sources) == 0 {
		return sources, err
	}
	ids := make([]uint, 0, len(sources))
	for _, source := range sources {
		ids = append(ids, source.ID)
	}
	var events []fitmentcatalogdomain.ForkAxleInterfaceStandardEvidenceReviewEvent
	if err := repository.db.Where("evidence_id IN ?", ids).Order("id DESC").Find(&events).Error; err != nil {
		return nil, err
	}
	byEvidenceID := make(map[uint][]fitmentcatalogdomain.EvidenceReviewEventFields, len(sources))
	for _, event := range events {
		byEvidenceID[event.EvidenceID] = append(byEvidenceID[event.EvidenceID], event.EvidenceReviewEventFields)
	}
	for index := range sources {
		sources[index].ReviewEvents = byEvidenceID[sources[index].ID]
		if sources[index].ReviewEvents == nil {
			sources[index].ReviewEvents = []fitmentcatalogdomain.EvidenceReviewEventFields{}
		}
	}
	return sources, nil
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) CreateFrameEvidence(source *fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence) error {
	if repository == nil || repository.db == nil {
		return errors.New("fitment source evidence repository is unavailable")
	}
	return repository.db.Create(source).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) CreateForkEvidence(source *fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence) error {
	if repository == nil || repository.db == nil {
		return errors.New("fitment source evidence repository is unavailable")
	}
	return repository.db.Create(source).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) FindFrameEvidenceForUpdate(frameEntryID, evidenceID uint) (*fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fitment source evidence repository is unavailable")
	}
	var source fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence
	err := repository.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Joins("JOIN fitment_frame_axle_interface_standards relation ON relation.id = fitment_frame_axle_interface_standard_evidence.relation_id").
		Where("relation.frame_entry_id = ? AND fitment_frame_axle_interface_standard_evidence.id = ?", frameEntryID, evidenceID).
		First(&source).Error
	return &source, err
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) FindForkEvidenceForUpdate(forkEntryID, evidenceID uint) (*fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fitment source evidence repository is unavailable")
	}
	var source fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence
	err := repository.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Joins("JOIN fitment_fork_axle_interface_standards relation ON relation.id = fitment_fork_axle_interface_standard_evidence.relation_id").
		Where("relation.fork_entry_id = ? AND fitment_fork_axle_interface_standard_evidence.id = ?", forkEntryID, evidenceID).
		First(&source).Error
	return &source, err
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) UpdateFrameEvidenceReview(source *fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence) error {
	return repository.db.Model(&fitmentcatalogdomain.FrameAxleInterfaceStandardEvidence{}).
		Where("id = ?", source.ID).
		Updates(map[string]interface{}{
			"review_status":       source.ReviewStatus,
			"verified_at":         source.VerifiedAt,
			"verified_by_user_id": source.VerifiedByUserID,
			"updated_at":          time.Now().UTC(),
		}).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) UpdateForkEvidenceReview(source *fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence) error {
	return repository.db.Model(&fitmentcatalogdomain.ForkAxleInterfaceStandardEvidence{}).
		Where("id = ?", source.ID).
		Updates(map[string]interface{}{
			"review_status":       source.ReviewStatus,
			"verified_at":         source.VerifiedAt,
			"verified_by_user_id": source.VerifiedByUserID,
			"updated_at":          time.Now().UTC(),
		}).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) CreateFrameReviewEvent(event *fitmentcatalogdomain.FrameAxleInterfaceStandardEvidenceReviewEvent) error {
	return repository.db.Create(event).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) CreateForkReviewEvent(event *fitmentcatalogdomain.ForkAxleInterfaceStandardEvidenceReviewEvent) error {
	return repository.db.Create(event).Error
}

func (repository *FitmentAxleInterfaceStandardEvidenceRepository) Transaction(fn func(*gorm.DB) error) error {
	if repository == nil || repository.db == nil {
		return errors.New("fitment source evidence repository is unavailable")
	}
	return repository.db.Transaction(fn)
}

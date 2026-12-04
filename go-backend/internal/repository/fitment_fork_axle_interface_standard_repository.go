package repository

import (
	"database/sql"
	"errors"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FitmentForkAxleInterfaceStandardRepository struct {
	db *gorm.DB
}

func NewFitmentForkAxleInterfaceStandardRepository(db *gorm.DB) *FitmentForkAxleInterfaceStandardRepository {
	return &FitmentForkAxleInterfaceStandardRepository{db: db}
}

func (repository *FitmentForkAxleInterfaceStandardRepository) WithTx(tx *gorm.DB) *FitmentForkAxleInterfaceStandardRepository {
	return &FitmentForkAxleInterfaceStandardRepository{db: tx}
}

func (repository *FitmentForkAxleInterfaceStandardRepository) FindRelation(forkEntryID, relationID uint) (*fitmentcatalogdomain.ForkAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	var relation fitmentcatalogdomain.ForkAxleInterfaceStandard
	if err := repository.db.Where("id = ? AND fork_entry_id = ?", relationID, forkEntryID).First(&relation).Error; err != nil {
		return nil, err
	}
	return &relation, nil
}

func (repository *FitmentForkAxleInterfaceStandardRepository) FindRelationByStandardID(forkEntryID, standardID uint) (*fitmentcatalogdomain.ForkAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	var relation fitmentcatalogdomain.ForkAxleInterfaceStandard
	if err := repository.db.Where("fork_entry_id = ? AND standard_id = ? AND is_active", forkEntryID, standardID).First(&relation).Error; err != nil {
		return nil, err
	}
	return &relation, nil
}

func (repository *FitmentForkAxleInterfaceStandardRepository) ListForFork(forkEntryID uint) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	standards := make([]axleinterfacecatalog.BicycleAxleInterfaceStandard, 0)
	err := repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).
		Joins("JOIN fitment_fork_axle_interface_standards AS link ON link.standard_id = bicycle_axle_interface_standards.id").
		Where("link.fork_entry_id = ? AND link.is_active", forkEntryID).
		Order("bicycle_axle_interface_standards.sort_order ASC, bicycle_axle_interface_standards.standard_code ASC").
		Find(&standards).Error
	return standards, err
}

func (repository *FitmentForkAxleInterfaceStandardRepository) CountForkReferencesByForkIDs(forkEntryIDs []uint) (map[uint]int, error) {
	counts := make(map[uint]int, len(forkEntryIDs))
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	if len(forkEntryIDs) == 0 {
		return counts, nil
	}
	var rows []struct {
		ForkEntryID uint
		Count       int64
	}
	err := repository.db.Table("fitment_fork_axle_interface_standards").
		Select("fork_entry_id, COUNT(*) AS count").
		Where("fork_entry_id IN ? AND is_active", forkEntryIDs).
		Group("fork_entry_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.ForkEntryID] = int(row.Count)
	}
	return counts, nil
}

func (repository *FitmentForkAxleInterfaceStandardRepository) ReplaceForkStandards(forkEntryID uint, standardIDs []uint) error {
	if repository == nil || repository.db == nil {
		return errors.New("fork axle interface standard repository is unavailable")
	}
	var current []uint
	if err := repository.db.Table("fitment_fork_axle_interface_standards").
		Where("fork_entry_id = ? AND is_active", forkEntryID).
		Pluck("standard_id", &current).Error; err != nil {
		return err
	}
	requested := make(map[uint]struct{}, len(standardIDs))
	for _, standardID := range standardIDs {
		requested[standardID] = struct{}{}
	}
	currentIDs := make(map[uint]struct{}, len(current))
	for _, standardID := range current {
		currentIDs[standardID] = struct{}{}
		if _, retained := requested[standardID]; !retained {
			if err := repository.db.Model(&fitmentcatalogdomain.ForkAxleInterfaceStandard{}).
				Where("fork_entry_id = ? AND standard_id = ?", forkEntryID, standardID).
				Updates(map[string]interface{}{"is_active": false, "updated_at": time.Now().UTC()}).Error; err != nil {
				return err
			}
		}
	}
	for _, standardID := range standardIDs {
		if _, exists := currentIDs[standardID]; exists {
			continue
		}
		if err := repository.db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "fork_entry_id"}, {Name: "standard_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"is_active":  true,
				"updated_at": time.Now().UTC(),
			}),
		}).Create(&fitmentcatalogdomain.ForkAxleInterfaceStandard{
			ForkEntryID: forkEntryID,
			StandardID:  standardID,
			IsActive:    true,
			CreatedAt:   time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (repository *FitmentForkAxleInterfaceStandardRepository) HasCurrentVerifiedEvidence(forkEntryID uint) (bool, error) {
	if repository == nil || repository.db == nil {
		return false, errors.New("fork axle interface standard repository is unavailable")
	}
	var hasInvalidRelation bool
	err := repository.db.Raw(`
SELECT EXISTS (
    SELECT 1
    FROM fitment_fork_entries fork
    WHERE fork.id = ? AND fork.deleted_at IS NULL
      AND EXISTS (
          SELECT 1
          FROM fitment_fork_axle_interface_standards relation
          JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
          WHERE relation.fork_entry_id = fork.id AND relation.is_active
            AND standard.lifecycle_status IN ('active', 'retired')
            AND NOT EXISTS (
                SELECT 1
                FROM fitment_fork_axle_interface_standard_evidence evidence
                WHERE evidence.relation_id = relation.id
                  AND evidence.review_status = 'verified'
                  AND evidence.applicability_snapshot->>'brand_name' = fork.brand_name
                  AND evidence.applicability_snapshot->>'model_name' = fork.model_name
                  AND COALESCE(evidence.applicability_snapshot->>'series_name', '') = COALESCE(fork.series_name, '')
                  AND COALESCE(evidence.applicability_snapshot->>'generation_name', '') = COALESCE(fork.generation_name, '')
                  AND evidence.applicability_snapshot->>'year_mode' = fork.year_mode
				  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_from' AS TEXT), '') = COALESCE(CAST(fork.year_from AS TEXT), '')
				  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_to' AS TEXT), '') = COALESCE(CAST(fork.year_to AS TEXT), '')
                  AND COALESCE(evidence.applicability_snapshot->>'market_code', '') = COALESCE(fork.market_code, '')
                  AND COALESCE(evidence.applicability_snapshot->>'wheel_size', '') = COALESCE(fork.wheel_size, '')
                  AND evidence.applicability_snapshot->>'standard_code' = standard.standard_code
              )
      )
)`, forkEntryID).Scan(&hasInvalidRelation).Error
	if err != nil {
		return false, err
	}
	if hasInvalidRelation {
		return false, nil
	}
	var hasUsableRelation bool
	err = repository.db.Raw(`SELECT EXISTS (
    SELECT 1 FROM fitment_fork_axle_interface_standards relation
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.fork_entry_id = ? AND relation.is_active
      AND standard.lifecycle_status IN ('active', 'retired')
)`, forkEntryID).Scan(&hasUsableRelation).Error
	return hasUsableRelation, err
}

// LatestCurrentVerifiedEvidenceAt returns the newest verification time across
// the current usable front-axle relationships for a fork entry.
func (repository *FitmentForkAxleInterfaceStandardRepository) LatestCurrentVerifiedEvidenceAt(forkEntryID uint) (*time.Time, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	var verifiedAt sql.NullString
	err := repository.db.Raw(`
SELECT CAST(MAX(evidence.verified_at) AS TEXT)
FROM fitment_fork_axle_interface_standards relation
JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
JOIN fitment_fork_axle_interface_standard_evidence evidence ON evidence.relation_id = relation.id
JOIN fitment_fork_entries fork ON fork.id = relation.fork_entry_id
WHERE relation.fork_entry_id = ?
  AND relation.is_active
  AND standard.lifecycle_status IN ('active', 'retired')
  AND evidence.review_status = 'verified'
  AND evidence.applicability_snapshot->>'brand_name' = fork.brand_name
  AND evidence.applicability_snapshot->>'model_name' = fork.model_name
  AND COALESCE(evidence.applicability_snapshot->>'series_name', '') = COALESCE(fork.series_name, '')
  AND COALESCE(evidence.applicability_snapshot->>'generation_name', '') = COALESCE(fork.generation_name, '')
  AND evidence.applicability_snapshot->>'year_mode' = fork.year_mode
  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_from' AS TEXT), '') = COALESCE(CAST(fork.year_from AS TEXT), '')
  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_to' AS TEXT), '') = COALESCE(CAST(fork.year_to AS TEXT), '')
  AND COALESCE(evidence.applicability_snapshot->>'market_code', '') = COALESCE(fork.market_code, '')
  AND COALESCE(evidence.applicability_snapshot->>'wheel_size', '') = COALESCE(fork.wheel_size, '')
  AND evidence.applicability_snapshot->>'standard_code' = standard.standard_code`, forkEntryID).Scan(&verifiedAt).Error
	return parseFitmentVerifiedTimestamp(verifiedAt, err)
}

package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FitmentFrameAxleInterfaceStandardRepository struct {
	db *gorm.DB
}

func NewFitmentFrameAxleInterfaceStandardRepository(db *gorm.DB) *FitmentFrameAxleInterfaceStandardRepository {
	return &FitmentFrameAxleInterfaceStandardRepository{db: db}
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) WithTx(tx *gorm.DB) *FitmentFrameAxleInterfaceStandardRepository {
	return &FitmentFrameAxleInterfaceStandardRepository{db: tx}
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) FindRelation(frameEntryID, relationID uint) (*fitmentcatalogdomain.FrameAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	var relation fitmentcatalogdomain.FrameAxleInterfaceStandard
	if err := repository.db.Where("id = ? AND frame_entry_id = ?", relationID, frameEntryID).First(&relation).Error; err != nil {
		return nil, err
	}
	return &relation, nil
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) FindRelationByStandardID(frameEntryID, standardID uint) (*fitmentcatalogdomain.FrameAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	var relation fitmentcatalogdomain.FrameAxleInterfaceStandard
	if err := repository.db.Where("frame_entry_id = ? AND standard_id = ? AND is_active", frameEntryID, standardID).First(&relation).Error; err != nil {
		return nil, err
	}
	return &relation, nil
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) ListForFrame(frameEntryID uint) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	standards := make([]axleinterfacecatalog.BicycleAxleInterfaceStandard, 0)
	err := repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).
		Joins("JOIN fitment_frame_axle_interface_standards AS link ON link.standard_id = bicycle_axle_interface_standards.id").
		Where("link.frame_entry_id = ? AND link.is_active", frameEntryID).
		Order("bicycle_axle_interface_standards.sort_order ASC, bicycle_axle_interface_standards.standard_code ASC").
		Find(&standards).Error
	return standards, err
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) CountFrameReferencesByFrameIDs(frameEntryIDs []uint) (map[uint]int, error) {
	counts := make(map[uint]int, len(frameEntryIDs))
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	if len(frameEntryIDs) == 0 {
		return counts, nil
	}
	var rows []struct {
		FrameEntryID uint
		Count        int64
	}
	err := repository.db.Table("fitment_frame_axle_interface_standards").
		Select("frame_entry_id, COUNT(*) AS count").
		Where("frame_entry_id IN ? AND is_active", frameEntryIDs).
		Group("frame_entry_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		counts[row.FrameEntryID] = int(row.Count)
	}
	return counts, nil
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) ReplaceFrameStandards(frameEntryID uint, standardIDs []uint) error {
	if repository == nil || repository.db == nil {
		return errors.New("frame axle interface standard repository is unavailable")
	}
	var current []uint
	if err := repository.db.Table("fitment_frame_axle_interface_standards").
		Where("frame_entry_id = ? AND is_active", frameEntryID).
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
			if err := repository.db.Model(&fitmentcatalogdomain.FrameAxleInterfaceStandard{}).
				Where("frame_entry_id = ? AND standard_id = ?", frameEntryID, standardID).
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
			Columns: []clause.Column{{Name: "frame_entry_id"}, {Name: "standard_id"}},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"is_active":  true,
				"updated_at": time.Now().UTC(),
			}),
		}).Create(&fitmentcatalogdomain.FrameAxleInterfaceStandard{
			FrameEntryID: frameEntryID,
			StandardID:   standardID,
			IsActive:     true,
			CreatedAt:    time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (repository *FitmentFrameAxleInterfaceStandardRepository) HasCurrentVerifiedEvidence(frameEntryID uint) (bool, error) {
	if repository == nil || repository.db == nil {
		return false, errors.New("frame axle interface standard repository is unavailable")
	}
	var hasInvalidRelation bool
	err := repository.db.Raw(`
SELECT EXISTS (
    SELECT 1
    FROM fitment_frame_entries frame
    WHERE frame.id = ? AND frame.deleted_at IS NULL
      AND EXISTS (
          SELECT 1
          FROM fitment_frame_axle_interface_standards relation
          JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
          WHERE relation.frame_entry_id = frame.id AND relation.is_active
            AND standard.lifecycle_status IN ('active', 'retired')
            AND NOT EXISTS (
                SELECT 1
                FROM fitment_frame_axle_interface_standard_evidence evidence
                WHERE evidence.relation_id = relation.id
                  AND evidence.review_status = 'verified'
                  AND evidence.applicability_snapshot->>'brand_name' = frame.brand_name
                  AND evidence.applicability_snapshot->>'model_name' = frame.model_name
                  AND COALESCE(evidence.applicability_snapshot->>'series_name', '') = COALESCE(frame.series_name, '')
                  AND COALESCE(evidence.applicability_snapshot->>'generation_name', '') = COALESCE(frame.generation_name, '')
                  AND evidence.applicability_snapshot->>'year_mode' = frame.year_mode
				  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_from' AS TEXT), '') = COALESCE(CAST(frame.year_from AS TEXT), '')
				  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_to' AS TEXT), '') = COALESCE(CAST(frame.year_to AS TEXT), '')
                  AND COALESCE(evidence.applicability_snapshot->>'market_code', '') = COALESCE(frame.market_code, '')
                  AND COALESCE(evidence.applicability_snapshot->>'wheel_size', '') = COALESCE(frame.wheel_size, '')
                  AND evidence.applicability_snapshot->>'standard_code' = standard.standard_code
              )
      )
)`, frameEntryID).Scan(&hasInvalidRelation).Error
	if err != nil {
		return false, err
	}
	if hasInvalidRelation {
		return false, nil
	}
	var hasUsableRelation bool
	err = repository.db.Raw(`SELECT EXISTS (
    SELECT 1 FROM fitment_frame_axle_interface_standards relation
    JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
    WHERE relation.frame_entry_id = ? AND relation.is_active
      AND standard.lifecycle_status IN ('active', 'retired')
)`, frameEntryID).Scan(&hasUsableRelation).Error
	return hasUsableRelation, err
}

// LatestCurrentVerifiedEvidenceAt returns the newest verification time across
// the current usable rear-axle relationships for a frame entry.
func (repository *FitmentFrameAxleInterfaceStandardRepository) LatestCurrentVerifiedEvidenceAt(frameEntryID uint) (*time.Time, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	var verifiedAt sql.NullString
	err := repository.db.Raw(`
SELECT CAST(MAX(evidence.verified_at) AS TEXT)
FROM fitment_frame_axle_interface_standards relation
JOIN bicycle_axle_interface_standards standard ON standard.id = relation.standard_id
JOIN fitment_frame_axle_interface_standard_evidence evidence ON evidence.relation_id = relation.id
JOIN fitment_frame_entries frame ON frame.id = relation.frame_entry_id
WHERE relation.frame_entry_id = ?
  AND relation.is_active
  AND standard.lifecycle_status IN ('active', 'retired')
  AND evidence.review_status = 'verified'
  AND evidence.applicability_snapshot->>'brand_name' = frame.brand_name
  AND evidence.applicability_snapshot->>'model_name' = frame.model_name
  AND COALESCE(evidence.applicability_snapshot->>'series_name', '') = COALESCE(frame.series_name, '')
  AND COALESCE(evidence.applicability_snapshot->>'generation_name', '') = COALESCE(frame.generation_name, '')
  AND evidence.applicability_snapshot->>'year_mode' = frame.year_mode
  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_from' AS TEXT), '') = COALESCE(CAST(frame.year_from AS TEXT), '')
  AND COALESCE(CAST(evidence.applicability_snapshot->>'year_to' AS TEXT), '') = COALESCE(CAST(frame.year_to AS TEXT), '')
  AND COALESCE(evidence.applicability_snapshot->>'market_code', '') = COALESCE(frame.market_code, '')
  AND COALESCE(evidence.applicability_snapshot->>'wheel_size', '') = COALESCE(frame.wheel_size, '')
  AND evidence.applicability_snapshot->>'standard_code' = standard.standard_code`, frameEntryID).Scan(&verifiedAt).Error
	return parseFitmentVerifiedTimestamp(verifiedAt, err)
}

func parseFitmentVerifiedTimestamp(value sql.NullString, queryErr error) (*time.Time, error) {
	if queryErr != nil {
		return nil, queryErr
	}
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02 15:04:05.999999999-07", "2006-01-02 15:04:05.999999999"} {
		if parsed, err := time.Parse(layout, value.String); err == nil {
			return &parsed, nil
		}
	}
	return nil, errors.New("stored fitment evidence verification timestamp is invalid")
}

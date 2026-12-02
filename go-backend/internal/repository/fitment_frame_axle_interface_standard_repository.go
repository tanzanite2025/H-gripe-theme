package repository

import (
	"errors"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"

	"gorm.io/gorm"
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

func (repository *FitmentFrameAxleInterfaceStandardRepository) ListForFrame(frameEntryID uint) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("frame axle interface standard repository is unavailable")
	}
	standards := make([]axleinterfacecatalog.BicycleAxleInterfaceStandard, 0)
	err := repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).
		Joins("JOIN fitment_frame_axle_interface_standards AS link ON link.standard_id = bicycle_axle_interface_standards.id").
		Where("link.frame_entry_id = ?", frameEntryID).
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
		Where("frame_entry_id IN ?", frameEntryIDs).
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
		Where("frame_entry_id = ?", frameEntryID).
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
			if err := repository.db.Where("frame_entry_id = ? AND standard_id = ?", frameEntryID, standardID).
				Delete(&fitmentcatalogdomain.FrameAxleInterfaceStandard{}).Error; err != nil {
				return err
			}
		}
	}
	for _, standardID := range standardIDs {
		if _, exists := currentIDs[standardID]; exists {
			continue
		}
		if err := repository.db.Create(&fitmentcatalogdomain.FrameAxleInterfaceStandard{
			FrameEntryID: frameEntryID,
			StandardID:   standardID,
			CreatedAt:    time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

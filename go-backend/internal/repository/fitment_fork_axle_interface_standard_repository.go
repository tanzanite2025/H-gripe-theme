package repository

import (
	"errors"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"
	fitmentcatalogdomain "commerce-platform/internal/domain/fitmentcatalog"

	"gorm.io/gorm"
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

func (repository *FitmentForkAxleInterfaceStandardRepository) ListForFork(forkEntryID uint) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("fork axle interface standard repository is unavailable")
	}
	standards := make([]axleinterfacecatalog.BicycleAxleInterfaceStandard, 0)
	err := repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).
		Joins("JOIN fitment_fork_axle_interface_standards AS link ON link.standard_id = bicycle_axle_interface_standards.id").
		Where("link.fork_entry_id = ?", forkEntryID).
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
		Where("fork_entry_id IN ?", forkEntryIDs).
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
		Where("fork_entry_id = ?", forkEntryID).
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
			if err := repository.db.Where("fork_entry_id = ? AND standard_id = ?", forkEntryID, standardID).
				Delete(&fitmentcatalogdomain.ForkAxleInterfaceStandard{}).Error; err != nil {
				return err
			}
		}
	}
	for _, standardID := range standardIDs {
		if _, exists := currentIDs[standardID]; exists {
			continue
		}
		if err := repository.db.Create(&fitmentcatalogdomain.ForkAxleInterfaceStandard{
			ForkEntryID: forkEntryID,
			StandardID:  standardID,
			CreatedAt:   time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

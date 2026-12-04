package repository

import (
	"encoding/json"
	"errors"
	"time"

	"commerce-platform/internal/domain/axleinterfacecatalog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BicycleAxleInterfaceStandardFilter struct {
	Search               string
	Position             *axleinterfacecatalog.Position
	AxleType             *axleinterfacecatalog.AxleType
	LifecycleStatus      *axleinterfacecatalog.LifecycleStatus
	IncludeReviewHistory bool
}

type BicycleAxleInterfaceStandardRepository struct {
	db *gorm.DB
}

func NewBicycleAxleInterfaceStandardRepository(db *gorm.DB) *BicycleAxleInterfaceStandardRepository {
	return &BicycleAxleInterfaceStandardRepository{db: db}
}

func (repository *BicycleAxleInterfaceStandardRepository) List(
	page int,
	pageSize int,
	filter BicycleAxleInterfaceStandardFilter,
) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, int64, error) {
	if repository == nil || repository.db == nil {
		return nil, 0, errors.New("bicycle axle interface standard repository is unavailable")
	}
	query := repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{})
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		query = query.Where("standard_code ILIKE ? OR display_name ILIKE ? OR interface_variant ILIKE ?", like, like, like)
	}
	if filter.Position != nil {
		query = query.Where("position = ?", *filter.Position)
	}
	if filter.AxleType != nil {
		query = query.Where("axle_type = ?", *filter.AxleType)
	}
	if filter.LifecycleStatus != nil {
		query = query.Where("lifecycle_status = ?", *filter.LifecycleStatus)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var standards []axleinterfacecatalog.BicycleAxleInterfaceStandard
	if filter.IncludeReviewHistory {
		query = query.
			Preload("Sources", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).
			Preload("StatusEvents", func(db *gorm.DB) *gorm.DB { return db.Order("id DESC") })
	}
	err := query.
		Order("sort_order ASC").
		Order("position ASC").
		Order("standard_code ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&standards).Error
	return standards, total, err
}

func (repository *BicycleAxleInterfaceStandardRepository) FindByID(id uint) (*axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("bicycle axle interface standard repository is unavailable")
	}
	var standard axleinterfacecatalog.BicycleAxleInterfaceStandard
	err := repository.db.
		Preload("Sources", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).
		Preload("StatusEvents", func(db *gorm.DB) *gorm.DB { return db.Order("id DESC") }).
		First(&standard, id).Error
	return &standard, err
}

func (repository *BicycleAxleInterfaceStandardRepository) FindByIDs(ids []uint) ([]axleinterfacecatalog.BicycleAxleInterfaceStandard, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("bicycle axle interface standard repository is unavailable")
	}
	if len(ids) == 0 {
		return []axleinterfacecatalog.BicycleAxleInterfaceStandard{}, nil
	}
	standards := make([]axleinterfacecatalog.BicycleAxleInterfaceStandard, 0, len(ids))
	if err := repository.db.Where("id IN ?", ids).Find(&standards).Error; err != nil {
		return nil, err
	}
	return standards, nil
}

func (repository *BicycleAxleInterfaceStandardRepository) Create(standard *axleinterfacecatalog.BicycleAxleInterfaceStandard) error {
	if repository == nil || repository.db == nil {
		return errors.New("bicycle axle interface standard repository is unavailable")
	}
	return repository.db.Omit("Sources", "StatusEvents").Create(standard).Error
}

func (repository *BicycleAxleInterfaceStandardRepository) UpdateDraft(
	standard *axleinterfacecatalog.BicycleAxleInterfaceStandard,
) error {
	if repository == nil || repository.db == nil {
		return errors.New("bicycle axle interface standard repository is unavailable")
	}
	return repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceStandard{}).
		Where("id = ? AND lifecycle_status = ?", standard.ID, axleinterfacecatalog.LifecycleStatusDraft).
		Updates(map[string]interface{}{
			"standard_code":                 standard.StandardCode,
			"display_name":                  standard.DisplayName,
			"position":                      standard.Position,
			"axle_type":                     standard.AxleType,
			"hub_over_locknut_dimension_mm": standard.HubOverLocknutDimensionMM,
			"dropout_interface_diameter_mm": standard.DropoutInterfaceDiameterMM,
			"interface_variant":             standard.InterfaceVariant,
			"notes":                         standard.Notes,
			"sort_order":                    standard.SortOrder,
			"updated_at":                    time.Now().UTC(),
		}).Error
}

func (repository *BicycleAxleInterfaceStandardRepository) AddSource(source *axleinterfacecatalog.BicycleAxleInterfaceSource) error {
	if repository == nil || repository.db == nil {
		return errors.New("bicycle axle interface standard repository is unavailable")
	}
	return repository.db.Create(source).Error
}

func (repository *BicycleAxleInterfaceStandardRepository) FindSource(
	standardID uint,
	sourceID uint,
) (*axleinterfacecatalog.BicycleAxleInterfaceSource, error) {
	if repository == nil || repository.db == nil {
		return nil, errors.New("bicycle axle interface standard repository is unavailable")
	}
	var source axleinterfacecatalog.BicycleAxleInterfaceSource
	err := repository.db.Where("standard_id = ? AND id = ?", standardID, sourceID).First(&source).Error
	return &source, err
}

func (repository *BicycleAxleInterfaceStandardRepository) UpdateSourceReview(
	sourceID uint,
	status axleinterfacecatalog.SourceReviewStatus,
	reviewedFields []string,
	reviewNotes string,
	verifiedAt *time.Time,
	verifiedByUserID *uint,
) error {
	if repository == nil || repository.db == nil {
		return errors.New("bicycle axle interface standard repository is unavailable")
	}
	return repository.db.Model(&axleinterfacecatalog.BicycleAxleInterfaceSource{}).
		Where("id = ? AND review_status = ?", sourceID, axleinterfacecatalog.SourceReviewStatusSubmitted).
		Updates(map[string]interface{}{
			"review_status":       status,
			"reviewed_fields":     marshalAxleInterfaceReviewedFields(reviewedFields),
			"review_notes":        reviewNotes,
			"verified_at":         verifiedAt,
			"verified_by_user_id": verifiedByUserID,
			"updated_at":          time.Now().UTC(),
		}).Error
}

func (repository *BicycleAxleInterfaceStandardRepository) UpdateLifecycleStatus(
	id uint,
	expectedCurrentStatus axleinterfacecatalog.LifecycleStatus,
	newStatus axleinterfacecatalog.LifecycleStatus,
	changedByUserID uint,
	reason string,
) error {
	if repository == nil || repository.db == nil {
		return errors.New("bicycle axle interface standard repository is unavailable")
	}
	return repository.db.Transaction(func(tx *gorm.DB) error {
		var standard axleinterfacecatalog.BicycleAxleInterfaceStandard
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&standard, id).Error; err != nil {
			return err
		}
		if standard.LifecycleStatus != expectedCurrentStatus {
			return errors.New("axle interface standard status changed concurrently")
		}
		if err := tx.Model(&standard).Updates(map[string]interface{}{
			"lifecycle_status": newStatus,
			"updated_at":       time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
		return tx.Create(&axleinterfacecatalog.StandardStatusEvent{
			StandardID:      id,
			PreviousStatus:  expectedCurrentStatus,
			NewStatus:       newStatus,
			ChangedByUserID: &changedByUserID,
			Reason:          reason,
		}).Error
	})
}

func marshalAxleInterfaceReviewedFields(fields []string) string {
	encodedFields, err := json.Marshal(fields)
	if err != nil {
		return "[]"
	}
	return string(encodedFields)
}

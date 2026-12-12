package repository

import (
	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

type ProductRidingUseRepository struct {
	db *gorm.DB
}

func NewProductRidingUseRepository(db *gorm.DB) *ProductRidingUseRepository {
	return &ProductRidingUseRepository{db: db}
}

func (r *ProductRidingUseRepository) List(includeDisabled bool) ([]product.ProductRidingUse, error) {
	var items []product.ProductRidingUse
	query := r.db.Order("sort_order ASC, id ASC")
	if !includeDisabled {
		query = query.Where("is_enabled = ?", true)
	}
	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *ProductRidingUseRepository) FindByID(id uint) (*product.ProductRidingUse, error) {
	var item product.ProductRidingUse
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProductRidingUseRepository) FindByCode(code string) (*product.ProductRidingUse, error) {
	var item product.ProductRidingUse
	if err := r.db.Where("code = ?", code).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ProductRidingUseRepository) Create(item *product.ProductRidingUse) error {
	return r.db.Create(item).Error
}

func (r *ProductRidingUseRepository) Update(item *product.ProductRidingUse) error {
	return r.db.Model(&product.ProductRidingUse{}).Where("id = ?", item.ID).Updates(map[string]any{
		"name_zh":    item.NameZh,
		"name_en":    item.NameEn,
		"is_enabled": item.IsEnabled,
		"sort_order": item.SortOrder,
	}).Error
}

func (r *ProductRidingUseRepository) ValidateEnabledCodes(codes []string, allowDisabledCodes []string) error {
	if len(codes) == 0 {
		return nil
	}

	items, err := r.List(true)
	if err != nil {
		return err
	}
	itemsByCode := make(map[string]product.ProductRidingUse, len(items))
	for _, item := range items {
		itemsByCode[item.Code] = item
	}
	allowedDisabled := make(map[string]struct{}, len(allowDisabledCodes))
	for _, code := range allowDisabledCodes {
		allowedDisabled[code] = struct{}{}
	}
	for _, code := range codes {
		item, exists := itemsByCode[code]
		if !exists {
			return gorm.ErrRecordNotFound
		}
		if !item.IsEnabled {
			if _, isExistingValue := allowedDisabled[code]; !isExistingValue {
				return gorm.ErrRecordNotFound
			}
		}
	}
	return nil
}

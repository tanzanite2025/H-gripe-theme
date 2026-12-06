package service

import (
	"errors"
	"fmt"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

func (s *ProductService) validateBicycleTireProductTypeAndSystemCategoryBinding(productType string, categoryID *uint) error {
	if productType != product.ProductTypeBicycleTire {
		return nil
	}
	if categoryID == nil || *categoryID == 0 {
		return fmt.Errorf("%w: bicycle tires require the tire system category", ErrProductCategoryInvalid)
	}
	if s.productCategoryRepo == nil {
		return fmt.Errorf("%w: category repository is not configured", ErrProductCategoryInvalid)
	}
	category, err := s.productCategoryRepo.FindByID(*categoryID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrProductCategoryNotFound
	}
	if err != nil {
		return err
	}
	if category.Slug != product.BicycleTireProductCategorySlug || !category.IsEnabled {
		return fmt.Errorf("%w: bicycle tires require the enabled tire system category", ErrProductCategoryInvalid)
	}
	return s.validateEnabledSystemProductCategoryPath(*category)
}

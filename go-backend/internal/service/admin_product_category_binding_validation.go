package service

import (
	"errors"
	"fmt"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

var requiredCategorySlugByDedicatedProductType = map[string]string{
	product.ProductTypeBicycleTire: SystemProductCategoryTireSlug,
	product.ProductTypeCarbonRim:   SystemProductCategoryCarbonRimSlug,
	product.ProductTypeCarbonSpoke: SystemProductCategoryCarbonSpokesSlug,
	product.ProductTypeHub:         SystemProductCategoryHubSlug,
	product.ProductTypeSpoke:       SystemProductCategorySpokesSlug,
	product.ProductTypeSpokeNipple: SystemProductCategorySpokeNipplesSlug,
	product.ProductTypeWheelset:    SystemProductCategoryWheelsetSlug,
}

var exclusiveCategoryOwnerBySlug = map[string]string{
	SystemProductCategoryCarbonRimSlug: product.ProductTypeCarbonRim,
	SystemProductCategoryHubSlug:       product.ProductTypeHub,
	SystemProductCategorySpokesSlug:    product.ProductTypeSpoke,
	SystemProductCategoryWheelsetSlug:  product.ProductTypeWheelset,
}

func (s *ProductService) validateAdminProductCategoryBinding(productType string, categoryID, retainedCategoryID *uint) error {
	requiredSlug := requiredCategorySlugByDedicatedProductType[productType]
	if categoryID == nil || *categoryID == 0 {
		if requiredSlug != "" {
			return fmt.Errorf("%w: %s products require the %s system category", ErrProductCategoryInvalid, productType, requiredSlug)
		}
		return nil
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
	if requiredSlug != "" && category.Slug != requiredSlug {
		return fmt.Errorf("%w: %s products require the %s system category", ErrProductCategoryInvalid, productType, requiredSlug)
	}
	retainsCategory := uintPointerEqual(categoryID, retainedCategoryID)
	// The wheelset migration preserves historical products whose category predates the dedicated type.
	retainsLegacyWheelsetCategory := retainsCategory && category.Slug == SystemProductCategoryWheelsetSlug
	if owner := exclusiveCategoryOwnerBySlug[category.Slug]; owner != "" && owner != productType && !retainsLegacyWheelsetCategory {
		return fmt.Errorf("%w: the %s system category is reserved for %s products", ErrProductCategoryInvalid, category.Slug, owner)
	}
	if requiredSlug != "" {
		return s.validateSystemProductCategoryPath(*category, !retainsCategory)
	}
	if !category.IsEnabled && !retainsCategory {
		return fmt.Errorf("%w: category is disabled", ErrProductCategoryInvalid)
	}
	return nil
}

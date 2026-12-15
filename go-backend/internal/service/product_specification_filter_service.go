package service

import (
	"errors"

	"commerce-platform/internal/repository"
)

func (s *ProductService) ListFilterableSpecificationsWithDynamicValuesForCategory(categorySlug string) ([]repository.ProductCategoryFilterableSpecification, error) {
	if s == nil || s.productRepo == nil {
		return []repository.ProductCategoryFilterableSpecification{}, errors.New("product repository is not configured")
	}
	return s.productRepo.ListFilterableSpecificationsWithDynamicValuesForCategory(categorySlug)
}

func (s *ProductService) ListPublicFilterableSpecificationsWithDynamicValuesForCategory(categorySlug string) ([]repository.ProductCategoryFilterableSpecification, error) {
	if s == nil || s.productRepo == nil {
		return []repository.ProductCategoryFilterableSpecification{}, errors.New("product repository is not configured")
	}
	return s.productRepo.ListPublicFilterableSpecificationsWithDynamicValuesForCategory(categorySlug)
}

func (s *ProductService) ListPublicRidingUseCodesForCategory(categorySlug string) ([]string, error) {
	if s == nil || s.productRepo == nil {
		return []string{}, errors.New("product repository is not configured")
	}
	return s.productRepo.ListPublicRidingUseCodesForCategory(categorySlug)
}

func (s *ProductService) ListPublicProductCategoryFilterOptions(categorySlug string) (repository.PublicProductCategoryFilterOptions, error) {
	if s == nil || s.productRepo == nil {
		return repository.PublicProductCategoryFilterOptions{}, errors.New("product repository is not configured")
	}
	return s.productRepo.ListPublicProductCategoryFilterOptions(categorySlug)
}

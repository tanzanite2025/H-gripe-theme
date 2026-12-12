package service

import (
	"errors"
	"fmt"
	"strings"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

const SystemProductCategoryWheelsetSlug = "wheelset"
const SystemProductCategoryWheelComponentsSlug = "wheel-components"
const SystemProductCategoryTireSlug = "tire"
const SystemProductCategorySpokeRepairKitsSlug = product.SpokeRepairKitProductCategorySlug
const SystemProductCategoryCarbonRimSlug = product.CarbonRimProductCategorySlug
const SystemProductCategorySpokesSlug = "spokes"
const SystemProductCategorySpokeNipplesSlug = product.SpokeNippleProductCategorySlug
const SystemProductCategoryCarbonSpokesSlug = product.CarbonSpokeProductCategorySlug
const SystemProductCategoryHubSlug = product.ProductTypeHub

var systemProductCategorySlugs = map[string]struct{}{
	SystemProductCategoryWheelsetSlug:        {},
	SystemProductCategoryWheelComponentsSlug: {},
	SystemProductCategoryTireSlug:            {},
	SystemProductCategorySpokeRepairKitsSlug: {},
	SystemProductCategoryCarbonRimSlug:       {},
	SystemProductCategorySpokesSlug:          {},
	SystemProductCategorySpokeNipplesSlug:    {},
	SystemProductCategoryCarbonSpokesSlug:    {},
	SystemProductCategoryHubSlug:             {},
}

func isSystemProductCategorySlug(slug string) bool {
	_, ok := systemProductCategorySlugs[strings.ToLower(strings.TrimSpace(slug))]
	return ok
}

func (s *ProductService) validateEnabledSystemProductCategoryPath(category product.ProductCategory) error {
	return s.validateSystemProductCategoryPath(category, true)
}

func (s *ProductService) validateSystemProductCategoryPath(category product.ProductCategory, requireEnabled bool) error {
	if s == nil || s.productCategoryRepo == nil {
		return fmt.Errorf("%w: category repository is not configured", ErrProductCategoryInvalid)
	}

	return validateSystemProductCategoryPathWithLookup(category, func(id uint) (product.ProductCategory, bool, error) {
		parent, err := s.productCategoryRepo.FindByID(id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return product.ProductCategory{}, false, nil
		}
		if err != nil {
			return product.ProductCategory{}, false, err
		}
		return *parent, true, nil
	}, requireEnabled)
}

func validateEnabledSystemProductCategoryPathWithLookup(
	category product.ProductCategory,
	lookup productCategoryPathLookup,
) error {
	return validateSystemProductCategoryPathWithLookup(category, lookup, true)
}

func validateSystemProductCategoryPathWithLookup(
	category product.ProductCategory,
	lookup productCategoryPathLookup,
	requireEnabled bool,
) error {
	_, reason, err := resolveProductCategoryAncestorPath(category, lookup, requireEnabled)
	if err != nil {
		return err
	}
	if reason != "" {
		return fmt.Errorf("%w: %s", ErrProductCategoryInvalid, reason)
	}
	return nil
}

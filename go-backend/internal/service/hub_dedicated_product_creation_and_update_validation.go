package service

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"commerce-platform/internal/domain/product"

	"gorm.io/gorm"
)

func (s *ProductService) validateDedicatedHubCreation(input ProductCreateInput) error {
	if dedicatedProductTypeValue(input.ProductType) != product.ProductTypeHub {
		return s.rejectNewProductBindingToHubCategory(input.ProductCategoryID)
	}
	input.HubSpecification.Normalize()
	if err := product.ValidateHubSpecification(input.HubSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.ParentID != nil {
		return fmt.Errorf("%w: hub products use their dedicated product and SKU specifications, not generic templates, options, repair-kit models or a manual translation parent", ErrProductSpecInvalid)
	}
	if err := s.validateHubProductTypeAndSystemCategoryBinding(product.ProductTypeHub, input.ProductCategoryID); err != nil {
		return err
	}
	if err := s.validateSalesVariantAxleInterfaceCatalogReferences(product.ProductTypeHub, input.Variants, nil); err != nil {
		return err
	}
	for index := range input.Variants {
		if input.Variants[index].HubVariantSpecification != nil {
			input.Variants[index].HubVariantSpecification.Normalize()
		}
		if err := product.ValidateHubVariantSpecification(input.HubSpecification, input.Variants[index].HubVariantSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
	}
	return nil
}

func (s *ProductService) validateDedicatedHubUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if existing.ProductType != product.ProductTypeHub {
		if input.UpdateProductCategoryID && !uintPointerEqual(existing.ProductCategoryID, input.ProductCategoryID) {
			return s.rejectNewProductBindingToHubCategory(input.ProductCategoryID)
		}
		return nil
	}

	effectiveCategoryID := existing.ProductCategoryID
	if input.UpdateProductCategoryID {
		effectiveCategoryID = input.ProductCategoryID
	}
	if err := s.validateHubProductTypeAndSystemCategoryBinding(existing.ProductType, effectiveCategoryID); err != nil {
		return err
	}
	if input.ProductSpecificationTemplateID != nil || input.UpdateProductSpecificationTemplateID || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.UpdateSpokeRepairKitModelKeys || input.UpdateParentID {
		return fmt.Errorf("%w: hub products use their dedicated product and SKU specifications, not generic templates, options, repair-kit models or a manual translation parent", ErrProductSpecInvalid)
	}
	if input.HubSpecification != nil && !input.UpdateHubSpecification {
		return fmt.Errorf("%w: hub specification update marker is required", ErrProductSpecInvalid)
	}
	if input.UpdateHubSpecification {
		input.HubSpecification.Normalize()
		if err := product.ValidateHubSpecification(input.HubSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(input.HubSpecification, existing.HubSpecification) {
			return fmt.Errorf("%w: edit shared hub engineering facts on the source-language product", ErrProductSpecInvalid)
		}
	}
	effectiveSpecification := existing.HubSpecification
	if input.UpdateHubSpecification {
		effectiveSpecification = input.HubSpecification
	}
	if err := product.ValidateHubSpecification(effectiveSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if !input.UpdateVariants {
		return nil
	}
	byID := make(map[uint]product.ProductVariant, len(existing.Variants))
	for _, variant := range existing.Variants {
		byID[variant.ID] = variant
	}
	seenIDs := make(map[uint]bool, len(input.Variants))
	for index := range input.Variants {
		variant := &input.Variants[index]
		if variant.ID == nil || *variant.ID == 0 {
			if existing.ParentID != nil {
				return fmt.Errorf("%w: add hub SKUs on the source-language product", ErrProductVariantInvalid)
			}
			continue
		}
		saved, found := byID[*variant.ID]
		if !found || seenIDs[*variant.ID] {
			return fmt.Errorf("%w: duplicated or foreign hub SKU ID", ErrProductVariantInvalid)
		}
		seenIDs[*variant.ID] = true
		if variant.HubVariantSpecification == nil {
			variant.HubVariantSpecification = saved.HubVariantSpecification
		}
		if variant.HubVariantSpecification != nil {
			variant.HubVariantSpecification.Normalize()
		}
		if product.HubVariantMechanicalConfigurationWithoutAxleCodeSelectionIdentity(variant.HubVariantSpecification) != product.HubVariantMechanicalConfigurationWithoutAxleCodeSelectionIdentity(saved.HubVariantSpecification) {
			return fmt.Errorf("%w: existing hub SKU mechanical configuration is immutable; add a new SKU and disable the old one", ErrProductVariantInvalid)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(variant.HubVariantSpecification, saved.HubVariantSpecification) {
			return fmt.Errorf("%w: edit shared hub SKU specifications on the source-language product", ErrProductVariantInvalid)
		}
		if existing.ParentID != nil && (strings.TrimSpace(variant.ManufacturerProductIdentifier) != saved.ManufacturerProductIdentifier || strings.TrimSpace(variant.StandardProductIdentifier) != saved.StandardProductIdentifier) {
			return fmt.Errorf("%w: edit hub SKU identifiers on the source-language product", ErrProductVariantInvalid)
		}
	}
	for id := range byID {
		if !seenIDs[id] {
			return fmt.Errorf("%w: retain existing hub SKUs; disable unwanted rows instead of deleting them", ErrProductVariantInvalid)
		}
	}
	return s.validateSalesVariantAxleInterfaceCatalogReferences(product.ProductTypeHub, input.Variants, existing)
}

func (s *ProductService) rejectNewProductBindingToHubCategory(categoryID *uint) error {
	if categoryID == nil || *categoryID == 0 {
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
	if category.Slug == SystemProductCategoryHubSlug {
		return fmt.Errorf("%w: the hub system category is reserved for hub products", ErrProductCategoryInvalid)
	}
	return nil
}

func (s *ProductService) validateHubProductTypeAndSystemCategoryBinding(productType string, categoryID *uint) error {
	if productType != product.ProductTypeHub {
		return nil
	}
	if categoryID == nil || *categoryID == 0 {
		return fmt.Errorf("%w: hub products require the hub system category", ErrProductCategoryInvalid)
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
	if category.Slug != SystemProductCategoryHubSlug || !category.IsEnabled {
		return fmt.Errorf("%w: hub products require the enabled hub system category", ErrProductCategoryInvalid)
	}
	return s.validateEnabledSystemProductCategoryPath(*category)
}

func (s *ProductService) buildDedicatedHubProductVariants(specification *product.HubSpecification, inputs []ProductVariantInput, currency string) ([]product.ProductVariant, error) {
	if err := product.ValidateHubSpecification(specification); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	variants := make([]product.ProductVariant, 0, len(inputs))
	seenConfigurations := make(map[string]struct{}, len(inputs))
	seenSKUs := make(map[string]struct{}, len(inputs))
	defaultCount, activeCount := 0, 0
	for _, input := range inputs {
		if input.CarbonRimSpecification != nil {
			return nil, fmt.Errorf("%w: carbon rim SKU specifications cannot be used by hub products", ErrProductVariantInvalid)
		}
		if err := product.ValidateHubVariantSpecification(specification, input.HubVariantSpecification); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
		if len(input.OptionValues) != 0 || len(input.OptionGroupRules) != 0 || len(input.OptionValueRules) != 0 {
			return nil, fmt.Errorf("%w: hub SKU configurations are stored in hub_variant_specification, not generic SKU options", ErrProductVariantInvalid)
		}
		configurationKey := product.HubVariantSalesConfigurationIdentity(input.HubVariantSpecification)
		skuKey := strings.ToLower(strings.TrimSpace(input.SKU))
		if _, exists := seenConfigurations[configurationKey]; exists {
			return nil, fmt.Errorf("%w: duplicate hub SKU mechanical configuration", ErrProductVariantInvalid)
		}
		if _, exists := seenSKUs[skuKey]; exists {
			return nil, fmt.Errorf("%w: duplicate hub SKU", ErrProductVariantInvalid)
		}
		seenConfigurations[configurationKey] = struct{}{}
		seenSKUs[skuKey] = struct{}{}
		isActive := input.IsActive == nil || *input.IsActive
		if input.IsDefault {
			defaultCount++
			if !isActive {
				return nil, fmt.Errorf("%w: default hub SKU must be enabled", ErrProductVariantInvalid)
			}
		}
		if isActive {
			activeCount++
		}
		validationInput := input
		validationInput.IsActive = nil
		validationInput.IsDefault = true
		built, err := s.buildVariants(nil, []ProductVariantInput{validationInput}, currency, nil)
		if err != nil {
			return nil, err
		}
		variant := built[0]
		variant.HubVariantSpecification = input.HubVariantSpecification
		if err := product.NormalizeAndValidateHubSalesVariantIdentifiers(&variant); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
		variant.IsDefault, variant.IsActive = input.IsDefault, isActive
		variants = append(variants, variant)
	}
	if defaultCount != 1 || activeCount == 0 {
		return nil, fmt.Errorf("%w: hub products require exactly one enabled default SKU", ErrProductVariantInvalid)
	}
	return variants, nil
}

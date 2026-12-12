package service

import (
	"fmt"
	"reflect"
	"strings"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) validateDedicatedCarbonRimCreation(input ProductCreateInput) error {
	kind := dedicatedProductTypeValue(input.ProductType)
	if kind != product.ProductTypeCarbonRim {
		return nil
	}
	var specificationError error
	if input.Status == "inactive" {
		specificationError = product.ValidateCarbonRimDraftSpecification(input.CarbonRimSpecification)
	} else {
		specificationError = product.ValidateCarbonRimSpecification(input.CarbonRimSpecification)
	}
	if specificationError != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, specificationError)
	}
	if input.Status != "inactive" {
		if err := validateCarbonRimSelectableOptionCatalogForVariants(input.CarbonRimSpecification, carbonRimVariantSpecificationsFromInputs(input.Variants)); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if err := requireCarbonRimAsymmetricOffset(input.CarbonRimSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if err := product.ValidateCarbonRimWheelSizeMaterialAndRidingUses(input.CarbonRimSpecification, true); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
	}
	for _, variant := range input.Variants {
		if err := product.ValidateCarbonRimVariantSelectableOptions(input.CarbonRimSpecification, variant.CarbonRimSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
	}
	if input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.ParentID != nil {
		return fmt.Errorf("%w: carbon rims cannot bind a specification template, generic options, repair-kit models or a manual translation parent", ErrProductSpecInvalid)
	}
	return nil
}

func (s *ProductService) validateDedicatedCarbonRimUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if existing.ProductType != product.ProductTypeCarbonRim {
		return nil
	}
	if input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.UpdateParentID {
		return fmt.Errorf("%w: carbon rim specifications cannot be replaced by a template, generic options, repair-kit models or another translation parent", ErrProductSpecInvalid)
	}
	if input.UpdateCarbonRimSpecification {
		status := existing.Status
		if input.Status != nil {
			status = *input.Status
		}
		var specificationError error
		if status == "inactive" {
			specificationError = product.ValidateCarbonRimDraftSpecification(input.CarbonRimSpecification)
		} else {
			specificationError = product.ValidateCarbonRimSpecification(input.CarbonRimSpecification)
		}
		if specificationError != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, specificationError)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(input.CarbonRimSpecification, existing.CarbonRimSpecification) {
			return fmt.Errorf("%w: edit shared carbon rim engineering facts on the source-language product", ErrProductSpecInvalid)
		}
	}
	effectiveSpecification := existing.CarbonRimSpecification
	if input.UpdateCarbonRimSpecification {
		effectiveSpecification = input.CarbonRimSpecification
	}
	effectiveStatus := existing.Status
	if input.Status != nil {
		effectiveStatus = *input.Status
	}
	var effectiveSpecificationError error
	if effectiveStatus == "inactive" {
		effectiveSpecificationError = product.ValidateCarbonRimDraftSpecification(effectiveSpecification)
	} else {
		effectiveSpecificationError = product.ValidateCarbonRimSpecification(effectiveSpecification)
	}
	if effectiveSpecificationError != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, effectiveSpecificationError)
	}
	if effectiveStatus != "inactive" && (input.UpdateCarbonRimSpecification || existing.Status == "inactive") {
		variantSpecifications := make([]*product.CarbonRimVariantSpecification, 0, len(existing.Variants))
		for _, variant := range existing.Variants {
			variantSpecifications = append(variantSpecifications, variant.CarbonRimSpecification)
		}
		if input.UpdateVariants {
			variantSpecifications = carbonRimVariantSpecificationsFromInputs(input.Variants)
		}
		if err := validateCarbonRimSelectableOptionCatalogForVariants(effectiveSpecification, variantSpecifications); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
	}
	if !input.UpdateVariants {
		for _, variant := range existing.Variants {
			if err := product.ValidateCarbonRimVariantSelectableOptions(effectiveSpecification, variant.CarbonRimSpecification); err != nil {
				return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
			}
		}
	}
	if effectiveStatus != "inactive" {
		if err := requireCarbonRimAsymmetricOffset(effectiveSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if err := product.ValidateCarbonRimWheelSizeMaterialAndRidingUses(effectiveSpecification, true); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
	}
	if !input.UpdateVariants {
		return nil
	}
	byID := make(map[uint]product.ProductVariant)
	for _, variant := range existing.Variants {
		byID[variant.ID] = variant
	}
	seenIDs := make(map[uint]bool)
	for index := range input.Variants {
		variant := &input.Variants[index]
		if variant.ID == nil || *variant.ID == 0 {
			if existing.ParentID != nil {
				return fmt.Errorf("%w: add carbon rim SKUs on the source-language product", ErrProductVariantInvalid)
			}
			continue
		}
		saved, exists := byID[*variant.ID]
		if !exists || seenIDs[*variant.ID] {
			return fmt.Errorf("%w: duplicated or foreign variant ID", ErrProductVariantInvalid)
		}
		seenIDs[*variant.ID] = true
		if variant.CarbonRimSpecification == nil {
			variant.CarbonRimSpecification = saved.CarbonRimSpecification
		}
		if err := product.ValidateCarbonRimVariantSelectableOptions(effectiveSpecification, variant.CarbonRimSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
		if variant.CarbonRimSpecification.SpokeHoleCount != saved.CarbonRimSpecification.SpokeHoleCount {
			return fmt.Errorf("%w: an existing SKU hole count is immutable", ErrProductVariantInvalid)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(variant.CarbonRimSpecification, saved.CarbonRimSpecification) {
			return fmt.Errorf("%w: edit shared SKU engineering facts on the source-language product", ErrProductVariantInvalid)
		}
	}
	for id := range byID {
		if !seenIDs[id] {
			return fmt.Errorf("%w: retain existing carbon rim SKUs; disable unwanted rows instead of deleting them", ErrProductVariantInvalid)
		}
	}
	return nil
}

func carbonRimVariantSpecificationsFromInputs(inputs []ProductVariantInput) []*product.CarbonRimVariantSpecification {
	specifications := make([]*product.CarbonRimVariantSpecification, 0, len(inputs))
	for index := range inputs {
		specifications = append(specifications, inputs[index].CarbonRimSpecification)
	}
	return specifications
}

func validateCarbonRimSelectableOptionCatalogForVariants(
	specification *product.CarbonRimSpecification,
	variantSpecifications []*product.CarbonRimVariantSpecification,
) error {
	if specification == nil {
		return nil
	}
	if len(specification.FinishOptions) == 0 {
		return fmt.Errorf("add image-backed finish options before the product can be active")
	}
	if len(specification.DecalOptions) == 0 {
		for _, variantSpecification := range variantSpecifications {
			if variantSpecification != nil && strings.TrimSpace(variantSpecification.DecalName) != "" {
				return fmt.Errorf("add image-backed decal options before activating SKU watermarks")
			}
		}
	}
	return nil
}

func (s *ProductService) buildDedicatedCarbonRimProductVariants(inputs []ProductVariantInput, currency string, allowInactiveProduct bool) ([]product.ProductVariant, error) {
	variants := make([]product.ProductVariant, 0, len(inputs))
	seenConfigurations := map[string]bool{}
	seenSKUs := map[string]bool{}
	defaultCount, activeCount := 0, 0
	for _, input := range inputs {
		var specificationError error
		if allowInactiveProduct {
			specificationError = product.ValidateCarbonRimDraftVariantSpecification(input.CarbonRimSpecification)
		} else {
			specificationError = product.ValidateCarbonRimVariantSpecification(input.CarbonRimSpecification)
		}
		if specificationError != nil {
			return nil, fmt.Errorf("%w: %v", ErrProductVariantInvalid, specificationError)
		}
		if len(input.OptionValues) != 0 || len(input.OptionGroupRules) != 0 || len(input.OptionValueRules) != 0 {
			return nil, fmt.Errorf("%w: carbon rim choices are derived from their SKU specification", ErrProductVariantInvalid)
		}
		if input.Weight < 0 || (!allowInactiveProduct && input.Weight == 0) {
			return nil, fmt.Errorf("%w: carbon rim SKU weight_grams must be positive", ErrProductVariantInvalid)
		}
		label := product.CarbonRimSalesConfigurationLabel(input.CarbonRimSpecification)
		configurationTitle := strings.TrimSpace(input.Title)
		if configurationTitle == "" {
			configurationTitle = label
		}
		configurationKey := strings.Join([]string{configurationTitle, label}, "\x00")
		skuKey := strings.ToLower(strings.TrimSpace(input.SKU))
		if seenConfigurations[configurationKey] || seenSKUs[skuKey] {
			return nil, fmt.Errorf("%w: duplicate carbon rim configuration or SKU", ErrProductVariantInvalid)
		}
		seenConfigurations[configurationKey], seenSKUs[skuKey] = true, true
		isActive := input.IsActive == nil || *input.IsActive
		if input.IsDefault {
			defaultCount++
			if !isActive && !allowInactiveProduct {
				return nil, fmt.Errorf("%w: default SKU must be enabled", ErrProductVariantInvalid)
			}
		}
		if isActive {
			activeCount++
		}
		validationInput := input
		validationInput.IsActive = nil
		validationInput.IsDefault = true
		built, err := s.buildVariantsWithZeroPrice(nil, []ProductVariantInput{validationInput}, currency, nil, allowInactiveProduct, allowInactiveProduct)
		if err != nil {
			return nil, err
		}
		variant := built[0]
		carbonRimSpecification := *input.CarbonRimSpecification
		carbonRimSpecification.DecalName = strings.TrimSpace(carbonRimSpecification.DecalName)
		variant.CarbonRimSpecification = &carbonRimSpecification
		variant.IsDefault, variant.IsActive = input.IsDefault, isActive
		variant.OptionValues = "{}"
		if strings.TrimSpace(input.Title) == "" && label != "" {
			variant.Title = label
		}
		variants = append(variants, variant)
	}
	if defaultCount != 1 || (!allowInactiveProduct && activeCount == 0) {
		return nil, fmt.Errorf("%w: carbon rims require exactly one enabled default SKU", ErrProductVariantInvalid)
	}
	return variants, nil
}

func (s *ProductService) validateCarbonRimActivation(candidate *product.Product) error {
	if candidate == nil || candidate.ProductType != product.ProductTypeCarbonRim {
		return nil
	}
	if err := product.ValidateCarbonRimSpecification(candidate.CarbonRimSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if err := requireCarbonRimAsymmetricOffset(candidate.CarbonRimSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if err := product.ValidateCarbonRimWheelSizeMaterialAndRidingUses(candidate.CarbonRimSpecification, true); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if err := s.validateProductRidingUseCodes(candidate.CarbonRimSpecification.RidingUses, nil); err != nil {
		return err
	}

	activeVariants := candidate.ActiveVariants()
	if len(activeVariants) == 0 {
		return fmt.Errorf("%w: activate at least one complete carbon rim SKU before enabling the product", ErrProductVariantInvalid)
	}
	defaultCount := 0
	for index := range activeVariants {
		variant := &activeVariants[index]
		if variant.IsDefault {
			defaultCount++
		}
		if err := product.ValidateCarbonRimVariantSpecification(variant.CarbonRimSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
		}
		if variant.PriceMinor <= 0 || variant.Weight <= 0 {
			return fmt.Errorf("%w: each enabled carbon rim SKU needs a positive price and fulfillment weight", ErrProductVariantInvalid)
		}
	}
	if defaultCount != 1 {
		return fmt.Errorf("%w: carbon rim products require exactly one enabled default SKU", ErrProductVariantInvalid)
	}

	candidate.Status = "active"
	if err := normalizeAndValidateRequiredProductIdentifiers(candidate); err != nil {
		return err
	}
	return nil
}

func requireCarbonRimAsymmetricOffset(specification *product.CarbonRimSpecification) error {
	if specification == nil || specification.AsymmetricOffsetMM == nil {
		return fmt.Errorf("asymmetric_offset_mm must be confirmed before enabling a carbon rim")
	}
	return nil
}

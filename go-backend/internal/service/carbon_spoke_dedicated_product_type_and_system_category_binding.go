package service

import (
	"fmt"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) validateDedicatedCarbonSpokeCreation(input ProductCreateInput) error {
	if dedicatedProductTypeValue(input.ProductType) != product.ProductTypeCarbonSpoke {
		return nil
	}
	input.CarbonSpokeSpecification.Normalize()
	if err := product.ValidateCarbonSpokeProductSpecification(input.CarbonSpokeSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if input.ParentID != nil || input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 {
		return fmt.Errorf("%w: carbon spoke products use dedicated specifications and the product translation workflow", ErrProductSpecInvalid)
	}
	return nil
}

func (s *ProductService) validateDedicatedCarbonSpokeUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if existing.ProductType != product.ProductTypeCarbonSpoke {
		return nil
	}
	if input.UpdateParentID || (input.UpdateProductSpecificationTemplateID && input.ProductSpecificationTemplateID != nil) || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 {
		return fmt.Errorf("%w: carbon spoke products use dedicated specifications and the product translation workflow", ErrProductSpecInvalid)
	}
	if !input.UpdateCarbonSpokeSpecification {
		if input.CarbonSpokeSpecification != nil {
			return fmt.Errorf("%w: carbon spoke specification update marker is required", ErrProductSpecInvalid)
		}
		return nil
	}
	if existing.ParentID != nil && *existing.ParentID != 0 {
		return fmt.Errorf("%w: edit shared carbon spoke specifications on the source-language product", ErrProductSpecInvalid)
	}
	input.CarbonSpokeSpecification.Normalize()
	if err := product.ValidateCarbonSpokeProductSpecification(input.CarbonSpokeSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	return nil
}

package service

import (
	"fmt"
	"reflect"
	"strings"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) validateDedicatedSpokeCreation(input ProductCreateInput) error {
	kind := dedicatedProductTypeValue(input.ProductType)
	if kind != product.ProductTypeSpoke {
		if input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
		return nil
	}
	if input.SpokeSpecification == nil {
		return fmt.Errorf("%w: spoke specification document is required", ErrProductSpecInvalid)
	}
	input.SpokeSpecification.Normalize()
	if err := product.ValidateSpokesProductSpecification(input.SpokeSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.ParentID != nil {
		return fmt.Errorf("%w: spokes use their product-level specification, not templates, generic options, repair-kit models or manual translation parents", ErrProductSpecInvalid)
	}
	if len(input.Variants) == 0 && strings.TrimSpace(input.Status) != "inactive" {
		return fmt.Errorf("%w: a spoke without sales variants must remain an inactive draft", ErrProductSpecInvalid)
	}
	return nil
}

func (s *ProductService) validateDedicatedSpokeUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if existing.ProductType != product.ProductTypeSpoke {
		if input.UpdateProductCategoryID {
			return nil
		}
		if input.UpdateSpokeSpecification || input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
		return nil
	}

	if (input.UpdateProductSpecificationTemplateID && input.ProductSpecificationTemplateID != nil) || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.UpdateParentID {
		return fmt.Errorf("%w: spoke products cannot use templates, generic options, repair-kit models or manual translation parents", ErrProductSpecInvalid)
	}
	if input.SpokeSpecification != nil && !input.UpdateSpokeSpecification {
		return fmt.Errorf("%w: spoke specification update marker is required", ErrProductSpecInvalid)
	}
	if input.UpdateSpokeSpecification {
		input.SpokeSpecification.Normalize()
		if err := product.ValidateSpokesProductSpecification(input.SpokeSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(input.SpokeSpecification, existing.SpokeSpecification) {
			return fmt.Errorf("%w: edit shared spoke facts on the source-language product", ErrProductSpecInvalid)
		}
	}
	effectiveSpecification := existing.SpokeSpecification
	if input.UpdateSpokeSpecification {
		effectiveSpecification = input.SpokeSpecification
	}
	if err := product.ValidateSpokesProductSpecification(effectiveSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if input.Status != nil && strings.TrimSpace(*input.Status) == "active" {
		variants := existing.Variants
		if input.UpdateVariants {
			variants = make([]product.ProductVariant, 0, len(input.Variants))
			for _, variant := range input.Variants {
				if variant.IsActive == nil || *variant.IsActive {
					variants = append(variants, product.ProductVariant{IsActive: true})
				}
			}
		}
		if len(variants) == 0 {
			return fmt.Errorf("%w: add a sales SKU before activating a spoke product", ErrProductVariantInvalid)
		}
	}
	return nil
}

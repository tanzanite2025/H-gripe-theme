package service

import (
	"fmt"
	"reflect"
	"strings"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) validateDedicatedSpokeNippleCreation(input ProductCreateInput) error {
	kind := dedicatedProductTypeValue(input.ProductType)
	if kind != product.ProductTypeSpokeNipple {
		if input.SpokeNippleSpecification != nil {
			return fmt.Errorf("%w: spoke nipple specification requires spoke_nipple product_type", ErrProductSpecInvalid)
		}
		return nil
	}
	if input.SpokeNippleSpecification == nil {
		return fmt.Errorf("%w: spoke nipple specification document is required", ErrProductSpecInvalid)
	}
	input.SpokeNippleSpecification.Normalize()
	if err := product.ValidateSpokeNippleProductSpecification(input.SpokeNippleSpecification); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if input.ProductSpecificationTemplateID != nil || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.ParentID != nil {
		return fmt.Errorf("%w: spoke nipples use their product-level specification, not templates, generic options, repair-kit models or manual translation parents", ErrProductSpecInvalid)
	}
	if len(input.Variants) == 0 && strings.TrimSpace(input.Status) != "inactive" {
		return fmt.Errorf("%w: a spoke nipple without sales variants must remain an inactive draft", ErrProductSpecInvalid)
	}
	return nil
}

func (s *ProductService) validateDedicatedSpokeNippleUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if existing.ProductType != product.ProductTypeSpokeNipple {
		if input.UpdateProductCategoryID {
			return nil
		}
		if input.UpdateSpokeNippleSpecification || input.SpokeNippleSpecification != nil {
			return fmt.Errorf("%w: spoke nipple specification requires spoke_nipple product_type", ErrProductSpecInvalid)
		}
		return nil
	}

	if (input.UpdateProductSpecificationTemplateID && input.ProductSpecificationTemplateID != nil) || len(input.SpecValues) != 0 || len(input.VariantOptionValues) != 0 || len(input.OptionValueRelations) != 0 || len(input.SpokeRepairKitModelKeys) != 0 || input.UpdateParentID {
		return fmt.Errorf("%w: spoke nipple products cannot use templates, generic options, repair-kit models or manual translation parents", ErrProductSpecInvalid)
	}
	if input.SpokeNippleSpecification != nil && !input.UpdateSpokeNippleSpecification {
		return fmt.Errorf("%w: spoke nipple specification update marker is required", ErrProductSpecInvalid)
	}
	if input.UpdateSpokeNippleSpecification {
		input.SpokeNippleSpecification.Normalize()
		if err := product.ValidateSpokeNippleProductSpecification(input.SpokeNippleSpecification); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		if existing.ParentID != nil && !reflect.DeepEqual(input.SpokeNippleSpecification, existing.SpokeNippleSpecification) {
			return fmt.Errorf("%w: edit shared spoke nipple facts on the source-language product", ErrProductSpecInvalid)
		}
	}
	effectiveSpecification := existing.SpokeNippleSpecification
	if input.UpdateSpokeNippleSpecification {
		effectiveSpecification = input.SpokeNippleSpecification
	}
	if err := product.ValidateSpokeNippleProductSpecification(effectiveSpecification); err != nil {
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
			return fmt.Errorf("%w: add a sales SKU before activating a spoke nipple product", ErrProductVariantInvalid)
		}
	}
	return nil
}

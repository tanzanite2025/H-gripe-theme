package service

import (
	"fmt"

	"commerce-platform/internal/domain/product"
)

func (s *ProductService) buildProductVariantsForDedicatedType(kind string, templateID *uint, inputs []ProductVariantInput, currency string, options []product.ProductVariantOptionValue, hubSpecification *product.HubSpecification, allowInactiveProduct bool) ([]product.ProductVariant, error) {
	if kind == product.ProductTypeCarbonRim && len(inputs) == 0 && allowInactiveProduct {
		return []product.ProductVariant{}, nil
	}
	if (kind == product.ProductTypeSpoke || kind == product.ProductTypeSpokeNipple) && len(inputs) == 0 {
		return []product.ProductVariant{}, nil
	}
	if kind == product.ProductTypeHub {
		return s.buildDedicatedHubProductVariants(hubSpecification, inputs, currency, allowInactiveProduct)
	}
	if kind == product.ProductTypeWheelset {
		variants, err := s.buildVariantsWithZeroPrice(templateID, inputs, currency, options, false, allowInactiveProduct)
		if err != nil {
			return nil, err
		}
		for index := range variants {
			if err := product.ValidateWheelsetVariantSpecification(inputs[index].WheelsetVariantSpecification); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
			}
			variants[index].WheelsetVariantSpecification = inputs[index].WheelsetVariantSpecification
		}
		return variants, nil
	}
	if kind != product.ProductTypeCarbonRim {
		return s.buildVariantsWithZeroPrice(templateID, inputs, currency, options, false, allowInactiveProduct)
	}
	return s.buildDedicatedCarbonRimProductVariants(inputs, currency, allowInactiveProduct)
}

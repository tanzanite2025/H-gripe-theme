package service

import (
	"commerce-platform/internal/domain/product"
	"fmt"
	"reflect"
)

func (service *ProductService) validateSalesVariantAxleInterfaceCatalogReferences(kind string, inputs []ProductVariantInput, existing *product.Product) error {
	if len(inputs) == 0 && kind == product.ProductTypeWheelset {
		return fmt.Errorf("%w: wheelset products require SKU axle configurations", ErrProductVariantInvalid)
	}
	previous := map[uint]product.ProductVariant{}
	if existing != nil {
		for _, variant := range existing.Variants {
			previous[variant.ID] = variant
		}
	}
	for index := range inputs {
		input := &inputs[index]
		var saved product.ProductVariant
		if input.ID != nil {
			saved = previous[*input.ID]
		}
		if kind == product.ProductTypeWheelset {
			if input.WheelsetVariantSpecification == nil && saved.ID != 0 {
				input.WheelsetVariantSpecification = saved.WheelsetVariantSpecification
			}
			if err := product.ValidateWheelsetVariantSpecification(input.WheelsetVariantSpecification); err != nil {
				return fmt.Errorf("%w: %v", ErrProductVariantInvalid, err)
			}
			if existing != nil && existing.ParentID != nil && !reflect.DeepEqual(input.WheelsetVariantSpecification, saved.WheelsetVariantSpecification) {
				return fmt.Errorf("%w: edit shared wheelset SKU axle configurations on the source-language product", ErrProductVariantInvalid)
			}
		}
		variant := product.ProductVariant{HubVariantSpecification: input.HubVariantSpecification, WheelsetVariantSpecification: input.WheelsetVariantSpecification}
		for position, codes := range product.SalesVariantAxleInterfaceStandardCodes(variant) {
			if service.productRepo == nil {
				return fmt.Errorf("%w: axle catalog repository is unavailable", ErrProductVariantInvalid)
			}
			if err := service.productRepo.ValidateSalesVariantAxleInterfaceStandardCodes(codes, product.SalesVariantAxleInterfaceStandardCodes(saved)[position], position); err != nil {
				return fmt.Errorf("%w: SKU %s: %v", ErrProductVariantInvalid, input.SKU, err)
			}
		}
	}
	return nil
}

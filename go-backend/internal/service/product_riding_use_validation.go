package service

import (
	"commerce-platform/internal/domain/product"
	"fmt"
	"strings"
)

func (s *ProductService) validateProductRidingUseCodes(codes, allowDisabledCodes []string) error {
	uniqueCodes := make([]string, 0, len(codes))
	seenCodes := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		code = strings.TrimSpace(code)
		if _, exists := seenCodes[code]; exists {
			continue
		}
		seenCodes[code] = struct{}{}
		uniqueCodes = append(uniqueCodes, code)
	}
	if err := product.ValidateProductRidingUseCodes(uniqueCodes, false); err != nil {
		return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
	}
	if len(uniqueCodes) == 0 {
		return nil
	}
	if s.productRidingUseRepo == nil {
		if err := product.ValidateProductRidingUses(uniqueCodes, false); err != nil {
			return fmt.Errorf("%w: %v", ErrProductSpecInvalid, err)
		}
		return nil
	}
	if err := s.productRidingUseRepo.ValidateEnabledCodes(uniqueCodes, allowDisabledCodes); err != nil {
		return fmt.Errorf("%w: riding_uses contains a missing or disabled option", ErrProductSpecInvalid)
	}
	return nil
}

func productRidingUseCodesFromCreateInput(input ProductCreateInput) []string {
	codes := make([]string, 0)
	if input.BicycleTireSpecification != nil {
		codes = append(codes, input.BicycleTireSpecification.RidingUses...)
	}
	if input.CarbonRimSpecification != nil {
		codes = append(codes, input.CarbonRimSpecification.RidingUses...)
	}
	if input.WheelsetSpecification != nil {
		codes = append(codes, input.WheelsetSpecification.RidingUses...)
	}
	for _, variant := range input.Variants {
		if variant.HubVariantSpecification != nil {
			codes = append(codes, variant.HubVariantSpecification.RidingUses...)
		}
	}
	return codes
}

func productRidingUseCodesFromUpdateInput(input ProductUpdateInput) []string {
	codes := make([]string, 0)
	if input.UpdateBicycleTireSpecification && input.BicycleTireSpecification != nil {
		codes = append(codes, input.BicycleTireSpecification.RidingUses...)
	}
	if input.UpdateCarbonRimSpecification && input.CarbonRimSpecification != nil {
		codes = append(codes, input.CarbonRimSpecification.RidingUses...)
	}
	if input.UpdateWheelsetSpecification && input.WheelsetSpecification != nil {
		codes = append(codes, input.WheelsetSpecification.RidingUses...)
	}
	if input.UpdateVariants {
		for _, variant := range input.Variants {
			if variant.HubVariantSpecification != nil {
				codes = append(codes, variant.HubVariantSpecification.RidingUses...)
			}
		}
	}
	return codes
}

func productRidingUseCodesFromProduct(item *product.Product) []string {
	if item == nil {
		return nil
	}
	codes := make([]string, 0)
	if item.BicycleTireSpecification != nil {
		codes = append(codes, item.BicycleTireSpecification.RidingUses...)
	}
	if item.CarbonRimSpecification != nil {
		codes = append(codes, item.CarbonRimSpecification.RidingUses...)
	}
	if item.WheelsetSpecification != nil {
		codes = append(codes, item.WheelsetSpecification.RidingUses...)
	}
	for _, variant := range item.Variants {
		if variant.HubVariantSpecification != nil {
			codes = append(codes, variant.HubVariantSpecification.RidingUses...)
		}
	}
	return codes
}

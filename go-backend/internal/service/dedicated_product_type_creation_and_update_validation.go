package service

import (
	"fmt"

	"commerce-platform/internal/domain/product"
)

func dedicatedProductTypeValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func validateDedicatedProductTypeCreation(input ProductCreateInput) error {
	productType := dedicatedProductTypeValue(input.ProductType)
	if err := rejectWheelsetVariantSpecificationsOutsideWheelsetProduct(productType, input.Variants); err != nil {
		return err
	}
	if productType != product.ProductTypeCarbonSpoke && input.CarbonSpokeSpecification != nil {
		return fmt.Errorf("%w: carbon spoke specification requires carbon_spoke product_type", ErrProductSpecInvalid)
	}
	if productType != product.ProductTypeHub && input.HubSpecification != nil {
		return fmt.Errorf("%w: hub specification requires hub product_type", ErrProductSpecInvalid)
	}
	if productType != product.ProductTypeSpokeNipple && input.SpokeNippleSpecification != nil {
		return fmt.Errorf("%w: spoke nipple specification requires spoke_nipple product_type", ErrProductSpecInvalid)
	}
	if productType != product.ProductTypeHub {
		if err := rejectHubVariantSpecificationsOutsideHubProduct(input.Variants); err != nil {
			return err
		}
	}
	switch productType {
	case "":
		if input.BicycleTireSpecification != nil {
			return fmt.Errorf("%w: bicycle tire specification requires bicycle_tire product_type", ErrProductSpecInvalid)
		}
		if input.CarbonRimSpecification != nil {
			return fmt.Errorf("%w: carbon rim specification requires carbon_rim product_type", ErrProductSpecInvalid)
		}
		if input.WheelsetSpecification != nil {
			return fmt.Errorf("%w: wheelset specification requires wheelset product_type", ErrProductSpecInvalid)
		}
		if input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeCarbonRim:
		if input.BicycleTireSpecification != nil {
			return fmt.Errorf("%w: bicycle tire specification requires bicycle_tire product_type", ErrProductSpecInvalid)
		}
		if input.WheelsetSpecification != nil {
			return fmt.Errorf("%w: wheelset specification requires wheelset product_type", ErrProductSpecInvalid)
		}
		if input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
	case product.ProductTypeBicycleTire:
		if input.CarbonRimSpecification != nil {
			return fmt.Errorf("%w: carbon rim specification requires carbon_rim product_type", ErrProductSpecInvalid)
		}
		if input.WheelsetSpecification != nil {
			return fmt.Errorf("%w: wheelset specification requires wheelset product_type", ErrProductSpecInvalid)
		}
		if input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeWheelset:
		if input.CarbonRimSpecification != nil || input.BicycleTireSpecification != nil {
			return fmt.Errorf("%w: wheelset products cannot include carbon rim or bicycle tire specifications", ErrProductSpecInvalid)
		}
		if input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeSpoke:
		if input.CarbonRimSpecification != nil || input.BicycleTireSpecification != nil || input.WheelsetSpecification != nil {
			return fmt.Errorf("%w: spoke products cannot include carbon rim, bicycle tire or wheelset specifications", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeCarbonSpoke:
		if input.CarbonRimSpecification != nil || input.BicycleTireSpecification != nil || input.WheelsetSpecification != nil || input.SpokeSpecification != nil {
			return fmt.Errorf("%w: carbon spoke products cannot include another dedicated product specification", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeSpokeNipple:
		if input.CarbonRimSpecification != nil || input.BicycleTireSpecification != nil || input.WheelsetSpecification != nil || input.SpokeSpecification != nil {
			return fmt.Errorf("%w: spoke nipple products cannot include another dedicated product specification", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	case product.ProductTypeHub:
		if input.CarbonRimSpecification != nil || input.BicycleTireSpecification != nil || input.WheelsetSpecification != nil || input.SpokeSpecification != nil || input.SpokeNippleSpecification != nil || input.GenericProductSchema != nil {
			return fmt.Errorf("%w: hub products cannot include another dedicated or generic product specification", ErrProductSpecInvalid)
		}
		return rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants)
	default:
		return fmt.Errorf("%w: unsupported product_type", ErrProductSpecInvalid)
	}
	return nil
}

func validateDedicatedProductTypeUpdate(existing *product.Product, input *ProductUpdateInput) error {
	if err := rejectWheelsetVariantSpecificationsOutsideWheelsetProduct(existing.ProductType, input.Variants); err != nil {
		return err
	}
	if input.ProductType != nil && *input.ProductType != existing.ProductType {
		return fmt.Errorf("%w: product_type is immutable; dedicated product type changes require an explicit migration", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeBicycleTire && (input.UpdateBicycleTireSpecification || input.BicycleTireSpecification != nil) {
		return fmt.Errorf("%w: bicycle tire specification requires bicycle_tire product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeCarbonRim && (input.UpdateCarbonRimSpecification || input.CarbonRimSpecification != nil) {
		return fmt.Errorf("%w: carbon rim specification requires carbon_rim product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeWheelset && (input.UpdateWheelsetSpecification || input.WheelsetSpecification != nil) {
		return fmt.Errorf("%w: wheelset specification requires wheelset product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeSpoke && (input.UpdateSpokeSpecification || input.SpokeSpecification != nil) {
		return fmt.Errorf("%w: spoke specification requires spoke product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeHub && (input.UpdateHubSpecification || input.HubSpecification != nil) {
		return fmt.Errorf("%w: hub specification requires hub product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeCarbonSpoke && (input.UpdateCarbonSpokeSpecification || input.CarbonSpokeSpecification != nil) {
		return fmt.Errorf("%w: carbon spoke specification requires carbon_spoke product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType != product.ProductTypeSpokeNipple && (input.UpdateSpokeNippleSpecification || input.SpokeNippleSpecification != nil) {
		return fmt.Errorf("%w: spoke nipple specification requires spoke_nipple product_type", ErrProductSpecInvalid)
	}
	if existing.ProductType == product.ProductTypeWheelset && (input.UpdateCarbonRimSpecification || input.CarbonRimSpecification != nil || input.UpdateBicycleTireSpecification || input.BicycleTireSpecification != nil) {
		return fmt.Errorf("%w: wheelset products cannot include carbon rim or bicycle tire specifications", ErrProductSpecInvalid)
	}
	if existing.ProductType == product.ProductTypeSpoke && (input.UpdateCarbonRimSpecification || input.CarbonRimSpecification != nil || input.UpdateBicycleTireSpecification || input.BicycleTireSpecification != nil || input.UpdateWheelsetSpecification || input.WheelsetSpecification != nil) {
		return fmt.Errorf("%w: spoke products cannot include carbon rim, bicycle tire or wheelset specifications", ErrProductSpecInvalid)
	}
	if existing.ProductType == product.ProductTypeSpokeNipple && (input.UpdateCarbonRimSpecification || input.CarbonRimSpecification != nil || input.UpdateBicycleTireSpecification || input.BicycleTireSpecification != nil || input.UpdateWheelsetSpecification || input.WheelsetSpecification != nil || input.UpdateSpokeSpecification || input.SpokeSpecification != nil) {
		return fmt.Errorf("%w: spoke nipple products cannot include another dedicated product specification", ErrProductSpecInvalid)
	}
	if input.UpdateVariants && existing.ProductType != product.ProductTypeCarbonRim {
		if err := rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(input.Variants); err != nil {
			return err
		}
	}
	if input.UpdateVariants && existing.ProductType != product.ProductTypeHub {
		return rejectHubVariantSpecificationsOutsideHubProduct(input.Variants)
	}
	return nil
}

func rejectCarbonRimVariantSpecificationsOutsideCarbonRimProduct(inputs []ProductVariantInput) error {
	for _, input := range inputs {
		if input.CarbonRimSpecification != nil {
			return fmt.Errorf("%w: carbon rim SKU specification requires carbon_rim product_type", ErrProductVariantInvalid)
		}
	}
	return nil
}

func rejectHubVariantSpecificationsOutsideHubProduct(inputs []ProductVariantInput) error {
	for _, input := range inputs {
		if input.HubVariantSpecification != nil {
			return fmt.Errorf("%w: hub SKU specification requires hub product_type", ErrProductVariantInvalid)
		}
	}
	return nil
}

func rejectWheelsetVariantSpecificationsOutsideWheelsetProduct(kind string, inputs []ProductVariantInput) error {
	for _, input := range inputs {
		if kind != product.ProductTypeWheelset && input.WheelsetVariantSpecification != nil {
			return fmt.Errorf("%w: wheelset SKU specifications require wheelset product_type", ErrProductVariantInvalid)
		}
	}
	return nil
}

package product

import (
	"fmt"
	"strings"
)

type CarbonRimWheelSizeDefinition struct {
	BeadSeatDiameterMM float64
	Label              string
}

var carbonRimWheelSizeDefinitions = map[string]CarbonRimWheelSizeDefinition{
	"700c": {622, "700C"}, "29-inch": {622, "29 inch"},
	"650b": {584, "650B"}, "27.5-inch": {584, "27.5 inch"},
	"650c": {571, "650C"}, "26-inch": {559, "26 inch"},
	"24-inch": {507, "24 inch"}, "20-inch-406": {406, "20 inch (406 mm BSD)"},
	"20-inch-451": {451, "20 inch (451 mm BSD)"},
}

func CarbonRimWheelSizeDisplayLabel(wheelSize string) string {
	return carbonRimWheelSizeDefinitions[wheelSize].Label
}

// New products require these facts. Older version-1 documents may omit them
// until explicitly completed; a 622 mm BSD must not invent 700C vs 29-inch use.
func ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec *CarbonRimSpecification, requireComplete bool) error {
	if spec == nil {
		return fmt.Errorf("carbon rim specification is required")
	}
	if requireComplete && (spec.WheelSize == "" || spec.Material == "" || len(spec.RidingUses) == 0) {
		return fmt.Errorf("wheel_size, material and at least one riding_uses value are required")
	}
	if spec.WheelSize != "" {
		definition, exists := carbonRimWheelSizeDefinitions[spec.WheelSize]
		if !exists || definition.BeadSeatDiameterMM != spec.BeadSeatDiameterMM {
			return fmt.Errorf("wheel_size must be supported and agree with bead_seat_diameter_mm")
		}
	}
	if spec.Material != "" && spec.Material != "carbon_fiber" {
		return fmt.Errorf("carbon rim material must be carbon_fiber")
	}
	if strings.TrimSpace(spec.MaterialDetails) != "" && spec.Material != "carbon_fiber" {
		return fmt.Errorf("material_details requires explicit carbon_fiber material")
	}
	if len(spec.MaterialDetails) > 500 {
		return fmt.Errorf("material_details exceeds 500 bytes")
	}
	return ValidateProductRidingUseCodes(spec.RidingUses, false)
}

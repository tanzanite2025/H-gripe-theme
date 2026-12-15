package product

import (
	"fmt"
	"strings"
)

type CarbonRimWheelSizeDefinition struct {
	BeadSeatDiameterMM float64
	Label              string
	FilterOptionKey    string
}

var carbonRimWheelSizeDefinitions = map[string]CarbonRimWheelSizeDefinition{
	"700c":        {BeadSeatDiameterMM: 622, Label: "700C", FilterOptionKey: "700c"},
	"29-inch":     {BeadSeatDiameterMM: 622, Label: "29 inch", FilterOptionKey: "29"},
	"650b":        {BeadSeatDiameterMM: 584, Label: "650B", FilterOptionKey: "27.5"},
	"27.5-inch":   {BeadSeatDiameterMM: 584, Label: "27.5 inch", FilterOptionKey: "27.5"},
	"650c":        {BeadSeatDiameterMM: 571, Label: "650C", FilterOptionKey: "650c"},
	"26-inch":     {BeadSeatDiameterMM: 559, Label: "26 inch", FilterOptionKey: "26"},
	"24-inch":     {BeadSeatDiameterMM: 507, Label: "24 inch", FilterOptionKey: "24"},
	"20-inch-406": {BeadSeatDiameterMM: 406, Label: "20 inch (406 mm BSD)", FilterOptionKey: "20"},
	"20-inch-451": {BeadSeatDiameterMM: 451, Label: "20 inch (451 mm BSD)", FilterOptionKey: "20"},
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

package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
)

type SalesVariantAxleInterfaceStandardReference struct {
	StandardCode               string   `json:"standard_code"`
	DisplayName                string   `json:"display_name"`
	Position                   string   `json:"position"`
	AxleType                   string   `json:"axle_type"`
	HubOverLocknutDimensionMM  int      `json:"hub_over_locknut_dimension_mm"`
	DropoutInterfaceDiameterMM *float64 `json:"dropout_interface_diameter_mm"`
	LifecycleStatus            string   `json:"lifecycle_status"`
}

var productAxleInterfaceStandardCodePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,79}$`)

func SalesVariantAxleInterfaceStandardCodes(variant ProductVariant) map[string][]string {
	result := map[string][]string{}
	if specification := variant.HubVariantSpecification; specification != nil {
		if specification.FrontHub != nil {
			result["front"] = specification.FrontHub.AxleInterfaceStandardCodes
		}
		if specification.RearHub != nil {
			result["rear"] = specification.RearHub.AxleInterfaceStandardCodes
		}
	}
	if specification := variant.WheelsetVariantSpecification; specification != nil {
		result["front"] = specification.FrontWheel.AxleInterfaceStandardCodes
		result["rear"] = specification.RearWheel.AxleInterfaceStandardCodes
	}
	return result
}

type WheelsetVariantSpecification struct {
	SchemaVersion int                                       `json:"schema_version"`
	FrontWheel    WheelsetVariantAxleInterfaceConfiguration `json:"front_wheel"`
	RearWheel     WheelsetVariantAxleInterfaceConfiguration `json:"rear_wheel"`
}

type WheelsetVariantAxleInterfaceConfiguration struct {
	AxleInterfaceStandardCodes []string `json:"axle_interface_standard_codes"`
}

func (specification *WheelsetVariantSpecification) UnmarshalJSON(data []byte) error {
	type wheelsetVariantSpecificationJSON WheelsetVariantSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*wheelsetVariantSpecificationJSON)(specification))
}

func (configuration *HubVariantPositionConfiguration) UnmarshalJSON(data []byte) error {
	type hubVariantPositionConfigurationJSON HubVariantPositionConfiguration
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*hubVariantPositionConfigurationJSON)(configuration))
}

func (configuration *WheelsetVariantAxleInterfaceConfiguration) UnmarshalJSON(data []byte) error {
	type wheelsetVariantAxleInterfaceConfigurationJSON WheelsetVariantAxleInterfaceConfiguration
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*wheelsetVariantAxleInterfaceConfigurationJSON)(configuration))
}

func ValidateProductAxleInterfaceStandardCodes(codes []string) error {
	if len(codes) == 0 || len(codes) > 32 {
		return fmt.Errorf("axle_interface_standard_codes requires between 1 and 32 catalog codes")
	}
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		if !productAxleInterfaceStandardCodePattern.MatchString(code) || seen[code] {
			return fmt.Errorf("axle_interface_standard_codes contains an invalid or duplicate catalog code %q", code)
		}
		seen[code] = true
	}
	return nil
}

func ValidateWheelsetVariantSpecification(specification *WheelsetVariantSpecification) error {
	if specification == nil || specification.SchemaVersion != 2 {
		return fmt.Errorf("every wheelset SKU requires wheelset_variant_specification schema_version 2")
	}
	if err := ValidateProductAxleInterfaceStandardCodes(specification.FrontWheel.AxleInterfaceStandardCodes); err != nil {
		return fmt.Errorf("front_wheel: %w", err)
	}
	if err := ValidateProductAxleInterfaceStandardCodes(specification.RearWheel.AxleInterfaceStandardCodes); err != nil {
		return fmt.Errorf("rear_wheel: %w", err)
	}
	return nil
}

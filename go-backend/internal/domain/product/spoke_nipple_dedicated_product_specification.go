package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strings"
)

const (
	ProductTypeSpokeNipple                               = "spoke_nipple"
	SpokeNippleProductCategorySlug                       = "spoke-nipples"
	SpokeNippleProductSpecificationVersion               = 3
	SpokeNippleRimNipplePositionInternal                 = "internal"
	SpokeNippleRimNipplePositionExternal                 = "external"
	SpokeNippleAntiLooseningMethodNone                   = "none"
	SpokeNippleAntiLooseningMethodMechanicalSelfLocking  = "mechanical_self_locking"
	SpokeNippleAntiLooseningMethodThreadLockingTreatment = "thread_locking_treatment"
	SpokeNippleAntiLooseningMethodManufacturerSpecific   = "manufacturer_specific"
	SpokeNippleDriveInterfaceExternalHex                 = "external_hex"
	SpokeNippleDriveInterfaceDoubleSquare                = "double_square"
)

// SpokeNippleProductSpecification contains manufacturer facts shared by one
// spoke nipple product. Actual sale quantities, price, and stock belong to
// product variants.
type SpokeNippleProductSpecification struct {
	SchemaVersion           int       `json:"schema_version"`
	ModelName               string    `json:"model_name"`
	ManufacturerPartNumber  string    `json:"manufacturer_part_number,omitempty"`
	ManufacturerFamily      string    `json:"manufacturer_family,omitempty"`
	Material                string    `json:"material,omitempty"`
	ThreadStandard          string    `json:"thread_standard,omitempty"`
	CompatibleSpokeGauges   []string  `json:"compatible_spoke_gauges,omitempty"`
	LengthOptionsMM         []float64 `json:"length_options_mm,omitempty"`
	RimNipplePosition       string    `json:"rim_nipple_position,omitempty"`
	AntiLooseningMethod     string    `json:"anti_loosening_method,omitempty"`
	HeadType                string    `json:"head_type,omitempty"`
	RimSideDriveInterface   string    `json:"rim_side_drive_interface,omitempty"`
	RimSideToolSizeMM       *float64  `json:"rim_side_tool_size_mm,omitempty"`
	HeadDiameterMM          *float64  `json:"head_diameter_mm,omitempty"`
	Coating                 string    `json:"coating,omitempty"`
	ColorOptions            []string  `json:"color_options,omitempty"`
	ManufacturerOptions     []string  `json:"manufacturer_options,omitempty"`
	ManufacturerDescription string    `json:"manufacturer_description,omitempty"`
	ManufacturerClaims      []string  `json:"manufacturer_claims,omitempty"`
	SourceURLs              []string  `json:"source_urls,omitempty"`
}

func (spec *SpokeNippleProductSpecification) UnmarshalJSON(data []byte) error {
	type spokeNippleProductSpecificationJSON SpokeNippleProductSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*spokeNippleProductSpecificationJSON)(spec))
}

func (spec *SpokeNippleProductSpecification) Normalize() {
	if spec == nil {
		return
	}
	spec.ModelName = strings.TrimSpace(spec.ModelName)
	spec.ManufacturerPartNumber = strings.TrimSpace(spec.ManufacturerPartNumber)
	spec.ManufacturerFamily = strings.TrimSpace(spec.ManufacturerFamily)
	spec.Material = strings.TrimSpace(spec.Material)
	spec.ThreadStandard = strings.TrimSpace(spec.ThreadStandard)
	spec.RimNipplePosition = strings.ToLower(strings.TrimSpace(spec.RimNipplePosition))
	spec.AntiLooseningMethod = strings.ToLower(strings.TrimSpace(spec.AntiLooseningMethod))
	spec.HeadType = strings.TrimSpace(spec.HeadType)
	spec.RimSideDriveInterface = strings.ToLower(strings.TrimSpace(spec.RimSideDriveInterface))
	spec.Coating = strings.TrimSpace(spec.Coating)
	spec.ManufacturerDescription = strings.TrimSpace(spec.ManufacturerDescription)
	for _, values := range [][]string{spec.CompatibleSpokeGauges, spec.ColorOptions, spec.ManufacturerOptions, spec.ManufacturerClaims, spec.SourceURLs} {
		for index := range values {
			values[index] = strings.TrimSpace(values[index])
		}
	}
}

func ValidateSpokeNippleProductSpecification(spec *SpokeNippleProductSpecification) error {
	if spec == nil || spec.SchemaVersion != SpokeNippleProductSpecificationVersion {
		return fmt.Errorf("spoke_nipple_specification requires schema_version %d", SpokeNippleProductSpecificationVersion)
	}
	if strings.TrimSpace(spec.ModelName) == "" || len(spec.ModelName) > 120 {
		return fmt.Errorf("model_name is required and must not exceed 120 bytes")
	}
	for _, field := range []struct {
		name  string
		value string
		limit int
	}{
		{"manufacturer_part_number", spec.ManufacturerPartNumber, 120},
		{"manufacturer_family", spec.ManufacturerFamily, 120},
		{"material", spec.Material, 160},
		{"thread_standard", spec.ThreadStandard, 120},
		{"rim_nipple_position", spec.RimNipplePosition, 20},
		{"anti_loosening_method", spec.AntiLooseningMethod, 40},
		{"head_type", spec.HeadType, 120},
		{"coating", spec.Coating, 120},
		{"manufacturer_description", spec.ManufacturerDescription, 4000},
	} {
		if len(field.value) > field.limit {
			return fmt.Errorf("%s exceeds %d bytes", field.name, field.limit)
		}
	}
	if spec.RimNipplePosition != "" && spec.RimNipplePosition != SpokeNippleRimNipplePositionInternal && spec.RimNipplePosition != SpokeNippleRimNipplePositionExternal {
		return fmt.Errorf("rim_nipple_position must be internal or external")
	}
	if spec.AntiLooseningMethod != "" && !isSupportedSpokeNippleAntiLooseningMethod(spec.AntiLooseningMethod) {
		return fmt.Errorf("anti_loosening_method must be a supported anti-loosening method")
	}
	if spec.RimSideDriveInterface != "" && !isSupportedSpokeNippleDriveInterface(spec.RimSideDriveInterface) {
		return fmt.Errorf("rim_side_drive_interface must be a supported nipple drive interface")
	}
	if spec.RimSideToolSizeMM != nil && !isFinitePositiveSpokeNippleMeasurement(*spec.RimSideToolSizeMM) {
		return fmt.Errorf("rim_side_tool_size_mm must be a finite positive number")
	}
	if spec.HeadDiameterMM != nil && !isFinitePositiveSpokeNippleMeasurement(*spec.HeadDiameterMM) {
		return fmt.Errorf("head_diameter_mm must be a finite positive number")
	}
	if err := validateSpokeNippleTextValues("compatible_spoke_gauges", spec.CompatibleSpokeGauges, 80); err != nil {
		return err
	}
	if err := validateSpokeNippleTextValues("color_options", spec.ColorOptions, 120); err != nil {
		return err
	}
	if err := validateSpokeNippleTextValues("manufacturer_options", spec.ManufacturerOptions, 240); err != nil {
		return err
	}
	if err := validateSpokeNippleTextValues("manufacturer_claims", spec.ManufacturerClaims, 500); err != nil {
		return err
	}
	seenLengths := make(map[float64]struct{}, len(spec.LengthOptionsMM))
	for _, length := range spec.LengthOptionsMM {
		if !isFinitePositiveSpokeNippleMeasurement(length) {
			return fmt.Errorf("length_options_mm values must be finite positive numbers")
		}
		if _, exists := seenLengths[length]; exists {
			return fmt.Errorf("length_options_mm cannot contain duplicate values")
		}
		seenLengths[length] = struct{}{}
	}
	if err := validateSpokeNippleTextValues("source_urls", spec.SourceURLs, 1000); err != nil {
		return err
	}
	for _, source := range spec.SourceURLs {
		parsed, err := url.Parse(source)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
			return fmt.Errorf("source_urls values must be absolute HTTP(S) URLs")
		}
	}
	return nil
}

func isSupportedSpokeNippleDriveInterface(driveInterface string) bool {
	switch driveInterface {
	case SpokeNippleDriveInterfaceExternalHex, SpokeNippleDriveInterfaceDoubleSquare:
		return true
	default:
		return false
	}
}

func isSupportedSpokeNippleAntiLooseningMethod(method string) bool {
	switch method {
	case SpokeNippleAntiLooseningMethodNone,
		SpokeNippleAntiLooseningMethodMechanicalSelfLocking,
		SpokeNippleAntiLooseningMethodThreadLockingTreatment,
		SpokeNippleAntiLooseningMethodManufacturerSpecific:
		return true
	default:
		return false
	}
}

func validateSpokeNippleTextValues(name string, values []string, maxBytes int) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if normalized == "" || len(value) > maxBytes {
			return fmt.Errorf("%s values must be non-empty and not exceed %d bytes", name, maxBytes)
		}
		if _, exists := seen[normalized]; exists {
			return fmt.Errorf("%s cannot contain duplicate values", name)
		}
		seen[normalized] = struct{}{}
	}
	return nil
}

func isFinitePositiveSpokeNippleMeasurement(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

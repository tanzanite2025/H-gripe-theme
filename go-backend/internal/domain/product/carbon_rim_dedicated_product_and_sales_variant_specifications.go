package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
)

const ProductTypeCarbonRim = "carbon_rim"

// CarbonRimSpecification is a versioned, typed product-owned document. It is
// stored atomically with the product, independently of specification templates.
type CarbonRimSpecification struct {
	FinishOptions       []CarbonRimSelectableOption `json:"finish_options,omitempty"`
	DecalOptions        []CarbonRimSelectableOption `json:"decal_options,omitempty"`
	WheelSize           string                      `json:"wheel_size,omitempty"`
	Material            string                      `json:"material,omitempty"`
	MaterialDetails     string                      `json:"material_details,omitempty"`
	RidingUses          []string                    `json:"riding_uses,omitempty"`
	SchemaVersion       int                         `json:"schema_version"`
	Model               string                      `json:"model"`
	BeadSeatDiameterMM  float64                     `json:"bead_seat_diameter_mm,omitempty"`
	DepthMM             float64                     `json:"depth_mm,omitempty"`
	InternalWidthMM     float64                     `json:"internal_width_mm,omitempty"`
	ExternalWidthMM     float64                     `json:"external_width_mm,omitempty"`
	BeadStructure       string                      `json:"bead_structure,omitempty"`
	TubelessReady       *bool                       `json:"tubeless_ready"`
	MaxTirePressurePSI  *float64                    `json:"max_tire_pressure_psi,omitempty"`
	RimTapeRequired     *bool                       `json:"rim_tape_required,omitempty"`
	ValveHoleDiameterMM *float64                    `json:"valve_hole_diameter_mm,omitempty"`
	AsymmetricOffsetMM  *float64                    `json:"asymmetric_offset_mm,omitempty"`
	TechnicalNotes      string                      `json:"technical_notes,omitempty"`
}

// CarbonRimSelectableOption stores the product-level label and thumbnail for
// a customer-facing finish or decal choice. SKU values remain the inventory
// identity and refer to Value.
type CarbonRimSelectableOption struct {
	ImageMediaAssetID *uint  `json:"image_media_asset_id,omitempty"`
	Value             string `json:"value"`
	Label             string `json:"label,omitempty"`
	ImageURL          string `json:"image_url,omitempty"`
}

type CarbonRimVariantSpecification struct {
	SpokeHoleCount       int      `json:"spoke_hole_count,omitempty"`
	DrillingPattern      string   `json:"drilling_pattern"`
	FinishCode           string   `json:"finish_code"`
	DecalName            string   `json:"decal_name,omitempty"`
	ERDMM                *float64 `json:"erd_mm,omitempty"`
	ERDMeasurementNotes  string   `json:"erd_measurement_notes,omitempty"`
	WeightToleranceGrams float64  `json:"weight_tolerance_grams,omitempty"`
}

// Reject misspelled or unimplemented engineering fields rather than accepting
// a successful save which silently discarded a manufacturer's specification.
func (spec *CarbonRimSpecification) UnmarshalJSON(data []byte) error {
	type carbonRimSpecificationJSON CarbonRimSpecification
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	delete(fields, "riding_use_weight_references")
	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*carbonRimSpecificationJSON)(spec))
}

func (spec *CarbonRimVariantSpecification) UnmarshalJSON(data []byte) error {
	type carbonRimVariantSpecificationJSON CarbonRimVariantSpecification
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	delete(fields, "build_version")
	delete(fields, "net_weight_grams")
	data, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*carbonRimVariantSpecificationJSON)(spec))
}

func ValidateCarbonRimSpecification(spec *CarbonRimSpecification) error {
	if spec == nil || spec.SchemaVersion != 1 || strings.TrimSpace(spec.Model) == "" || len(spec.Model) > 120 {
		return fmt.Errorf("carbon_rim_specification requires schema_version 1 and a model (max 120 characters)")
	}
	for name, value := range map[string]float64{"bead_seat_diameter_mm": spec.BeadSeatDiameterMM, "depth_mm": spec.DepthMM, "internal_width_mm": spec.InternalWidthMM, "external_width_mm": spec.ExternalWidthMM} {
		if !isFinitePositiveCarbonRimMeasurement(value) {
			return fmt.Errorf("%s must be a finite positive number", name)
		}
	}
	if spec.ExternalWidthMM <= spec.InternalWidthMM || spec.DepthMM >= spec.BeadSeatDiameterMM/2 {
		return fmt.Errorf("external_width_mm must exceed internal_width_mm; depth_mm must be less than the bead seat radius")
	}
	if spec.BeadStructure != "hooked" && spec.BeadStructure != "hookless" {
		return fmt.Errorf("bead_structure must be hooked or hookless")
	}
	if spec.TubelessReady == nil {
		return fmt.Errorf("tubeless_ready must explicitly be true or false")
	}
	if spec.MaxTirePressurePSI != nil && !isFinitePositiveCarbonRimMeasurement(*spec.MaxTirePressurePSI) {
		return fmt.Errorf("max_tire_pressure_psi must be positive when provided")
	}
	if spec.AsymmetricOffsetMM != nil && (math.IsNaN(*spec.AsymmetricOffsetMM) || math.IsInf(*spec.AsymmetricOffsetMM, 0) || *spec.AsymmetricOffsetMM < 0 || *spec.AsymmetricOffsetMM >= spec.ExternalWidthMM/2) {
		return fmt.Errorf("asymmetric_offset_mm must be non-negative and less than half the external width")
	}
	if spec.ValveHoleDiameterMM != nil && !isFinitePositiveCarbonRimMeasurement(*spec.ValveHoleDiameterMM) {
		return fmt.Errorf("valve_hole_diameter_mm must be positive when provided")
	}
	if len(spec.TechnicalNotes) > 4000 {
		return fmt.Errorf("technical_notes exceeds 4000 bytes")
	}
	if err := ValidateCarbonRimWheelSizeMaterialAndRidingUses(spec, false); err != nil {
		return err
	}
	if err := ValidateCarbonRimSelectableOptions(spec); err != nil {
		return err
	}
	if err := validateCarbonRimSelectableOptionImages(spec); err != nil {
		return err
	}
	return nil
}

// ValidateCarbonRimDraftSpecification accepts blank engineering facts for an
// unpublished product while rejecting malformed values that were supplied.
func ValidateCarbonRimDraftSpecification(spec *CarbonRimSpecification) error {
	if spec == nil || spec.SchemaVersion != 1 || strings.TrimSpace(spec.Model) == "" || len(spec.Model) > 120 {
		return fmt.Errorf("carbon_rim_specification requires schema_version 1 and a model (max 120 characters)")
	}
	for name, value := range map[string]float64{
		"bead_seat_diameter_mm": spec.BeadSeatDiameterMM,
		"depth_mm":              spec.DepthMM,
		"internal_width_mm":     spec.InternalWidthMM,
		"external_width_mm":     spec.ExternalWidthMM,
	} {
		if value != 0 && !isFinitePositiveCarbonRimMeasurement(value) {
			return fmt.Errorf("%s must be a finite positive number when provided", name)
		}
	}
	if spec.InternalWidthMM > 0 && spec.ExternalWidthMM > 0 && spec.ExternalWidthMM <= spec.InternalWidthMM {
		return fmt.Errorf("external_width_mm must exceed internal_width_mm")
	}
	if spec.DepthMM > 0 && spec.BeadSeatDiameterMM > 0 && spec.DepthMM >= spec.BeadSeatDiameterMM/2 {
		return fmt.Errorf("depth_mm must be less than the bead seat radius")
	}
	if spec.WheelSize != "" {
		definition, exists := carbonRimWheelSizeDefinitions[spec.WheelSize]
		if !exists || (spec.BeadSeatDiameterMM > 0 && definition.BeadSeatDiameterMM != spec.BeadSeatDiameterMM) {
			return fmt.Errorf("wheel_size must be supported and agree with bead_seat_diameter_mm when both are provided")
		}
	}
	if spec.Material != "" && spec.Material != "carbon_fiber" {
		return fmt.Errorf("carbon rim material must be carbon_fiber")
	}
	if spec.BeadStructure != "" && spec.BeadStructure != "hooked" && spec.BeadStructure != "hookless" {
		return fmt.Errorf("bead_structure must be hooked or hookless when provided")
	}
	if spec.AsymmetricOffsetMM != nil && (*spec.AsymmetricOffsetMM < 0 || math.IsNaN(*spec.AsymmetricOffsetMM) || math.IsInf(*spec.AsymmetricOffsetMM, 0)) {
		return fmt.Errorf("asymmetric_offset_mm must be finite and non-negative")
	}
	if spec.AsymmetricOffsetMM != nil && spec.ExternalWidthMM > 0 && *spec.AsymmetricOffsetMM >= spec.ExternalWidthMM/2 {
		return fmt.Errorf("asymmetric_offset_mm must be less than half the external width")
	}
	if spec.MaxTirePressurePSI != nil && !isFinitePositiveCarbonRimMeasurement(*spec.MaxTirePressurePSI) {
		return fmt.Errorf("max_tire_pressure_psi must be positive when provided")
	}
	if spec.ValveHoleDiameterMM != nil && !isFinitePositiveCarbonRimMeasurement(*spec.ValveHoleDiameterMM) {
		return fmt.Errorf("valve_hole_diameter_mm must be positive when provided")
	}
	if len(spec.MaterialDetails) > 500 || len(spec.TechnicalNotes) > 4000 {
		return fmt.Errorf("carbon rim material details or technical notes exceed their supported length")
	}
	if err := ValidateProductRidingUseCodes(spec.RidingUses, false); err != nil {
		return err
	}
	if err := ValidateCarbonRimSelectableOptions(spec); err != nil {
		return err
	}
	return nil
}

func ValidateCarbonRimSelectableOptions(spec *CarbonRimSpecification) error {
	if spec == nil {
		return nil
	}
	if err := validateCarbonRimSelectableOptionList("finish_options", spec.FinishOptions, true); err != nil {
		return err
	}
	return validateCarbonRimSelectableOptionList("decal_options", spec.DecalOptions, false)
}

func validateCarbonRimSelectableOptionImages(spec *CarbonRimSpecification) error {
	if spec == nil {
		return nil
	}
	for _, option := range spec.FinishOptions {
		if strings.TrimSpace(option.ImageURL) == "" {
			return fmt.Errorf("finish option %q requires an image before the product can be active", option.Value)
		}
	}
	for _, option := range spec.DecalOptions {
		if strings.TrimSpace(option.ImageURL) == "" {
			return fmt.Errorf("decal option %q requires an image before the product can be active", option.Value)
		}
	}
	return nil
}

func ValidateCarbonRimVariantSelectableOptions(
	specification *CarbonRimSpecification,
	variantSpecification *CarbonRimVariantSpecification,
) error {
	if specification == nil || variantSpecification == nil {
		return nil
	}
	if len(specification.FinishOptions) > 0 && variantSpecification.FinishCode != "" && !carbonRimSelectableOptionValueExists(specification.FinishOptions, variantSpecification.FinishCode) {
		return fmt.Errorf("finish_code must reference an option configured on the carbon rim product")
	}
	if len(specification.DecalOptions) > 0 && variantSpecification.DecalName != "" && !carbonRimSelectableOptionValueExists(specification.DecalOptions, variantSpecification.DecalName) {
		return fmt.Errorf("decal_name must reference an option configured on the carbon rim product")
	}
	return nil
}

func carbonRimSelectableOptionValueExists(options []CarbonRimSelectableOption, value string) bool {
	for _, option := range options {
		if option.Value == value {
			return true
		}
	}
	return false
}

func validateCarbonRimSelectableOptionList(field string, options []CarbonRimSelectableOption, requireFinishCode bool) error {
	if len(options) > 32 {
		return fmt.Errorf("%s cannot contain more than 32 options", field)
	}
	seenValues := make(map[string]struct{}, len(options))
	for index, option := range options {
		value := strings.TrimSpace(option.Value)
		if value == "" {
			return fmt.Errorf("%s[%d].value is required", field, index)
		}
		if value != option.Value {
			return fmt.Errorf("%s[%d].value must not have surrounding whitespace", field, index)
		}
		if requireFinishCode && (!carbonRimFinishCodePattern.MatchString(value) || len(value) > 80) {
			return fmt.Errorf("%s[%d].value must be a lowercase hyphen-separated finish code (max 80 characters)", field, index)
		}
		if !requireFinishCode && len(value) > 120 {
			return fmt.Errorf("%s[%d].value exceeds 120 bytes", field, index)
		}
		if _, exists := seenValues[value]; exists {
			return fmt.Errorf("%s contains a duplicate value", field)
		}
		seenValues[value] = struct{}{}
		if len(option.Label) > 240 {
			return fmt.Errorf("%s[%d].label exceeds 240 bytes", field, index)
		}
		if option.ImageMediaAssetID != nil && *option.ImageMediaAssetID == 0 {
			return fmt.Errorf("%s[%d].image_media_asset_id must be positive", field, index)
		}
		if err := validateCarbonRimOptionImageURL(option.ImageURL); err != nil {
			return fmt.Errorf("%s[%d].image_url: %w", field, index, err)
		}
	}
	return nil
}

func validateCarbonRimOptionImageURL(value string) error {
	imageURL := strings.TrimSpace(value)
	if imageURL == "" {
		return nil
	}
	if len(imageURL) > 2048 {
		return fmt.Errorf("must not exceed 2048 characters")
	}
	parsed, err := url.ParseRequestURI(imageURL)
	if err != nil {
		return fmt.Errorf("must be an HTTP(S) or root-relative image URL")
	}
	if parsed.IsAbs() && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		return nil
	}
	if strings.HasPrefix(imageURL, "/") && !strings.HasPrefix(imageURL, "//") {
		return nil
	}
	return fmt.Errorf("must be an HTTP(S) or root-relative image URL")
}

var carbonRimFinishCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidateCarbonRimVariantSpecification(spec *CarbonRimVariantSpecification) error {
	if spec == nil {
		return fmt.Errorf("each carbon rim SKU requires carbon_rim_specification")
	}
	if spec.SpokeHoleCount <= 0 || spec.SpokeHoleCount > 128 {
		return fmt.Errorf("spoke_hole_count must be between 1 and 128")
	}
	switch spec.DrillingPattern {
	case "uniform", "paired", "2-to-1", "g3":
	default:
		return fmt.Errorf("unsupported drilling_pattern")
	}
	if !carbonRimFinishCodePattern.MatchString(spec.FinishCode) || len(spec.FinishCode) > 80 {
		return fmt.Errorf("finish_code must be a lowercase hyphen-separated code (max 80 characters)")
	}
	if len(spec.DecalName) > 120 {
		return fmt.Errorf("decal_name exceeds 120 bytes")
	}
	if spec.ERDMM != nil && (!isFinitePositiveCarbonRimMeasurement(*spec.ERDMM) || strings.TrimSpace(spec.ERDMeasurementNotes) == "") {
		return fmt.Errorf("erd_mm requires a positive value and erd_measurement_notes")
	}
	if len(spec.ERDMeasurementNotes) > 1000 {
		return fmt.Errorf("erd_measurement_notes exceeds 1000 bytes")
	}
	if spec.WeightToleranceGrams < 0 || math.IsNaN(spec.WeightToleranceGrams) || math.IsInf(spec.WeightToleranceGrams, 0) {
		return fmt.Errorf("weight_tolerance_grams must be non-negative when provided")
	}
	return nil
}

func ValidateCarbonRimDraftVariantSpecification(spec *CarbonRimVariantSpecification) error {
	if spec == nil {
		return fmt.Errorf("each carbon rim SKU requires carbon_rim_specification")
	}
	if spec.SpokeHoleCount < 0 || spec.SpokeHoleCount > 128 {
		return fmt.Errorf("spoke_hole_count must be between 1 and 128 when provided")
	}
	if spec.DrillingPattern != "" {
		switch spec.DrillingPattern {
		case "uniform", "paired", "2-to-1", "g3":
		default:
			return fmt.Errorf("unsupported drilling_pattern")
		}
	}
	if spec.FinishCode != "" && (!carbonRimFinishCodePattern.MatchString(spec.FinishCode) || len(spec.FinishCode) > 80) {
		return fmt.Errorf("finish_code must be a lowercase hyphen-separated code (max 80 characters)")
	}
	if len(spec.DecalName) > 120 {
		return fmt.Errorf("decal_name exceeds 120 bytes")
	}
	if spec.ERDMM != nil && !isFinitePositiveCarbonRimMeasurement(*spec.ERDMM) {
		return fmt.Errorf("erd_mm must be positive when provided")
	}
	if len(spec.ERDMeasurementNotes) > 1000 {
		return fmt.Errorf("erd_measurement_notes exceeds 1000 bytes")
	}
	if spec.WeightToleranceGrams < 0 || math.IsNaN(spec.WeightToleranceGrams) || math.IsInf(spec.WeightToleranceGrams, 0) {
		return fmt.Errorf("weight_tolerance_grams must be non-negative when provided")
	}
	return nil
}

func isFinitePositiveCarbonRimMeasurement(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

// One complete actual SKU choice avoids generating unavailable combinations.
func CarbonRimSalesConfigurationLabel(spec *CarbonRimVariantSpecification) string {
	if spec == nil {
		return ""
	}
	parts := make([]string, 0, 5)
	if spec.SpokeHoleCount > 0 {
		parts = append(parts, fmt.Sprintf("%dH", spec.SpokeHoleCount))
	}
	if spec.DrillingPattern != "" {
		parts = append(parts, spec.DrillingPattern)
	}
	if spec.FinishCode != "" {
		parts = append(parts, spec.FinishCode)
	}
	if strings.TrimSpace(spec.DecalName) != "" {
		parts = append(parts, strings.TrimSpace(spec.DecalName))
	}
	return strings.Join(parts, " / ")
}

package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	ProductTypeCarbonSpoke                 = "carbon_spoke"
	CarbonSpokeProductCategorySlug         = "carbon-spokes"
	CarbonSpokeProductSpecificationVersion = 1
	CarbonSpokeBodyMaterialCarbonFiber     = "carbon_fiber"
)

type CarbonSpokeEndFittingMaterial string

const (
	CarbonSpokeEndFittingMaterialAluminumAlloy  CarbonSpokeEndFittingMaterial = "aluminum_alloy"
	CarbonSpokeEndFittingMaterialStainlessSteel CarbonSpokeEndFittingMaterial = "stainless_steel"
	CarbonSpokeEndFittingMaterialAlloySteel     CarbonSpokeEndFittingMaterial = "alloy_steel"
	CarbonSpokeEndFittingMaterialTitaniumAlloy  CarbonSpokeEndFittingMaterial = "titanium_alloy"
	CarbonSpokeEndFittingMaterialCarbonFiber    CarbonSpokeEndFittingMaterial = "carbon_fiber"
	CarbonSpokeEndFittingMaterialOther          CarbonSpokeEndFittingMaterial = "other"
)

type CarbonSpokeMidsectionProfile string

const (
	CarbonSpokeMidsectionProfileBladed CarbonSpokeMidsectionProfile = "bladed"
	CarbonSpokeMidsectionProfileRound  CarbonSpokeMidsectionProfile = "round"
	CarbonSpokeMidsectionProfileOval   CarbonSpokeMidsectionProfile = "oval"
	CarbonSpokeMidsectionProfileOther  CarbonSpokeMidsectionProfile = "other"
)

type CarbonSpokeHubCompatibility string

const (
	CarbonSpokeHubCompatibilityStandardHub          CarbonSpokeHubCompatibility = "standard_hub"
	CarbonSpokeHubCompatibilityDedicatedHubRequired CarbonSpokeHubCompatibility = "dedicated_hub_required"
)

// CarbonSpokeProductSpecification describes one spoke configuration shared by its sales SKUs.
type CarbonSpokeProductSpecification struct {
	SchemaVersion     int                          `json:"schema_version"`
	Model             string                       `json:"model"`
	BodyMaterial      string                       `json:"body_material"`
	LengthMM          *float64                     `json:"length_mm,omitempty"`
	MidsectionProfile CarbonSpokeMidsectionProfile `json:"midsection_profile,omitempty"`
	// Width and thickness are measured at the spoke body midsection.
	BodyWidthMM           *float64                      `json:"body_width_mm,omitempty"`
	BodyThicknessMM       *float64                      `json:"body_thickness_mm,omitempty"`
	HubEndInterface       string                        `json:"hub_end_interface,omitempty"`
	HubEndMaterial        CarbonSpokeEndFittingMaterial `json:"hub_end_material,omitempty"`
	HubEndMaterialDetail  string                        `json:"hub_end_material_detail,omitempty"`
	RimEndInterface       string                        `json:"rim_end_interface,omitempty"`
	RimEndMaterial        CarbonSpokeEndFittingMaterial `json:"rim_end_material,omitempty"`
	RimEndMaterialDetail  string                        `json:"rim_end_material_detail,omitempty"`
	HubCompatibility      CarbonSpokeHubCompatibility   `json:"hub_compatibility,omitempty"`
	HubCompatibilityNotes string                        `json:"hub_compatibility_notes,omitempty"`
	NetWeightGrams        *float64                      `json:"net_weight_grams,omitempty"`
	TechnicalNotes        string                        `json:"technical_notes,omitempty"`
}

func (spec *CarbonSpokeProductSpecification) UnmarshalJSON(data []byte) error {
	type carbonSpokeProductSpecificationJSON CarbonSpokeProductSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*carbonSpokeProductSpecificationJSON)(spec))
}

func (spec *CarbonSpokeProductSpecification) Normalize() {
	if spec == nil {
		return
	}
	spec.Model = strings.TrimSpace(spec.Model)
	spec.BodyMaterial = strings.TrimSpace(spec.BodyMaterial)
	spec.MidsectionProfile = CarbonSpokeMidsectionProfile(strings.TrimSpace(string(spec.MidsectionProfile)))
	spec.HubEndInterface = strings.TrimSpace(spec.HubEndInterface)
	spec.HubEndMaterial = CarbonSpokeEndFittingMaterial(strings.TrimSpace(string(spec.HubEndMaterial)))
	spec.HubEndMaterialDetail = strings.TrimSpace(spec.HubEndMaterialDetail)
	spec.RimEndInterface = strings.TrimSpace(spec.RimEndInterface)
	spec.RimEndMaterial = CarbonSpokeEndFittingMaterial(strings.TrimSpace(string(spec.RimEndMaterial)))
	spec.RimEndMaterialDetail = strings.TrimSpace(spec.RimEndMaterialDetail)
	spec.HubCompatibility = CarbonSpokeHubCompatibility(strings.TrimSpace(string(spec.HubCompatibility)))
	spec.HubCompatibilityNotes = strings.TrimSpace(spec.HubCompatibilityNotes)
	spec.TechnicalNotes = strings.TrimSpace(spec.TechnicalNotes)
}

func ValidateCarbonSpokeProductSpecification(spec *CarbonSpokeProductSpecification) error {
	if spec == nil || spec.SchemaVersion != CarbonSpokeProductSpecificationVersion {
		return fmt.Errorf("carbon_spoke_specification requires schema_version %d", CarbonSpokeProductSpecificationVersion)
	}
	if strings.TrimSpace(spec.Model) == "" {
		return fmt.Errorf("carbon spoke model is required")
	}
	if spec.BodyMaterial != CarbonSpokeBodyMaterialCarbonFiber {
		return fmt.Errorf("carbon spoke body_material must be carbon_fiber")
	}
	for _, field := range []struct {
		name  string
		value string
		limit int
	}{
		{"model", spec.Model, 160},
		{"hub_end_interface", spec.HubEndInterface, 160},
		{"rim_end_interface", spec.RimEndInterface, 160},
		{"hub_compatibility_notes", spec.HubCompatibilityNotes, 500},
		{"technical_notes", spec.TechnicalNotes, 1000},
	} {
		if utf8.RuneCountInString(field.value) > field.limit {
			return fmt.Errorf("carbon spoke %s exceeds %d characters", field.name, field.limit)
		}
	}
	for _, measurement := range []struct {
		name  string
		value *float64
	}{
		{"length_mm", spec.LengthMM},
		{"body_width_mm", spec.BodyWidthMM},
		{"body_thickness_mm", spec.BodyThicknessMM},
		{"net_weight_grams", spec.NetWeightGrams},
	} {
		if measurement.value != nil && (math.IsNaN(*measurement.value) || math.IsInf(*measurement.value, 0) || *measurement.value <= 0) {
			return fmt.Errorf("carbon spoke %s must be finite and positive", measurement.name)
		}
	}
	switch spec.MidsectionProfile {
	case "", CarbonSpokeMidsectionProfileBladed, CarbonSpokeMidsectionProfileRound, CarbonSpokeMidsectionProfileOval, CarbonSpokeMidsectionProfileOther:
	default:
		return fmt.Errorf("carbon spoke midsection_profile is unsupported")
	}
	switch spec.HubCompatibility {
	case "", CarbonSpokeHubCompatibilityStandardHub, CarbonSpokeHubCompatibilityDedicatedHubRequired:
	default:
		return fmt.Errorf("carbon spoke hub_compatibility is unsupported")
	}
	for _, end := range []struct {
		field    string
		material CarbonSpokeEndFittingMaterial
		detail   string
	}{
		{"hub_end_material", spec.HubEndMaterial, spec.HubEndMaterialDetail},
		{"rim_end_material", spec.RimEndMaterial, spec.RimEndMaterialDetail},
	} {
		if err := validateCarbonSpokeEndFittingMaterial(end.field, end.material, end.detail); err != nil {
			return err
		}
	}
	return nil
}

func validateCarbonSpokeEndFittingMaterial(field string, material CarbonSpokeEndFittingMaterial, detail string) error {
	switch material {
	case "", CarbonSpokeEndFittingMaterialAluminumAlloy, CarbonSpokeEndFittingMaterialStainlessSteel,
		CarbonSpokeEndFittingMaterialAlloySteel, CarbonSpokeEndFittingMaterialTitaniumAlloy,
		CarbonSpokeEndFittingMaterialCarbonFiber, CarbonSpokeEndFittingMaterialOther:
	default:
		return fmt.Errorf("carbon spoke %s is unsupported", field)
	}
	if utf8.RuneCountInString(detail) > 160 {
		return fmt.Errorf("carbon spoke %s_detail exceeds 160 characters", field)
	}
	if material == CarbonSpokeEndFittingMaterialOther && strings.TrimSpace(detail) == "" {
		return fmt.Errorf("carbon spoke %s_detail is required for other material", field)
	}
	return nil
}

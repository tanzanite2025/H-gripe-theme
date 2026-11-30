package product

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const ProductTypeHub = "hub"

type HubSalesUnit string

const (
	HubSalesUnitFrontHub HubSalesUnit = "front_hub"
	HubSalesUnitRearHub  HubSalesUnit = "rear_hub"
	HubSalesUnitHubset   HubSalesUnit = "hubset"
)

type HubProductAxleType string

const (
	HubProductAxleTypeQuickRelease HubProductAxleType = "quick_release"
	HubProductAxleTypeThruAxle     HubProductAxleType = "thru_axle"
	HubProductAxleTypeBoltOn       HubProductAxleType = "bolt_on"
	HubProductAxleTypeOther        HubProductAxleType = "other"
)

type HubProductPosition string

const (
	HubProductPositionFront HubProductPosition = "front_hub"
	HubProductPositionRear  HubProductPosition = "rear_hub"
)

type HubSpecification struct {
	SchemaVersion int                      `json:"schema_version"`
	SalesUnit     HubSalesUnit             `json:"sales_unit"`
	Model         string                   `json:"model"`
	RidingUses    []string                 `json:"riding_uses"`
	FrontHub      *HubProductPositionFacts `json:"front_hub,omitempty"`
	RearHub       *HubProductPositionFacts `json:"rear_hub,omitempty"`
}

type HubProductPositionFacts struct {
	Material            string                  `json:"material,omitempty"`
	BearingType         string                  `json:"bearing_type,omitempty"`
	SpokeFlangeGeometry *HubSpokeFlangeGeometry `json:"spoke_flange_geometry,omitempty"`
}

type HubSpokeFlangeGeometry struct {
	LeftFlangeDistanceFromCenterMM  *float64 `json:"left_flange_distance_from_center_mm"`
	RightFlangeDistanceFromCenterMM *float64 `json:"right_flange_distance_from_center_mm"`
	LeftFlangePCDMM                 *float64 `json:"left_flange_pcd_mm"`
	RightFlangePCDMM                *float64 `json:"right_flange_pcd_mm"`
}

type HubVariantSpecification struct {
	FrontHub *HubVariantPositionConfiguration `json:"front_hub,omitempty"`
	RearHub  *HubVariantPositionConfiguration `json:"rear_hub,omitempty"`
}

type HubVariantPositionConfiguration struct {
	AxleType              string   `json:"axle_type"`
	AxleStandard          string   `json:"axle_standard"`
	AxleSpacingMM         int      `json:"axle_spacing_mm"`
	BrakeInterface        string   `json:"brake_interface"`
	SpokeHoleCount        int      `json:"spoke_hole_count"`
	SpokeHoleDistribution string   `json:"spoke_hole_distribution,omitempty"`
	SpokeHeadStyle        string   `json:"spoke_head_style"`
	SpokeHoleDiameterMM   *float64 `json:"spoke_hole_diameter_mm,omitempty"`
	WeightG               *float64 `json:"weight_g,omitempty"`
	DriveInterface        string   `json:"drive_interface,omitempty"`
	FreehubBody           string   `json:"freehub_body,omitempty"`
}

func (spec *HubSpecification) UnmarshalJSON(data []byte) error {
	type hubSpecificationJSON HubSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*hubSpecificationJSON)(spec))
}

func (spec *HubVariantSpecification) UnmarshalJSON(data []byte) error {
	type hubVariantSpecificationJSON HubVariantSpecification
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode((*hubVariantSpecificationJSON)(spec))
}

func (spec *HubSpecification) Normalize() {
	if spec == nil {
		return
	}
	spec.SalesUnit = HubSalesUnit(strings.TrimSpace(string(spec.SalesUnit)))
	spec.Model = strings.TrimSpace(spec.Model)
	normalizeProductRidingUses(spec.RidingUses)
	if spec.FrontHub != nil {
		spec.FrontHub.normalize()
	}
	if spec.RearHub != nil {
		spec.RearHub.normalize()
	}
}

func (facts *HubProductPositionFacts) normalize() {
	facts.Material = strings.TrimSpace(facts.Material)
	facts.BearingType = strings.TrimSpace(facts.BearingType)
}

func (spec *HubVariantSpecification) Normalize() {
	if spec == nil {
		return
	}
	if spec.FrontHub != nil {
		spec.FrontHub.normalize()
	}
	if spec.RearHub != nil {
		spec.RearHub.normalize()
	}
}

func (configuration *HubVariantPositionConfiguration) normalize() {
	configuration.AxleType = strings.ToLower(strings.TrimSpace(configuration.AxleType))
	configuration.AxleStandard = strings.TrimSpace(configuration.AxleStandard)
	configuration.BrakeInterface = strings.ToLower(strings.TrimSpace(configuration.BrakeInterface))
	configuration.SpokeHoleDistribution = strings.ToLower(strings.TrimSpace(configuration.SpokeHoleDistribution))
	configuration.SpokeHeadStyle = strings.ToLower(strings.TrimSpace(configuration.SpokeHeadStyle))
	configuration.DriveInterface = strings.ToLower(strings.TrimSpace(configuration.DriveInterface))
	configuration.FreehubBody = strings.TrimSpace(configuration.FreehubBody)
}

func isSupportedHubProductAxleType(axleType HubProductAxleType) bool {
	switch axleType {
	case HubProductAxleTypeQuickRelease, HubProductAxleTypeThruAxle, HubProductAxleTypeBoltOn, HubProductAxleTypeOther:
		return true
	default:
		return false
	}
}

func ValidateHubSpecification(spec *HubSpecification) error {
	if spec == nil || spec.SchemaVersion != 1 {
		return fmt.Errorf("hub_specification requires schema_version 1")
	}
	if spec.SalesUnit != HubSalesUnitFrontHub && spec.SalesUnit != HubSalesUnitRearHub && spec.SalesUnit != HubSalesUnitHubset {
		return fmt.Errorf("hub_specification.sales_unit must be front_hub, rear_hub or hubset")
	}
	if strings.TrimSpace(spec.Model) == "" || len(spec.Model) > 160 {
		return fmt.Errorf("hub_specification.model is required and must not exceed 160 bytes")
	}
	if err := ValidateProductRidingUses(spec.RidingUses, true); err != nil {
		return err
	}
	if requiresFrontHub(spec.SalesUnit) != (spec.FrontHub != nil) {
		return fmt.Errorf("hub_specification.front_hub does not match sales_unit")
	}
	if requiresRearHub(spec.SalesUnit) != (spec.RearHub != nil) {
		return fmt.Errorf("hub_specification.rear_hub does not match sales_unit")
	}
	if spec.FrontHub != nil {
		if err := validateHubProductPositionFacts("front_hub", spec.FrontHub); err != nil {
			return err
		}
	}
	if spec.RearHub != nil {
		if err := validateHubProductPositionFacts("rear_hub", spec.RearHub); err != nil {
			return err
		}
	}
	return nil
}

func ValidateHubVariantSpecification(productSpecification *HubSpecification, variantSpecification *HubVariantSpecification) error {
	if productSpecification == nil {
		return fmt.Errorf("hub_specification is required before validating hub SKU configuration")
	}
	if variantSpecification == nil {
		return fmt.Errorf("hub SKU requires hub_variant_specification")
	}
	if requiresFrontHub(productSpecification.SalesUnit) != (variantSpecification.FrontHub != nil) {
		return fmt.Errorf("hub_variant_specification.front_hub does not match sales_unit")
	}
	if requiresRearHub(productSpecification.SalesUnit) != (variantSpecification.RearHub != nil) {
		return fmt.Errorf("hub_variant_specification.rear_hub does not match sales_unit")
	}
	if variantSpecification.FrontHub != nil {
		if err := validateHubVariantPositionConfiguration("front_hub", variantSpecification.FrontHub, false); err != nil {
			return err
		}
	}
	if variantSpecification.RearHub != nil {
		if err := validateHubVariantPositionConfiguration("rear_hub", variantSpecification.RearHub, true); err != nil {
			return err
		}
	}
	return nil
}

func HubVariantSalesConfigurationIdentity(specification *HubVariantSpecification) string {
	if specification == nil {
		return ""
	}
	identity := *specification
	if identity.FrontHub != nil {
		front := *identity.FrontHub
		front.WeightG = nil
		identity.FrontHub = &front
	}
	if identity.RearHub != nil {
		rear := *identity.RearHub
		rear.WeightG = nil
		identity.RearHub = &rear
	}
	encoded, _ := json.Marshal(identity)
	return string(encoded)
}

func requiresFrontHub(salesUnit HubSalesUnit) bool {
	return salesUnit == HubSalesUnitFrontHub || salesUnit == HubSalesUnitHubset
}

func requiresRearHub(salesUnit HubSalesUnit) bool {
	return salesUnit == HubSalesUnitRearHub || salesUnit == HubSalesUnitHubset
}

func validateHubProductPositionFacts(position string, facts *HubProductPositionFacts) error {
	if len(facts.Material) > 120 {
		return fmt.Errorf("hub_specification.%s.material exceeds 120 bytes", position)
	}
	if len(facts.BearingType) > 120 {
		return fmt.Errorf("hub_specification.%s.bearing_type exceeds 120 bytes", position)
	}
	if facts.SpokeFlangeGeometry != nil {
		geometry := facts.SpokeFlangeGeometry
		values := []*float64{
			geometry.LeftFlangeDistanceFromCenterMM,
			geometry.RightFlangeDistanceFromCenterMM,
			geometry.LeftFlangePCDMM,
			geometry.RightFlangePCDMM,
		}
		filled := 0
		for _, value := range values {
			if value != nil {
				filled++
			}
		}
		if filled != len(values) {
			return fmt.Errorf("hub_specification.%s.spoke_flange_geometry requires all four flange measurements", position)
		}
		for index, value := range values {
			maximum := 100.0
			if index >= 2 {
				maximum = 150
			}
			if !isFiniteHubMeasurement(*value) || *value <= 0 || *value > maximum {
				return fmt.Errorf("hub_specification.%s.spoke_flange_geometry measurement is outside its supported range", position)
			}
		}
	}
	return nil
}

func validateHubVariantPositionConfiguration(position string, configuration *HubVariantPositionConfiguration, rear bool) error {
	if !isSupportedHubProductAxleType(HubProductAxleType(configuration.AxleType)) {
		return fmt.Errorf("hub_variant_specification.%s.axle_type is unsupported", position)
	}
	if configuration.AxleStandard == "" || len(configuration.AxleStandard) > 120 {
		return fmt.Errorf("hub_variant_specification.%s.axle_standard is required and must not exceed 120 bytes", position)
	}
	if configuration.AxleSpacingMM <= 0 || configuration.AxleSpacingMM > 250 {
		return fmt.Errorf("hub_variant_specification.%s.axle_spacing_mm must be between 1 and 250 mm", position)
	}
	switch configuration.BrakeInterface {
	case "6_bolt", "center_lock", "rim_brake", "no_disc_mount", "other":
	default:
		return fmt.Errorf("hub_variant_specification.%s.brake_interface is unsupported", position)
	}
	if configuration.SpokeHoleCount < 1 || configuration.SpokeHoleCount > 128 {
		return fmt.Errorf("hub_variant_specification.%s.spoke_hole_count must be between 1 and 128", position)
	}
	if configuration.SpokeHoleDistribution != "" {
		switch configuration.SpokeHoleDistribution {
		case "uniform", "paired", "2-to-1", "g3", "other":
		default:
			return fmt.Errorf("hub_variant_specification.%s.spoke_hole_distribution is unsupported", position)
		}
	}
	switch configuration.SpokeHeadStyle {
	case "j_bend", "straight_pull", "other":
	default:
		return fmt.Errorf("hub_variant_specification.%s.spoke_head_style is unsupported", position)
	}
	if configuration.SpokeHoleDiameterMM != nil && (!isFiniteHubMeasurement(*configuration.SpokeHoleDiameterMM) || *configuration.SpokeHoleDiameterMM > 10) {
		return fmt.Errorf("hub_variant_specification.%s.spoke_hole_diameter_mm must be positive and no greater than 10 mm", position)
	}
	if configuration.WeightG != nil && !isFiniteHubMeasurement(*configuration.WeightG) {
		return fmt.Errorf("hub_variant_specification.%s.weight_g must be a finite positive number", position)
	}
	if !rear {
		if configuration.DriveInterface != "" || configuration.FreehubBody != "" {
			return fmt.Errorf("hub_variant_specification.front_hub cannot contain rear drive fields")
		}
		return nil
	}
	switch configuration.DriveInterface {
	case "freehub":
		if configuration.FreehubBody == "" || len(configuration.FreehubBody) > 120 {
			return fmt.Errorf("hub_variant_specification.rear_hub.freehub_body is required for freehub drive interface")
		}
	case "freewheel", "fixed", "single_speed", "internal_gear", "other":
		if configuration.FreehubBody != "" {
			return fmt.Errorf("hub_variant_specification.rear_hub.freehub_body is only valid with freehub drive interface")
		}
	default:
		return fmt.Errorf("hub_variant_specification.rear_hub.drive_interface is unsupported")
	}
	return nil
}

func isFiniteHubMeasurement(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}
